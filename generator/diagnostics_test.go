// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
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

	t.Run("should drop repeated diagnostics", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic
		sink := newDiagnostics(func(d Diagnostic) { got = append(got, d) })
		warning := Diagnostic{Severity: SeverityWarning, Code: "codegen.test", Message: "once"}
		sink.report(warning)
		sink.report(warning)
		sink.report(Diagnostic{Severity: SeverityWarning, Code: "codegen.test", Message: "once", Location: "/definitions/Pet"})

		assert.Len(t, got, 2)
	})

	t.Run("should serialize concurrent reports", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic // appended without a lock: the sink serializes the calls
		sink := newDiagnostics(func(d Diagnostic) { got = append(got, d) })

		const reports = 64
		var wg sync.WaitGroup
		for i := range reports {
			wg.Go(func() {
				sink.report(Diagnostic{Severity: SeverityInfo, Code: "codegen.test", Message: strconv.Itoa(i)})
			})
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

// diagnosticsCollector collects the diagnostics of a generator run, for tests.
type diagnosticsCollector struct {
	mx  sync.Mutex
	got []Diagnostic
}

// collectDiagnostics installs a new collector on opts, prepared or not, and returns it.
func collectDiagnostics(opts *GenOpts) *diagnosticsCollector {
	c := &diagnosticsCollector{}
	opts.OnDiagnostic = c.collect
	opts.diagnostics = newDiagnostics(c.collect)

	return c
}

// Len returns the number of diagnostics collected so far.
func (c *diagnosticsCollector) Len() int {
	c.mx.Lock()
	defer c.mx.Unlock()

	return len(c.got)
}

// Since returns the diagnostics collected after the first n, one [Diagnostic.String] per line.
func (c *diagnosticsCollector) Since(n int) string {
	c.mx.Lock()
	defer c.mx.Unlock()

	var b strings.Builder
	for _, d := range c.got[n:] {
		b.WriteString(d.String())
		b.WriteByte('\n')
	}

	return b.String()
}

// String returns all the diagnostics collected, one per line.
func (c *diagnosticsCollector) String() string {
	return c.Since(0)
}

func (c *diagnosticsCollector) collect(d Diagnostic) {
	c.mx.Lock()
	defer c.mx.Unlock()

	c.got = append(c.got, d)
}

func TestDiagnosticsReported(t *testing.T) {
	t.Parallel()

	t.Run("should report an enum on a binary format", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic
		schema := new(spec.Schema).Typed(str, "binary").WithEnum("a", "b")
		guardFormatConflicts(newDiagnostics(func(d Diagnostic) { got = append(got, d) }), "binary", schema)

		require.Len(t, got, 1)
		assert.EqualT(t, CodeIncompatibleValidation, got[0].Code)
		assert.StringContainsT(t, got[0].Message, "validation enum")
		assert.Empty(t, schema.Enum)
	})

	t.Run("should report an unknown kind hint of x-go-type", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic
		ext := spec.Extensions{}
		ext.Add(extensions.GoType, map[string]any{"type": "Thing", "hints": map[string]any{"kind": "blob"}})
		_, ok := hasExternalType(newDiagnostics(func(d Diagnostic) { got = append(got, d) }), ext)

		assert.TrueT(t, ok)
		require.Len(t, got, 1)
		assert.EqualT(t, `x-go-type hint kind "blob" is not supported: ignored`, got[0].Message)
	})

	t.Run("should locate an undecodable response at its operation", func(t *testing.T) {
		t.Parallel()

		b, err := opBuilder(t, "textArray", "../testdata/bugs/1787/fixture-1787.yaml")
		require.NoError(t, err)
		diagnostics := collectDiagnostics(b.GenOpts)
		_, err = b.MakeOperation()
		require.NoError(t, err)

		assert.StringContainsT(t, diagnostics.String(),
			`/paths/~1text-array/get: warning: operation "textArray" produces only text/plain`)
	})

	t.Run("should summarize a run", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic
		target := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(target, "go.mod"), []byte("module example.com/summary\n"), 0o600))
		opts := NewGenOpts(ForServer(),
			WithSpec("../testdata/codegen/todolist.simple.yml"),
			WithTarget(target),
			WithDiagnostics(func(d Diagnostic) { got = append(got, d) }),
		)
		require.NoError(t, GenerateModels(nil, opts))

		require.NotEmpty(t, got)
		summary := got[len(got)-1]
		assert.EqualT(t, CodeSummary, summary.Code)
		assert.EqualT(t, SeverityInfo, summary.Severity)
		assert.Regexp(t, `^wrote [1-9][0-9]* files in ".+": [1-9][0-9]* models?$`, summary.Message)
	})
}

