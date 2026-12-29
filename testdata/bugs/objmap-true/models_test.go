// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/go-openapi/runtime"
)

// extras holds an extra key for each kind of JSON value: additionalProperties: true accepts all of them.
const extras = `"s":"x","n":1,"l":[1,"a"],"o":{"k":"v"},"z":null`

// TestObjectAsMapTrue checks that a value of additionalProperties: true may be any JSON value, also with
// --with-object-as-map, which renders an object without properties as a map.
func TestObjectAsMapTrue(t *testing.T) {
	t.Run("Thing", func(t *testing.T) {
		input := `{"a":"x","inner":{"b":"y",` + extras + `},` + extras + `}`
		var thing Thing
		if err := json.Unmarshal([]byte(input), &thing); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(thing.ThingAdditionalProperties) != 5 || len(thing.Inner.ThingInnerAdditionalProperties) != 5 {
			t.Fatalf("decode: got %v and %v", thing.ThingAdditionalProperties, thing.Inner.ThingInnerAdditionalProperties)
		}
		roundTrip(t, input, thing)
	})

	t.Run("Dog", func(t *testing.T) {
		input := `{"kind":"Dog","bark":"w",` + extras + `}`
		pet, err := UnmarshalPet(bytes.NewReader([]byte(input)), runtime.JSONConsumer())
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		dog, ok := pet.(*Dog)
		if !ok {
			t.Fatalf("got %T, want *Dog", pet)
		}
		if len(dog.PetAdditionalProperties) != 5 {
			t.Fatalf("decode: got %v", dog.PetAdditionalProperties)
		}
		roundTrip(t, input, dog)
	})
}

func roundTrip(t *testing.T, input string, value any) {
	t.Helper()

	output, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("round trip: got %s, want %s", output, input)
	}
}
