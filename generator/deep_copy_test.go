// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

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

func TestDeepCopyPlan(t *testing.T) {
	t.Parallel()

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
		{"strfmt.Binary", GenSchema{resolvedType: resolvedType{GoType: "strfmt.Binary", IsBinary: true}}, "", deepCopyMethod, ""},
		{"strfmt.Base64", GenSchema{resolvedType: resolvedType{GoType: "strfmt.Base64", IsBase64: true}}, "", deepCopyMethod, ""},
		{"stream", GenSchema{resolvedType: resolvedType{GoType: "io.ReadCloser", IsStream: true}}, "", deepCopyNone, ""},
		{"any", GenSchema{resolvedType: resolvedType{GoType: "any", IsInterface: true, IsMap: true}}, "", deepCopyJSON, ""},
		{"external interface", GenSchema{resolvedType: resolvedType{GoType: "io.Reader", IsInterface: true}}, "", deepCopyNone, ""},
		{"external", GenSchema{resolvedType: resolvedType{GoType: "ext.Buffer"}}, "", deepCopyExternal, ""},
		{"pointer to external", GenSchema{resolvedType: resolvedType{GoType: "ext.Buffer", IsNullable: true}}, "", deepCopyPointerExternal, ""},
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
