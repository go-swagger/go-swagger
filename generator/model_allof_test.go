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

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
)

func TestClassifyAllOfMember(t *testing.T) {
	t.Parallel()

	withExtension := func(s *spec.Schema, key string, value any) *spec.Schema {
		s.AddExtension(key, value)

		return s
	}
	minProperties := int64(1)

	for _, tc := range []struct {
		name        string
		member      *spec.Schema
		objectAsMap bool
		want        allOfMemberKind
	}{
		{"a $ref", spec.RefSchema("#/definitions/Named"), false, allOfMemberRef},
		{"a $ref with a description", spec.RefSchema("#/definitions/Named").WithDescription("doc"), false, allOfMemberRef},
		{"x-go-type", withExtension(new(spec.Schema), extensions.GoType, map[string]any{"type": "URL"}), false, allOfMemberExternal},
		{"a nested allOf", new(spec.Schema).WithAllOf(*spec.RefSchema("#/definitions/Named")), false, allOfMemberNested},
		{"properties", new(spec.Schema).SetProperty("a", *spec.StringProperty()), false, allOfMemberObject},
		{"additionalProperties", spec.MapProperty(spec.StringProperty()), false, allOfMemberObject},
		{"x-go-map", withExtension(new(spec.Schema).Typed(object, ""), extensions.GoMap, true), false, allOfMemberObject},
		{"an object as map", new(spec.Schema).Typed(object, ""), true, allOfMemberObject},
		{"minProperties, as a map", &spec.Schema{SchemaProps: spec.SchemaProps{MinProperties: &minProperties}}, false, allOfMemberObject},
		{"a primitive", spec.StringProperty(), false, allOfMemberTyped},
		{"a format", &spec.Schema{SchemaProps: spec.SchemaProps{Format: "date"}}, false, allOfMemberTyped},
		{"an array", spec.ArrayProperty(spec.StringProperty()), false, allOfMemberTyped},
		{"an object alone", new(spec.Schema).Typed(object, ""), false, allOfMemberAnnotation},
		{"a description", new(spec.Schema).WithDescription("doc"), false, allOfMemberAnnotation},
		{"x-nullable", withExtension(new(spec.Schema), extensions.Nullable, true), false, allOfMemberAnnotation},
		{"an extension", withExtension(new(spec.Schema), "x-custom", "a"), false, allOfMemberAnnotation},
		{"required", new(spec.Schema).WithRequired("a"), false, allOfMemberValidation},
		{"required on an object", new(spec.Schema).Typed(object, "").WithRequired("a"), false, allOfMemberValidation},
		{"maxLength", new(spec.Schema).WithMaxLength(3), false, allOfMemberValidation},
		{"enum", new(spec.Schema).WithEnum("a", "b"), false, allOfMemberValidation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.EqualT(t, tc.want, classifyAllOfMember(tc.member, tc.objectAsMap))
		})
	}
}

func TestBuiltAllOfMembers(t *testing.T) {
	t.Parallel()

	schema := new(spec.Schema).WithAllOf(
		*new(spec.Schema).WithDescription("doc"),
		*spec.RefSchema("#/definitions/Named"),
		*new(spec.Schema).WithRequired("a"),
		*new(spec.Schema).SetProperty("b", *spec.StringProperty()),
	)

	assert.Equal(t, []int{1, 3}, builtAllOfMembers(schema, false))
}

func TestFillAnnotations(t *testing.T) {
	t.Parallel()

	t.Run("should fill what the composed schema does not set", func(t *testing.T) {
		t.Parallel()

		composed := new(spec.Schema).WithMaxLength(5)
		member := new(spec.Schema).WithDescription("doc").WithMinLength(1)
		member.AddExtension("x-custom", "a")

		assert.Empty(t, fillAnnotations(composed, member))
		assert.EqualT(t, "doc", composed.Description)
		require.NotNil(t, composed.MinLength)
		assert.EqualT(t, int64(1), *composed.MinLength)
		assert.Equal(t, "a", composed.Extensions["x-custom"])
		assert.Nil(t, member.Extensions["x-other"])
	})

	t.Run("should keep the values of the composed schema", func(t *testing.T) {
		t.Parallel()

		composed := new(spec.Schema).WithDescription("mine").WithMaxLength(5)
		composed.AddExtension("x-custom", "a")
		member := new(spec.Schema).WithDescription("theirs").WithMaxLength(3)
		member.AddExtension("x-custom", "b")

		assert.Equal(t, []string{"maxLength", "x-custom"}, fillAnnotations(composed, member))
		assert.EqualT(t, "mine", composed.Description)
		assert.EqualT(t, int64(5), *composed.MaxLength)
		assert.Equal(t, "a", composed.Extensions["x-custom"])
	})

	t.Run("should not change the extensions of the spec", func(t *testing.T) {
		t.Parallel()

		shared := spec.Extensions{"x-custom": "a"}
		composed := new(spec.Schema)
		composed.Extensions = shared
		member := new(spec.Schema)
		member.AddExtension("x-other", "b")

		fillAnnotations(composed, member)
		assert.Len(t, shared, 1)
		assert.Len(t, composed.Extensions, 2)
	})
}