func TestDiagnosticsRenames(t *testing.T) {
	t.Parallel()

	const fixture = "../testdata/enhancements/diagnostics/fixture-renamed-parameters.yaml"

	operationHints := func(t *testing.T, operation string) string {
		t.Helper()

		b, err := opBuilder(t, operation, fixture)
		require.NoError(t, err)
		diagnostics := collectDiagnostics(b.GenOpts)
		_, err = b.MakeOperation()
		require.NoError(t, err)

		return diagnostics.String()
	}

	t.Run("should hint at parameters renamed for a name in two locations", func(t *testing.T) {
		t.Parallel()

		hints := operationHints(t, "getItem")
		assert.StringContainsT(t, hints,
			`/paths/~1items~1{id}/get: hint: parameter "id" in path is named PathID: a parameter in query has the same name [codegen.parameter-renamed]`)
		assert.StringContainsT(t, hints,
			`/paths/~1items~1{id}/get: hint: parameter "id" in query is named QueryID: a parameter in path has the same name [codegen.parameter-renamed]`)
		assert.StringContainsT(t, hints,
			`hint: the timeout field of the parameters is named requestTimeout: a parameter is named timeout [codegen.parameter-renamed]`)
	})

	t.Run("should hint at the multipart form field renamed for a parameter", func(t *testing.T) {
		t.Parallel()

		assert.StringContainsT(t, operationHints(t, "upload"),
			`the MultipartForm field of the parameters is named RequestMultipartForm: a parameter is named MultipartForm`)
	})

	t.Run("should not hint when nothing is renamed", func(t *testing.T) {
		t.Parallel()

		assert.StringNotContainsT(t, operationHints(t, "plain"), "codegen.parameter-renamed")
	})

	t.Run("should rename an operation with the operationId of another method on the same path", func(t *testing.T) {
		t.Parallel()

		opts := NewGenOpts(ForServer(), WithSpec("../testdata/enhancements/diagnostics/fixture-duplicate-operation-id-same-path.yaml"))
		ensureMachinery(t, opts)
		diagnostics := collectDiagnostics(opts)
		doc, err := loads.Spec(opts.Spec)
		require.NoError(t, err)

		operations := gatherOperations(opts, analysis.New(doc.Spec()), nil)
		require.Len(t, operations, 2)
		assert.EqualT(t, "GET", operations["items"].Method)
		assert.EqualT(t, "POST", operations["PostItems"].Method)
		assert.EqualT(t,
			"/paths/~1items/post: hint: operation \"items\" is named PostItems: GET /items has the same operationId [codegen.operation-renamed]\n",
			diagnostics.String())
	})

	t.Run("should hint at an operation renamed for a duplicate operationId", func(t *testing.T) {
		t.Parallel()

		opts := NewGenOpts(ForServer(), WithSpec("../testdata/enhancements/diagnostics/fixture-duplicate-operation-id.yaml"))
		ensureMachinery(t, opts)
		diagnostics := collectDiagnostics(opts)
		doc, err := loads.Spec(opts.Spec)
		require.NoError(t, err)

		operations := gatherOperations(opts, analysis.New(doc.Spec()), nil)
		assert.Len(t, operations, 2)
		assert.EqualT(t,
			"/paths/~1others/post: hint: operation \"listItems\" is named PostOthers: GET /items has the same operationId [codegen.operation-renamed]\n",
			diagnostics.String())
	})
}

func TestFlattenDiagnostics(t *testing.T) {
	t.Parallel()

	for _, verbose := range []bool{true, false} {
		opts := NewGenOpts()
		opts.Spec = filepath.Join("..", "testdata", "enhancements", "flatten-conflicts", "swagger.yaml")
		opts.FlattenOpts = &analysis.FlattenOpts{Minimal: true, Verbose: verbose}
		got := collectDiagnostics(opts)

		_, _, err := analyzeSpec(opts)
		require.NoError(t, err)

		if !verbose {
			assert.EqualT(t, 0, got.Len())

			continue
		}

		assert.EqualT(t, 2, got.Len())
		assert.StringContainsT(t, got.String(), "/definitions/getAOKBodyOAIGen: warning: ")
		assert.StringContainsT(t, got.String(), "/definitions/getCOKBodyOAIGen: hint: ")
	}
}

func TestFromAnalysis(t *testing.T) {
	t.Parallel()

	for from, to := range map[analysis.Severity]Severity{
		analysis.SeverityHint:    SeverityHint,
		analysis.SeverityInfo:    SeverityInfo,
		analysis.SeverityWarning: SeverityWarning,
		analysis.SeverityError:   SeverityError,
	} {
		assert.EqualT(t, Diagnostic{Severity: to, Code: "code", Message: "text", Location: "/info"},
			fromAnalysis(analysis.Diagnostic{Severity: from, Code: "code", Message: "text", Location: "/info"}))
	}
}
