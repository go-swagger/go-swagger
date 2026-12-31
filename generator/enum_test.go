// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestEnum_CheckValues(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		schema  spec.Schema
		wantErr string
	}{
		{name: "integer", schema: enumSchema("integer", "", 1.0, 2.0)},
		{name: "integer with null", schema: enumSchema("integer", "", 1.0, nil)},
		{name: "integer with a string", schema: enumSchema("integer", "", 1.0, "two"), wantErr: `enum value "two" at index 1: does not match type "integer"`},
		{name: "integer with a fraction", schema: enumSchema("integer", "", 1.5), wantErr: "enum value 1.5 at index 0: is not an integer"},
		{name: "int8 in range", schema: enumSchema("integer", "int8", -128.0, 127.0)},
		{name: "int8 out of range", schema: enumSchema("integer", "int8", 300.0), wantErr: `enum value 300 at index 0: overflows format "int8"`},
		{name: "uint32 negative", schema: enumSchema("integer", "uint32", -1.0), wantErr: `overflows format "uint32"`},
		{name: "int64 in range", schema: enumSchema("integer", "int64", -0x1p63, 0x1p63-1024)},
		// 9223372036854775807 reads as 2^63
		{name: "int64 at 2^63", schema: enumSchema("integer", "int64", 0x1p63), wantErr: `overflows format "int64"`},
		{name: "integer at 2^63", schema: enumSchema("integer", "", 0x1p63), wantErr: `enum value 9223372036854775808 at index 0: overflows int64`},
		{name: "integer at 1e21", schema: enumSchema("integer", "", 1e21), wantErr: `overflows int64`},
		{name: "uint64 in range", schema: enumSchema("integer", "uint64", 0.0, 0x1p64-2048)},
		{name: "uint64 at 2^64", schema: enumSchema("integer", "uint64", 0x1p64), wantErr: `overflows format "uint64"`},
		{name: "uint64 negative", schema: enumSchema("integer", "uint64", -1.0), wantErr: `overflows format "uint64"`},
		{name: "number", schema: enumSchema("number", "", 1.5, 2.0)},
		{name: "float overflow", schema: enumSchema("number", "float", 1e39), wantErr: `overflows format "float"`},
		{name: "number with a bool", schema: enumSchema("number", "", true), wantErr: `does not match type "number"`},
		{name: "string", schema: enumSchema("string", "", "a", "b")},
		{name: "string with a number", schema: enumSchema("string", "", "a", 1.0), wantErr: `enum value 1 at index 1: does not match type "string"`},
		{name: "boolean with a string", schema: enumSchema("boolean", "", true, "yes"), wantErr: `does not match type "boolean"`},
		{name: "object", schema: enumSchema("object", "", map[string]any{"a": 1.0})},
		{name: "object with a string", schema: enumSchema("object", "", `{"a": 1}`), wantErr: `does not match type "object"`},
		{name: "array", schema: enumSchema("array", "", []any{1.0})},
		{name: "array with a string", schema: enumSchema("array", "", "[1]"), wantErr: `does not match type "array"`},
		{name: "no type", schema: spec.Schema{SchemaProps: spec.SchemaProps{Enum: []any{1.0, "two"}}}},
		{
			name: "external type",
			schema: func() spec.Schema {
				s := enumSchema("integer", "", "two")
				s.AddExtension("x-go-type", map[string]any{"type": "MyLevel"})

				return s
			}(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkEnum(goFormats{registry: new(GenOpts).formatRegistry()}, &tc.schema)
			if tc.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.ErrorContains(t, err, tc.wantErr)
		})
	}
}

func TestEnum_MismatchFailsGeneration(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/bugs/runtime-panics/fixture-enum-mismatch.yaml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	t.Run("should reject a value of another type", func(t *testing.T) {
		_, err := makeGenDefinition("Level", "models", definitions["Level"], specDoc, opts(t))
		require.ErrorContains(t, err, `schema "Level": enum value "two" at index 1: does not match type "integer"`)
	})

	t.Run("should reject an item value out of the range of its format", func(t *testing.T) {
		_, err := makeGenDefinition("Holder", "models", definitions["Holder"], specDoc, opts(t))
		require.ErrorContains(t, err, `enum value 300 at index 1: overflows format "int8"`)
	})

	t.Run("should not check an enum rendered as any", func(t *testing.T) {
		_, err := makeGenDefinition("Anything", "models", definitions["Anything"], specDoc, opts(t))
		require.NoError(t, err)
	})
}

func enumSchema(tpe, format string, values ...any) spec.Schema {
	return spec.Schema{SchemaProps: spec.SchemaProps{
		Type:   spec.StringOrArray{tpe},
		Format: format,
		Enum:   values,
	}}
}

func TestEnum_StringThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "StringThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("string_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	// the values come from the constants, in the order of the spec, with no init function to decode them
	assertInCode(t, "var stringThingEnum = []StringThing{\n\tStringThingBird,\n\tStringThingFish,\n\tStringThingMammal,\n}", res)
	assertNotInCode(t, "func init()", res)
	assertNotInCode(t, "encoding/json", res)
	assertInCode(t, "// StringThingEnumValues returns the allowed values for [StringThing].", res)
	assertInCode(t, k+") validateStringThingEnum(path, location string, value StringThing)", res)
	assertInCode(t, "m.validateStringThingEnum(\"\", \"body\", m)", res)
}

func TestEnum_ComposedThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "ComposedThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("composed_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "m.StringThing.Validate(formats)", res)
	// the properties of allOf members get no constants: the slice holds the literals
	assertInCode(t, "var composedThingTypeNamePropEnum = []string{\n\t\"one\",\n\t\"two\",\n\t\"three\",\n}", res)
	// string is not a named type: the comment has no doc link
	assertInCode(t, "// ComposedThingNameEnumValues returns the allowed values.\n", res)
	assertInCode(t, "m.validateNameEnum(\"name\", \"body\", *m.Name)", res)
	assertInCode(t, k+") validateNameEnum(path, location string, value string)", res)
}

func TestEnum_IntThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "IntThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("int_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "var intThingEnum = []IntThing{", res)
	assertInCode(t, k+") validateIntThingEnum(path, location string, value IntThing)", res)
	assertInCode(t, "m.validateIntThingEnum(\"\", \"body\", m)", res)

	// an enum factory is generated for non-string enums too, so clients can build values
	assertInCode(t, "func NewIntThing(value IntThing) *IntThing {", res)
	assertInCode(t, "func (m IntThing) Pointer() *IntThing {", res)
}

func TestEnum_FloatThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "FloatThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("float_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "var floatThingEnum = []FloatThing{", res)
	assertInCode(t, k+") validateFloatThingEnum(path, location string, value FloatThing)", res)
	assertInCode(t, "m.validateFloatThingEnum(\"\", \"body\", m)", res)
}

func TestEnum_SliceThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "SliceThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("slice_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "var sliceThingEnum [][]string", res)
	assertInCode(t, k+") validateSliceThingEnum(path, location string, value []string)", res)
	assertInCode(t, "m.validateSliceThingEnum(\"\", \"body\", m)", res)
}

func TestEnum_SliceAndItemsThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "SliceAndItemsThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("slice_and_items_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "var sliceAndItemsThingEnum [][]string", res)
	assertInCode(t, k+") validateSliceAndItemsThingEnum(path, location string, value []string)", res)
	assertInCode(t, "m.validateSliceAndItemsThingEnum(\"\", \"body\", m)", res)
	assertInCode(t, "var sliceAndItemsThingItemsEnum = []string{", res)
	assertInCode(t, k+") validateSliceAndItemsThingItemsEnum(path, location string, value string)", res)
	assertInCode(t, "m.validateSliceAndItemsThingItemsEnum(strconv.Itoa(i), \"body\", m[i])", res)
}

func TestEnum_SliceAndAdditionalItemsThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "SliceAndAdditionalItemsThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("slice_and_additional_items_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "var sliceAndAdditionalItemsThingEnum []SliceAndAdditionalItemsThing", res)
	assertInCode(t, k+") validateSliceAndAdditionalItemsThingEnum(path, location string, value *SliceAndAdditionalItemsThing)", res)
	assertInCode(t, "var sliceAndAdditionalItemsThingTypeP0PropEnum = []string{", res)
	assertInCode(t, k+") validateP0Enum(path, location string, value string)", res)
	assertInCode(t, "m.validateP0Enum(\"0\", \"body\", *m.P0)", res)
	assertInCode(t, "var sliceAndAdditionalItemsThingItemsEnum = []float32{", res)
	assertInCode(t, k+") validateSliceAndAdditionalItemsThingItemsEnum(path, location string, value float32)", res)
	assertInCode(t, "m.validateSliceAndAdditionalItemsThingItemsEnum(strconv.Itoa(i+1), \"body\", m.SliceAndAdditionalItemsThingItems[i])", res)
}

