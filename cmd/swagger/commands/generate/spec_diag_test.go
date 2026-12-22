// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate

import (
	"bytes"
	"go/token"
	"log/slog"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/codescan"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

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

// TestSpecFileNameCollisions_Issue1098 scans two packages that declare the same model. codescan keeps both models
// under distinct names and warns about the collision.
//
// swagger flatten and swagger mixin warn about their own name collisions: see the tests of the commands package.
func TestSpecFileNameCollisions_Issue1098(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	s := &SpecFile{
		WorkDir:    filepath.Join("..", "..", "..", "..", "testdata", "enhancements", "caps-runs"),
		ScanModels: true,
		Output:     flags.Filename(filepath.Join(t.TempDir(), "spec.json")),
	}
	require.NoError(t, s.scan(nil, diag.NewLogger(slog.New(slog.NewTextHandler(&buf, nil)), diag.SeverityHint)))

	out := buf.String()
	assert.StringContainsT(t, out, `level=WARN msg="model name \"ACMEChallengeType\" is declared in 2 packages`)
	assert.StringContainsT(t, out, "diagnostic=validate.colliding-model-name")
	assert.StringContainsT(t, out, `api -> APIACMEChallengeType, `)
	assert.StringContainsT(t, out, `system -> SystemACMEChallengeType]`)
	assert.StringContainsT(t, out, "diagnostic=scan.renamed-definition file="+filepath.Join("api", "api.go"))
	assert.StringContainsT(t, out, "diagnostic=scan.renamed-definition file="+filepath.Join("system", "system.go"))
}
