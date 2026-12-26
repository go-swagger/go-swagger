// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/testify/v2/require"
)

const fixtureEnumUntyped = "../testdata/codegen/enum-untyped.yml"

func renderEnumUntypedModel(t *testing.T, name string) string {
	t.Helper()

	specDoc, err := loads.Spec(fixtureEnumUntyped)
	require.NoError(t, err)

	o := opts(t)
	genModel, err := makeGenDefinition(name, "models", specDoc.Spec().Definitions[name], specDoc, o)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, o.templates.MustGet("model").Execute(buf, genModel))
	code, err := o.LanguageOpts.FormatContent(name+".go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	return string(code)
}

func TestEnumUntyped_Model(t *testing.T) {
	t.Parallel()

	t.Run("a definition gets a validation function", func(t *testing.T) {
		t.Parallel()

		code := renderEnumUntypedModel(t, "anything")
		assertInCode(t, "type Anything any", code)
		assertInCode(t, "var anythingEnum []any", code)
		assertInCode(t, "func ValidateAnything(path, location string, value any) error {", code)
		assertInCode(t, "jsonutils.FromDynamicJSON(value, &decoded)", code)
		assertInCode(t, "validate.EnumCase(path, location, decoded, anythingEnum, true)", code)
		assertInCode(t, "func AnythingEnumValues() []any {", code)
		// an interface type has no methods
		assertNotInCode(t, "func (m Anything)", code)
		assertNotInCode(t, "func (m *Anything)", code)
	})

	t.Run("the uses of an enum without a type are checked", func(t *testing.T) {
		t.Parallel()

		code := renderEnumUntypedModel(t, "holder")
		// inline enums: a method compares the values
		assertInCode(t, `m.validateAnyEnum("any", "body", m.Any)`, code)
		assertInCode(t, `m.validateItemsItemsEnum("items"+"."+strconv.Itoa(i), "body", m.Items[i])`, code)
		assertInCode(t, `m.validateMapValueEnum("map"+"."+k, "body", m.Map[k])`, code)
		// a required value is checked for null before its enum
		assertInCode(t, "if m.Must == nil {\n\t\treturn errors.Required(\"must\", \"body\", nil)\n\t}\n"+
			"\tif err := m.validateMustEnum(\"must\", \"body\", m.Must); err != nil {", code)
		// $ref to a definition: the function of the definition
		assertInCode(t, `ValidateAnything("ref", "body", m.Ref)`, code)
		assertInCode(t, `ValidateAnything("refs"+"."+strconv.Itoa(i), "body", m.Refs[i])`, code)
		assertInCode(t, `ValidateAnything("refmap"+"."+k, "body", m.Refmap[k])`, code)
	})
}

func TestEnumUntyped_ServerBody(t *testing.T) {
	t.Parallel()

	render := func(t *testing.T, opID string) string {
		t.Helper()

		o := opBuildGetOpts(t, fixtureEnumUntyped, true, true)
		o.ValidateSpec = false
		b, err := opBuilderWithOpts(opID, fixtureEnumUntyped, o)
		require.NoError(t, err)
		op, err := b.MakeOperation()
		require.NoError(t, err)

		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("serverParameter").Execute(buf, op))
		code, err := o.LanguageOpts.FormatContent(opID+"_parameters.go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code)
	}

	t.Run("a $ref body calls the function of the definition", func(t *testing.T) {
		t.Parallel()

		code := render(t, "postRef")
		assertInCode(t, `models.ValidateAnything("body", "body", body)`, code)
		assertNotInCode(t, "no validation on generic interface", code)
	})

	t.Run("an inline body gets its values and a validator", func(t *testing.T) {
		t.Parallel()

		code := render(t, "postInline")
		assertInCode(t, "var postInlineParamsBodyEnum []any", code)
		assertInCode(t, "func (o *PostInlineParams) validateBodyEnum(path, location string, value any) error {", code)
		assertInCode(t, `o.validateBodyEnum("body", "body", body)`, code)
		assertInCode(t, "func PostInlineParamsBodyEnumValues() []any {", code)
		assertNotInCode(t, "no validation on generic interface", code)
	})
}
