// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"bytes"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/analysis"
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
