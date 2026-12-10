// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/swag/conv"
)

type externalTypeFixture struct {
	title     string
	schema    string
	expected  *externalTypeDefinition
	knownDefs struct{ tpe, pkg, alias string }
	resolved  resolvedType
}

func makeResolveExternalTypes() []externalTypeFixture {
	return []externalTypeFixture{
		{
			title: "hint as map",
			schema: `{
		"type": "object",
		"x-go-type": {
			"type": "Mytype",
			"import": {
				"package": "github.com/fredbi/mymodels",
				"alias": "external"
			},
			"hints": {
			  "kind": "map"
			},
			"embedded": false
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					Package: "github.com/fredbi/mymodels",
					Alias:   "external",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind: "map",
				},
				Embedded: false,
			},
			knownDefs: struct{ tpe, pkg, alias string }{
				tpe:   "external.Mytype",
				pkg:   "github.com/fredbi/mymodels",
				alias: "external",
			},
			resolved: resolvedType{
				GoType:         "external.Mytype",
				IsMap:          true,
				SwaggerType:    "object",
				IsEmptyOmitted: true,
				Pkg:            "github.com/fredbi/mymodels",
				PkgAlias:       "external",
			},
		},
		{
			title: "hint as map, embedded",
			schema: `{
		"type": "object",
		"x-go-type": {
			"type": "Mytype",
			"import": {
				"package": "github.com/fredbi/mymodels",
				"alias": "external"
			},
			"hints": {
			  "kind": "map"
			},
			"embedded": true
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					Package: "github.com/fredbi/mymodels",
					Alias:   "external",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind: "map",
				},
				Embedded: true,
			},
			knownDefs: struct{ tpe, pkg, alias string }{
				tpe:   "A",
				pkg:   "",
				alias: "",
			},
			resolved: resolvedType{
				GoType:         "A",
				IsMap:          true,
				SwaggerType:    "object",
				IsEmptyOmitted: true,
			},
		},
		{
			title: "hint as array, nullable",
			schema: `{
		"type": "object",
		"x-go-type": {
			"type": "Mytype",
			"import": {
				"package": "github.com/fredbi/mymodels"
			},
			"hints": {
			  "kind": "array",
				"nullable": true
			}
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					Package: "github.com/fredbi/mymodels",
					// Alias:   "mymodels",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind:     "array",
					Nullable: new(true),
				},
				Embedded: false,
			},
			knownDefs: struct{ tpe, pkg, alias string }{tpe: "mymodels.Mytype", pkg: "github.com/fredbi/mymodels", alias: "mymodels"},
			resolved: resolvedType{
				GoType:         "mymodels.Mytype",
				IsArray:        true,
				SwaggerType:    "array",
				IsEmptyOmitted: false,
				Pkg:            "github.com/fredbi/mymodels",
				PkgAlias:       "mymodels",
				IsNullable:     true,
			},
		},
		{
			title: "hint as map, unaliased",
			schema: `{
		"type": "object",
		"x-go-type": {
			"type": "Mytype",
			"import": {
				"package": "github.com/fredbi/mymodels"
			},
			"hints": {
			  "kind": "map"
			}
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					Package: "github.com/fredbi/mymodels",
					// Alias:   "mymodels",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind: "map",
				},
			},
			knownDefs: struct{ tpe, pkg, alias string }{tpe: "mymodels.Mytype", pkg: "github.com/fredbi/mymodels", alias: "mymodels"},
			resolved: resolvedType{
				GoType:         "mymodels.Mytype",
				IsMap:          true,
				SwaggerType:    "object",
				IsEmptyOmitted: true,
				Pkg:            "github.com/fredbi/mymodels",
				PkgAlias:       "mymodels",
			},
		},
		{
			title: "hint as tuple, unaliased",
			schema: `{
		"type": "object",
		"x-go-type": {
			"type": "Mytype",
			"import": {
				"package": "github.com/fredbi/mymodels"
			},
			"hints": {
			  "kind": "tuple"
			}
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					Package: "github.com/fredbi/mymodels",
					// Alias:   "mymodels",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind: "tuple",
				},
			},
			knownDefs: struct{ tpe, pkg, alias string }{tpe: "mymodels.Mytype", pkg: "github.com/fredbi/mymodels", alias: "mymodels"},
			resolved: resolvedType{
				GoType:         "mymodels.Mytype",
				IsTuple:        true,
				SwaggerType:    "array",
				IsEmptyOmitted: true,
				Pkg:            "github.com/fredbi/mymodels",
				PkgAlias:       "mymodels",
			},
		},
		{
			title: "hint as primitive, unaliased",
			schema: `{
		"type": "number",
		"x-go-type": {
			"type": "Mytype",
			"import": {
				"package": "github.com/fredbi/mymodels"
			},
			"hints": {
			  "kind": "primitive"
			}
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					Package: "github.com/fredbi/mymodels",
					// Alias:   "mymodels",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind: "primitive",
				},
			},
			knownDefs: struct{ tpe, pkg, alias string }{tpe: "mymodels.Mytype", pkg: "github.com/fredbi/mymodels", alias: "mymodels"},
			resolved: resolvedType{
				GoType:         "mymodels.Mytype",
				IsPrimitive:    true,
				SwaggerType:    "",
				IsEmptyOmitted: true,
				Pkg:            "github.com/fredbi/mymodels",
				PkgAlias:       "mymodels",
			},
		},
		{
			title: "default model package",
			schema: `{
		"type": "number",
		"x-go-type": {
			"type": "Mytype",
			"hints": {
			  "kind": "primitive"
			}
		}
	}`,
			expected: &externalTypeDefinition{
				Type: "Mytype",
				Import: struct {
					Package string
					Alias   string
				}{
					// Package: "github.com/example/custom",
					// Alias:   "custom",
				},
				Hints: struct {
					Kind         string
					Nullable     *bool
					NoValidation *bool
				}{
					Kind: "primitive",
				},
			},
			knownDefs: struct{ tpe, pkg, alias string }{tpe: "Mytype", pkg: "", alias: ""},
			resolved: resolvedType{
				GoType:         "Mytype",
				IsPrimitive:    true,
				SwaggerType:    "",
				IsEmptyOmitted: true,
				Pkg:            "",
				PkgAlias:       "",
			},
		},
	}
}