func TestEnum_MapThing(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "MapThing"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("map_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "var mapThingEnum []MapThing", res)
	assertInCode(t, k+") validateMapThingEnum(path, location string, value MapThing)", res)
	assertInCode(t, "m.validateMapThingEnum(\"\", \"body\", m)", res)
	assertInCode(t, "var mapThingValueEnum = []string{", res)
	assertInCode(t, k+") validateMapThingValueEnum(path, location string, value string)", res)
	assertInCode(t, "m.validateMapThingValueEnum(k, \"body\", m[k])", res)
}

func TestEnum_ObjectThing(t *testing.T) {
	// verify that additionalItems render the same from an expanded and a flattened spec
	// known issue: there are some slight differences in generated code and variables for enum,
	// depending on how the spec has been preprocessed
	specs := []string{
		"../testdata/codegen/todolist.enums.yml",
		"../testdata/codegen/todolist.enums.flattened.json", // this one is the first one, after "swagger flatten"
	}
	k := "ObjectThing"
	for _, toPin := range specs {
		fixture := toPin

		t.Run(fmt.Sprintf("%s from spec %s", k, fixture), func(t *testing.T) {
			specDoc, err := loads.Spec(fixture)
			require.NoError(t, err)

			definitions := specDoc.Spec().Definitions
			schema := definitions[k]
			opts := opts(t)
			genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
			require.NoError(t, err)

			buf := bytes.NewBuffer(nil)
			require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

			ff, err := opts.LanguageOpts.FormatContent("object_thing.go", buf.Bytes())
			require.NoErrorf(t, err, buf.String())

			res := string(ff)
			// all these remain unaffected
			assertInCode(t, "var objectThingTypeNamePropEnum = []string{", res)
			assertInCode(t, "var objectThingTypeFlowerPropEnum = []int32{", res)
			assertInCode(t, "var objectThingTypeFlourPropEnum = []float32{", res)
			assertInCode(t, "var objectThingTypeWolvesPropEnum []map[string]string", res)
			assertInCode(t, "var objectThingWolvesValueEnum = []string{", res)
			assertInCode(t, "var objectThingCatsItemsEnum = []string{", res)
			assertInCode(t, k+") validateNameEnum(path, location string, value string)", res)
			assertInCode(t, k+") validateFlowerEnum(path, location string, value int32)", res)
			assertInCode(t, k+") validateFlourEnum(path, location string, value float32)", res)
			assertInCode(t, k+") validateWolvesEnum(path, location string, value map[string]string)", res)
			assertInCode(t, k+") validateWolvesValueEnum(path, location string, value string)", res)
			assertInCode(t, k+") validateCatsItemsEnum(path, location string, value string)", res)
			assertInCode(t, k+") validateCats(", res)
			assertInCode(t, "m.validateNameEnum(\"name\", \"body\", *m.Name)", res)
			assertInCode(t, "m.validateFlowerEnum(\"flower\", \"body\", m.Flower)", res)
			assertInCode(t, "m.validateFlourEnum(\"flour\", \"body\", m.Flour)", res)
			assertInCode(t, "m.validateWolvesEnum(\"wolves\", \"body\", m.Wolves)", res)
			assertInCode(t, "m.validateWolvesValueEnum(\"wolves\"+\".\"+k, \"body\", m.Wolves[k])", res)
			assertInCode(t, "m.validateCatsItemsEnum(\"cats\"+\".\"+strconv.Itoa(i), \"body\", m.Cats[i])", res)

			// small naming differences may be found between the expand and the flatten version of spec
			namingDifference := "Tuple0"
			if strings.Contains(fixture, "flattened") {
				// when expanded, all defs are in the same template for AdditionalItems
				schema := definitions["objectThingLions"]
				genModel, err = makeGenDefinition("ObjectThingLions", "models", schema, specDoc, opts)
				require.NoError(t, err)

				buf = bytes.NewBuffer(nil)
				require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

				ff, err := opts.LanguageOpts.FormatContent("object_thing_lions.go", buf.Bytes())
				require.NoErrorf(t, err, buf.String())

				res = string(ff)
				namingDifference = ""
			}
			// now common check resumes
			assertInCode(t, "var objectThingLions"+namingDifference+"TypeP0PropEnum = []string{", res)
			assertInCode(t, "var objectThingLions"+namingDifference+"TypeP1PropEnum = []int64{", res)
			assertInCode(t, "var objectThingLions"+namingDifference+"ItemsEnum = []float64{", res)
			assertInCode(t, "m.validateP1Enum(\"1\", \"body\", *m.P1)", res)
			assertInCode(t, "m.validateP0Enum(\"0\", \"body\", *m.P0)", res)
			assertInCode(t, k+"Lions"+namingDifference+") validateObjectThingLions"+namingDifference+"ItemsEnum(path, location string, value float64)", res)

			if namingDifference != "" {
				assertInCode(t, "m.validateObjectThingLions"+namingDifference+"ItemsEnum(strconv.Itoa(i+2), \"body\", m.ObjectThingLions"+namingDifference+"Items[i])", res)
				assertInCode(t, "var objectThingTypeLionsPropEnum = []float64{", res)
				assertInCode(t, k+") validateLionsEnum(path, location string, value float64)", res)
			} else {
				assertInCode(t, "m.validateObjectThingLions"+namingDifference+"ItemsEnum(strconv.Itoa(i+2), \"body\", m.ObjectThingLions"+namingDifference+"Items[i])", res)
				assertInCode(t, "var objectThingLionsItemsEnum = []float64{", res)
				assertInCode(t, k+"Lions) validateObjectThingLionsItemsEnum(path, location string, value float64)", res)
			}
		})
	}
}

func TestEnum_ComputeInstance(t *testing.T) {
	// ensure that the enum validation for the anonymous object under the delegate property
	// is rendered.

	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "ComputeInstance"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("object_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "Region *string `json:\"region\"`", res)
	assertInCode(t, "var computeInstanceTypeRegionPropEnum = []string{", res)
	assertInCode(t, "m.validateRegionEnum(\"region\", \"body\", *m.Region)", res)
}

func TestEnum_Cluster(t *testing.T) {
	// ensure that the enum validation for the anonymous object under the delegate property
	// is rendered.
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "Cluster"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("object_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "Data *ClusterData `json:\"data\"`", res)
	assertInCode(t, `ClusterDataStatusScheduled string = "scheduled"`, res)
	assertInCode(t, `ClusterDataStatusBuilding string = "building"`, res)
	assertInCode(t, `ClusterDataStatusUp string = "up"`, res)
	assertInCode(t, `ClusterDataStatusDeleting string = "deleting"`, res)
	assertInCode(t, `ClusterDataStatusExited string = "exited"`, res)
	assertInCode(t, `ClusterDataStatusError string = "error"`, res)
	assertInCode(t, `// Default: "scheduled"`, res)
}

func TestEnum_NewPrototype(t *testing.T) {
	// ensure that the enum validation for the anonymous object under the delegate property
	// is rendered.
	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	k := "NewPrototype"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("object_thing.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assertInCode(t, "ActivatingUser *NewPrototypeActivatingUser `json:\"activating_user,omitempty\"`", res)
	assertInCode(t, "Delegate *NewPrototypeDelegate `json:\"delegate\"`", res)
	assertInCode(t, "Role *string `json:\"role\"`", res)
	assertInCode(t, "var newPrototypeTypeRolePropEnum = []string{", res)
	assertInCode(t, "var newPrototypeDelegateTypeKindPropEnum = []string{", res)
	assertInCode(t, "m.validateDelegate(formats)", res)
	assertInCode(t, "m.validateRole(formats)", res)
	assertInCode(t, "m.validateActivatingUser(formats)", res)
	assertInCode(t, "m.Delegate.Validate(formats)", res)
	assertInCode(t, "m.ActivatingUser.Validate(formats)", res)
}

func TestEnum_Issue265(t *testing.T) {
	specDoc, err := loads.Spec("../testdata/codegen/sodabooth.json")
	require.NoError(t, err)

	definitions := specDoc.Spec().Definitions
	const k = "SodaBrand"
	schema := definitions[k]
	opts := opts(t)
	genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

	ff, err := opts.LanguageOpts.FormatContent("soda_brand.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(ff)
	assert.EqualT(t, 1, strings.Count(res, "m.validateSodaBrandEnum"))
}

func TestGenerateModel_Issue303(t *testing.T) {
	specDoc, e := loads.Spec("../testdata/enhancements/303/swagger.yml")
	require.NoError(t, e)

	opts := opts(t)
	tpl := opts.templates.MustGet("schema")
	definitions := specDoc.Spec().Definitions
	for name, schema := range definitions {
		genModel, err := makeGenDefinition(name, "models", schema, specDoc, opts)
		require.NoError(t, err)

		assert.EqualT(t, name, genModel.Name)
		assert.EqualT(t, name, genModel.GoType)
		assert.TrueT(t, genModel.IsEnumCI)

		extension := genModel.Extensions["x-go-enum-ci"]
		require.NotNil(t, extension)

		enumCI, ok := extension.(bool)
		assert.TrueT(t, ok)
		assert.TrueT(t, enumCI)

		buf := bytes.NewBuffer(nil)
		require.NoError(t, tpl.Execute(buf, genModel))

		ff, err := opts.LanguageOpts.FormatContent("case_insensitive_enum_definition.go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		res := string(ff)
		assertInCode(t, `switch strings.ToLower(string(value)) {`, res)
		assertInCode(t, `case "tomato", "cucumber", "pepper":`, res)
		assertInCode(t, `return errors.EnumFailT(path, location, value, vegetableEnum)`, res)
	}
}

func TestEnum_Issue325(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/sodabooths.json")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	t.Run("with SodaBrand enum", func(t *testing.T) {
		const k = "SodaBrand"
		schema := definitions[k]

		t.Run("should generate model", func(t *testing.T) {
			modelOpts := opts(t)
			genModel, err := makeGenDefinition(k, "models", schema, specDoc, modelOpts)
			require.NoError(t, err)

			buf := bytes.NewBuffer(nil)
			require.NoError(t, modelOpts.templates.MustGet("model").Execute(buf, genModel))

			ff, err := modelOpts.LanguageOpts.FormatContent("soda_brand.go", buf.Bytes())
			require.NoErrorf(t, err, buf.String())

			t.Run("code should define enum slice", func(t *testing.T) {
				res := string(ff)
				assertInCode(t, "var sodaBrandEnum = []SodaBrand{", res)
				assertInCode(t, "return errors.EnumFailT(path, location, value, sodaBrandEnum)", res)
				assert.EqualT(t, 1, strings.Count(res, "m.validateSodaBrandEnum"))
			})
		})
	})

	t.Run("with Soda enum", func(t *testing.T) {
		const k = "Soda"
		schema := definitions[k]

		t.Run("should generate model", func(t *testing.T) {
			modelOpts := opts(t)
			genModel, err := makeGenDefinition(k, "models", schema, specDoc, modelOpts)
			require.NoError(t, err)

			buf := bytes.NewBuffer(nil)
			require.NoError(t, modelOpts.templates.MustGet("model").Execute(buf, genModel))

			ff, err := modelOpts.LanguageOpts.FormatContent("soda.go", buf.Bytes())
			require.NoErrorf(t, err, buf.String())

			t.Run("code should define enum slice", func(t *testing.T) {
				res := string(ff)
				assertInCode(t, "var sodaTypeBrandPropEnum = []string{", res)
				assertInCode(t, "return errors.EnumFailT(path, location, value, sodaTypeBrandPropEnum)", res)
				assert.EqualT(t, 1, strings.Count(res, "m.validateBrandEnum"))
			})
		})
	})
}

func TestEnum_Issue352(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	t.Run("with slp_action enum", func(t *testing.T) {
		const k = "slp_action_enum"

		t.Run("should generate model", func(t *testing.T) {
			schema := definitions[k]
			opts := opts(t)
			genModel, err := makeGenDefinition(k, "models", schema, specDoc, opts)
			require.NoError(t, err)

			buf := bytes.NewBuffer(nil)
			require.NoError(t, opts.templates.MustGet("model").Execute(buf, genModel))

			ff, err := opts.LanguageOpts.FormatContent("slp_action_enum.go", buf.Bytes())
			require.NoErrorf(t, err, buf.String())

			t.Run("code should define value for enum type", func(t *testing.T) {
				res := string(ff)
				assertInCode(t, ", value SlpActionEnum", res)
			})
		})
	})
}

func TestEnum_DefaultAndCustomFormatters(t *testing.T) {
	t.Parallel()

	const specYAML = `swagger: "2.0"
info:
  title: "Enum torture"
  version: "1.0.0"
definitions:
  IP:
    type: "string"
    format: "ipv4"
    enum: ["127.0.0.1", "8.8.8.8"]
  IPWithDefault:
    type: "string"
    format: "ipv4"
    enum: ["127.0.0.1", "8.8.8.8"]
    default: "127.0.0.1"
  Date:
    type: "string"
    format: "date"
    enum: ["2026-01-01", "1999-12-12"]
  DateWithDefault:
    type: "string"
    format: "date"
    enum: ["2026-01-01", "1999-12-12"]
    default: "1999-12-12"
  PrivatePort:
    type: "integer"
    format: "uint16"
    x-nullable: false
    enum: [1, 2, 65535, 3.00]
  PrivatePortWithDefault:
    type: "integer"
    format: "uint16"
    x-nullable: false
    enum: [1, 2, 65535, 3.00]
    default: 65535
  X:
    type: "number"
    format: "double"
    enum: [1e100, -1e-50, 0.1111111, 0.00000000000000001]
  XWithDefault:
    type: "number"
    format: "double"
    enum: [1e100, -1e-50, 0.1111111, 0.00000000000000001, 5]
    default: 1e100
  Type:
    type: "string"
    x-nullable: false
    enum: ["tcp", "udp", "sctp"]
  TypeWithDefault:
    type: "string"
    x-nullable: false
    enum: ["tcp", "udp", "sctp"]
    default: "udp"
  Bool:
    type: "boolean"
    x-nullable: false
    enum: [true, false]
  BoolWithDefault:
    type: "boolean"
    x-nullable: false
    enum: [true, false]
    default: false
  IntZeroDefault:
    type: "integer"
    format: "int64"
    # 9223372036854775807 would read as 2^63, which overflows int64: 2^63-1024 is the largest float64 below it
    enum: [-9223372036854775808, 0, 9223372036854774784]
    default: 0
`
	specPath := filepath.Join(t.TempDir(), "enum_torture.yaml")
	require.NoError(t, os.WriteFile(specPath, []byte(specYAML), 0o600))
	specDoc, err := loads.Spec(specPath)
	require.NoError(t, err)

	modelOpts := opts(t)
	definitions := specDoc.Spec().Definitions

	render := func(name string) string {
		t.Helper()
		genModel, err := makeGenDefinition(name, "models", definitions[name], specDoc, modelOpts)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, modelOpts.templates.MustGet("model").Execute(buf, genModel))
		ff, err := modelOpts.LanguageOpts.FormatContent(strings.ToLower(name)+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())
		return string(ff)
	}

	// Models without an explicit default do not emit a misleading zero-value Default() method.
	for _, name := range []string{"IP", "Date", "PrivatePort", "X", "Type", "Bool"} {
		res := render(name)
		assertInCode(t, "func New"+name+"(value "+name+") *"+name+" {", res)
		assertInCode(t, "func (m "+name+") Pointer() *"+name+" {", res)
		assertNotInCode(t, ") Default() "+name, res)
	}

	// Non-string custom formatters (e.g. strfmt.Date) must not emit invalid string consts or string conversions.
	dateRes := render("Date")
	assertNotInCode(t, "const (", dateRes)

	dateDefRes := render("DateWithDefault")
	assertNotInCode(t, "const (", dateDefRes)
	assertNotInCode(t, `DateWithDefault("1999-12-12")`, dateDefRes)
	assertInCode(t, "var dateWithDefaultDefault DateWithDefault", dateDefRes)
	assertInCode(t, `json.Unmarshal([]byte(`+"`"+`"1999-12-12"`+"`"+`), &dateWithDefaultDefault)`, dateDefRes)
	assertInCode(t, "func (m DateWithDefault) Default() DateWithDefault {", dateDefRes)

	// String-backed custom formatters (e.g. strfmt.IPv4) keep string consts and unmarshal default cleanly.
	ipDefRes := render("IPWithDefault")
	assertInCode(t, `IPWithDefaultOneHundredAndTwentySevenDot0Dot0Dot1 IPWithDefault = "127.0.0.1"`, ipDefRes)
	assertInCode(t, "func (m IPWithDefault) Default() IPWithDefault {", ipDefRes)

	// Numeric bounds and falsy defaults (false, 0) emit valid Default() methods.
	portDefRes := render("PrivatePortWithDefault")
	assertInCode(t, `json.Unmarshal([]byte(`+"`65535`"+`), &privatePortWithDefaultDefault)`, portDefRes)
	assertInCode(t, "func (m PrivatePortWithDefault) Default() PrivatePortWithDefault {", portDefRes)

	xDefRes := render("XWithDefault")
	assertInCode(t, `json.Unmarshal([]byte(`+"`1e+100`"+`), &xWithDefaultDefault)`, xDefRes)
	assertInCode(t, "func (m XWithDefault) Default() XWithDefault {", xDefRes)

	boolDefRes := render("BoolWithDefault")
	assertInCode(t, `json.Unmarshal([]byte(`+"`false`"+`), &boolWithDefaultDefault)`, boolDefRes)
	assertInCode(t, "func (m BoolWithDefault) Default() BoolWithDefault {", boolDefRes)

	zeroDefRes := render("IntZeroDefault")
	assertInCode(t, `json.Unmarshal([]byte(`+"`0`"+`), &intZeroDefaultDefault)`, zeroDefRes)
	// integers are written in full: json.Marshal would write -2^63 as -9223372036854776000, which overflows int64
	assertInCode(t, "= -9223372036854775808", zeroDefRes)
	// the values slice is built from the constants, with no JSON decoding
	assertRegexpInCode(t, `var intZeroDefaultEnum = \[\]IntZeroDefault\{\s+IntZeroDefault\w+,\s+IntZeroDefault\w+,\s+IntZeroDefault\w+,\s+\}`, zeroDefRes)
	assertNotInCode(t, "&intZeroDefaultEnum", zeroDefRes)
	assertInCode(t, "func (m IntZeroDefault) Default() IntZeroDefault {", zeroDefRes)
}

// TestPlanEnums checks the names that planEnums sets at each declaration site of schemavalidator.gotmpl.
func TestPlanEnums(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/todolist.enums.yml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	build := func(t *testing.T, name string) *GenDefinition {
		t.Helper()
		genModel, err := makeGenDefinition(name, "models", definitions[name], specDoc, opts(t))
		require.NoError(t, err)

		return genModel
	}
	property := func(t *testing.T, schema *GenSchema, name string) *GenSchema {
		t.Helper()
		for i := range schema.Properties {
			if schema.Properties[i].Name == name {
				return &schema.Properties[i]
			}
		}
		require.Failf(t, "property not found", "%q", name)

		return nil
	}
	assertNames := func(t *testing.T, enum *GenEnum, sliceVar, validateFunc, valuesFunc string) {
		t.Helper()
		require.NotNil(t, enum)
		assert.EqualT(t, sliceVar, enum.SliceVar)
		assert.EqualT(t, validateFunc, enum.ValidateFunc)
		assert.EqualT(t, valuesFunc, enum.ValuesFunc)
	}

	t.Run("definition, with constants", func(t *testing.T) {
		top := build(t, "StringThing").GenSchema
		assertNames(t, top.GenEnum, "stringThingEnum", "validateStringThingEnum", "StringThingEnumValues")
		assert.EqualT(t, "StringThing", top.GenEnum.ConstType)
		assert.True(t, top.GenEnum.IsScalar)
		require.Len(t, top.GenEnum.Consts, 3)
		assert.EqualT(t, "StringThingBird", top.GenEnum.Consts[0].Name)
		assert.EqualT(t, `"bird"`, top.GenEnum.Consts[0].Literal)
		assert.EqualT(t, "m StringThing", top.GenEnum.Receiver) // a primitive type: value receiver
		assert.Equal(t, []any{"bird", "fish", "mammal"}, top.GenEnum.Values)
	})

	t.Run("definition additionalProperties", func(t *testing.T) {
		top := build(t, "MapThing").GenSchema
		assertNames(t, top.GenEnum, "mapThingEnum", "validateMapThingEnum", "MapThingEnumValues")
		assert.False(t, top.GenEnum.IsScalar)
		assertNames(t, top.AdditionalProperties.GenEnum, "mapThingValueEnum", "validateMapThingValueEnum", "MapThingValueEnumValues")
		assert.Empty(t, top.AdditionalProperties.GenEnum.Consts)
	})

	t.Run("properties", func(t *testing.T) {
		top := build(t, "ObjectThing").GenSchema

		flower := property(t, &top, "flower")
		assertNames(t, flower.GenEnum, "objectThingTypeFlowerPropEnum", "validateFlowerEnum", "ObjectThingFlowerEnumValues")
		require.Len(t, flower.GenEnum.Consts, 3)
		assert.EqualT(t, "ObjectThingFlowerOne", flower.GenEnum.Consts[0].Name)
		assert.EqualT(t, "1", flower.GenEnum.Consts[0].Literal)
		assert.EqualT(t, "int32", flower.GenEnum.ConstType)
		assert.EqualT(t, "m *ObjectThing", flower.GenEnum.Receiver)
		assert.Same(t, flower, flower.GenEnum.ValueSchema)

		cats := property(t, &top, "cats")
		assertNames(t, cats.ItemsGenEnum, "objectThingCatsItemsEnum", "validateCatsItemsEnum", "ObjectThingCatsItemsEnumValues")
		require.NotEmpty(t, cats.ItemsGenEnum.Consts)
		assert.EqualT(t, "ObjectThingCatsItemsFour", cats.ItemsGenEnum.Consts[0].Name)
		assert.Same(t, cats.ItemsGenEnum, cats.Items.GenEnum) // the items validator calls the same method
		assert.Same(t, cats.ItemsEnumSchema, cats.ItemsGenEnum.ValueSchema)

		lions := property(t, &top, "lions")
		assertNames(t, lions.AdditionalItems.GenEnum, "objectThingTypeLionsPropEnum", "validateLionsEnum",
			"ObjectThingLionsAdditionalItemsEnumValues")

		wolves := property(t, &top, "wolves")
		assertNames(t, wolves.GenEnum, "objectThingTypeWolvesPropEnum", "validateWolvesEnum", "ObjectThingWolvesEnumValues")
		assertNames(t, wolves.AdditionalProperties.GenEnum, "objectThingWolvesValueEnum", "validateWolvesValueEnum",
			"ObjectThingWolvesValueEnumValues")
	})
}

func TestEnumVarNames(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/enum-varnames.yml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	constNames := func(enum *GenEnum) []string {
		names := make([]string, 0, len(enum.Consts))
		for _, c := range enum.Consts {
			names = append(names, c.Name)
		}

		return names
	}
	build := func(t *testing.T, name string) (*GenDefinition, *diagnosticsCollector) {
		t.Helper()
		modelOpts := opts(t)
		collector := collectDiagnostics(modelOpts)
		genModel, err := makeGenDefinition(name, "models", definitions[name], specDoc, modelOpts)
		require.NoError(t, err)
		require.NotNil(t, genModel.GenEnum)

		return genModel, collector
	}

	t.Run("should use the listed names in full, mangled once", func(t *testing.T) {
		t.Parallel()

		color, _ := build(t, "Color")
		assert.Equal(t, []string{"ColorRed", "ColorGreen", "LovelyBlue"}, constNames(color.GenEnum))
		assert.EqualT(t, `"light-blue"`, color.GenEnum.Consts[2].Literal)
	})

	t.Run("should read x-enum-varnames", func(t *testing.T) {
		t.Parallel()

		size, _ := build(t, "Size")
		assert.Equal(t, []string{"Small", "Medium", "Large"}, constNames(size.GenEnum))
	})

	t.Run("should prefer x-go-enum-varnames", func(t *testing.T) {
		t.Parallel()

		shape, _ := build(t, "Shape")
		assert.Equal(t, []string{"ShapeCircle", "ShapeSquare"}, constNames(shape.GenEnum))
	})

	t.Run("should give no constant to a value without a name", func(t *testing.T) {
		t.Parallel()

		weight, collector := build(t, "Weight")
		assert.Equal(t, []string{"WeightLight", "WeightMedium"}, constNames(weight.GenEnum))
		assert.Len(t, weight.GenEnum.Values, 3) // validation still checks every value
		assert.StringContainsT(t, collector.String(),
			"/definitions/Weight: warning: x-go-enum-varnames of Weight lists 2 names for 3 values")
	})

	t.Run("should name the constants of properties, items and additionalProperties", func(t *testing.T) {
		t.Parallel()

		modelOpts := opts(t)
		garment, err := makeGenDefinition("Garment", "models", definitions["Garment"], specDoc, modelOpts)
		require.NoError(t, err)

		byName := make(map[string]*GenSchema)
		for i := range garment.Properties {
			byName[garment.Properties[i].Name] = &garment.Properties[i]
		}
		require.NotNil(t, byName["fabric"].GenEnum)
		assert.Equal(t, []string{"Wool", "Cotton"}, constNames(byName["fabric"].GenEnum))
		require.NotNil(t, byName["tags"].ItemsGenEnum)
		assert.Equal(t, []string{"TagNew", "TagSale"}, constNames(byName["tags"].ItemsGenEnum))
		require.NotNil(t, byName["notes"].AdditionalProperties)
		require.NotNil(t, byName["notes"].AdditionalProperties.GenEnum)
		assert.Equal(t, []string{"NoteOK", "NoteKO"}, constNames(byName["notes"].AdditionalProperties.GenEnum))
	})

	t.Run("should build", func(t *testing.T) {
		t.Parallel()

		target := t.TempDir()
		gentest.GoModInit(target)(t)
		genOpts := NewGenOpts(ForServer(), WithSpec("../testdata/codegen/enum-varnames.yml"), WithTarget(target))
		require.NoError(t, GenerateModels(nil, genOpts))
		gentest.GoModTidy(target)(t)
		gentest.GoExecInDir(target, "build", "./...")(t)
	})
}

func TestEnumNameConflicts(t *testing.T) {
	t.Parallel()

	const fixture = "../testdata/codegen/enum-name-conflict.yml"
	target := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		gentest.GoModInit(dir)(t)

		return dir
	}

	t.Run("should warn about package-level names that two declarations share", func(t *testing.T) {
		t.Parallel()

		var got []Diagnostic
		genOpts := NewGenOpts(ForServer(), WithSpec(fixture), WithTarget(target(t)),
			WithDiagnostics(func(d Diagnostic) { got = append(got, d) }))
		require.NoError(t, GenerateModels(nil, genOpts))

		var conflicts []string
		for _, d := range got {
			if d.Code == CodeNameConflict {
				conflicts = append(conflicts, d.String())
			}
		}
		require.Len(t, conflicts, 3)
		assert.StringContainsT(t, conflicts[0], "enum constant of Mood and type of Pet are both named Pet in package models")
		assert.StringContainsT(t, conflicts[1],
			"/definitions/PetStatus: warning: enum constant of Pet.status and enum constant of PetStatus are both named PetStatusAvailable")
		assert.StringContainsT(t, conflicts[2],
			"enum values function of Pet.status and enum values function of PetStatus are both named PetStatusEnumValues")
	})

	t.Run("should fail with StopOnNameConflict", func(t *testing.T) {
		t.Parallel()

		genOpts := NewGenOpts(ForServer(), WithSpec(fixture), WithTarget(target(t)))
		genOpts.StopOnNameConflict = true
		err := GenerateModels(nil, genOpts)
		require.Error(t, err)
		assert.TrueT(t, errors.Is(err, ErrNameConflict), "got: %v", err)
	})
}

func TestEnumDescriptions(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/enum-varnames.yml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	descriptions := func(t *testing.T, name string) []string {
		t.Helper()
		genModel, err := makeGenDefinition(name, "models", definitions[name], specDoc, opts(t))
		require.NoError(t, err)
		require.NotNil(t, genModel.GenEnum)

		got := make([]string, 0, len(genModel.GenEnum.Consts))
		for _, c := range genModel.GenEnum.Consts {
			got = append(got, c.Description)
		}

		return got
	}

	t.Run("should read x-go-enum-desc as codescan writes it", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, []string{"the pet is for sale", "", "the pet has a new home"}, descriptions(t, "Status"))
	})

	t.Run("should read x-enum-descriptions", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, []string{"the lowest level", "a high level.\ngo:embed is not a directive here", "*/ still a comment"},
			descriptions(t, "Level"))
	})

	t.Run("should read x-go-enum-desc as a list by position", func(t *testing.T) {
		t.Parallel()

		modelOpts := opts(t)
		collector := collectDiagnostics(modelOpts)
		genModel, err := makeGenDefinition("Drink", "models", definitions["Drink"], specDoc, modelOpts)
		require.NoError(t, err)
		require.NotNil(t, genModel.GenEnum)
		require.Len(t, genModel.GenEnum.Consts, 3)
		assert.EqualT(t, "Refreshing", genModel.GenEnum.Consts[0].Description)
		assert.EqualT(t, "Energizing", genModel.GenEnum.Consts[1].Description)
		assert.Empty(t, genModel.GenEnum.Consts[2].Description)
		assert.StringContainsT(t, collector.String(), "x-go-enum-desc of Drink lists 2 descriptions for 3 values")
	})

	t.Run("should match x-go-enum-desc lines by value, in any order", func(t *testing.T) {
		t.Parallel()

		modelOpts := opts(t)
		collector := collectDiagnostics(modelOpts)
		genModel, err := makeGenDefinition("Letter", "models", definitions["Letter"], specDoc, modelOpts)
		require.NoError(t, err)
		require.NotNil(t, genModel.GenEnum)
		require.Len(t, genModel.GenEnum.Consts, 3)
		assert.EqualT(t, "first", genModel.GenEnum.Consts[0].Description)
		assert.EqualT(t, "second", genModel.GenEnum.Consts[1].Description) // "a" is a prefix of "a b": the longest value wins
		assert.Empty(t, genModel.GenEnum.Consts[2].Description)
		assert.StringContainsT(t, collector.String(), `x-go-enum-desc of Letter: line 2 does not start with a value of the enum: skipped`)
	})
}

