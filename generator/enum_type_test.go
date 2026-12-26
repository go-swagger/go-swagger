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

const fixtureEnumTypesOperations = "../testdata/codegen/enum-types-operations.yml"

func makeEnumTypesOperation(t *testing.T, withEnumTypes bool) GenOperation {
	t.Helper()

	o := opBuildGetOpts(t, fixtureEnumTypesOperations, true, true)
	o.ValidateSpec = false
	o.WantsEnumTypes = withEnumTypes
	b, err := opBuilderWithOpts("updatePet", fixtureEnumTypesOperations, o)
	require.NoError(t, err)
	op, err := b.MakeOperation()
	require.NoError(t, err)

	return op
}

func TestEnumTypes_Parameters(t *testing.T) {
	t.Parallel()

	param := func(t *testing.T, op GenOperation, name string) GenParameter {
		t.Helper()
		for _, p := range op.Params {
			if p.Name == name {
				return p
			}
		}
		require.Failf(t, "missing parameter", "%s", name)

		return GenParameter{}
	}

	t.Run("without the flag, parameters keep their types", func(t *testing.T) {
		t.Parallel()

		op := makeEnumTypesOperation(t, false)
		ref := param(t, op, "ref")
		assert.EqualT(t, "strfmt.UUID", ref.GoType)
		assert.False(t, ref.IsEnumType())
		assert.EqualT(t, "strfmt.UUID", ref.GenEnum.ConstType)
		assert.Empty(t, ref.GenEnum.DeclaredType)
		// x-go-enum-type still applies to its own parameter
		assert.EqualT(t, "Color", param(t, op, "color").GoType)
	})

	t.Run("with the flag, parameters get a defined type", func(t *testing.T) {
		t.Parallel()

		op := makeEnumTypesOperation(t, true)
		for name, want := range map[string][2]string{
			"id":      {"UpdatePetParamsID", "string"},
			"ref":     {"UpdatePetParamsRef", "strfmt.UUID"},
			"site":    {"UpdatePetParamsSite", "strfmt.URI"},
			"ratio":   {"UpdatePetParamsRatio", "float64"},
			"on":      {"UpdatePetParamsOn", "bool"},
			"X-Trace": {"UpdatePetParamsXTrace", "strfmt.UUID"},
			"color":   {"Color", "string"},
		} {
			p := param(t, op, name)
			assert.Truef(t, p.IsEnumType(), "%s", name)
			assert.EqualTf(t, want[0], p.GoType, "%s", name)
			assert.EqualTf(t, want[1], p.BaseGoType(), "%s", name)
			// the converters and formatters stay those of the type of the values
			require.NotNilf(t, p.GenEnum, "%s", name)
			assert.EqualTf(t, want[0], p.GenEnum.ConstType, "%s", name)
			assert.EqualTf(t, want[1], p.GenEnum.DeclaredType, "%s", name)
		}

		ratio := param(t, op, "ratio")
		assert.EqualT(t, "conv.ConvertFloat64", ratio.Converter)
		assert.EqualT(t, "UpdatePetParamsRatio(value)", ratio.Typed("value"))
		assert.EqualT(t, "(*UpdatePetParamsRatio)(&value)", ratio.TypedRef("value"))
		assert.EqualT(t, "float64(o.Ratio)", ratio.Untyped("o.Ratio"))
		assert.EqualT(t, "float64(*o.Ratio)", ratio.UntypedValue("o.Ratio"))

		// the constants of an explicit name keep their prefix
		color := param(t, op, "color")
		require.NotEmpty(t, color.GenEnum.Consts)
		assert.EqualT(t, "UpdatePetParamsColorRed", color.GenEnum.Consts[0].Name)

		// items get a type, and the array a slice of it
		levels := param(t, op, "levels")
		assert.EqualT(t, "[]UpdatePetParamsLevelsItems", levels.GoType)
		assert.False(t, levels.IsEnumType())
		require.NotNil(t, levels.Child)
		assert.EqualT(t, "UpdatePetParamsLevelsItems", levels.Child.GoType)
		assert.EqualT(t, "int32", levels.Child.BaseGoType())

		// x-go-enum-type: false opts out
		plain := param(t, op, "plain")
		assert.EqualT(t, "string", plain.GoType)
		assert.False(t, plain.IsEnumType())
	})

	t.Run("with the flag, response headers get a defined type", func(t *testing.T) {
		t.Parallel()

		op := makeEnumTypesOperation(t, true)
		require.NotEmpty(t, op.Responses)
		headers := map[string]GenHeader{}
		for _, h := range op.Responses[0].Headers {
			headers[h.Name] = h
		}

		assert.EqualT(t, "UpdatePetOKXRef", headers["X-Ref"].GoType)
		assert.EqualT(t, "strfmt.UUID", headers["X-Ref"].BaseGoType())
		assert.EqualT(t, "UpdatePetOKXRatio", headers["X-Ratio"].GoType)
		levels := headers["X-Levels"]
		assert.EqualT(t, "[]UpdatePetOKXLevelsItems", levels.GoType)
		require.NotNil(t, levels.Child)
		assert.EqualT(t, "UpdatePetOKXLevelsItems", levels.Child.GoType)
		assert.EqualT(t, "int64", levels.Child.BaseGoType())
	})
}