func TestShortCircuitResolveExternal(t *testing.T) {
	defer discardOutput()()

	for i, toPin := range makeResolveExternalTypes() {
		fixture := toPin
		var title string
		if fixture.title == "" {
			title = strconv.Itoa(i)
		} else {
			title = fixture.title
		}

		t.Run(title, func(t *testing.T) {
			t.Parallel()

			jazonDoc := fixture.schema
			doc, err := loads.Embedded([]byte(jazonDoc), []byte(jazonDoc))
			require.NoErrorf(t, err, "fixture %d", i)

			opts := opts(t)
			r := newTypeResolver("models", doc, opts)
			var schema spec.Schema
			err = json.Unmarshal([]byte(jazonDoc), &schema)
			require.NoErrorf(t, err, "fixture %d", i)

			extType, ok := hasExternalType(schema.Extensions)
			require.TrueTf(t, ok, "fixture %d", i)
			require.NotNil(t, extType)

			tpe, pkg, alias := r.knownDefGoType("A", schema, r.goTypeName)
			require.EqualT(t,
				struct{ tpe, pkg, alias string }{tpe, pkg, alias},
				fixture.knownDefs,
				"fixture %d", i,
			)

			resolved := r.shortCircuitResolveExternal(tpe, pkg, alias, extType, &schema, false)

			require.Equal(t, fixture.expected, extType)

			resolved.Extensions = nil // don't assert this
			require.Equal(t, fixture.resolved, resolved, "fixture %d", i)
		})
	}
}

