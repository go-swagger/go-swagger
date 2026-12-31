// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const (
	deepCopyFixtures = "../testdata/enhancements/deep-copy"
	deepCopyExtPath  = "github.com/go-swagger/go-swagger/testdata/enhancements/deep-copy/ext"
)

// fixtureServerDeepCopy2129 generates the models of fixture-2129.yaml with --with-deep-copy, then runs a test in the
// models package: it changes every reference held by a copy and checks that the original does not change.
//
// The x-go-type properties import the package ext, copied into the generated module.
func fixtureServerDeepCopy2129() generateFixture {
	return generateFixture{
		spec: deepCopyFixtures + "/fixture-2129.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			extPath := gentest.SanitizeGoModPath(target) + "/ext"
			relocate := func(from, to string) {
				input, err := os.ReadFile(from)
				require.NoError(t, err)
				rebased := bytes.ReplaceAll(removeBuildTags(input), []byte(deepCopyExtPath), []byte(extPath))
				require.NoError(t, os.MkdirAll(filepath.Dir(to), 0o700))
				require.NoError(t, os.WriteFile(to, rebased, 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory
			}

			relocate(filepath.Join(deepCopyFixtures, "ext", "ext.go"), filepath.Join(target, "ext", "ext.go"))
			rebasedSpec := filepath.Join(target, "fixture-2129.yaml")
			relocate(spec, rebasedSpec)

			g := defaultServerOpts(t, rebasedSpec, target)
			g.WantsDeepCopy = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join(deepCopyFixtures, "models_deep_copy_test.go"))
				require.NoError(t, err)
				rebased := bytes.ReplaceAll(removeBuildTags(input), []byte(deepCopyExtPath),
					[]byte(gentest.SanitizeGoModPath(target)+"/ext"))
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "models_deep_copy_test.go"), rebased, 0o600))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
				t.Run("should copy deeply", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

// deepCopyKinds are the kinds of schema of the matrix, as definitions in YAML flow style.
//
// maintainers: add a kind here when the generator renders a schema as a new kind of Go type.
func deepCopyKinds() map[string]string {
	const (
		object = `{$ref: "#/definitions/Obj"}`
		pet    = `{$ref: "#/definitions/Pet"}`
		text   = `{type: string}`
	)

	return map[string]string{
		"String":        text,
		"Integer":       `{type: integer}`,
		"NullString":    `{type: string, x-nullable: true}`,
		"Enum":          `{type: string, enum: [a, b]}`,
		"Date":          `{type: string, format: date}`,
		"Base64":        `{type: string, format: byte}`,
		"NullBase64":    `{type: string, format: byte, x-nullable: true}`,
		"IntegerByte":   `{type: integer, format: byte}`,
		"Binary":        `{type: string, format: binary}`,
		"Untyped":       `{}`,
		"Array":         `{type: array, items: ` + text + `}`,
		"NullArray":     `{type: array, x-nullable: true, items: ` + text + `}`,
		"UntypedArray":  `{type: array, items: {}}`,
		"ObjectArray":   `{type: array, items: ` + object + `}`,
		"PetArray":      `{type: array, items: ` + pet + `}`,
		"Map":           `{type: object, additionalProperties: ` + text + `}`,
		"NullMap":       `{type: object, x-nullable: true, additionalProperties: ` + text + `}`,
		"UntypedMap":    `{type: object, additionalProperties: true}`,
		"ArrayMap":      `{type: object, additionalProperties: {type: array, items: ` + text + `}}`,
		"PetMap":        `{type: object, additionalProperties: ` + pet + `}`,
		"Object":        `{type: object, properties: {a: {type: array, items: ` + text + `}, b: {}}}`,
		"MoreObject":    `{type: object, properties: {a: ` + text + `}, additionalProperties: {type: array, items: ` + text + `}}`,
		"Tuple":         `{type: array, items: [` + text + `, {type: array, items: ` + text + `}]}`,
		"PetTuple":      `{type: array, items: [` + text + `, ` + pet + `]}`,
		"Composed":      `{allOf: [` + object + `, {type: object, properties: {c: {type: array, items: ` + text + `}}}]}`,
		"Polymorphic":   pet,
		"PolymorphicOf": `{$ref: "#/definitions/Cat"}`,
	}
}

// deepCopyPositions are the places where the matrix uses a kind: %s is the schema.
func deepCopyPositions() map[string]string {
	return map[string]string{
		"Property":   `{type: object, properties: {p: %s}}`,
		"Required":   `{type: object, required: [p], properties: {p: %s}}`,
		"Items":      `{type: object, properties: {p: {type: array, items: %s}}}`,
		"Values":     `{type: object, properties: {p: {type: object, additionalProperties: %s}}}`,
		"Nested":     `{type: object, properties: {p: {type: object, properties: {q: %s}}}}`,
		"Element":    `{type: object, properties: {p: {type: array, items: [{type: string}, %s]}}}`,
		"Member":     `{allOf: [{type: object, properties: {p: %s}}, {type: object, properties: {z: {type: string}}}]}`,
		"Subtype":    `{allOf: [{$ref: "#/definitions/Pet"}, {type: object, properties: {p: %s}}]}`,
		"Additional": `{type: object, properties: {n: {type: string}}, additionalProperties: %s}`,
		"Array":      `{type: array, items: %s}`,
		"Map":        `{type: object, additionalProperties: %s}`,
	}
}

// deepCopyMatrix returns a spec with a definition for each kind, in each position, reached inline, by a $ref, and by a
// $ref to a $ref whose name sorts before or after its users. It also returns the names of these definitions.
func deepCopyMatrix() (string, []string) {
	var (
		spec    strings.Builder
		holders []string
	)
	spec.WriteString(`swagger: "2.0"
info: {title: matrix of deep copies, version: "1"}
paths:
  /object:
    get:
      operationId: getObject
      responses: {200: {description: ok, schema: {$ref: "#/definitions/Obj"}}}
definitions:
  Obj: {type: object, properties: {tags: {type: array, items: {type: string}}}}
  Pet:
    type: object
    discriminator: kind
    required: [kind]
    properties: {kind: {type: string}, petTags: {type: array, items: {type: string}}}
  Cat:
    allOf:
      - $ref: "#/definitions/Pet"
      - {type: object, properties: {claws: {type: array, items: {type: integer}}}}
`)

	// known defects of the generator, with or without the methods to copy
	isExcluded := func(kind, reach, position string) bool {
		isPolymorphicAlias := kind == "Polymorphic" && reach != "Inline" // not decoded as a polymorphic value
		switch position {
		case "Values", "Map":
			return reach == "Inline" && strings.HasSuffix(kind, "Tuple") // issue #3691
		case "Element":
			return isPolymorphicAlias || kind == "NullMap" || reach == "Inline" && (kind == "Composed" || kind == "PetArray")
		case "Array":
			return isPolymorphicAlias
		default:
			return false
		}
	}

	positions := deepCopyPositions()
	for kind, schema := range deepCopyKinds() {
		target := "M" + kind
		fmt.Fprintf(&spec, "  %s: %s\n", target, schema)
		fmt.Fprintf(&spec, "  A%s: {$ref: \"#/definitions/%s\"}\n", kind, target)
		fmt.Fprintf(&spec, "  Z%s: {$ref: \"#/definitions/%s\"}\n", kind, target)

		for reach, use := range map[string]string{
			"Inline": schema,
			"Ref":    `{$ref: "#/definitions/` + target + `"}`,
			"First":  `{$ref: "#/definitions/A` + kind + `"}`,
			"Last":   `{$ref: "#/definitions/Z` + kind + `"}`,
		} {
			for position, holder := range positions {
				if isExcluded(kind, reach, position) {
					continue
				}
				name := "Hold" + kind + reach + position
				fmt.Fprintf(&spec, "  %s: %s\n", name, fmt.Sprintf(holder, use))
				holders = append(holders, name)
			}
		}
	}

	return spec.String(), holders
}

// fixtureServerDeepCopyMatrix generates the definitions of deepCopyMatrix with --with-deep-copy, then checks that each
// copy shares no reference with its original.
func fixtureServerDeepCopyMatrix() generateFixture {
	document, holders := deepCopyMatrix()

	return generateFixture{
		spec: "matrix.yaml",
		prepare: func(t *testing.T, _, target string) *GenOpts {
			t.Helper()

			spec := filepath.Join(target, "matrix.yaml")
			require.NoError(t, os.WriteFile(spec, []byte(document), 0o600))
			g := defaultServerOpts(t, spec, target)
			g.WantsDeepCopy = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				input, err := os.ReadFile(filepath.Join(deepCopyFixtures, "matrix_deep_copy_test.go"))
				require.NoError(t, err)
				list := "package models\n\nvar holders = []any{\n\tnew(" + strings.Join(holders, "),\n\tnew(") + "),\n}\n"
				for name, content := range map[string][]byte{"matrix_deep_copy_test.go": removeBuildTags(input), "holders_test.go": []byte(list)} {
					require.NoError(t, os.WriteFile(
						filepath.Join(modelsTarget, name), content, 0o600))
				}

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should copy deeply", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

func TestDeepCopyPlan(t *testing.T) {
	t.Parallel()

	bytesFormat := &strfmt.GoFormat{PkgPath: strfmtPkgPath}
	child := GenSchema{resolvedType: resolvedType{GoType: "Child", IsComplexObject: true, IsNullable: true}}
	pet := GenSchema{resolvedType: resolvedType{GoType: "Pet", IsComplexObject: true, IsBaseType: true, HasDiscriminator: true}}
	str := GenSchema{resolvedType: resolvedType{GoType: "string", IsPrimitive: true}}

	for _, tc := range []struct {
		name     string
		schema   GenSchema
		goType   string
		want     string
		wantElem string
	}{
		{"primitive", str, "", deepCopyNone, ""},
		{"pointer to a primitive", GenSchema{resolvedType: resolvedType{GoType: "string", IsNullable: true}}, "", deepCopyPointerValue, ""},
		{"strfmt value", GenSchema{resolvedType: resolvedType{GoType: "strfmt.DateTime", IsCustomFormatter: true}}, "", deepCopyNone, ""},
		{"pointer to strfmt", GenSchema{resolvedType: resolvedType{GoType: "strfmt.Date", IsNullable: true}}, "", deepCopyPointerMethod, ""},
		{"strfmt.Binary", GenSchema{resolvedType: resolvedType{GoType: "strfmt.Binary", IsBinary: true, goFormat: bytesFormat}}, "", deepCopyMethod, ""},
		{"strfmt.Base64", GenSchema{resolvedType: resolvedType{GoType: "strfmt.Base64", IsBase64: true, goFormat: bytesFormat}}, "", deepCopyMethod, ""},
		{"named slice of bytes", GenSchema{resolvedType: resolvedType{GoType: "Key", IsBase64: true, goFormat: bytesFormat}}, "", deepCopyMethod, ""},
		{"integer with format byte", GenSchema{resolvedType: resolvedType{GoType: "int64", IsBase64: true}}, "", deepCopyNone, ""},
		{"named untyped", GenSchema{resolvedType: resolvedType{GoType: "Anything", IsInterface: true}}, "", deepCopyJSON, ""},
		{"pointer to a named slice", GenSchema{resolvedType: resolvedType{GoType: "Names", IsArray: true, IsNullable: true}}, "", deepCopyPointerItems, ""},
		{"pointer to a map", GenSchema{resolvedType: resolvedType{GoType: "map[string]string", IsMap: true}}, "*map[string]string", deepCopyPointerItems, ""},
		{"stream", GenSchema{resolvedType: resolvedType{GoType: "io.ReadCloser", IsStream: true}}, "", deepCopyNone, ""},
		{"any", GenSchema{resolvedType: resolvedType{GoType: "any", IsInterface: true, IsMap: true}}, "", deepCopyJSON, ""},
		{"external interface", GenSchema{resolvedType: resolvedType{GoType: "io.Reader", IsInterface: true}}, "", deepCopyNone, ""},
		{"external", GenSchema{resolvedType: resolvedType{GoType: "ext.Buffer"}}, "", deepCopyExternal, ""},
		{"pointer to external", GenSchema{resolvedType: resolvedType{GoType: "ext.Buffer", IsNullable: true}}, "", deepCopyPointerExternal, ""},
		{"alias of external", GenSchema{resolvedType: resolvedType{GoType: "Alias", aliasedGoType: "ext.Buffer", IsMap: true}}, "", deepCopyExternal, ""},
		{"pointer to an alias of external", GenSchema{resolvedType: resolvedType{GoType: "Alias", aliasedGoType: "ext.Buffer", IsNullable: true}}, "", deepCopyPointerExternal, ""},
		{"alias of a slice of bytes", GenSchema{resolvedType: resolvedType{GoType: "Alias", aliasedGoType: "[]byte", IsPrimitive: true}}, "", deepCopySlice, ""},
		{"pointer to a model", child, "", deepCopyPointerMethod, ""},
		{"embedded model", child, "Child", deepCopyMethod, ""},
		{"polymorphic", pet, "", deepCopyPolymorphic, ""},
		{"named slice", GenSchema{resolvedType: resolvedType{GoType: "Names", IsArray: true}}, "", deepCopyMethod, ""},
		{"slice of pointers", GenSchema{resolvedType: resolvedType{GoType: "[]*Child", IsArray: true}, Items: &child}, "", deepCopySlice, deepCopyPointerMethod},
		{"slice of strings", GenSchema{resolvedType: resolvedType{GoType: "[]string", IsArray: true}, Items: &str}, "", deepCopySlice, ""},
		{"untyped map", GenSchema{resolvedType: resolvedType{GoType: "map[string]any", IsMap: true}}, "", deepCopyMap, deepCopyJSON},
		{
			// the container tells the element is a value, even though the element schema is nullable
			"map of values",
			GenSchema{resolvedType: resolvedType{GoType: "map[string]Child", IsMap: true}, AdditionalProperties: &child},
			"", deepCopyMap, deepCopyMethod,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			plan := tc.schema.DeepCopyPlan(tc.goType)
			assert.Equal(t, tc.want, plan.Kind)
			assert.Equal(t, tc.wantElem, plan.ElemKind)
		})
	}
}
