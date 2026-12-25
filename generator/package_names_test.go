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
}
