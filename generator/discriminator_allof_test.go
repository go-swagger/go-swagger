// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestFlattenDiscriminatorAllOf_Issue2413(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/bugs/2413/fixture-2413.yaml")
	require.NoError(t, err)

	original := specDoc.Spec().Definitions["parentType"]
	require.NotEmpty(t, original.AllOf)

	merged, err := flattenDiscriminatorAllOf(original, specDoc.Spec())
	require.NoError(t, err)
	assert.Equal(t, "type", merged.Discriminator)
	assert.Empty(t, merged.AllOf)
	assert.Contains(t, merged.Properties, "id")
	assert.Contains(t, merged.Properties, "parentProp")
	assert.Contains(t, merged.Properties, "type")
	assert.Contains(t, merged.Required, "type")
	assert.True(t, merged.Type.Contains("object"))

	// Generation sees the merged schema. The loaded definition stays composed.
	assert.NotEmpty(t, specDoc.Spec().Definitions["parentType"].AllOf)
}

func TestFlattenDiscriminatorAllOf_LeavesUnsupportedMembers(t *testing.T) {
	t.Parallel()

	parent := spec.Schema{
		SchemaProps: spec.SchemaProps{
			AllOf: []spec.Schema{
				{SchemaProps: spec.SchemaProps{Type: spec.StringOrArray{"array"}}},
			},
		},
	}
	parent.Discriminator = "kind"

	swagger := &spec.Swagger{
		SwaggerProps: spec.SwaggerProps{
			Definitions: spec.Definitions{"parentType": parent},
		},
	}

	got, err := flattenDiscriminatorAllOf(swagger.Definitions["parentType"], swagger)
	require.NoError(t, err)
	assert.Len(t, got.AllOf, 1)
	assert.Empty(t, got.Properties)
}

func TestFlattenDiscriminatorAllOf_DiamondRef(t *testing.T) {
	t.Parallel()

	baseRef, err := spec.NewRef("#/definitions/base")
	require.NoError(t, err)

	parent := spec.Schema{
		SchemaProps: spec.SchemaProps{
			AllOf: []spec.Schema{
				{SchemaProps: spec.SchemaProps{Ref: baseRef}},
				{SchemaProps: spec.SchemaProps{Ref: baseRef}},
				{
					SchemaProps: spec.SchemaProps{
						Type: spec.StringOrArray{"object"},
						Properties: map[string]spec.Schema{
							"kind": {SchemaProps: spec.SchemaProps{Type: spec.StringOrArray{"string"}}},
						},
					},
				},
			},
		},
	}
	parent.Discriminator = "kind"

	swagger := &spec.Swagger{
		SwaggerProps: spec.SwaggerProps{
			Definitions: spec.Definitions{
				"base": {
					SchemaProps: spec.SchemaProps{
						Type: spec.StringOrArray{"object"},
						Properties: map[string]spec.Schema{
							"id": {SchemaProps: spec.SchemaProps{Type: spec.StringOrArray{"string"}}},
						},
					},
				},
				"parentType": parent,
			},
		},
	}

	merged, err := flattenDiscriminatorAllOf(swagger.Definitions["parentType"], swagger)
	require.NoError(t, err)
	assert.Empty(t, merged.AllOf)
	assert.Contains(t, merged.Properties, "id")
	assert.Contains(t, merged.Properties, "kind")
}

func TestGenerateModel_DiscriminatorAllOf_Issue2413(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/bugs/2413/fixture-2413.yaml")
	require.NoError(t, err)

	genOpts := opts(t)

	parent, err := makeGenDefinition("parentType", "models", specDoc.Spec().Definitions["parentType"], specDoc, genOpts)
	require.NoError(t, err)
	assert.True(t, parent.IsBaseType)
	assert.Empty(t, parent.AllOf)
	assert.Len(t, parent.Properties, 3)

	parentSrc := renderDiscriminatorModel(t, genOpts, parent, "parent_type.go")
	assertInCode(t, "type ParentType interface {", parentSrc)
	assertInCode(t, "ParentProp()", parentSrc)
	assertInCode(t, "Type() string", parentSrc)
	assertNotInCode(t, "\n\tBase\n", parentSrc)

	child, err := makeGenDefinition("childType", "models", specDoc.Spec().Definitions["childType"], specDoc, genOpts)
	require.NoError(t, err)
	assert.True(t, child.IsSubType)

	childSrc := renderDiscriminatorModel(t, genOpts, child, "child_type.go")
	assertInCode(t, "type ChildType struct {", childSrc)
	assertInCode(t, "func (m *ChildType) ParentProp()", childSrc)
	assertInCode(t, "func (m *ChildType) Type() string", childSrc)
	assertNotInCode(t, "m.Base", childSrc)
}

func TestGenerateModels_DiscriminatorAllOfCompiles_Issue2413(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	gentest.GoModInit(target)(t)

	genOpts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/2413/fixture-2413.yaml"), WithTarget(target))
	genOpts.ExcludeSpec = true
	require.NoError(t, GenerateModels(nil, genOpts))

	gentest.GoModTidy(target)(t)

	input, err := os.ReadFile("../testdata/bugs/2413/models_roundtrip_test.go")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(target, defaultModelPackage, "roundtrip_test.go"), removeBuildTags(input), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

	gentest.GoExecInDir(filepath.Join(target, defaultModelPackage), "test", "-count=1")(t)
}

func renderDiscriminatorModel(t *testing.T, genOpts *GenOpts, genModel *GenDefinition, filename string) string {
	t.Helper()

	buf := bytes.NewBuffer(nil)
	require.NoError(t, genOpts.templates.MustGet("model").Execute(buf, genModel))

	formatted, err := genOpts.LanguageOpts.FormatContent(filename, buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	return string(formatted)
}
