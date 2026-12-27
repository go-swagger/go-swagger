// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// TestInlinedMembers checks that allOf members with only annotations or validations are merged into the composed
// type, instead of emptying it.
func TestInlinedMembers(t *testing.T) {
	const payload = `{"a":"x"}`

	t.Run("a $ref with a description keeps the $ref", func(t *testing.T) {
		var described Described
		roundTrip(t, payload, &described, payload)
		if described.A != "x" {
			t.Fatalf("expected the embedded Named to hold a, got %+v", described)
		}
	})

	t.Run("a $ref with x-nullable keeps the $ref", func(t *testing.T) {
		var nullable Nullable
		roundTrip(t, payload, &nullable, payload)
	})

	t.Run("a $ref with an extension keeps the $ref", func(t *testing.T) {
		var extended Extended
		roundTrip(t, payload, &extended, payload)
	})

	t.Run("a $ref with required keeps the $ref", func(t *testing.T) {
		var required RequiredOnRef
		roundTrip(t, payload, &required, payload)
	})

	t.Run("required applies to the inline member that declares the property", func(t *testing.T) {
		var required RequiredOnInline
		if err := json.Unmarshal([]byte(`{}`), &required); err != nil {
			t.Fatal(err)
		}
		if err := required.Validate(strfmt.Default); err == nil {
			t.Fatal("expected b to be required")
		}
		roundTrip(t, `{"b":"y"}`, &required, `{"b":"y"}`)
		if err := required.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("a composition keeps its own properties", func(t *testing.T) {
		var own OwnProperties
		roundTrip(t, `{"a":"x","c":"z"}`, &own, `{"a":"x","c":"z"}`)
	})

	t.Run("an x-go-type member is embedded", func(t *testing.T) {
		var external External
		external.A = "x"
		external.Host = "example.com" // promoted from the embedded url.URL
	})

	t.Run("an allOf of inlined members is an object without properties", func(t *testing.T) {
		var inlined AllInlined = map[string]any{"any": true}
		_ = inlined
	})

	t.Run("a property keeps its pointer to the $ref", func(t *testing.T) {
		var holder Holder
		holder.Described = &Named{A: "x"}
	})
}

// TestInlinedMembersInHierarchy checks that an inlined member in front of the base type leaves the hierarchy intact.
func TestInlinedMembersInHierarchy(t *testing.T) {
	t.Run("subtype", func(t *testing.T) {
		pet, err := UnmarshalPet(bytes.NewBufferString(`{"kind":"Cat","meow":"m"}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		cat, ok := pet.(*Cat)
		if !ok {
			t.Fatalf("expected a *Cat, got %T", pet)
		}
		if cat.Meow != "m" {
			t.Fatalf("expected meow, got %+v", cat)
		}
		out, err := json.Marshal(cat)
		if err != nil {
			t.Fatal(err)
		}
		assertJSON(t, `{"kind":"Cat","meow":"m"}`, out)
	})

	t.Run("composed root", func(t *testing.T) {
		vehicle, err := UnmarshalVehicle(bytes.NewBufferString(`{"kind":"Car","a":"x","wheels":4}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		car, ok := vehicle.(*Car)
		if !ok {
			t.Fatalf("expected a *Car, got %T", vehicle)
		}
		if car.A() != "x" || car.Wheels != 4 {
			t.Fatalf("expected a and wheels, got %+v", car)
		}
	})
}

func roundTrip(t *testing.T, input string, value any, expected string) {
	t.Helper()

	if err := json.Unmarshal([]byte(input), value); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	assertJSON(t, expected, out)
}

func assertJSON(t *testing.T, expected string, actual []byte) {
	t.Helper()

	var want, got any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(actual, &got); err != nil {
		t.Fatal(err)
	}
	wantJSON, _ := json.Marshal(want)
	gotJSON, _ := json.Marshal(got)
	if !bytes.Equal(wantJSON, gotJSON) {
		t.Fatalf("expected %s, got %s", expected, actual)
	}
}
