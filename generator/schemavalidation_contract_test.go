// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"encoding"
	"reflect"
	"strings"
	"testing"

	oaerrors "github.com/go-openapi/errors"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/codegen/gentesting"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

// TestSchemaValidationContract checks what the generated validations do, on the models of todolist.schemavalidation.yml.
//
// It generates the models once, vets and lints them, checks their doc comments, and builds them in a Go plugin.
// It then checks each model's contract: the documents it accepts, the ones it rejects and with which validation error,
// and its JSON round trip.
func TestSchemaValidationContract(t *testing.T) {
	tg := gentesting.NewTarget(t)

	opts := NewGenOpts(
		ForModel(),
		WithSpec("../testdata/codegen/todolist.schemavalidation.yml"),
		WithTarget(tg.Dir()),
		WithInitModule(tg.ModulePath()),
	)
	require.NoError(t, GenerateModels([]string{
		"RequiredProps", "NamedString", "StringValidations", "NamedNumber", "NumberValidations",
		"NamedArray", "ArrayValidations", "NamedMap", "MapValidations", "Pet", "Category", "Tag",
	}, opts))
	tg.Prepare(t)

	t.Parallel()

	tg.ShouldVet(t)
	tg.ShouldGoDoc(t, gentesting.WithGoDocRule(gentesting.StartsWithName))
	tg.ShouldLint(t)

	models, ok := tg.Build(t).Package(tg.ModulePath() + "/models")
	require.True(t, ok)

	t.Run("RequiredProps", func(t *testing.T) {
		m := gentest.Model(t, models, "RequiredProps")
		const valid = `{"id":1,"name":"n","createdAt":"2026-12-09T10:00:00Z","age":3,"score":1.5,"tags":[]}`
		m.Accepts(t, valid)
		for _, prop := range []string{"id", "name", "createdAt", "age", "score", "tags"} {
			m.Rejects(t, `{}`, gentest.ValidationError(oaerrors.RequiredFailCode).At(prop))
		}
		m.Marshals(t, valid, `{"id":1,"name":"n","createdAt":"2026-12-09T10:00:00.000Z","age":3,"score":1.5,"tags":[]}`)
		m.Rejects(t, `{"id":"one"}`, gentesting.AtDecode())
	})

	t.Run("NamedString", func(t *testing.T) {
		m := gentest.Model(t, models, "NamedString") // 2 to 50 chars, pattern [A-Za-z0-9][\w- ]+
		m.Accepts(t, `"ab"`)
		m.Accepts(t, `"-bad"`) // JSON schema patterns are not anchored
		m.Rejects(t, `"a"`, gentest.ValidationError(oaerrors.TooShortFailCode).At(""))
		m.Rejects(t, `"`+strings.Repeat("a", 51)+`"`, gentest.ValidationError(oaerrors.TooLongFailCode))
		m.Rejects(t, `"!!!"`, gentest.ValidationError(oaerrors.PatternFailCode))
		m.RoundTrips(t, `"ab"`)
	})

	t.Run("StringValidations", func(t *testing.T) {
		m := gentest.Model(t, models, "StringValidations")
		m.Accepts(t, `{}`)
		m.Accepts(t, `{"name":"ab"}`)
		m.Rejects(t, `{"name":"a"}`, gentest.ValidationError(oaerrors.TooShortFailCode).At("name"))
		m.Rejects(t, `{"name":"!!!"}`, gentest.ValidationError(oaerrors.PatternFailCode).At("name"))
		m.RoundTrips(t, `{"name":"ab"}`)
	})

	t.Run("NamedNumber", func(t *testing.T) {
		m := gentest.Model(t, models, "NamedNumber") // int32, exclusive minimum 0, maximum 500, multipleOf 1.5
		m.Accepts(t, `3`)
		m.Rejects(t, `0`, gentest.ValidationError(oaerrors.MinFailCode))
		m.Rejects(t, `2`, gentest.ValidationError(oaerrors.MultipleOfFailCode))
		m.Rejects(t, `600`, gentest.ValidationError(oaerrors.MaxFailCode))
		m.Rejects(t, `1.5`, gentesting.AtDecode())
	})

	t.Run("NumberValidations", func(t *testing.T) {
		m := gentest.Model(t, models, "NumberValidations")
		m.Accepts(t, `{"age":3}`)
		m.Accepts(t, `{"age":0}`) // Age is int32, not *int32: a zero optional value counts as absent, and skips validation
		m.Rejects(t, `{"age":-3}`, gentest.ValidationError(oaerrors.MinFailCode).At("age"))
		m.Rejects(t, `{"age":2}`, gentest.ValidationError(oaerrors.MultipleOfFailCode).At("age"))
	})

	t.Run("NamedArray", func(t *testing.T) {
		m := gentest.Model(t, models, "NamedArray") // 3 to 10 items of 3 to 10 chars
		m.Accepts(t, `["abc","def","ghi"]`)
		m.Rejects(t, `["abc","def"]`, gentest.ValidationError(oaerrors.MinItemsFailCode).At(""))
		m.Rejects(t, `["abc","de","ghi"]`, gentest.ValidationError(oaerrors.TooShortFailCode).At("1"))
		m.Rejects(t, `["a1","b2","c3","d4","e5","f6","g7","h8","i9","j10","k11"]`, gentest.ValidationError(oaerrors.MaxItemsFailCode))
	})

	t.Run("ArrayValidations", func(t *testing.T) {
		m := gentest.Model(t, models, "ArrayValidations")
		m.Accepts(t, `{"tags":["abc","def","ghi"]}`)
		m.Rejects(t, `{"tags":["abc","def"]}`, gentest.ValidationError(oaerrors.MinItemsFailCode).At("tags"))
		m.Rejects(t, `{"tags":["abc","de","ghi"]}`, gentest.ValidationError(oaerrors.TooShortFailCode).At("tags.1"))
	})

	t.Run("NamedMap", func(t *testing.T) {
		m := gentest.Model(t, models, "NamedMap") // 5 to 10 properties, values 3 to 6
		m.Accepts(t, `{"a":3,"b":4,"c":5,"d":6,"e":3}`)
		m.Rejects(t, `{"a":3,"b":4,"c":5,"d":6}`, gentest.ValidationError(oaerrors.TooFewPropertiesCode))
		m.Rejects(t, `{"a":3,"b":4,"c":5,"d":6,"e":7}`, gentest.ValidationError(oaerrors.MaxFailCode).At("e"))
	})

	t.Run("MapValidations", func(t *testing.T) {
		m := gentest.Model(t, models, "MapValidations")
		m.Accepts(t, `{"meta":{"a":3}}`)
		m.Rejects(t, `{"meta":{"a":2}}`, gentest.ValidationError(oaerrors.MinFailCode).At("meta.a"))
	})

	t.Run("Pet", func(t *testing.T) {
		m := gentest.Model(t, models, "Pet") // name and photoUrls required, status enum
		m.HasMethod(t, "Validate", "func(github.com/go-openapi/strfmt.Registry) error")
		m.Implements(t, reflect.TypeFor[encoding.BinaryMarshaler]())
		m.Implements(t, reflect.TypeFor[encoding.BinaryUnmarshaler]())

		gentesting.NewExports(models).ConstEnum(t, `^PetStatus[A-Z][a-z]+$`, "string", map[string]any{
			"PetStatusAvailable": "available",
			"PetStatusPending":   "pending",
			"PetStatusSold":      "sold",
		})

		const valid = `{"name":"doggie","photoUrls":[]}`
		m.Accepts(t, valid) // no status, no tags
		m.Accepts(t, `{"name":"doggie","photoUrls":[],"status":"pending","tags":[{"id":1}]}`)
		m.Rejects(t, `{"name":"doggie","photoUrls":[],"status":"lost"}`, gentest.ValidationError(oaerrors.EnumFailCode).At("status"))
		m.Rejects(t, `{}`, gentest.ValidationError(oaerrors.RequiredFailCode).At("name"))
		m.Rejects(t, `{}`, gentest.ValidationError(oaerrors.RequiredFailCode).At("photoUrls"))
		// Tags has no omitempty: an absent optional array encodes as null
		m.Marshals(t, valid, `{"name":"doggie","photoUrls":[],"tags":null}`)
	})
}