func TestEnumConstTypes(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/enum-const-types.yml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	type wantConst struct{ name, literal string }
	consts := func(enum *GenEnum) []wantConst {
		if enum == nil {
			return nil
		}
		got := make([]wantConst, 0, len(enum.Consts))
		for _, c := range enum.Consts {
			got = append(got, wantConst{c.Name, c.Literal})
		}

		return got
	}
	build := func(t *testing.T, name string) *GenDefinition {
		t.Helper()
		genModel, err := makeGenDefinition(name, "models", definitions[name], specDoc, opts(t))
		require.NoError(t, err)

		return genModel
	}

	t.Run("should write numbers as JSON text", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, []wantConst{
			{"CodeZero", "0"},
			{"CodeOne", "1"},
			{"CodeDash1", "-1"},
			{"CodeFourHundredAndFour", "404"},
			{"CodeOneMillion", "1000000"},
		}, consts(build(t, "Code").GenEnum))
		assert.Equal(t, []wantConst{
			{"RatioZeroDot5", "0.5"}, {"RatioTwoDot5", "2.5"}, {"RatioOneEDash7", "1e-7"}, {"RatioThree", "3"},
		}, consts(build(t, "Ratio").GenEnum))
	})

	t.Run("should declare boolean and string-backed format constants", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, []wantConst{{"FlagTrue", "true"}}, consts(build(t, "Flag").GenEnum))
		assert.Equal(t, []wantConst{{"IdentFirst", `"a3bb189e-8bf9-3888-9912-ace4e6543002"`}},
			consts(build(t, "Ident").GenEnum))
	})

	t.Run("should keep a value listed twice once", func(t *testing.T) {
		t.Parallel()

		twice := build(t, "Twice").GenEnum
		require.NotNil(t, twice)
		assert.Equal(t, []any{"x", "y"}, twice.Values)
		assert.Equal(t, []wantConst{{"TwiceX", `"x"`}, {"TwiceY", `"y"`}}, consts(twice))
		assert.Equal(t, []string{"TwiceX", "TwiceY"}, twice.Cases)
	})

	t.Run("should switch on the lower-case value of a case-insensitive string enum", func(t *testing.T) {
		t.Parallel()

		fruit := build(t, "Fruit").GenEnum
		require.NotNil(t, fruit)
		assert.True(t, fruit.IsCI)
		assert.Equal(t, "strings.ToLower(string(value))", fruit.SwitchExpr)
		assert.Equal(t, []string{`"apple"`, `"banana"`, `"cherry"`}, fruit.Cases)

		rank := build(t, "Rank").GenEnum
		require.NotNil(t, rank)
		assert.False(t, rank.IsCI, "x-go-enum-ci applies to strings only")
		assert.Equal(t, "value", rank.SwitchExpr)
	})

	t.Run("should declare no constant for a type that cannot hold one", func(t *testing.T) {
		t.Parallel()

		for _, name := range []string{"When", "Lapse", "External"} {
			assert.Empty(t, consts(build(t, name).GenEnum), name)
		}

		holder := build(t, "Holder")
		for i := range holder.Properties {
			prop := &holder.Properties[i]
			switch prop.Name {
			case "when", "day", "lapse":
				assert.Empty(t, consts(prop.GenEnum), prop.Name)
			case "codes":
				assert.Equal(t, []wantConst{{"HolderCodesItemsSeven", "7"}, {"HolderCodesItemsEight", "8"}}, consts(prop.ItemsGenEnum))
			default:
				assert.NotEmpty(t, consts(prop.GenEnum), prop.Name)
			}
		}
	})

	t.Run("should plan no enum where no validator is rendered", func(t *testing.T) {
		t.Parallel()

		animal := build(t, "Animal")
		require.Len(t, animal.Properties, 1)
		assert.Nil(t, animal.Properties[0].GenEnum) // a discriminated base type

		noValidator := opts(t)
		noValidator.IncludeValidator = false
		code, err := makeGenDefinition("Code", "models", definitions["Code"], specDoc, noValidator)
		require.NoError(t, err)
		assert.Nil(t, code.GenEnum)
	})

	t.Run("should build", func(t *testing.T) {
		t.Parallel()

		target := t.TempDir()
		gentest.GoModInit(target)(t)
		genOpts := NewGenOpts(ForServer(), WithSpec("../testdata/codegen/enum-const-types.yml"), WithTarget(target))
		require.NoError(t, GenerateModels(nil, genOpts))
		gentest.GoModTidy(target)(t)
		gentest.GoExecInDir(target, "vet", "./...")(t)
	})
}