func TestInlineAllOfMembers(t *testing.T) {
	t.Parallel()

	const fixture = `swagger: "2.0"
info: {title: inlined members, version: "1.0"}
paths: {}
definitions:
  Named:
    type: object
    properties:
      a: {type: string}
  RequiredOnRef:
    allOf:
      - $ref: '#/definitions/Named'
      - required: [a]
  Conflicting:
    description: mine
    x-custom: a
    allOf:
      - $ref: '#/definitions/Named'
      - description: theirs
        x-custom: b
  RequiredOnInline:
    allOf:
      - type: object
        properties:
          b: {type: string}
      - required: [b]
  Short:
    type: string
  ShortMax:
    allOf:
      - $ref: '#/definitions/Short'
      - maxLength: 3
`
	specPath := filepath.Join(t.TempDir(), "fixture.yaml")
	require.NoError(t, os.WriteFile(specPath, []byte(fixture), 0o600))
	specDoc, err := loads.Spec(specPath)
	require.NoError(t, err)
	shared := specDoc.Spec().Definitions["RequiredOnInline"]
	sharedMember := shared.AllOf[0]

	render := func(t *testing.T, name string) (string, string) {
		t.Helper()

		opts := opts(t)
		diagnostics := collectDiagnostics(opts)
		genModel, err := makeGenDefinition(name, "models", specDoc.Spec().Definitions[name], specDoc, opts)
		require.NoError(t, err)

		buf := bytes.NewBuffer(nil)
		require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))
		code, err := opts.LanguageOpts.FormatContent(name+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code), diagnostics.String()
	}

	t.Run("should warn about a required name declared by a $ref member", func(t *testing.T) {
		t.Parallel()

		code, diagnostics := render(t, "RequiredOnRef")
		assertInCode(t, "type RequiredOnRef struct {\n\tNamed\n}", code)
		assertNotInCode(t, "RequiredOnRefAllOf1", code)
		assert.StringContainsT(t, diagnostics,
			`allOf[1] in "RequiredOnRef" requires "a", which neither the composed schema nor an inline member declares`)
	})

	t.Run("should keep the values of the composed schema, and warn about the extensions only", func(t *testing.T) {
		t.Parallel()

		code, diagnostics := render(t, "Conflicting")
		assertInCode(t, "// Conflicting mine", code)
		assert.StringContainsT(t, diagnostics, `allOf[1] in "Conflicting" sets x-custom`)
		assert.StringNotContainsT(t, diagnostics, "description")
	})

	t.Run("should warn about a validation next to a lifted $ref", func(t *testing.T) {
		t.Parallel()

		code, diagnostics := render(t, "ShortMax")
		assertInCode(t, "type ShortMax = Short", code)
		assert.StringContainsT(t, diagnostics,
			`validation maxLength (value: 3) next to $ref "#/definitions/Short" is not supported: skipped`)
		assert.StringNotContainsT(t, diagnostics, "does not fit type")
	})

	t.Run("should require the property in the inline member", func(t *testing.T) {
		t.Parallel()

		code, _ := render(t, "RequiredOnInline")
		assertInCode(t, "B *string `json:\"b\"`", code)
		assertInCode(t, `validate.Required("b", "body", m.B)`, code)

		// the spec is unchanged
		assert.Empty(t, sharedMember.Required)
		assert.Empty(t, specDoc.Spec().Definitions["RequiredOnInline"].AllOf[0].Required)
	})
}

func TestMarkKeyCapturingMembers(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/bugs/1880/fixture-1880.yaml")
	require.NoError(t, err)

	members := func(t *testing.T, name string) GenSchemaList {
		t.Helper()

		genModel, err := makeGenDefinition(name, "models", specDoc.Spec().Definitions[name], specDoc, opts(t))
		require.NoError(t, err)
		require.Len(t, genModel.AllOf, 2)

		return genModel.AllOf
	}

	t.Run("a map member does not receive the keys of the other members", func(t *testing.T) {
		t.Parallel()

		allOf := members(t, "WholeBody")
		assert.TrueT(t, allOf[0].CapturesKeys)
		assert.Equal(t, []string{"createdTime"}, allOf[0].SiblingKeys)
		assert.FalseT(t, allOf[0].OwnKeysOnly)
		assert.FalseT(t, allOf[1].CapturesKeys)
	})

	t.Run("the second map member receives only its own keys", func(t *testing.T) {
		t.Parallel()

		allOf := members(t, "TwoMaps")
		assert.TrueT(t, allOf[0].CapturesKeys)
		assert.Equal(t, []string{"tag"}, allOf[0].SiblingKeys)
		assert.TrueT(t, allOf[1].CapturesKeys)
		assert.TrueT(t, allOf[1].OwnKeysOnly)
		assert.Equal(t, []string{"tag"}, allOf[1].OwnKeys)
	})

	t.Run("an inline object member after a map member needs no filter", func(t *testing.T) {
		t.Parallel()

		allOf := members(t, "NamedAndInline")
		assert.TrueT(t, allOf[0].CapturesKeys)
		assert.Equal(t, []string{"note"}, allOf[0].SiblingKeys)
		assert.FalseT(t, allOf[1].CapturesKeys)
	})
}

