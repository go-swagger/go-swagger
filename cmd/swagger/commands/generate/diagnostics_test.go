// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/diag"
	"github.com/go-swagger/go-swagger/generator"
)

func TestGeneratorDiagnosticHandler(t *testing.T) {
	t.Parallel()

	diagnostics := []generator.Diagnostic{
		{Severity: generator.SeverityHint, Code: "codegen.external-type", Message: "a hint"},
		{Severity: generator.SeverityInfo, Code: generator.CodeSummary, Message: "an info"},
		{Severity: generator.SeverityWarning, Code: generator.CodeUndecodableMedia, Message: "a warning", Location: "/paths/~1a/get"},
		{Severity: generator.SeverityError, Code: "codegen.test", Message: "an error"},
	}

	run := func(minSeverity diag.Severity) string {
		var buf bytes.Buffer
		handler := generatorDiagnosticHandler(diag.NewLogger(slog.New(slog.NewTextHandler(&buf, nil)), minSeverity))
		for _, d := range diagnostics {
			handler(d)
		}

		return buf.String()
	}

	t.Run("should log info and above by default, with the location", func(t *testing.T) {
		t.Parallel()

		out := run(diag.SeverityInfo)
		assert.StringNotContainsT(t, out, "a hint")
		assert.StringContainsT(t, out, `level=INFO msg="an info" severity=info diagnostic=codegen.summary`)
		assert.StringContainsT(t, out,
			`level=WARN msg="a warning" severity=warning diagnostic=codegen.undecodable-media location=/paths/~1a/get`)
		assert.StringContainsT(t, out, `level=ERROR msg="an error" severity=error diagnostic=codegen.test`)
	})

	t.Run("should log hints with --min-severity=hint", func(t *testing.T) {
		t.Parallel()

		assert.StringContainsT(t, run(diag.SeverityHint), `level=INFO msg="a hint" severity=hint diagnostic=codegen.external-type`)
	})
}

func TestCommandDiagnostics(t *testing.T) {
	t.Parallel()

	collect := func() (*generator.GenOpts, *[]generator.Diagnostic) {
		var got []generator.Diagnostic

		return generator.NewGenOpts(generator.WithDiagnostics(func(d generator.Diagnostic) { got = append(got, d) })), &got
	}

	t.Run("should warn about deprecated options", func(t *testing.T) {
		t.Parallel()

		opts, got := collect()
		s := &Server{WithContext: true}
		s.Shared.AllowTemplateOverride = true
		s.Shared.WithCustomFormatter = true
		s.apply(opts)

		messages := make([]string, 0, len(*got))
		for _, d := range *got {
			assert.EqualT(t, codeDeprecatedOption, d.Code)
			assert.EqualT(t, generator.SeverityWarning, d.Severity)
			messages = append(messages, d.Message)
		}
		assert.ElementsMatch(t, []string{
			"deprecated option --with-context is ignored",
			"deprecated option --allow-template-override is ignored",
			"deprecated option --with-custom-formatter is ignored",
		}, messages)
	})

	t.Run("should warn that --existing-models is ignored for models", func(t *testing.T) {
		t.Parallel()

		opts, got := collect()
		m := &Model{}
		m.Models.ExistingModels = "example.com/models"
		m.apply(opts)

		require.Len(t, *got, 1)
		assert.EqualT(t, codeIgnoredOption, (*got)[0].Code)
	})
}

func TestGenerateModelDiagnostics(t *testing.T) {
	// not parallel: diag.SetOutput changes the output of every colorized logger
	var buf bytes.Buffer
	diag.SetOutput(&buf)
	t.Cleanup(func() { diag.SetOutput(nil) })

	target := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(target, "go.mod"), []byte("module example.com/diagnostics\n"), 0o600))

	m := &Model{}
	_, _ = flags.ParseArgs(m, nil)
	m.Shared.Spec = flags.Filename(filepath.Join("..", "..", "..", "..", "testdata", "enhancements", "guard-formats", "fixture-guard-formats.yaml"))
	m.Shared.Target = flags.Filename(target)
	m.Diagnostics.Colorized = true
	require.NoError(t, m.Execute(nil))

	out := buf.String()
	assert.StringContainsT(t, out, `does not fit type for format "binary": skipped`)
	assert.StringContainsT(t, out, "diagnostic=codegen.incompatible-validation")
	assert.StringContainsT(t, out, "diagnostic=codegen.summary")
	assert.StringContainsT(t, out, "diagnostic=cmd.imports")
	assert.StringContainsT(t, out, "github.com/go-openapi/validate", "the models import validate")
	assert.StringNotContainsT(t, out, "github.com/go-openapi/loads", "the models do not import loads")
	assert.StringNotContainsT(t, out, "example.com/diagnostics", "the module needs no requirement on itself")
}

func TestCommandErrorDiagnostic(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "missing.yaml")

	t.Run("should report the error of the command as a diagnostic", func(t *testing.T) {
		t.Parallel()

		var got []generator.Diagnostic
		m := &Model{}
		_, _ = flags.ParseArgs(m, nil)
		m.Shared.Spec = flags.Filename(missing)
		m.SetOnDiagnostic(func(d generator.Diagnostic) { got = append(got, d) })

		err := m.Execute(nil)
		require.Error(t, err)
		assert.TrueT(t, diag.IsReported(err))
		require.Len(t, got, 1)
		assert.EqualT(t, CodeFailed, got[0].Code)
		assert.EqualT(t, generator.SeverityError, got[0].Severity)
		assert.EqualT(t, err.Error(), got[0].Message)
	})

	t.Run("should leave the error to the root command with --quiet", func(t *testing.T) {
		t.Parallel()

		m := &Model{}
		_, _ = flags.ParseArgs(m, nil)
		m.Shared.Spec = flags.Filename(missing)
		m.Diagnostics.Quiet = true

		err := m.Execute(nil)
		require.Error(t, err)
		assert.FalseT(t, diag.IsReported(err))
	})
}