func TestSwitchCases(t *testing.T) {
	t.Parallel()

	valueType := func(swaggerType, goType string) *resolvedType {
		s := &resolvedType{}
		s.SwaggerType = swaggerType
		s.GoType = goType

		return s
	}

	for _, tc := range []struct {
		name     string
		enum     GenEnum
		wantExpr string
		want     []string
	}{
		{
			name: "constants by name, other values by literal, duplicates once",
			enum: GenEnum{
				Values:    []any{"a", "b", "a", "c"},
				Consts:    []GenEnumConst{{Name: "BrandA", Literal: `"a"`}, {Name: "BrandC", Literal: `"c"`}},
				valueType: valueType(str, "string"),
			},
			wantExpr: "value",
			want:     []string{"BrandA", `"b"`, "BrandC"},
		},
		{
			name:     "numbers as JSON text",
			enum:     GenEnum{Values: []any{1.0, 1e6, 1.0}, valueType: valueType(integer, "int64")},
			wantExpr: "value",
			want:     []string{"1", "1000000"},
		},
		{
			name:     "booleans",
			enum:     GenEnum{Values: []any{true, false}, valueType: valueType(boolean, "bool")},
			wantExpr: "value",
			want:     []string{"true", "false"},
		},
		{
			name: "case-insensitive string, by lower-case literal",
			enum: GenEnum{
				Values:    []any{"A", "a", "Bé"},
				Consts:    []GenEnumConst{{Name: "BrandA", Literal: `"A"`}},
				IsCI:      true,
				ConstType: "string",
				valueType: valueType(str, "string"),
			},
			wantExpr: "strings.ToLower(value)",
			want:     []string{`"a"`, `"bé"`},
		},
		{
			name: "case-insensitive named type",
			enum: GenEnum{Values: []any{"A"}, IsCI: true, ConstType: "Brand", valueType: func() *resolvedType {
				s := valueType(str, "Brand")
				s.IsAliased = true
				s.AliasedType = "string"

				return s
			}()},
			wantExpr: "strings.ToLower(string(value))",
			want:     []string{`"a"`},
		},
		{
			name: "by pointer",
			enum: GenEnum{Values: []any{"a"}, ValuePointer: true, valueType: valueType(str, "string")},
		},
		{
			name: "null value",
			enum: GenEnum{Values: []any{"a", nil}, valueType: valueType(str, "string")},
		},
		{
			name: "date",
			enum: GenEnum{Values: []any{"2026-12-25"}, valueType: valueType(str, "strfmt.Date")},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			enum := tc.enum
			expr, cases := switchCases(&enum)
			assert.Equal(t, tc.wantExpr, expr)
			assert.Equal(t, tc.want, cases)
		})
	}
}

