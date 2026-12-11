// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"sync"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
)

func TestDiagnostic(t *testing.T) {
	t.Parallel()

	t.Run("should order hint < info < warning < error", func(t *testing.T) {
		t.Parallel()

		assert.Less(t, SeverityHint, SeverityInfo)
		assert.Less(t, SeverityInfo, SeverityWarning)
		assert.Less(t, SeverityWarning, SeverityError)
	})

	t.Run("should format a diagnostic with its location", func(t *testing.T) {
		t.Parallel()

		d := Diagnostic{Severity: SeverityWarning, Code: "codegen.test", Message: "skipped", Location: "/definitions/Pet"}
		assert.EqualT(t, "/definitions/Pet: warning: skipped [codegen.test]", d.String())
		assert.EqualT(t, "-: info: done [codegen.test]", Diagnostic{Severity: SeverityInfo, Code: "codegen.test", Message: "done"}.String())
	})
}

func TestDiagnosticsSink(t *testing.T) {
	t.Parallel()

	t.Run("should drop diagnostics without a callback", func(t *testing.T) {
		t.Parallel()

		var nilSink *diagnostics
		assert.NotPanics(t, func() {
			nilSink.report(Diagnostic{Severity: SeverityWarning, Code: "codegen.test", Message: "dropped"})
			newDiagnostics(nil).report(Diagnostic{Severity: SeverityWarning, Code: "codegen.test", Message: "dropped"})
		})
	})

	t.Run("should serialize concurrent reports", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic // appended without a lock: the sink serializes the calls
		sink := newDiagnostics(func(d Diagnostic) { got = append(got, d) })

		const reports = 64
		var wg sync.WaitGroup
		for range reports {
			wg.Go(func() { sink.report(Diagnostic{Severity: SeverityInfo, Code: "codegen.test", Message: "report"}) })
		}
		wg.Wait()

		assert.Len(t, got, reports)
	})
}

func TestDiagnosticsPlumbing(t *testing.T) {
	t.Parallel()

	var got []Diagnostic
	opts := NewGenOpts(ForServer(),
		WithSpec("../testdata/bugs/1858/fixture-1858.yaml"),
		WithTarget(t.TempDir()),
		WithDiagnostics(func(d Diagnostic) { got = append(got, d) }),
	)
	require.NoError(t, opts.Prepare())
	require.NotNil(t, opts.diagnostics)

	doc, err := loads.Spec(opts.Spec)
	require.NoError(t, err)

	t.Run("should give the sink to the type resolvers", func(t *testing.T) {
		t.Parallel()

		resolver := newTypeResolver("models", doc, opts)
		assert.Same(t, opts.diagnostics, resolver.diagnostics)
		assert.Same(t, opts.diagnostics, resolver.NewWithModelName("Pet").diagnostics)
	})

	t.Run("should give the sink to the model analysis", func(t *testing.T) {
		t.Parallel()

		assert.Same(t, opts.diagnostics, newModelAnalysis(doc, analysis.New(doc.Spec()), opts).diagnostics)
	})

	t.Run("should deliver to the callback of the options", func(t *testing.T) {
		t.Parallel()

		opts.diagnostics.report(Diagnostic{Severity: SeverityWarning, Code: "codegen.test", Location: "/definitions/Pet", Message: "reached"})
		require.Len(t, got, 1)
		assert.EqualT(t, "/definitions/Pet: warning: reached [codegen.test]", got[0].String())
	})
}
