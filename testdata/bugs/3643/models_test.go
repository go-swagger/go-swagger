// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// TestRenamedPolymorphicProperties checks that the properties of a polymorphic type renamed with x-go-name keep their
// JSON name, and that a value marshalled by the generated code reads back.
func TestRenamedPolymorphicProperties(t *testing.T) {
	t.Run("a subtype", func(t *testing.T) {
		const input = `{"petType":"Dog","name":"Rex","bark":"woof"}`

		value, err := UnmarshalPet(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		dog, ok := value.(*Dog)
		if !ok {
			t.Fatalf("expected a *Dog, got %T", value)
		}
		if dog.PetKind() != "Dog" || dog.PetName() == nil || *dog.PetName() != "Rex" || dog.DogBark != "woof" {
			t.Fatalf("unexpected dog: %+v", dog)
		}
		assertRoundTrip(t, input, dog)
	})

	t.Run("a subtype built in Go marshals its discriminator value", func(t *testing.T) {
		name := "Rex"
		dog := &Dog{DogBark: "woof"}
		dog.SetPetName(&name)

		assertRoundTrip(t, `{"petType":"Dog","name":"Rex","bark":"woof"}`, dog)
	})

	t.Run("a leaf of an intermediate type", func(t *testing.T) {
		const input = `{"petType":"Cat","name":"Tom","fur":"grey","lives":9}`

		value, err := UnmarshalPet(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := value.(*Cat); !ok {
			t.Fatalf("expected a *Cat, got %T", value)
		}
		assertRoundTrip(t, input, value)
	})

	t.Run("properties of a holder", func(t *testing.T) {
		const input = `{"pet":{"petType":"Dog","name":"Rex"},"pets":[{"petType":"Cat","name":"Tom","lives":1}]}`

		var holder Holder
		if err := json.Unmarshal([]byte(input), &holder); err != nil {
			t.Fatal(err)
		}
		assertRoundTrip(t, input, holder)
	})

	t.Run("anonymous objects in a polymorphic type", func(t *testing.T) {
		const input = `{"petType":"Dog","name":"Rex","owner":{"ownerName":"Ann"},"tags":[{"label":"good"}],"collar":{"size":3}}`

		value, err := UnmarshalPet(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		dog, ok := value.(*Dog)
		if !ok {
			t.Fatalf("expected a *Dog, got %T", value)
		}
		if dog.Owner() == nil || dog.Owner().OwnerName == nil || *dog.Owner().OwnerName != "Ann" ||
			len(dog.Tags()) != 1 || dog.Tags()[0].TagLabel != "good" || dog.Collar == nil || dog.Collar.CollarSize != 3 {
			t.Fatalf("unexpected dog: %+v", dog)
		}
		assertRoundTrip(t, input, dog)
	})

	t.Run("anonymous objects in a holder", func(t *testing.T) {
		const input = `{"slot":{"slotName":"a","pet":{"petType":"Dog","name":"Rex"}},` +
			`"entries":[{"rank":1,"pet":{"petType":"Cat","name":"Tom","lives":1}}]}`

		var holder Holder
		if err := json.Unmarshal([]byte(input), &holder); err != nil {
			t.Fatal(err)
		}
		if holder.Slot == nil || holder.Slot.SlotName != "a" || len(holder.Entries) != 1 || holder.Entries[0].EntryRank != 1 {
			t.Fatalf("unexpected holder: %+v", holder)
		}
		if _, ok := holder.Entries[0].Pet().(*Cat); !ok {
			t.Fatalf("expected a *Cat, got %T", holder.Entries[0].Pet())
		}
		assertRoundTrip(t, input, holder)
	})

	t.Run("a wrong discriminator value", func(t *testing.T) {
		var dog Dog
		err := json.Unmarshal([]byte(`{"petType":"Cat","name":"Rex"}`), &dog)
		if err == nil || !strings.Contains(err.Error(), `invalid petType value: "Cat"`) {
			t.Fatalf("expected an invalid petType error, got %v", err)
		}
	})

	t.Run("validation paths", func(t *testing.T) {
		value, err := UnmarshalPet(bytes.NewBufferString(`{"petType":"Dog","name":""}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		err = value.Validate(strfmt.Default)
		if err == nil || !strings.Contains(err.Error(), "name in body should be at least 1 chars long") {
			t.Fatalf("expected a validation error on name, got %v", err)
		}

		value, err = UnmarshalPet(bytes.NewBufferString(`{"petType":"Dog","name":"Rex","owner":{"ownerName":""}}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		err = value.Validate(strfmt.Default)
		if err == nil || !strings.Contains(err.Error(), "owner.ownerName in body should be at least 1 chars long") {
			t.Fatalf("expected a validation error on owner.ownerName, got %v", err)
		}
	})
}

// assertRoundTrip checks that value marshals to the same JSON as expected, and that the output reads back.
func assertRoundTrip(t *testing.T, expected string, value any) {
	t.Helper()

	actual, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(actual, &got); err != nil {
		t.Fatal(err)
	}
	wantJSON, _ := json.Marshal(want)
	gotJSON, _ := json.Marshal(got)
	if string(wantJSON) != string(gotJSON) {
		t.Fatalf("expected %s, got %s", expected, actual)
	}
}
