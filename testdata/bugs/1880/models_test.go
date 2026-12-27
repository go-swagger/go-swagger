// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"testing"
)

// TestMapMembers checks that an allOf member with a map receives only the keys that the other members do not
// declare, and that each key is written once.
func TestMapMembers(t *testing.T) {
	t.Run("a named map member does not keep the properties of the other members", func(t *testing.T) {
		var whole WholeBody
		roundTrip(t, `{"name":"n","createdTime":"c","extra":1}`, &whole, `{"name":"n","createdTime":"c","extra":1}`)
		if _, ok := whole.MainBodyAdditionalProperties["createdTime"]; ok {
			t.Fatalf("expected createdTime in MainReadonly only, got %v", whole.MainBodyAdditionalProperties)
		}
	})

	t.Run("an inline map member is filled", func(t *testing.T) {
		var inline InlineMap
		roundTrip(t, `{"name":"n","createdTime":"c","extra":1}`, &inline, `{"name":"n","createdTime":"c","extra":1}`)
		if len(inline.AO1AdditionalProperties) != 1 {
			t.Fatalf("expected extra in the map, got %v", inline.AO1AdditionalProperties)
		}
	})

	t.Run("a named map of integers does not receive a string property", func(t *testing.T) {
		var typed NamedTyped
		roundTrip(t, `{"total":1,"label":"l","extra":2}`, &typed, `{"total":1,"label":"l","extra":2}`)
	})

	t.Run("an inline map of integers does not receive a string property", func(t *testing.T) {
		var typed InlineTyped
		roundTrip(t, `{"label":"l","extra":2}`, &typed, `{"label":"l","extra":2}`)
	})

	t.Run("the first of two named maps keeps the unknown keys", func(t *testing.T) {
		var two TwoMaps
		roundTrip(t, `{"total":1,"tag":"t","extra":2}`, &two, `{"total":1,"tag":"t","extra":2}`)
		if len(two.Bag.Bag) != 0 {
			t.Fatalf("expected an empty second map, got %v", two.Bag.Bag)
		}
	})

	t.Run("an inline map after a named map stays empty", func(t *testing.T) {
		var mixed NamedAndInline
		roundTrip(t, `{"total":1,"note":"n","extra":2}`, &mixed, `{"total":1,"note":"n","extra":2}`)
		if len(mixed.AO1AdditionalProperties) != 0 {
			t.Fatalf("expected an empty inline map, got %v", mixed.AO1AdditionalProperties)
		}
	})
}

// roundTrip decodes input into value, encodes it, and compares the output with expected. It fails on a duplicate key,
// which json.Unmarshal into a map would hide.
func roundTrip(t *testing.T, input string, value any, expected string) {
	t.Helper()

	if err := json.Unmarshal([]byte(input), value); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	dec := json.NewDecoder(bytes.NewReader(out))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		key := token.(string)
		if seen[key] {
			t.Fatalf("key %q written twice in %s", key, out)
		}
		seen[key] = true
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}

	var want, got any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	wantJSON, _ := json.Marshal(want)
	gotJSON, _ := json.Marshal(got)
	if !bytes.Equal(wantJSON, gotJSON) {
		t.Fatalf("expected %s, got %s", expected, out)
	}
}