func TestNewEnum(t *testing.T) {
	t.Parallel()

	schema := func(swaggerType, goType string) *GenSchema {
		s := &GenSchema{}
		s.SwaggerType = swaggerType
		s.GoType = goType
		s.setFormat(describeStrfmt(t, goType))

		return s
	}

	t.Run("should keep a value listed twice once", func(t *testing.T) {
		t.Parallel()

		enum := newEnum([]any{"a", "b", "a", map[string]any{"x": 1.0}, map[string]any{"x": 1.0}}, schema(str, "string"), false)
		assert.Equal(t, []any{"a", "b", map[string]any{"x": 1.0}}, enum.Values)
	})

	t.Run("should make only string enums case-insensitive", func(t *testing.T) {
		t.Parallel()

		assert.True(t, newEnum([]any{"a"}, schema(str, "string"), true).IsCI)
		assert.True(t, newEnum([]any{"a"}, schema(str, "strfmt.Email"), true).IsCI)
		assert.False(t, newEnum([]any{1.0}, schema(integer, "int64"), true).IsCI)
		assert.False(t, newEnum([]any{"2026-12-25"}, schema(str, "strfmt.Date"), true).IsCI)
	})
}

func TestGoEnumDescLine(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		line  string
		value any
		want  string
		ok    bool
	}{
		{name: "string", line: "available StatusAvailable the pet is for sale", value: "available", want: "the pet is for sale", ok: true},
		{name: "string with a space", line: "in stock StatusInStock", value: "in stock", ok: true},
		{name: "integer as codescan writes it", line: "1000000 BigMillion a million", value: 1e6, want: "a million", ok: true},
		{name: "integer as %v of a float64", line: "1e+06 BigMillion a million", value: 1e6, want: "a million", ok: true},
		{name: "float as codescan writes it", line: "1e-07 RatioTiny tiny", value: 1e-7, want: "tiny", ok: true},
		{name: "float as JSON text", line: "1e-7 RatioTiny tiny", value: 1e-7, want: "tiny", ok: true},
		{name: "boolean", line: "true FlagOn on", value: true, want: "on", ok: true},
		{name: "a prefix of the value is not the value", line: "10 SizeTen ten", value: 1.0},
		{name: "another value", line: "b LetterB", value: "a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, got, ok := goEnumDescLine(tc.line, tc.value)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPlanParameterEnums(t *testing.T) {
	t.Parallel()

	b, err := opBuilder(t, "listPets", "../testdata/codegen/enum-parameters.yml")
	require.NoError(t, err)
	op, err := b.MakeOperation()
	require.NoError(t, err)

	param := func(t *testing.T, name string) GenParameter {
		t.Helper()
		for _, p := range op.Params {
			if p.Name == name {
				return p
			}
		}
		require.Failf(t, "missing parameter", "%s", name)

		return GenParameter{}
	}
	names := func(enum *GenEnum) []string {
		out := make([]string, 0, len(enum.Consts))
		for _, c := range enum.Consts {
			out = append(out, c.Name)
		}

		return out
	}

	t.Run("should name constants after the Params type and the field", func(t *testing.T) {
		t.Parallel()

		enum := param(t, "size").GenEnum
		require.NotNil(t, enum)
		assert.Equal(t, []string{"ListPetsParamsSizeOne", "ListPetsParamsSizeOneMillion"}, names(enum))
		assert.EqualT(t, "int64", enum.ConstType)
		assert.EqualT(t, "listPetsParamsSizeEnum", enum.SliceVar)
		assert.Equal(t, []string{"ListPetsParamsSizeOne", "ListPetsParamsSizeOneMillion"}, enum.Elements)
		assert.Equal(t, enum.Elements, enum.Cases)
		assert.EqualT(t, "o.Size", enum.SwitchOn("o.Size"))
	})

	t.Run("should switch on lower case for a case-insensitive enum", func(t *testing.T) {
		t.Parallel()

		enum := param(t, "kind").GenEnum
		require.NotNil(t, enum)
		assert.TrueT(t, enum.IsCI)
		assert.Equal(t, []string{`"cat"`, `"dog"`}, enum.Cases)
		assert.Equal(t, []string{"ListPetsParamsKindCat", "ListPetsParamsKindDog"}, enum.Elements)
		assert.EqualT(t, "strings.ToLower(o.Kind)", enum.SwitchOn("o.Kind"))
	})

	t.Run("should read names and descriptions from the spec", func(t *testing.T) {
		t.Parallel()

		enum := param(t, "X-Mode").GenEnum
		require.NotNil(t, enum)
		assert.Equal(t, []string{"ModeFast", "ModeSlow"}, names(enum))
		assert.EqualT(t, "Skips the cache", enum.Consts[0].Description)
	})

	t.Run("should plan each level of items", func(t *testing.T) {
		t.Parallel()

		tags := param(t, "tags")
		assert.Nil(t, tags.GenEnum)
		require.NotNil(t, tags.Child)
		assert.Nil(t, tags.Child.GenEnum)
		require.NotNil(t, tags.Child.Child)
		enum := tags.Child.Child.GenEnum
		require.NotNil(t, enum)
		assert.Equal(t, []string{"ListPetsParamsTagsItemsItemsRed", "ListPetsParamsTagsItemsItemsBlue"}, names(enum))
		assert.EqualT(t, "listPetsParamsTagsItemsItemsEnum", enum.SliceVar)
		assert.Len(t, tags.DeclaredEnums(), 1)
	})

	t.Run("should plan nothing when values cannot be constants", func(t *testing.T) {
		t.Parallel()

		assert.Nil(t, param(t, "since").GenEnum)
		assert.Nil(t, param(t, "pair").GenEnum)
	})

	t.Run("should render the server parameters", func(t *testing.T) {
		t.Parallel()

		buf := bytes.NewBuffer(nil)
		opts := opts(t)
		require.NoError(t, opts.templates.MustGet("serverParameter").Execute(buf, op))
		ff, err := opts.LanguageOpts.FormatContent("list_pets_parameters.go", buf.Bytes())
		require.NoErrorf(t, err, "format error: %v\n%s", err, buf.String())
		res := string(ff)

		assertInCode(t, `ListPetsParamsKindCat string = "Cat"`, res)
		assertInCode(t, "// Skips the cache\n\tModeFast string = \"fast\"", res)
		assertInCode(t, "var listPetsParamsSizeEnum = []int64{\n\tListPetsParamsSizeOne,\n\tListPetsParamsSizeOneMillion,\n}", res)
		assertInCode(t, "switch strings.ToLower(*o.Kind) {\n\tcase \"cat\", \"dog\":\n\tdefault:\n"+
			"\t\treturn errors.EnumFailT(\"kind\", \"query\", *o.Kind, listPetsParamsKindEnum)", res)
		assertInCode(t, "switch *o.Owner {", res)
		assertInCode(t, `return errors.EnumFailT("owner", "query", *o.Owner, listPetsParamsOwnerEnum)`, res)
		assertInCode(t, "switch tagsII {", res)
		// an optional date is a pointer: String is called on it, not on a dereferenced value
		assertInCode(t, `validate.EnumCase("since", "query", *o.Since, values, true)`, res)
		// the values function copies the slice of the validation errors
		assertInCode(t, "// ListPetsParamsSizeEnumValues returns the allowed values of the listPets parameter size.\n//\n"+
			"// The returned slice is a shallow copy.\nfunc ListPetsParamsSizeEnumValues() []int64 {\n"+
			"\treturn slices.Clone(listPetsParamsSizeEnum)\n}", res)
		assertInCode(t, "func ListPetsParamsTagsItemsItemsEnumValues() []string {", res)
		// no constants, no values function
		assertNotInCode(t, "ListPetsParamsSinceEnumValues", res)
		assertNotInCode(t, "ListPetsParamsPairEnumValues", res)
	})

	t.Run("should render the client constants", func(t *testing.T) {
		t.Parallel()

		buf := bytes.NewBuffer(nil)
		opts := testClientGenOpts(t)
		require.NoError(t, opts.templates.MustGet("clientParameter").Execute(buf, op))
		ff, err := opts.LanguageOpts.FormatContent("list_pets_parameters.go", buf.Bytes())
		require.NoErrorf(t, err, "format error: %v\n%s", err, buf.String())
		res := string(ff)

		assertInCode(t, `ListPetsParamsKindCat string = "Cat"`, res)
		assertInCode(t, `ListPetsParamsTagsItemsItemsRed string = "red"`, res)
		assertNotInCode(t, "listPetsParamsKindEnum", res)
		// without a slice variable, the values function builds a new slice
		assertInCode(t, "func ListPetsParamsKindEnumValues() []string {\n"+
			"\treturn []string{\n\t\tListPetsParamsKindCat,\n\t\tListPetsParamsKindDog,\n\t}\n}", res)
	})
}

func TestPlanHeaderEnums(t *testing.T) {
	t.Parallel()

	b, err := opBuilder(t, "listPets", "../testdata/codegen/enum-parameters.yml")
	require.NoError(t, err)
	op, err := b.MakeOperation()
	require.NoError(t, err)
	require.Len(t, op.Responses, 1)
	require.NotNil(t, op.DefaultResponse)

	header := func(t *testing.T, response GenResponse, name string) GenHeader {
		t.Helper()
		for _, h := range response.Headers {
			if h.Name == name {
				return h
			}
		}
		require.Failf(t, "missing header", "%s", name)

		return GenHeader{}
	}
	names := func(enum *GenEnum) []string {
		out := make([]string, 0, len(enum.Consts))
		for _, c := range enum.Consts {
			out = append(out, c.Name)
		}

		return out
	}
	ok := op.Responses[0]

	t.Run("should name constants after the response type and the header", func(t *testing.T) {
		t.Parallel()

		enum := header(t, ok, "X-Rate-Limit").GenEnum
		require.NotNil(t, enum)
		assert.Equal(t, []string{"ListPetsOKXRateLimitHigh", "ListPetsOKXRateLimitLow"}, names(enum))
		assert.EqualT(t, "string", enum.ConstType)
		assert.EqualT(t, "", enum.SliceVar, "response headers are not validated")
		assert.EqualT(t, "ListPetsOKXRateLimitEnumValues", enum.ValuesFunc)
		assert.EqualT(t, "/paths/~1pets/get/responses/200/headers/X-Rate-Limit", enum.location)

		enum = header(t, *op.DefaultResponse, "X-Error").GenEnum
		require.NotNil(t, enum)
		assert.Equal(t, []string{"ListPetsDefaultXErrorRetry", "ListPetsDefaultXErrorFatal"}, names(enum))
		assert.EqualT(t, "/paths/~1pets/get/responses/default/headers/X-Error", enum.location)
	})

	t.Run("should plan items and read names from the spec", func(t *testing.T) {
		t.Parallel()

		codes := header(t, ok, "X-Codes")
		assert.Nil(t, codes.GenEnum)
		require.NotNil(t, codes.Child)
		require.NotNil(t, codes.Child.GenEnum)
		assert.Equal(t, []string{"ListPetsOKXCodesItemsOne", "ListPetsOKXCodesItemsTwo"}, names(codes.Child.GenEnum))
		assert.EqualT(t, "int64", codes.Child.GenEnum.ConstType)

		level := header(t, ok, "X-Level").GenEnum
		require.NotNil(t, level)
		assert.Equal(t, []string{"LevelA", "LevelB"}, names(level))

		assert.Nil(t, header(t, ok, "X-Since").GenEnum)
		assert.Len(t, ok.DeclaredEnums(), 3)
	})

	render := func(t *testing.T, opts *GenOpts, template string) string {
		t.Helper()
		buf := bytes.NewBuffer(nil)
		require.NoError(t, opts.templates.MustGet(template).Execute(buf, op))
		ff, err := opts.LanguageOpts.FormatContent("list_pets_responses.go", buf.Bytes())
		require.NoErrorf(t, err, "format error: %v\n%s", err, buf.String())

		return string(ff)
	}

	t.Run("should render the server constants", func(t *testing.T) {
		t.Parallel()

		res := render(t, opts(t), "serverResponses")
		assertInCode(t, `ListPetsOKXRateLimitHigh string = "high"`, res)
		assertInCode(t, "ListPetsOKXCodesItemsOne int64 = 1", res)
		assertInCode(t, `ListPetsDefaultXErrorRetry string = "retry"`, res)
		assertNotInCode(t, "EnumFailT", res)
		assertInCode(t, "// ListPetsOKXCodesItemsEnumValues returns the allowed values of the listPetsOK header X-Codes.items.\n"+
			"func ListPetsOKXCodesItemsEnumValues() []int64 {\n"+
			"\treturn []int64{\n\t\tListPetsOKXCodesItemsOne,\n\t\tListPetsOKXCodesItemsTwo,\n\t}\n}", res)
		assertNotInCode(t, "ListPetsOKXSinceEnumValues", res)
	})

	t.Run("should render the client constants", func(t *testing.T) {
		t.Parallel()

		res := render(t, testClientGenOpts(t), "clientResponse")
		assertInCode(t, `ListPetsOKXRateLimitHigh string = "high"`, res)
		assertInCode(t, `LevelA string = "a"`, res)
		assertInCode(t, `ListPetsDefaultXErrorRetry string = "retry"`, res)
		assertInCode(t, "func ListPetsOKXLevelEnumValues() []string {\n\treturn []string{\n\t\tLevelA,\n\t\tLevelB,\n\t}\n}", res)
		assertInCode(t, "func ListPetsDefaultXErrorEnumValues() []string {", res)
	})
}

func TestEnumLiteral_Numbers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		swaggerType string
		goType      string
		value       any
		want        string // empty: no literal
	}{
		{name: "int64 at -2^63", swaggerType: integer, goType: "int64", value: -0x1p63, want: "-9223372036854775808"},
		{name: "int64 at 2^63", swaggerType: integer, goType: "int64", value: 0x1p63},
		{name: "int64 at 1e21", swaggerType: integer, goType: "int64", value: 1e21},
		{name: "int64 million", swaggerType: integer, goType: "int64", value: 1e6, want: "1000000"},
		{name: "int64 fraction", swaggerType: integer, goType: "int64", value: 1.5},
		{name: "int32 above range", swaggerType: integer, goType: "int32", value: 3e9},
		{name: "uint64 below 2^64", swaggerType: integer, goType: "uint64", value: 0x1p64 - 2048, want: "18446744073709549568"},
		{name: "uint64 at 2^64", swaggerType: integer, goType: "uint64", value: 0x1p64},
		{name: "uint64 negative", swaggerType: integer, goType: "uint64", value: -1.0},
		{name: "int64 json.Number", swaggerType: integer, goType: "int64", value: json.Number("-9223372036854775808"), want: "-9223372036854775808"},
		{name: "float above range", swaggerType: number, goType: "float32", value: 1e39},
		{name: "float rounded to 0", swaggerType: number, goType: "float32", value: 1e-46},
		{name: "float zero", swaggerType: number, goType: "float32", value: 0.0, want: "0"},
		{name: "double", swaggerType: number, goType: "float64", value: 1e308, want: "1e+308"},
		{name: "double tenth", swaggerType: number, goType: "float64", value: 0.1, want: "0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			literal, text, ok := enumLiteral(&resolvedType{SwaggerType: tc.swaggerType, GoType: tc.goType}, tc.value)
			if tc.want == "" {
				assert.FalseT(t, ok, "got literal %s", literal)

				return
			}
			require.TrueT(t, ok)
			assert.EqualT(t, tc.want, literal)
			assert.EqualT(t, tc.want, text)
		})
	}
}

