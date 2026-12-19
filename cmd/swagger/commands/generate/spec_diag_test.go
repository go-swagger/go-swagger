// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate

import (
	"bytes"
	"go/token"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/testify/v2/assert"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/diag"
)

func TestSpecFileDiagnosticHandler(t *testing.T) {
	t.Parallel()

	workDir := t.TempDir()
	at := token.Position{Filename: filepath.Join(workDir, "api", "pet.go"), Line: 12, Column: 3}
	diagnostics := []codescan.Diagnostic{
		{Pos: at, Severity: codescan.SeverityHint, Code: "scan.hint", Message: "a hint"},
		{Pos: at, Severity: codescan.SeverityWarning, Code: "validate.shape-mismatch", Message: "a warning"},
		{Pos: at, Severity: codescan.SeverityError, Code: "parse.invalid-annotation", Message: "an error"},
	}

	run := func(minSeverity diag.Severity) string {
		var buf bytes.Buffer
		s := &SpecFile{WorkDir: workDir}
		handler := s.diagnosticHandler(diag.NewLogger(slog.New(slog.NewTextHandler(&buf, nil)), minSeverity))
		for _, d := range diagnostics {
			handler(d)
		}

		return buf.String()
	}

	t.Run("should log warnings and errors by default, with a path relative to the work dir", func(t *testing.T) {
		t.Parallel()

		out := run(diag.SeverityInfo)
		assert.StringNotContainsT(t, out, "a hint")
		assert.StringContainsT(t, out,
			`level=WARN msg="a warning" severity=warning diagnostic=validate.shape-mismatch file=`+
				filepath.Join("api", "pet.go")+` line=12 column=3`)
		assert.StringContainsT(t, out, `level=ERROR msg="an error" severity=error diagnostic=parse.invalid-annotation`)
	})

	t.Run("should log codescan hints with --min-severity=hint", func(t *testing.T) {
		t.Parallel()

		assert.StringContainsT(t, run(diag.SeverityHint), `level=INFO msg="a hint" severity=hint diagnostic=scan.hint`)
	})
}
