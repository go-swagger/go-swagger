// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestAllOfRefMember checks that each property composed of $ref members reads back what it writes: the
// UnmarshalJSON methods of the members run, also with encoding/json before Go 1.27.
func TestAllOfRefMember(t *testing.T) {
	for name, input := range map[string]string{
		"plain":    `{"plain":{"a":"x"}}`,
		"holder":   `{"holder":{"one":{"kind":"Dog","bark":"w"}}}`,
		"composed": `{"composed":{"a":"x","b":"y"}}`,
		"extra":    `{"extra":{"a":"x","n":1}}`,
		"dog":      `{"dog":{"kind":"Dog","bark":"w"}}`,
		"pair":     `{"pair":["x",1]}`,
		"two":      `{"two":{"a":"x","n":1}}`,
		"pet":      `{"pet":{"kind":"Dog","bark":"w"}}`,
		"nullable": `{"nullable":{"one":{"kind":"Dog","bark":"w"}}}`,
		"nested":   `{"nested":{"a":"x","n":1}}`,
		"mixed":    `{"mixed":{"a":"x","n":1,"c":"y"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var owner Owner
			if err := json.Unmarshal([]byte(input), &owner); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			out, err := json.Marshal(owner)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}

			var want, got map[string]any
			if err := json.Unmarshal([]byte(input), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(want[name], got[name]) {
				t.Fatalf("want %v, got %v", want[name], got[name])
			}
		})
	}

	t.Run("renames a hoisted type that has the name of a definition", func(t *testing.T) {
		field, ok := reflect.TypeOf(Owner{}).FieldByName("Two")
		if !ok {
			t.Fatal("no field Two")
		}
		if got := field.Type.Elem().Name(); got != "OwnerTwoAlt" {
			t.Fatalf("want OwnerTwoAlt, got %s", got)
		}
		if _, ok := reflect.TypeOf(OwnerTwo{}).FieldByName("Z"); !ok {
			t.Fatal("the definition OwnerTwo lost its property z")
		}
	})

	t.Run("decodes the subtype", func(t *testing.T) {
		var owner Owner
		if err := json.Unmarshal([]byte(`{"pet":{"kind":"Dog","bark":"w"}}`), &owner); err != nil {
			t.Fatal(err)
		}
		if dog, ok := owner.Pet().(*Dog); !ok || dog.Bark != "w" {
			t.Fatalf("want a *Dog that barks w, got %#v", owner.Pet())
		}
	})
}