func TestEnumTypes_ParametersRendered(t *testing.T) {
	t.Parallel()

	o := opBuildGetOpts(t, fixtureEnumTypesOperations, true, true)
	o.ValidateSpec = false
	o.WantsEnumTypes = true
	b, err := opBuilderWithOpts("updatePet", fixtureEnumTypesOperations, o)
	require.NoError(t, err)
	op, err := b.MakeOperation()
	require.NoError(t, err)

	render := func(t *testing.T, opts *GenOpts, template, name string) string {
		t.Helper()

		buf := bytes.NewBuffer(nil)
		require.NoError(t, opts.templates.MustGet(template).Execute(buf, op))
		code, err := opts.LanguageOpts.FormatContent(name, buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code)
	}

	t.Run("the server binds the values into the types", func(t *testing.T) {
		t.Parallel()

		code := render(t, o, "serverParameter", "update_pet_parameters.go")
		assertInCode(t, "// UpdatePetParamsRatio is the type of the values of the updatePet parameter ratio.", code)
		assertInCode(t, "type UpdatePetParamsRatio float64", code)
		assertInCode(t, "UpdatePetParamsRatioZeroDot5 UpdatePetParamsRatio = 0.5", code)
		assertInCode(t, "Ratio *UpdatePetParamsRatio", code)
		assertInCode(t, "o.Ratio = (*UpdatePetParamsRatio)(&value)", code)
		assertInCode(t, "o.ID = UpdatePetParamsID(raw)", code)
		assertInCode(t, "o.Site = UpdatePetParamsSite(*(value.(*strfmt.URI)))", code)
		assertInCode(t, "o.Ref = (*UpdatePetParamsRef)((value.(*strfmt.UUID)))", code)
		// errors name the type of the values on the wire
		assertInCode(t, `errors.InvalidType("ratio", "query", "float64", raw)`, code)
		// items are converted as they are bound, before their validation
		assertInCode(t, "levelsI := UpdatePetParamsLevelsItems(levelsIB)", code)
		assertInCode(t, `validate.FormatOf("ref", "query", "uuid", strfmt.UUID(*o.Ref).String(), formats)`, code)
		// the values function returns the type
		assertInCode(t, "func UpdatePetParamsRatioEnumValues() []UpdatePetParamsRatio {", code)
		assertInCode(t, "func UpdatePetParamsColorEnumValues() []Color {", code)
		assertInCode(t, "func UpdatePetParamsPlainEnumValues() []string {", code)
	})

	t.Run("the client writes the values of the types", func(t *testing.T) {
		t.Parallel()

		code := render(t, testClientGenOpts(t), "clientParameter", "update_pet_parameters.go")
		assertInCode(t, "Ratio *UpdatePetParamsRatio", code)
		assertInCode(t, "qRatio := conv.FormatFloat(float64(qrRatio))", code)
		assertInCode(t, "fColor := string(frColor)", code)
		// x-go-enum-type: false keeps the plain string
		assertInCode(t, "fPlain := frPlain", code)
		assertInCode(t, "r.SetPathParam(\"id\", string(o.ID))", code)
		assertInCode(t, "r.SetHeaderParam(\"X-Trace\", strfmt.UUID(*o.XTrace).String())", code)
	})
}
