// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"testing"
)

// TestStrictAllOf checks that, with --strict-additional-properties, a composed type accepts the properties of all its
// members, and rejects the keys that no member declares.
func TestStrictAllOf(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		valid string
	}{
		{"explicit additionalProperties: false", &DerivedProperty{}, `{"name":"n","value":"v"}`},
		{"a $ref and an inline member", &Plain{}, `{"name":"n","value":"v"}`},
		{"own properties", &OwnProperties{}, `{"name":"n","own":"o","value":"v"}`},
		{"a nested allOf", &Nested{}, `{"name":"n","deep":"d"}`},
		{"a $ref to a composed type", &RefToComposite{}, `{"name":"n","value":"v","top":"t"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := json.Unmarshal([]byte(tc.valid), tc.value); err != nil {
				t.Fatalf("expected %s to decode: %v", tc.valid, err)
			}
			out, err := json.Marshal(tc.value)
			if err != nil {
				t.Fatal(err)
			}
			assertSameJSON(t, tc.valid, out)

			err = json.Unmarshal([]byte(`{"name":"n","bogus":1}`), tc.value)
			if err == nil || err.Error() != `json: unknown field "bogus"` {
				t.Fatalf("expected the unknown key to fail, got %v", err)
			}
		})
	}

	t.Run("a map member keeps the unknown keys", func(t *testing.T) {
		var withMap WithMap
		if err := json.Unmarshal([]byte(`{"name":"n","x":1}`), &withMap); err != nil {
			t.Fatal(err)
		}
		if withMap.AO1["x"] != 1 {
			t.Fatalf("expected x in the map, got %+v", withMap)
		}
	})

	t.Run("a member alone stays strict", func(t *testing.T) {
		var base Base
		if err := json.Unmarshal([]byte(`{"name":"n","value":"v"}`), &base); err == nil {
			t.Fatal("expected value to fail on Base")
		}
	})
}

func assertSameJSON(t *testing.T, expected string, actual []byte) {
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
	if string(wantJSON) != string(gotJSON) {
		t.Fatalf("expected %s, got %s", expected, actual)
	}
}
