// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"bytes"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/analysis/diff"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/diag"
)

func TestFlattenDiagnostics(t *testing.T) {
	spec := filepath.Join(fixtureBase(), "enhancements", "flatten-conflicts", "swagger.yaml")

	run := func(t *testing.T, flattenOptions ...string) []analysis.Diagnostic {
		t.Helper()

		var got []analysis.Diagnostic
		c := &FlattenSpec{Output: flags.Filename(filepath.Join(t.TempDir(), "flat.json"))}
		c.WithFlatten = flattenOptions
		c.SetOnDiagnostic(func(d analysis.Diagnostic) { got = append(got, d) })
		require.NoError(t, c.Execute([]string{spec}))

		return got
	}

	t.Run("should warn about generated names, save with x-go-name", func(t *testing.T) {
		got := run(t)
		require.Len(t, got, 2)
		for _, d := range got {
			assert.EqualT(t, analysis.CodeFlattenGeneratedName, d.Code)
		}
		assert.EqualT(t, "/definitions/getAOKBodyOAIGen", got[0].Location)
		assert.EqualT(t, analysis.SeverityWarning, got[0].Severity)
		assert.EqualT(t, "/definitions/getCOKBodyOAIGen", got[1].Location)
		assert.EqualT(t, analysis.SeverityHint, got[1].Severity)
	})

	t.Run("should report nothing with noverbose", func(t *testing.T) {
		assert.Empty(t, run(t, "noverbose"))
	})
}

func TestServeFlattenDiagnostics(t *testing.T) {
	spec := filepath.Join(fixtureBase(), "enhancements", "flatten-conflicts", "swagger.yaml")

	load := func(t *testing.T, flatten bool) []analysis.Diagnostic {
		t.Helper()

		var got []analysis.Diagnostic
		c := &ServeCmd{Flatten: flatten}
		_, err := c.loadSpec(spec, nil, func(d analysis.Diagnostic) { got = append(got, d) })
		require.NoError(t, err)

		return got
	}

	t.Run("should warn about generated names with --flatten", func(t *testing.T) {
		got := load(t, true)
		require.Len(t, got, 2)
		assert.EqualT(t, analysis.CodeFlattenGeneratedName, got[0].Code)
		assert.EqualT(t, "/definitions/getAOKBodyOAIGen", got[0].Location)
	})

	t.Run("should report nothing without --flatten", func(t *testing.T) {
		assert.Empty(t, load(t, false))
	})
}

func TestMixinDiagnostics(t *testing.T) {
	primary := filepath.Join(fixtureBase(), "bugs", "1536", "fixture-1536.yaml")
	mixin := filepath.Join(fixtureBase(), "bugs", "1536", "fixture-1536-2.yaml")

	var got []analysis.Diagnostic
	c := &MixinSpec{ExpectedCollisionCount: 3, Output: flags.Filename(filepath.Join(t.TempDir(), "mixed.json"))}
	c.SetOnDiagnostic(func(d analysis.Diagnostic) { got = append(got, d) })
	require.NoError(t, c.Execute([]string{primary, mixin}))

	require.NotEmpty(t, got)
	for _, d := range got {
		assert.StringContainsT(t, d.Message, mixin)
	}
}

func TestDiffDiagnostics(t *testing.T) {
	run := func(t *testing.T, ignoreFile string) []analysis.Diagnostic {
		t.Helper()

		var got []analysis.Diagnostic
		c := &DiffCommand{IgnoreFile: ignoreFile, Format: JSONFormat, Destination: filepath.Join(t.TempDir(), "report.json")}
		c.Args.OldSpec = fixtureDiffPath("enum", ".v1.json")
		c.Args.NewSpec = fixtureDiffPath("enum", ".v2.json")
		c.SetOnDiagnostic(func(d analysis.Diagnostic) { got = append(got, d) })
		_ = c.Execute(nil) // an error when there are breaking changes

		return got
	}

	got := run(t, "")
	require.NotEmpty(t, got)
	for _, d := range got {
		assert.EqualT(t, diff.CodeBreaking, d.Code)
		assert.EqualT(t, analysis.SeverityWarning, d.Severity)
	}

	assert.Less(t, len(run(t, fixtureDiffPath("ignoreFile.json"))), len(got), "ignored changes give no diagnostic")
}

func TestDiagnosticsLog(t *testing.T) {
	// not parallel: diag.SetOutput changes the output of every colorized logger
	var buf bytes.Buffer
	diag.SetOutput(&buf)
	t.Cleanup(func() { diag.SetOutput(nil) })

	log := func(t *testing.T, options diag.Options) string {
		t.Helper()

		buf.Reset()
		options.Colorized = true
		w := withDiagnostics{Diagnostics: options}
		callback, err := w.diagnosticCallback()
		require.NoError(t, err)
		for _, d := range []analysis.Diagnostic{
			{Severity: analysis.SeverityHint, Code: "hint", Message: "a hint"},
			{Severity: analysis.SeverityInfo, Code: "info", Message: "an info"},
			{Severity: analysis.SeverityWarning, Code: "warning", Message: "a warning", Location: "/definitions/Pet"},
			{Severity: analysis.SeverityError, Code: "error", Message: "an error"},
		} {
			callback(d)
		}

		return buf.String()
	}

	out := log(t, diag.Options{})
	assert.StringNotContainsT(t, out, "a hint")
	for _, expected := range []string{"severity=info", "severity=warning", "severity=error", "diagnostic=warning", "location=/definitions/Pet"} {
		assert.StringContainsT(t, out, expected)
	}

	assert.StringContainsT(t, log(t, diag.Options{MinSeverity: "hint"}), "a hint")
	assert.Empty(t, log(t, diag.Options{Quiet: true}))

	w := withDiagnostics{Diagnostics: diag.Options{MinSeverity: "wrong"}}
	_, err := w.diagnosticCallback()
	require.Error(t, err)
}
