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

func TestTuple(t *testing.T) {
	const input = `[{"X-A":["1"]},{"X-B":["2"]},["a","b"]]`

	var pair Pair
	if err := json.Unmarshal([]byte(input), &pair); err != nil {
		t.Fatal(err)
	}
	if err := pair.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}
	if pair.P0.Get("X-A") != "1" || pair.P1.Get("X-B") != "2" || pair.P2.Len() != 2 {
		t.Errorf("unexpected values: %+v", pair)
	}
	if buf, err := json.Marshal(pair); err != nil || string(buf) != input {
		t.Errorf("got %s, %v, want %s", buf, err, input)
	}
	if err := new(Pair).Validate(strfmt.Default); err == nil {
		t.Error("want an error on the missing elements")
	}
}

func TestArray(t *testing.T) {
	var holder Holder
	if err := json.Unmarshal([]byte(`{"names":["b","a"],"list":[["c"]],"index":{"x":["d"]}}`), &holder); err != nil {
		t.Fatal(err)
	}
	if err := holder.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}
	holder.Names.Sort()
	if (*holder.Names)[0] != "a" || holder.List[0][0] != "c" || holder.Index["x"][0] != "d" {
		t.Errorf("unexpected values: %+v", holder)
	}
	if err := new(Holder).Validate(strfmt.Default); err == nil {
		t.Error("want an error on names")
	}
}

func TestAllOf(t *testing.T) {
	stamped := Stamped{Size: 11}
	if err := stamped.Validate(strfmt.Default); err == nil {
		t.Error("want an error on size")
	}
	stamped.Size = 1
	if err := stamped.Validate(strfmt.Default); err != nil {
		t.Error(err)
	}
	if err := new(WithHeader).Validate(strfmt.Default); err != nil {
		t.Error(err)
	}
}

// strfmt.Email has no Validate method: its format is checked, as with a plain schema.
func TestFormat(t *testing.T) {
	type validatable interface{ Validate(strfmt.Registry) error }

	const good, bad = "a@example.com", "bad"
	build := func(v string) map[string]validatable {
		email := strfmt.Email(v)

		return map[string]validatable{
			"property":       &Contact{Email: email},
			"alias":          &Contact{EmailRef: email},
			"array":          &Contact{List: []EmailRef{email}},
			"map":            &Contact{Index: map[string]EmailRef{"a": email}},
			"tuple":          &EmailPair{P0: &email, P1: &email},
			"allOf":          &WithEmail{Email: email},
			"allOf, alias":   &WithEmailRef{EmailRef: email},
			"allOf, inline":  &WithInlineEmail{Email: email},
			"allOf, no type": &WithFormat{WithFormatAllOf0: WithFormatAllOf0(email)},
		}
	}

	for name, value := range build(good) {
		if err := value.Validate(strfmt.Default); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, value := range build(bad) {
		if err := value.Validate(strfmt.Default); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if err := new(WithDuration).Validate(strfmt.Default); err != nil {
		t.Error(err)
	}
}
