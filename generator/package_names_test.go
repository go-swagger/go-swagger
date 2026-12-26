// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestCheckModelNames(t *testing.T) {
	t.Parallel()

	// model returns a definition of type goName, with an enum on its property status.
	model := func(name, goName, constName string) *GenDefinition {
		def := &GenDefinition{}
		def.Name = name
		def.GoName = goName
		def.IsExported = true
		def.enums = []*GenEnum{{
			owner:      name + ".status",
			Consts:     []GenEnumConst{{Name: constName}},
			SliceVar:   "statusEnum" + name,
			ValuesFunc: goName + "StatusEnumValues",
		}}

		return def
	}
	check := func(t *testing.T, models ...*GenDefinition) []string {
		t.Helper()
		var got []string
		d := newDiagnostics(func(diag Diagnostic) { got = append(got, diag.Message) })
		require.NoError(t, checkModelNames(false, d, "models", models))

		return got
	}

	t.Run("should accept distinct names", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, check(t, model("pet", "Pet", "PetStatusA"), model("toy", "Toy", "ToyStatusA")))
	})

	t.Run("should report the types only, when two types clash", func(t *testing.T) {
		t.Parallel()

		got := check(t, model("Pet", "Pet", "PetStatusA"), model("pet", "Pet", "PetStatusA"))
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0], "type of Pet and type of pet are both named Pet in package models")
	})

	t.Run("should report a member clash between distinct types", func(t *testing.T) {
		t.Parallel()

		got := check(t, model("pet", "Pet", "Shared"), model("toy", "Toy", "Shared"))
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0], "enum constant of pet.status and enum constant of toy.status are both named Shared")
		assert.StringContainsT(t, got[0], "Set x-go-enum-varnames")
	})

	t.Run("should report a clash with the validation function of an interface type", func(t *testing.T) {
		t.Parallel()

		anything := &GenDefinition{}
		anything.Name, anything.GoName, anything.IsExported = "anything", "Anything", true
		anything.enums = []*GenEnum{{owner: "anything", SliceVar: "anythingEnum", ValidateFunc: "ValidateAnything"}}
		other := &GenDefinition{}
		other.Name, other.GoName, other.IsExported = "validateAnything", "ValidateAnything", true

		got := check(t, anything, other)
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0], "enum validation function of anything")
		assert.StringContainsT(t, got[0], "both named ValidateAnything")
	})
}

