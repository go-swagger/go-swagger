// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/go-openapi/strfmt"
)

// roundTrip decodes input into value, encodes it back and checks that no key is lost.
func roundTrip(t *testing.T, input string, value any) {
	t.Helper()

	if err := json.Unmarshal([]byte(input), value); err != nil {
		t.Fatalf("decode %s: %v", input, err)
	}
	output, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	var want, got map[string]any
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

// TestAllOfMap checks that the map of a composed type keeps the keys that no member declares, and only those.
func TestAllOfMap(t *testing.T) {
	t.Run("Any", func(t *testing.T) {
		var value Any
		roundTrip(t, `{"b":"x","a":"y","n":1,"o":{"k":"v"}}`, &value)
		if value.B != "x" || value.A != "y" {
			t.Fatalf("members: got b=%q a=%q", value.B, value.A)
		}
		want := map[string]any{"n": float64(1), "o": map[string]any{"k": "v"}}
		if !reflect.DeepEqual(value.AnyAdditionalProperties, want) {
			t.Fatalf("map: got %v, want %v", value.AnyAdditionalProperties, want)
		}
	})

	t.Run("Short", func(t *testing.T) {
		var value Short
		roundTrip(t, `{"b":"x","p":"q","extra":"abc"}`, &value)
		if value.B != "x" || value.P != "q" {
			t.Fatalf("members: got b=%q p=%q", value.B, value.P)
		}
		if want := map[string]string{"extra": "abc"}; !reflect.DeepEqual(value.Short, want) {
			t.Fatalf("map: got %v, want %v", value.Short, want)
		}
		if err := value.Validate(strfmt.Default); err != nil {
			t.Fatalf("validate: %v", err)
		}

		var invalid Short
		if err := json.Unmarshal([]byte(`{"extra":"crimson"}`), &invalid); err != nil {
			t.Fatal(err)
		}
		if err := invalid.Validate(strfmt.Default); err == nil {
			t.Fatal("validate: want an error for a value longer than 3")
		}
	})

	t.Run("Both", func(t *testing.T) {
		var value Both
		roundTrip(t, `{"c":"x","a":"y","extra":"e"}`, &value)
		if value.C != "x" || value.A != "y" {
			t.Fatalf("members: got c=%q a=%q", value.C, value.A)
		}
		if want := map[string]string{"extra": "e"}; !reflect.DeepEqual(value.Both, want) {
			t.Fatalf("map: got %v, want %v", value.Both, want)
		}
		if len(value.Counts.Counts) != 0 {
			t.Fatalf("member map: got %v, want it empty", value.Counts.Counts)
		}
	})
}
