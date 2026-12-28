// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"testing"

	"github.com/go-openapi/strfmt"
)

// TestSingleRefAllOf checks that a child allOf with a single $ref renders as the type. An object property becomes a
// pointer to the type, as a plain $ref property.
func TestSingleRefAllOf(t *testing.T) {
	// the fields have the referenced types: this does not compile if they are structs
	var holder Holder
	holder.Enum = EnumOneDashTwo
	holder.Described = EnumTwoDashThree
	holder.Required = new(Enum)
	*holder.Required = EnumOneDashTwo
	holder.Nullable = new(Enum)
	*holder.Nullable = EnumOneDashTwo
	holder.NullableMember = new(Enum)
	*holder.NullableMember = EnumTwoDashThree
	holder.Bounded = Bounded(3)
	holder.List = List{"a"}
	holder.Dict = Dict{"a": 1}
	holder.Object = &Object{Name: "x"}
	holder.Items = []Enum{EnumOneDashTwo}
	holder.Values = map[string]Enum{"a": EnumOneDashTwo}
	value := EnumTwoDashThree
	holder.NullableValues = map[string]*Enum{"a": &value}

	const want = `{"bounded":3,"described":"two-three","dict":{"a":1},"enum":"one-two","items":["one-two"],` +
		`"list":["a"],"nullable":"one-two","nullableMember":"two-three","nullableValues":{"a":"two-three"},` +
		`"object":{"name":"x"},"required":"one-two","values":{"a":"one-two"}}`

	data, err := json.Marshal(holder)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Fatalf("marshal:\n got %s\nwant %s", data, want)
	}

	var back Holder
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if err := back.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}

	// the enum and the maximum of the referenced types are still validated
	for _, invalid := range []string{
		`{"required":"one-two","enum":"bad"}`,
		`{"required":"one-two","nullable":"bad"}`,
		`{"required":"one-two","bounded":11}`,
		`{"required":"one-two","items":["bad"]}`,
		`{"required":"one-two","values":{"a":"bad"}}`,
		`{"enum":"one-two"}`,
	} {
		var h Holder
		if err := json.Unmarshal([]byte(invalid), &h); err != nil {
			t.Fatal(err)
		}
		if err := h.Validate(strfmt.Default); err == nil {
			t.Errorf("want a validation error for %s", invalid)
		}
	}

	// a top-level definition keeps its struct and its JSON methods
	var alias Alias
	if err := json.Unmarshal([]byte(`"one-two"`), &alias); err != nil {
		t.Fatal(err)
	}
	if alias.Enum != EnumOneDashTwo {
		t.Fatalf("alias: got %q", alias.Enum)
	}
}