func TestResolveExternalType_Builtin(t *testing.T) {
	defer discardOutput()()

	const jazon = `{"swagger":"2.0","info":{"title":"x","version":"1"},"paths":{}}`
	doc, err := loads.Embedded([]byte(jazon), []byte(jazon))
	require.NoError(t, err)
	r := newTypeResolver("models", doc, opts(t))

	ext := func(v any) spec.Extensions { return spec.Extensions{"x-go-type": v} }

	t.Run("should leave a builtin type unqualified, primitive and without validation", func(t *testing.T) {
		for _, tpe := range []string{"string", "[]byte", "int32"} {
			schema := spec.Schema{VendorExtensible: spec.VendorExtensible{Extensions: ext(map[string]any{"type": tpe})}}
			schema.Typed("string", "binary")

			extType, ok := r.resolveExternalType(schema.Extensions)
			require.TrueT(t, ok)
			assert.EqualT(t, "", extType.Import.Package)
			assert.EqualT(t, "", extType.Import.Alias)
			assert.EqualT(t, "primitive", extType.Hints.Kind)
			require.NotNil(t, extType.Hints.NoValidation)
			assert.TrueT(t, *extType.Hints.NoValidation)

			goType, pkg, alias := r.knownDefGoType("A", schema, r.goTypeName)
			assert.EqualT(t, tpe, goType)
			assert.EqualT(t, "", pkg)
			assert.EqualT(t, "", alias)

			resolved, err := r.ResolveSchema(&schema, true, false)
			require.NoError(t, err)
			assert.EqualT(t, tpe, resolved.GoType)
			assert.FalseT(t, resolved.IsStream, "a builtin x-go-type replaces the binary stream")
			assert.TrueT(t, resolved.SkipExternalValidation)
		}
	})

	t.Run("should keep the hints given in the spec", func(t *testing.T) {
		schema := spec.Schema{VendorExtensible: spec.VendorExtensible{Extensions: ext(map[string]any{
			"type":  "string",
			"hints": map[string]any{"kind": "stream", "noValidation": false},
		})}}

		extType, ok := r.resolveExternalType(schema.Extensions)
		require.TrueT(t, ok)
		assert.EqualT(t, "stream", extType.Hints.Kind)
		require.NotNil(t, extType.Hints.NoValidation)
		assert.FalseT(t, *extType.Hints.NoValidation)
	})

	t.Run("should keep the import of a builtin name given with one", func(t *testing.T) {
		schema := spec.Schema{VendorExtensible: spec.VendorExtensible{Extensions: ext(map[string]any{
			"type":   "string",
			"import": map[string]any{"package": "example.com/mytypes"},
		})}}

		extType, ok := r.resolveExternalType(schema.Extensions)
		require.TrueT(t, ok)
		assert.EqualT(t, "example.com/mytypes", extType.Import.Package)
		assert.EqualT(t, "", extType.Hints.Kind)
	})

	t.Run("should skip a composite type other than []byte", func(t *testing.T) {
		_, ok := hasExternalType(ext(map[string]any{"type": "[]string"}))
		assert.FalseT(t, ok)
	})
}

type guardValidationsFixture struct {
	Title        string
	ResolvedType string
	Type         interface {
		Validations() spec.SchemaValidations
		SetValidations(validations spec.SchemaValidations)
	}
	Asserter func(*testing.T, spec.SchemaValidations)
}