func TestPlanParameterEnums_Numbers(t *testing.T) {
	t.Parallel()

	const fixture = "../testdata/codegen/enum-numbers.yml"
	o := opBuildGetOpts(t, fixture, true, true)
	o.ValidateSpec = false
	diagnostics := collectDiagnostics(o)
	b, err := opBuilderWithOpts("getNumbers", fixture, o)
	require.NoError(t, err)
	op, err := b.MakeOperation()
	require.NoError(t, err)

	param := func(t *testing.T, name string) *GenEnum {
		t.Helper()
		for _, p := range op.Params {
			if p.Name == name {
				return p.GenEnum
			}
		}
		require.Failf(t, "missing parameter", "%s", name)

		return nil
	}

	t.Run("should write -2^63 in full", func(t *testing.T) {
		t.Parallel()

		enum := param(t, "min")
		require.NotNil(t, enum)
		require.Len(t, enum.Consts, 1)
		assert.EqualT(t, "-9223372036854775808", enum.Consts[0].Literal)
		assert.Equal(t, []any{json.Number("-9223372036854775808")}, enum.Values)
		assert.NotEmpty(t, enum.Cases)
	})

	t.Run("should declare no constant for a value beyond the Go type", func(t *testing.T) {
		t.Parallel()

		enum := param(t, "max")
		require.NotNil(t, enum)
		require.Len(t, enum.Consts, 1)
		assert.EqualT(t, "1", enum.Consts[0].Literal)
		assert.Empty(t, enum.Cases, "validate.EnumCase checks the values")

		enum = param(t, "tiny")
		require.NotNil(t, enum)
		require.Len(t, enum.Consts, 1)
		assert.EqualT(t, "1.5", enum.Consts[0].Literal)
		assert.Empty(t, enum.Cases)
	})

	t.Run("should warn of an integer of 2^53 or more", func(t *testing.T) {
		t.Parallel()

		var warnings []string
		for line := range strings.SplitSeq(diagnostics.Since(0), "\n") {
			if strings.Contains(line, string(CodeInexactInteger)) {
				warnings = append(warnings, line)
			}
		}
		// -2^63 is exact, but -2^63+1 would read the same
		require.Len(t, warnings, 3)
		joined := strings.Join(warnings, "\n")
		assert.StringContainsT(t, joined, "enum value -9223372036854775808 of getNumbers parameter min is 2^53 or more")
		assert.StringContainsT(t, joined, "enum value 9223372036854775808 of getNumbers parameter max is 2^53 or more")
		assert.StringContainsT(t, joined,
			"/paths/~1numbers/get: warning: enum value 9007199254740992 of getNumbers parameter inexact is 2^53 or more")
	})

	t.Run("should render the server parameters", func(t *testing.T) {
		t.Parallel()

		buf := bytes.NewBuffer(nil)
		opts := opts(t)
		require.NoError(t, opts.templates.MustGet("serverParameter").Execute(buf, op))
		ff, err := opts.LanguageOpts.FormatContent("get_numbers_parameters.go", buf.Bytes())
		require.NoErrorf(t, err, "format error: %v\n%s", err, buf.String())
		res := string(ff)

		assertInCode(t, "GetNumbersParamsMinDash9223372036854775808 int64 = -9223372036854775808", res)
		assertInCode(t, `validate.EnumCase("max", "query", *o.Max,`, res)
		assertNotInCode(t, "9223372036854776000 int64", res)
	})
}

