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
	"github.com/go-openapi/strfmt"
)

// TestIntermediateMap checks that every type of the hierarchy keeps the keys that no type declares in the map of
// the base type Animal, and validates them: a leaf of Animal, the intermediate type Mammal, and a leaf of Mammal.
func TestIntermediateMap(t *testing.T) {
	for _, input := range []string{
		`{"kind":"Animal","color":"red"}`,
		`{"kind":"Dog","bark":"w","color":"red"}`,
		`{"kind":"Mammal","legs":4,"color":"red"}`,
		`{"kind":"Cat","legs":4,"lives":9,"color":"red"}`,
	} {
		animal, err := UnmarshalAnimal(bytes.NewReader([]byte(input)), runtime.JSONConsumer())
		if err != nil {
			t.Fatalf("decode %s: %v", input, err)
		}
		if err := animal.Validate(strfmt.Default); err != nil {
			t.Fatalf("validate %s: %v", input, err)
		}
		output, err := json.Marshal(animal)
		if err != nil {
			t.Fatalf("encode %s: %v", input, err)
		}
		var want, got any
		if err := json.Unmarshal([]byte(input), &want); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(output, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(want, got) {
			t.Errorf("round trip: got %s, want %s", output, input)
		}
	}

	cat, err := UnmarshalAnimal(bytes.NewReader([]byte(`{"kind":"Cat","lives":9,"color":"red"}`)), runtime.JSONConsumer())
	if err != nil {
		t.Fatal(err)
	}
	if got := cat.(*Cat).Animal["color"]; got != "red" {
		t.Errorf("Cat.Animal: got %q, want red", got)
	}

	for _, input := range []string{
		`{"kind":"Dog","color":"crimson"}`,
		`{"kind":"Mammal","color":"crimson"}`,
		`{"kind":"Cat","color":"crimson"}`,
	} {
		animal, err := UnmarshalAnimal(bytes.NewReader([]byte(input)), runtime.JSONConsumer())
		if err != nil {
			t.Fatalf("decode %s: %v", input, err)
		}
		if err := animal.Validate(strfmt.Default); err == nil {
			t.Errorf("validate %s: expected an error, color is longer than 3", input)
		}
	}
}
