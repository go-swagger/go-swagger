// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const vendorExtensionsFixtures = "../testdata/enhancements/vendor-extensions"

// TestVendorExtensions checks that every template data object carries the vendor extensions of its spec object.
//
// Each spec object of fixture-839.yaml has one extension of its own name. A $ref carries no extension of the
// definition it refers to.
func TestVendorExtensions(t *testing.T) {
	t.Parallel()

	spec := filepath.Join(vendorExtensionsFixtures, "fixture-839.yaml")

	t.Run("should fill the extensions of models", func(t *testing.T) {
		t.Parallel()

		doc, err := loads.Spec(spec)
		require.NoError(t, err)
		opts := testGenOpts(t)

		got := make(map[string]map[string]any)
		for _, name := range []string{"obj", "other", "arrdef", "composed", "tuple"} {
			def, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, opts)
			require.NoError(t, err)

			collectSchemaExtensions(got, name, &def.GenSchema)
			for i := range def.ExtraSchemas {
				collectSchemaExtensions(got, "extra:"+def.ExtraSchemas[i].Name, &def.ExtraSchemas[i])
			}
		}

		for path, want := range map[string]map[string]any{
			"obj":                  {"x-def": "d", "x-Mixed": "m"},
			"obj.prim":             {"x-prim": "v"},
			"obj.ref":              {"x-refsib": "v"}, // its own siblings, not x-other
			"obj.inline":           nil,               // a $ref to the extra type ObjInline
			"obj.arr":              {"x-arr": "v"},
			"obj.arr[items]":       nil, // a $ref to the extra type ObjArrItems0
			"obj.mp":               {"x-map": "v"},
			"obj.mp[ap]":           {"x-ap": "v"},
			"obj.en":               {"x-enum": "v"},
			"obj.dt":               {"x-fmt": "v"},
			"extra:ObjInline":      {"x-inline": "v"},
			"extra:ObjInline.a":    {"x-inner": "v"},
			"extra:ObjArrItems0":   {"x-items": "v"},
			"other":                {"x-other": "v"},
			"arrdef":               {"x-arrdef": "v"},
			"arrdef[items]":        {"x-arritems": "v"},
			"composed":             {"x-composed": "v"},
			"composed[allOf0]":     nil, // a $ref to other
			"composed[allOf1]":     {"x-member": "v"},
			"tuple":                {"x-tuple": "v"},
			"tuple.p0":             {"x-t0": "v"},
			"tuple.p1":             nil,
			"extra:ObjArrItems0.b": nil,
			"composed[allOf1].d":   nil,
			"other.c":              nil,
		} {
			assert.Equalf(t, want, got[path], "extensions of %s", path)
		}
	})

	t.Run("should fill the extensions of operations and of the app", func(t *testing.T) {
		t.Parallel()

		opts := testGenOpts(t)
		opts.Spec = spec
		gen, err := newAppGenerator("ext", nil, nil, opts)
		require.NoError(t, err)
		app, err := gen.makeCodegenApp()
		require.NoError(t, err)

		assert.Equal(t, map[string]any{"x-root": "r"}, app.Extensions)
		assert.Equal(t, map[string]any{"x-info": "i"}, map[string]any(app.Info.Extensions))

		require.Len(t, app.OperationGroups, 1)
		group := app.OperationGroups[0]
		assert.Equal(t, map[string]any{"x-tag": "t"}, group.Extensions)

		ops := make(map[string]GenOperation, len(group.Operations))
		for _, op := range group.Operations {
			ops[op.Name] = op
		}

		get, ok := ops["GetPets"]
		require.True(t, ok)
		assert.Equal(t, map[string]any{"x-op": "o"}, get.Extensions)
		assert.Equal(t, map[string]any{"x-path": "p"}, get.PathExtensions)

		require.Len(t, get.Params, 1)
		assert.Equal(t, map[string]any{"x-param": "pa"}, get.Params[0].Extensions)
		require.NotNil(t, get.Params[0].Child)
		assert.Equal(t, map[string]any{"x-pitems": "pi"}, map[string]any(get.Params[0].Child.Extensions))

		require.NotNil(t, get.SuccessResponse)
		assert.Equal(t, map[string]any{"x-resp": "re"}, get.SuccessResponse.Extensions)
		headers := make(map[string]GenHeader, len(get.SuccessResponse.Headers))
		for _, h := range get.SuccessResponse.Headers {
			headers[h.Name] = h
		}
		assert.Equal(t, map[string]any{"x-header": "h"}, map[string]any(headers["X-H"].Extensions))
		require.NotNil(t, headers["X-L"].Child)
		assert.Equal(t, map[string]any{"x-hitems": "hi"}, map[string]any(headers["X-L"].Child.Extensions))

		post, ok := ops["PostPets"]
		require.True(t, ok)
		assert.Equal(t, map[string]any{"x-path": "p"}, post.PathExtensions)
		// the inline body schema becomes the type PostPetsBody: the body parameter refers to it
		require.Len(t, post.Params, 1)
		assert.Empty(t, post.Params[0].Schema.Extensions)
		require.Len(t, post.ExtraSchemas, 1)
		assert.Equal(t, "PostPetsBody", post.ExtraSchemas[0].Name)
		assert.Equal(t, map[string]any{"x-body": "b"}, map[string]any(post.ExtraSchemas[0].Extensions))
	})
}

// collectSchemaExtensions records the extensions of s and of its children, keyed by their path from the definition.
func collectSchemaExtensions(got map[string]map[string]any, path string, s *GenSchema) {
	if s == nil {
		return
	}
	if len(s.Extensions) > 0 {
		got[path] = s.Extensions
	}

	for i := range s.Properties {
		collectSchemaExtensions(got, path+"."+s.Properties[i].Name, &s.Properties[i])
	}
	collectSchemaExtensions(got, path+"[items]", s.Items)
	collectSchemaExtensions(got, path+"[ap]", s.AdditionalProperties)
	for i := range s.AllOf {
		collectSchemaExtensions(got, fmt.Sprintf("%s[allOf%d]", path, i), &s.AllOf[i])
	}
}

// fixtureServerVendorExtensions839 generates a server with a custom template that reads vendor extensions with
// the hasExtension and extension functions.
func fixtureServerVendorExtensions839() generateFixture {
	return generateFixture{
		spec: vendorExtensionsFixtures + "/fixture-839.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			templates, err := filepath.Abs(filepath.Join(vendorExtensionsFixtures, "templates"))
			require.NoError(t, err)

			g := defaultServerOpts(t, spec, target)
			g.TemplateDir = templates

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				model, err := os.ReadFile(filepath.Join(target, defaultModelsTarget, "obj.go"))
				require.NoError(t, err)
				assert.Contains(t, string(model), "// x-def: d\n")    // a definition
				assert.Contains(t, string(model), "// x-inline: v\n") // an extra type

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}