func TestIsNamedType(t *testing.T) {
	t.Parallel()

	for goType, want := range map[string]bool{
		"Pet":            true,
		"strfmt.UUID":    true,
		"models.Pet":     true,
		"string":         false,
		"int64":          false,
		"any":            false,
		"[]int64":        false,
		"map[string]any": false,
		"*Pet":           false,
		"":               false,
	} {
		assert.Equalf(t, want, isNamedType(goType), "isNamedType(%q)", goType)
	}
}

func TestEnumInvalidValues(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/codegen/enum-invalid-values.yml")
	require.NoError(t, err)
	definitions := specDoc.Spec().Definitions

	generate := func(t *testing.T, name string) (string, string) {
		t.Helper()

		modelOpts := opts(t)
		collector := collectDiagnostics(modelOpts)
		genModel, err := makeGenDefinition(name, "models", definitions[name], specDoc, modelOpts)
		require.NoError(t, err)

		buf := bytes.NewBuffer(nil)
		require.NoError(t, modelOpts.templates.MustGet("model").Execute(buf, genModel))
		ff, err := modelOpts.LanguageOpts.FormatContent(name+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return collector.String(), string(ff)
	}

	for _, tc := range []struct {
		name string
		want []string // the diagnostics, empty when the values match the schema
	}{
		{name: "Pair", want: []string{`enum value ["a","b"] at index 0 of "Pair" does not match the schema: Pair.enum.0.1 in body must be of type integer`}},
		{name: "Arr", want: []string{`enum value ["a"] at index 1 of "Arr" does not match the schema: Arr.enum.1.0 in body must be of type integer`}},
		{name: "Obj", want: []string{`enum value {"n":"a"} at index 0 of "Obj" does not match the schema: Obj.enum.0.n in body must be of type integer`}},
		{name: "BadDate", want: []string{`BadDate.enum.0.0 in body must be of type date-time: "not-a-date"`}},
		{name: "BadDefault", want: []string{`default "xx" of "BadDefault" does not match the schema: BadDefault.default in body must be of type date`}},
		{name: "Holder", want: []string{`enum value ["a"] at index 0 of "Holder.pair" does not match the schema: Holder.pair.enum.0.0 in body`}},
		{name: "ReqMissing", want: []string{`ReqMissing.enum.0.n in body is required`}},
		{name: "TooLong", want: []string{`TooLong.enum.0.0 in body should be at most 1 chars long`}},
		{name: "RefItems", want: []string{`enum value [{"n":2}] at index 1 of "RefItems" does not match the schema`}},
		{name: "Good"},
		{name: "GoodDate"},
		{name: "External"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			diagnostics, _ := generate(t, tc.name)
			if len(tc.want) == 0 {
				assert.NotContains(t, diagnostics, string(CodeInvalidValue))

				return
			}

			for _, want := range tc.want {
				assert.StringContainsT(t, diagnostics, want)
			}
			assert.StringContainsT(t, diagnostics, "The generated code might fail to initialize it")
			assert.StringContainsT(t, diagnostics, string(CodeInvalidValue))
		})
	}

	t.Run("should name the enum when its values do not decode", func(t *testing.T) {
		t.Parallel()

		_, code := generate(t, "Arr")
		assertInCode(t, `panic(fmt.Errorf("enum values of %s do not match the schema: %w", "Arr", err))`, code)
	})

	t.Run("should name the type when its default does not decode", func(t *testing.T) {
		t.Parallel()

		_, code := generate(t, "BadDefault")
		assertInCode(t, `panic(fmt.Errorf("default value of %s does not match the schema: %w", "BadDefault", err))`, code)
	})
}
