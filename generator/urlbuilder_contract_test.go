// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/gentesting"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

// generateServer generates the server of spec into a new target, and prepares it.
func generateServer(t *testing.T, spec string) *gentesting.Target {
	t.Helper()

	tg := gentesting.NewTarget(t)

	opts := NewGenOpts(
		ForServer(),
		WithSpec(spec),
		WithTarget(tg.Dir()),
		WithInitModule(tg.ModulePath()),
	)
	require.NoError(t, GenerateServer("", nil, nil, opts))
	tg.Prepare(t)

	return tg
}

// TestURLBuilderContract checks the URLs the generated URL builders build, for todolist.url.simple.yml
// and its variant with a base path.
func TestURLBuilderContract(t *testing.T) {
	simple := generateServer(t, "../testdata/codegen/todolist.url.simple.yml")
	withBase := generateServer(t, "../testdata/codegen/todolist.url.basepath.yml")

	t.Parallel()

	ops := func(tg *gentesting.Target) *gentesting.Package {
		pkg, ok := tg.Build(t).Package(tg.ModulePath() + "/restapi/operations/testcgen")
		require.True(t, ok)

		return pkg
	}
	simpleOps, baseOps := ops(simple), ops(withBase)

	t.Run("SimplePathParams", func(t *testing.T) {
		u := gentest.URL(t, simpleOps, "SimplePathParamsURL").
			With("SiString", "Hello").With("SiInt", 10).With("SiInt32", 12).With("SiInt64", 14).
			With("SiFloat", 1.5).With("SiFloat32", 2.5).With("SiFloat64", 3.5).With("SiBool", true)
		u.Builds(t, "/singleValuePath/Hello/10/12/14/1.5/2.5/3.5/true") // no query
		u.WithBasePath("/other").Builds(t, "/other/singleValuePath/Hello/10/12/14/1.5/2.5/3.5/true")
		u.With("SiString", "").Fails(t, "siString is required on SimplePathParamsURL")
	})

	t.Run("SimpleQueryParams", func(t *testing.T) {
		u := gentest.URL(t, simpleOps, "SimpleQueryParamsURL").
			With("ID", 7).With("SiString", "s").With("SiInt64", 64).With("SiFloat64", 6.5).With("SiBool", false)
		u.Builds(t, "/singleValueQuery/7?siString=s&siInt64=64&siFloat64=6.5&siBool=false") // nil pointers left out
		u.With("SiString", "").Builds(t, "/singleValueQuery/7?siInt64=64&siFloat64=6.5&siBool=false")
		u.With("SiInt", 1).With("SiInt32", 32).With("SiFloat", 0.5).With("SiFloat32", 3.25).
			Builds(t, "/singleValueQuery/7?siString=s&siInt=1&siInt32=32&siInt64=64&siFloat=0.5&siFloat32=3.25&siFloat64=6.5&siBool=false")
	})

	arrays := func(ops *gentesting.Package) *gentest.URLBuilder {
		return gentest.URL(t, ops, "ArrayQueryParamsURL").
			With("ID", 1).
			With("SiString", []string{"a", "b"}).                         // csv
			With("SiNested", [][][]string{{{"a", "b"}, {"c"}}, {{"d"}}}). // multi of pipes of csv
			With("SiInt", []int64{1, 2}).                                 // pipes
			With("SiInt32", []int32{3, 4}).                               // tsv
			With("SiInt64", []int64{5, 6}).                               // ssv
			With("SiFloat", []float64{1.5, 2.5}).                         // multi
			With("SiFloat32", []float32{0.5}).                            // csv, the default
			With("SiFloat64", []float64{1, 2}).                           // pipes
			With("SiBool", []bool{true, false})                           // ssv
	}
	const arrayQuery = "?siString=a,b&siNested=a,b|c&siNested=d&siInt=1|2&siInt32=3%094&siInt64=5%206" +
		"&siFloat=1.5&siFloat=2.5&siFloat32=0.5&siFloat64=1|2&siBool=true%20false"

	t.Run("ArrayQueryParams", func(t *testing.T) {
		arrays(simpleOps).Builds(t, "/arrayValueQuery/1"+arrayQuery)
		gentest.URL(t, simpleOps, "ArrayQueryParamsURL").With("ID", 1).
			Builds(t, "/arrayValueQuery/1") // empty arrays left out
	})

	t.Run("ArrayQueryParams with a base path", func(t *testing.T) {
		arrays(baseOps).Builds(t, "/v1/api/arrayValueQuery/1"+arrayQuery)
		arrays(baseOps).WithBasePath("/v2").Builds(t, "/v2/arrayValueQuery/1"+arrayQuery)
	})
}