func TestMarkStrictMembers(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/bugs/2269/fixture-2269.yaml")
	require.NoError(t, err)

	build := func(t *testing.T, name string, strict bool) (*GenDefinition, string) {
		t.Helper()

		opts := opts(t)
		opts.StrictAdditionalProperties = strict
		diagnostics := collectDiagnostics(opts)
		genModel, err := makeGenDefinition(name, "models", specDoc.Spec().Definitions[name], specDoc, opts)
		require.NoError(t, err)

		return genModel, diagnostics.String()
	}

	t.Run("should check the union of the members' properties", func(t *testing.T) {
		t.Parallel()

		genModel, _ := build(t, "OwnProperties", true)
		require.NotNil(t, genModel.UndeclaredKeys)
		assert.TrueT(t, genModel.UndeclaredKeys.Reject)
		assert.Equal(t, []string{"name", "own", "value"}, genModel.UndeclaredKeys.Declared)
		require.Len(t, genModel.AllOf, 2)
		assert.TrueT(t, genModel.AllOf[0].OwnKeysOnly)
		assert.Equal(t, []string{"name"}, genModel.AllOf[0].OwnKeys)
		assert.FalseT(t, genModel.AllOf[1].OwnKeysOnly) // an inline member ignores unknown keys
	})

	t.Run("should not check keys when a member keeps them in a map", func(t *testing.T) {
		t.Parallel()

		genModel, _ := build(t, "WithMap", true)
		assert.Nil(t, genModel.UndeclaredKeys)
	})

	t.Run("should not check keys without the flag", func(t *testing.T) {
		t.Parallel()

		genModel, diagnostics := build(t, "DerivedProperty", false)
		assert.Nil(t, genModel.UndeclaredKeys)
		assert.FalseT(t, genModel.AllOf[0].OwnKeysOnly)
		assert.StringNotContainsT(t, diagnostics, string(CodeAllOfAdditionalProperties))
	})

	t.Run("should warn about additionalProperties: false", func(t *testing.T) {
		t.Parallel()

		genModel, diagnostics := build(t, "DerivedProperty", true)
		require.NotNil(t, genModel.UndeclaredKeys)
		assert.TrueT(t, genModel.UndeclaredKeys.Reject)
		assert.StringContainsT(t, diagnostics,
			`"DerivedProperty" has additionalProperties: false next to its allOf: in JSON Schema, it rejects the `+
				`properties of the allOf members`)
		assert.StringContainsT(t, diagnostics, `allOf[0] in "DerivedProperty" has additionalProperties: false`)
		assert.StringContainsT(t, diagnostics, `allOf[1] in "DerivedProperty" has additionalProperties: false`)
	})
}

func TestMarkMemberKeysPolymorphicMember(t *testing.T) {
	t.Parallel()

	// --with-expand inlines a base type: the member keeps its discriminator, and its factory decodes the whole object
	doc := `
swagger: "2.0"
info: {title: expanded, version: "1"}
paths: {}
definitions:
  Composed:
    allOf:
      - type: object
        discriminator: kind
        required: [kind]
        properties:
          kind: {type: string}
        additionalProperties: true
      - type: object
        properties:
          name: {type: string}
`
	specPath := filepath.Join(t.TempDir(), "expanded.yaml")
	require.NoError(t, os.WriteFile(specPath, []byte(doc), 0o600))
	specDoc, err := loads.Spec(specPath)
	require.NoError(t, err)
	for _, strict := range []bool{false, true} {
		o := opts(t)
		o.StrictAdditionalProperties = strict
		genModel, errModel := makeGenDefinition("Composed", "models", specDoc.Spec().Definitions["Composed"], specDoc, o)
		require.NoError(t, errModel)
		require.Len(t, genModel.AllOf, 2)
		require.TrueT(t, genModel.AllOf[0].IsBaseType)

		// the member keeps unknown keys, but Unmarshal<Base> decodes the object: it is not a capturing member
		assert.FalseT(t, genModel.AllOf[0].CapturesKeys)
		assert.FalseT(t, genModel.AllOf[0].OwnKeysOnly)
		if !strict {
			assert.Empty(t, genModel.AllOf[0].SiblingKeys)

			continue
		}

		// under strict, Unmarshal<Base> receives all keys but those of the other member, and rejects the leftovers
		assert.Equal(t, []string{"name"}, genModel.AllOf[0].SiblingKeys)
		assert.Nil(t, genModel.UndeclaredKeys)
	}
}