func TestCheckOperationNames(t *testing.T) {
	t.Parallel()

	// operation returns the operation name at GET /path, with a 200 response and the extra schemas.
	operation := func(name, path string, extraSchemas ...GenSchema) GenOperation {
		return GenOperation{
			Name:         name,
			Path:         path,
			Method:       "GET",
			Responses:    GenStatusCodeResponses{{Name: name + "OK", Code: 200}},
			ExtraSchemas: extraSchemas,
		}
	}
	// extraSchema returns a schema of type goName, with an enum constant constName.
	extraSchema := func(name, goName, constName string) GenSchema {
		var schema GenSchema
		schema.Name = name
		schema.GoName = goName
		schema.IsExported = true
		schema.enums = []*GenEnum{{
			owner:      name + ".status",
			Consts:     []GenEnumConst{{Name: constName}},
			SliceVar:   "statusEnum" + goName,
			ValuesFunc: goName + "StatusEnumValues",
		}}

		return schema
	}
	check := func(t *testing.T, ops ...GenOperation) []Diagnostic {
		t.Helper()
		var got []Diagnostic
		d := newDiagnostics(func(diag Diagnostic) { got = append(got, diag) })
		require.NoError(t, checkOperationNames(false, d, opts(t).LanguageOpts.Mangler, "pets", ops))

		return got
	}

	t.Run("should accept distinct names", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, check(t,
			operation("getPet", "/pets/{id}", extraSchema("GetPetOKBody", "GetPetOKBody", "GetPetOKBodyStatusA")),
			operation("listPets", "/pets"),
		))
	})

	t.Run("should index an extra schema shared by two operations once", func(t *testing.T) {
		t.Parallel()

		shared := extraSchema("PetTag", "PetTag", "PetTagStatusA")
		assert.Empty(t, check(t, operation("getPet", "/pets/{id}", shared), operation("listPets", "/pets", shared)))
	})

	t.Run("should report a response type and an extra schema with the same name", func(t *testing.T) {
		t.Parallel()

		got := check(t,
			operation("getPet", "/pets/{id}"),
			operation("listPets", "/pets", extraSchema("getPetOK", "GetPetOK", "GetPetOKStatusA")),
		)
		require.Len(t, got, 1)
		assert.Equal(t, CodeNameConflict, got[0].Code)
		assert.StringContainsT(t, got[0].Message,
			"response type of getPet response 200 and type of getPetOK are both named GetPetOK in package pets")
		assert.StringContainsT(t, got[0].Message, "Change the operationId")
	})

	t.Run("should report a parameters type at the operation", func(t *testing.T) {
		t.Parallel()

		got := check(t,
			operation("listPets", "/pets", extraSchema("listPetsParams", "ListPetsParams", "ListPetsParamsStatusA")),
		)
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0].Message, "parameters type of listPets and type of listPetsParams")
	})

	t.Run("should report a parameter constant that an extra schema declares too", func(t *testing.T) {
		t.Parallel()

		op := operation("listPets", "/pets", extraSchema("ListPetsBody", "ListPetsBody", "ListPetsParamsKindCat"))
		op.Params = GenParameters{{Name: "kind", GenEnum: &GenEnum{
			owner:    "listPets parameter kind",
			location: "/paths/~1pets/get",
			Consts:   []GenEnumConst{{Name: "ListPetsParamsKindCat"}},
			SliceVar: "listPetsParamsKindEnum",
		}}}

		got := check(t, op)
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0].Message,
			"enum constant of listPets parameter kind and enum constant of ListPetsBody.status are both named ListPetsParamsKindCat")
		assert.EqualT(t, "/paths/~1pets/get", got[0].Location)
	})

	t.Run("should report a response header constant that a parameter declares too", func(t *testing.T) {
		t.Parallel()

		op := operation("listPets", "/pets")
		op.Params = GenParameters{{Name: "mode", GenEnum: &GenEnum{
			owner:    "listPets parameter mode",
			location: "/paths/~1pets/get",
			Consts:   []GenEnumConst{{Name: "ModeFast"}},
		}}}
		op.Responses[0].Headers = GenHeaders{{Name: "X-Mode", GenEnum: &GenEnum{
			owner:    "listPetsOK header X-Mode",
			location: "/paths/~1pets/get/responses/200/headers/X-Mode",
			Consts:   []GenEnumConst{{Name: "ModeFast"}},
		}}}

		got := check(t, op)
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0].Message,
			"enum constant of listPets parameter mode and enum constant of listPetsOK header X-Mode are both named ModeFast")
		assert.EqualT(t, "/paths/~1pets/get/responses/200/headers/X-Mode", got[0].Location)
	})

	t.Run("should report two parameter enum types with the same name", func(t *testing.T) {
		t.Parallel()

		color := func(op string) GenParameters {
			return GenParameters{{Name: "color", GenEnum: &GenEnum{
				owner:        op + " parameter color",
				location:     "/paths/~1" + op + "/get",
				ConstType:    "Color",
				DeclaredType: "string",
			}}}
		}
		getPet, listPets := operation("getPet", "/pets/{id}"), operation("listPets", "/pets")
		getPet.Params, listPets.Params = color("getPet"), color("listPets")

		got := check(t, getPet, listPets)
		require.Len(t, got, 1)
		assert.StringContainsT(t, got[0].Message,
			"enum type of getPet parameter color and enum type of listPets parameter color are both named Color")
		assert.StringContainsT(t, got[0].Message, "Set x-go-enum-type to choose the name of the type")
	})

	t.Run("should stop on a clash with --stop-on-name-conflict", func(t *testing.T) {
		t.Parallel()

		d := newDiagnostics(func(Diagnostic) {})
		err := checkOperationNames(true, d, opts(t).LanguageOpts.Mangler, "pets", []GenOperation{
			operation("getPet", "/pets/{id}"),
			operation("listPets", "/pets", extraSchema("getPetOK", "GetPetOK", "GetPetOKStatusA")),
		})
		require.ErrorIs(t, err, ErrNameConflict)
		assert.StringContainsT(t, err.Error(), "/paths/~1pets~1{id}/get/responses/200")
	})
}
