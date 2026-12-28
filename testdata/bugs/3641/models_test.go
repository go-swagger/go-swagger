// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"
)

// TestPolymorphicTupleElement checks that a polymorphic tuple element decodes to its subtype and round-trips.
func TestPolymorphicTupleElement(t *testing.T) {
	t.Run("a tuple definition", func(t *testing.T) {
		const input = `["a",{"petType":"Dog","name":"Rex","bark":"woof"}]`

		var pair Pair
		if err := json.Unmarshal([]byte(input), &pair); err != nil {
			t.Fatal(err)
		}
		dog, ok := pair.P1.(*Dog)
		if !ok {
			t.Fatalf("expected a *Dog, got %T", pair.P1)
		}
		if dog.Bark != "woof" || dog.Name() != "Rex" {
			t.Fatalf("unexpected dog: %+v", dog)
		}
		if err := pair.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		assertSameJSON(t, input, pair)
	})

	t.Run("an inline tuple", func(t *testing.T) {
		const input = `{"pair":["b",{"petType":"Dog","bark":"w"}]}`

		var owner Owner
		if err := json.Unmarshal([]byte(input), &owner); err != nil {
			t.Fatal(err)
		}
		if _, ok := owner.Pair.P1.(*Dog); !ok {
			t.Fatalf("expected a *Dog, got %T", owner.Pair.P1)
		}
		if err := owner.Validate(strfmt.Default); err != nil {
			t.Fatal(err)
		}
		assertSameJSON(t, input, owner)
	})

	t.Run("a missing element", func(t *testing.T) {
		var pair Pair
		if err := json.Unmarshal([]byte(`["a"]`), &pair); err != nil {
			t.Fatal(err)
		}
		err := pair.Validate(strfmt.Default)
		if err == nil || !strings.Contains(err.Error(), "1 in body is required") {
			t.Fatalf("expected the missing element to fail, got %v", err)
		}
	})

	t.Run("an unknown discriminator value", func(t *testing.T) {
		var pair Pair
		err := json.Unmarshal([]byte(`["a",{"petType":"Cat"}]`), &pair)
		if err == nil || !strings.Contains(err.Error(), `invalid petType value: "Cat"`) {
			t.Fatalf("expected an unknown petType to fail, got %v", err)
		}
	})
}

func assertSameJSON(t *testing.T, expected string, value any) {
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
