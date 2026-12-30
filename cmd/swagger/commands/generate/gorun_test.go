// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/linked"
	"github.com/go-swagger/go-swagger/generator"
)

//nolint:paralleltest // linked.Set changes a package variable
func TestWarnGoRun(t *testing.T) {
	var diagnostics []generator.Diagnostic
	opts := generator.NewGenOpts()
	opts.WithGoRunGoGenerate = true
	opts.OnDiagnostic = func(d generator.Diagnostic) { diagnostics = append(diagnostics, d) }

	warnGoRun(opts)
	assert.Empty(t, diagnostics, "an official swagger has no package")

	linked.Set(linked.Package{Path: "example.com/shop"})
	t.Cleanup(func() { linked.Set() })
	warnGoRun(opts)
	require.Len(t, diagnostics, 1)
	assert.EqualT(t, codeLinkedPackages, diagnostics[0].Code)
	assert.EqualT(t, generator.SeverityWarning, diagnostics[0].Severity)
}