func makeGuardValidationFixtures() []guardValidationsFixture {
	return []guardValidationsFixture{
		{
			Title:        "simple schema: guard array",
			ResolvedType: "array",
			Type: spec.NewItems().
				Typed("number", "int64").
				WithValidations(spec.CommonValidations{MinLength: conv.Pointer[int64](15), Maximum: new(12.00)}).
				UniqueValues(),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasNumberValidations(), "expected no number validations, got: %#v", val)
				require.FalseT(t, val.HasStringValidations(), "expected no string validations, got: %#v", val)
				require.TrueT(t, val.HasArrayValidations(), "expected array validations, got: %#v", val)
			},
		},
		{
			Title:        "simple schema: guard string",
			ResolvedType: "string",
			Type: spec.QueryParam("p1").
				Typed("string", "uuid").
				WithValidations(spec.CommonValidations{MinItems: conv.Pointer[int64](15), Maximum: new(12.00)}).
				WithMinLength(12),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasNumberValidations(), "expected no number validations, got: %#v", val)
				require.FalseT(t, val.HasArrayValidations(), "expected no array validations, got: %#v", val)
				require.TrueT(t, val.HasStringValidations(), "expected string validations, got: %#v", val)
			},
		},
		{
			Title:        "simple schema: guard file (1/3)",
			ResolvedType: "file",
			Type: spec.FileParam("p1").
				WithValidations(spec.CommonValidations{MinItems: conv.Pointer[int64](15), Maximum: new(12.00)}).
				WithMinLength(12),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasNumberValidations(), "expected no number validations, got: %#v", val)
				require.FalseT(t, val.HasArrayValidations(), "expected no array validations, got: %#v", val)
				require.TrueT(t, val.HasStringValidations(), "expected string validations, got: %#v", val)
			},
		},
		{
			Title:        "simple schema: guard file (2/3)",
			ResolvedType: "file",
			Type: spec.FileParam("p1").
				WithValidations(spec.CommonValidations{
					MinItems: conv.Pointer[int64](15),
					Maximum:  new(12.00),
					Pattern:  "xyz",
					Enum:     []any{"x", 34},
				}),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasNumberValidations(), "expected no number validations, got: %#v", val)
				require.FalseT(t, val.HasArrayValidations(), "expected no array validations, got: %#v", val)
				require.FalseT(t, val.HasStringValidations(), "expected no string validations, got: %#v", val)
				require.FalseT(t, val.HasEnum(), "expected no enum validations, got: %#v", val)
			},
		},
		{
			Title:        "schema: guard object",
			ResolvedType: "object",
			Type: spec.RefSchema("#/definitions/nowhere").
				WithValidations(spec.SchemaValidations{
					CommonValidations: spec.CommonValidations{
						MinItems: conv.Pointer[int64](15),
						Maximum:  new(12.00),
					},
					MinProperties: conv.Pointer[int64](10),
				}).
				WithMinLength(12),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasNumberValidations(), "expected no number validations, got: %#v", val)
				require.FalseT(t, val.HasArrayValidations(), "expected no array validations, got: %#v", val)
				require.FalseT(t, val.HasStringValidations(), "expected no string validations, got: %#v", val)
				require.TrueT(t, val.HasObjectValidations(), "expected object validations, got: %#v", val)
			},
		},
		{
			Title:        "simple schema: guard number",
			ResolvedType: "number",
			Type: spec.QueryParam("p1").
				Typed("number", "double").
				WithValidations(spec.CommonValidations{MinItems: conv.Pointer[int64](15), MultipleOf: new(12.00), Pattern: "xyz"}).
				WithMinLength(12),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasArrayValidations(), "expected no array validations, got: %#v", val)
				require.FalseT(t, val.HasStringValidations(), "expected no string validations, got: %#v", val)
				require.TrueT(t, val.HasNumberValidations(), "expected number validations, got: %#v", val)
			},
		},
	}
}

func TestGuardValidations(t *testing.T) {
	defer discardOutput()()

	for _, toPin := range makeGuardValidationFixtures() {
		testCase := toPin
		t.Run(testCase.Title, func(t *testing.T) {
			t.Parallel()
			input := testCase.Type
			guardValidations(testCase.ResolvedType, input)
			if testCase.Asserter != nil {
				testCase.Asserter(t, input.Validations())
			}
		})
	}
}

func makeGuardFormatFixtures() []guardValidationsFixture {
	return []guardValidationsFixture{
		{
			Title:        "schema: guard date format",
			ResolvedType: "date",
			Type: spec.StringProperty().
				WithValidations(spec.SchemaValidations{
					CommonValidations: spec.CommonValidations{
						MinLength: conv.Pointer[int64](15),
						Pattern:   "xyz",
						Enum:      []any{"x", 34},
					},
				}),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.TrueT(t, val.HasStringValidations(), "expected string validations, got: %#v", val)
				require.TrueT(t, val.HasEnum())
			},
		},
		{
			Title:        "simple schema: guard binary format",
			ResolvedType: "binary",
			Type: spec.StringProperty().
				WithValidations(spec.SchemaValidations{
					CommonValidations: spec.CommonValidations{
						MinLength: conv.Pointer[int64](15),
						Pattern:   "xyz",
						Enum:      []any{"x", 34},
					},
				}),
			Asserter: func(t *testing.T, val spec.SchemaValidations) {
				require.FalseT(t, val.HasStringValidations(), "expected no string validations, got: %#v", val)
				require.FalseT(t, val.HasEnum())
			},
		},
	}
}

func TestGuardFormatConflicts(t *testing.T) {
	defer discardOutput()()

	for _, toPin := range makeGuardFormatFixtures() {
		testCase := toPin
		t.Run(testCase.Title, func(t *testing.T) {
			t.Parallel()
			input := testCase.Type
			guardFormatConflicts(testCase.ResolvedType, input)
			if testCase.Asserter != nil {
				testCase.Asserter(t, input.Validations())
			}
		})
	}
}
