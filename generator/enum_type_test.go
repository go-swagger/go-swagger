// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const fixtureEnumTypes = "../testdata/codegen/enum-types.yml"

// renderEnumTypesModel renders the model name of the enum-types fixture, with or without --with-enum-types, and
// returns its code and the diagnostics of the generation.
func renderEnumTypesModel(t *testing.T, name string, withEnumTypes bool) (string, string) {
	t.Helper()

	// each model gets its own document: hoisting adds definitions to the spec
	specDoc, err := loads.Spec(fixtureEnumTypes)
	require.NoError(t, err)

	o := opts(t)
	o.WantsEnumTypes = withEnumTypes
	diagnostics := collectDiagnostics(o)

	genModel, err := makeGenDefinition(name, "models", specDoc.Spec().Definitions[name], specDoc, o)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, o.templates.MustGet("model").Execute(buf, genModel))
	code, err := o.LanguageOpts.FormatContent(name+".go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	return string(code), diagnostics.String()
}

func TestEnumTypes_Model(t *testing.T) {
	t.Parallel()

	t.Run("without the flag, inline enums keep their bare types", func(t *testing.T) {
		t.Parallel()

		code, _ := renderEnumTypesModel(t, "Pet", false)
		assertInCode(t, "Status *string `json:\"status\"`", code)
		assertInCode(t, "PetStatusAvailable string = \"available\"", code)
		assertInCode(t, "Tags []string `json:\"tags\"`", code)
		assertNotInCode(t, "type PetStatus string", code)
		// x-go-enum-type still applies to its own schema
		assertInCode(t, "Kind Species `json:\"kind,omitempty\"`", code)
		assertInCode(t, "type Species string", code)
	})

	t.Run("with the flag, inline enums get a defined type", func(t *testing.T) {
		t.Parallel()

		code, diagnostics := renderEnumTypesModel(t, "Pet", true)

		// the name is the prefix of the constants, which keep their names
		assertInCode(t, "type PetStatus string", code)
		assertInCode(t, "PetStatusAvailable PetStatus = \"available\"", code)
		assertInCode(t, "func PetStatusEnumValues() []PetStatus {", code)
		// the field follows the pointer rule of a $ref: required, so a pointer
		assertInCode(t, "Status *PetStatus `json:\"status\"`", code)
		// the field keeps its description, and the type gets it too
		assertRegexpInCode(t, `// the pet status\n\t// Required: true\n\tStatus \*PetStatus`, code)
		assertInCode(t, "// PetStatus the pet status", code)
		// x-go-name names the field, not the type
		assertInCode(t, "Humor PetMood `json:\"mood,omitempty\"`", code)
		assertInCode(t, "type PetMood string", code)
		// x-nullable goes with the type
		assertInCode(t, "Level *PetLevel `json:\"level,omitempty\"`", code)
		assertInCode(t, "PetLevelOne PetLevel = 1", code)
		// items
		assertInCode(t, "Tags []PetTagsItems `json:\"tags\"`", code)
		assertInCode(t, "PetTagsItemsRed PetTagsItems = \"red\"", code)
		// an explicit name: the constants keep the prefix of the inline enum
		assertInCode(t, "Kind Species `json:\"kind,omitempty\"`", code)
		assertInCode(t, "PetKindCat Species = \"cat\"", code)
		// false opts out
		assertInCode(t, "Plain string `json:\"plain,omitempty\"`", code)
		// values that cannot be constants, and x-go-type, keep their types
		assertInCode(t, "Day strfmt.Date `json:\"day,omitempty\"`", code)
		assertInCode(t, "External ext.Mode `json:\"external,omitempty\"`", code)
		// a name taken by another definition
		assertInCode(t, "Clash string `json:\"clash,omitempty\"`", code)
		// the parent validates the field with the method of the type
		assertInCode(t, "m.Status.Validate(formats)", code)

		assert.Contains(t, diagnostics, "x-go-enum-type of Pet.day is skipped: the values of a strfmt.Date enum cannot be constants")
		assert.Contains(t, diagnostics, "x-go-enum-type of Pet.external is skipped: x-go-type sets the type")
		assert.Contains(t, diagnostics, "the enum type Owner of Pet.clash has the name of another definition")
		assert.Contains(t, diagnostics, "x-go-enum-type of Pet.odd is neither a type name nor a boolean: skipped")
	})

	t.Run("x-go-enum-type: true works without the flag", func(t *testing.T) {
		t.Parallel()

		code, _ := renderEnumTypesModel(t, "Tagged", false)
		assertInCode(t, "Tag TaggedTag `json:\"tag,omitempty\"`", code)
		assertInCode(t, "TaggedTagNew TaggedTag = \"new\"", code)
	})

	t.Run("the items of an array model get a defined type", func(t *testing.T) {
		t.Parallel()

		code, _ := renderEnumTypesModel(t, "Tags", true)
		assertInCode(t, "type Tags []TagsItems", code)
		assertInCode(t, "TagsItemsX TagsItems = \"x\"", code)
	})

	t.Run("a property of an inline object in array items gets a defined type", func(t *testing.T) {
		t.Parallel()

		code, _ := renderEnumTypesModel(t, "CreateItem", true)
		assertInCode(t, "Ida *CreateItemIncludedItems0Ida `json:\"ida\"`", code)
		assertInCode(t, "CreateItemIncludedItems0IdaOne CreateItemIncludedItems0Ida = \"1\"", code)
	})

	t.Run("the type of a property of an allOf member is named after the composed type", func(t *testing.T) {
		t.Parallel()

		code, _ := renderEnumTypesModel(t, "Composed", true)
		assertInCode(t, "Role ComposedRole `json:\"role,omitempty\"`", code)
		assertInCode(t, "ComposedRoleAdmin ComposedRole = \"admin\"", code)
	})
}

func TestEnumTypes_BuiltTwice(t *testing.T) {
	t.Parallel()

	// a model built twice from the same document finds its hoisted type: no clash
	specDoc, err := loads.Spec(fixtureEnumTypes)
	require.NoError(t, err)

	o := opts(t)
	o.WantsEnumTypes = true
	o.StopOnNameConflict = true
	diagnostics := collectDiagnostics(o)

	for range 2 {
		_, err := makeGenDefinition("Tagged", "models", specDoc.Spec().Definitions["Tagged"], specDoc, o)
		require.NoError(t, err)
	}
	assert.NotContains(t, diagnostics.String(), "name-conflict")
}

func TestEnumTypes_StopOnNameConflict(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec(fixtureEnumTypes)
	require.NoError(t, err)

	o := opts(t)
	o.StopOnNameConflict = true

	_, err = makeGenDefinition("Pet", "models", specDoc.Spec().Definitions["Pet"], specDoc, o)
	require.ErrorIs(t, err, ErrNameConflict)
	assert.ErrorContains(t, err, "the enum type Owner of Pet.clash has the name of another definition")
}

func TestEnumTypes_Operation(t *testing.T) {
	t.Parallel()

	o := opBuildGetOpts(t, fixtureEnumTypes, true, true)
	o.ValidateSpec = false
	o.WantsEnumTypes = true
	b, err := opBuilderWithOpts("createItem", fixtureEnumTypes, o)
	require.NoError(t, err)
	op, err := b.MakeOperation()
	require.NoError(t, err)

	names := make([]string, 0, len(op.ExtraSchemas))
	for _, schema := range op.ExtraSchemas {
		names = append(names, schema.Name)
	}
	// the types of inline bodies are named after their structs, as their constants are
	assert.Contains(t, names, "CreateItemBodyColor")
	assert.Contains(t, names, "CreateItemOKBodyState")
}
