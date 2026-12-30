// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

type factory func([]byte) (any, error)

// TestBaseMemberMap checks that a base or intermediate type whose inline allOf member declares a typed
// additionalProperties keeps the properties and the extra keys of that member, validates the extra values, and writes
// them back once, in the type itself and in the types below it.
func TestBaseMemberMap(t *testing.T) {
	str := func(d []byte) (any, error) { return UnmarshalStr(bytes.NewReader(d), runtime.JSONConsumer()) }
	ref := func(d []byte) (any, error) { return UnmarshalRef(bytes.NewReader(d), runtime.JSONConsumer()) }
	anon := func(d []byte) (any, error) { return UnmarshalAnon(bytes.NewReader(d), runtime.JSONConsumer()) }
	top := func(d []byte) (any, error) { return UnmarshalTop(bytes.NewReader(d), runtime.JSONConsumer()) }
	mid := func(d []byte) (any, error) { return UnmarshalMid(bytes.NewReader(d), runtime.JSONConsumer()) }
	imp := func(d []byte) (any, error) { return UnmarshalImp(bytes.NewReader(d), runtime.JSONConsumer()) }
	bare := func(d []byte) (any, error) { return UnmarshalBare(bytes.NewReader(d), runtime.JSONConsumer()) }
	midBare := func(d []byte) (any, error) { return UnmarshalMidBare(bytes.NewReader(d), runtime.JSONConsumer()) }
	bareTrue := func(d []byte) (any, error) { return UnmarshalBareTrue(bytes.NewReader(d), runtime.JSONConsumer()) }
	midBareTrue := func(d []byte) (any, error) { return UnmarshalMidBareTrue(bytes.NewReader(d), runtime.JSONConsumer()) }

	for _, c := range []struct {
		input     string
		want      string
		factories map[string]factory
	}{
		{`{"kind":"Str","hash":"h","x":"abc"}`, "*models.str", map[string]factory{"Str": str}},
		{`{"kind":"StrLeaf","hash":"h","size":2,"x":"abc"}`, "*models.StrLeaf", map[string]factory{"Str": str}},
		{`{"kind":"Ref","hash":"h","x":{"x":1}}`, "*models.ref", map[string]factory{"Ref": ref}},
		{`{"kind":"RefLeaf","hash":"h","x":{"x":1}}`, "*models.RefLeaf", map[string]factory{"Ref": ref}},
		{`{"kind":"Anon","hash":"h","x":{"n":1}}`, "*models.anon", map[string]factory{"Anon": anon}},
		{`{"kind":"AnonLeaf","hash":"h","x":{"n":1}}`, "*models.AnonLeaf", map[string]factory{"Anon": anon}},
		{`{"kind":"Mid","tag":"t","x":1}`, "*models.mid", map[string]factory{"Top": top, "Mid": mid}},
		{`{"kind":"MidLeaf","tag":"t","label":"l","x":1}`, "*models.MidLeaf", map[string]factory{"Top": top, "Mid": mid}},
		{`{"kind":"Imp","note":"n","x":true}`, "*models.imp", map[string]factory{"Top": top, "Imp": imp}},
		{`{"kind":"ImpLeaf","note":"n","x":true}`, "*models.ImpLeaf", map[string]factory{"Top": top, "Imp": imp}},
		// no extra key: the map is optional
		{`{"kind":"Ref","hash":"h"}`, "*models.ref", map[string]factory{"Ref": ref}},
		{`{"kind":"RefLeaf","hash":"h"}`, "*models.RefLeaf", map[string]factory{"Ref": ref}},
		{`{"kind":"AnonLeaf","hash":"h"}`, "*models.AnonLeaf", map[string]factory{"Anon": anon}},
		{`{"kind":"MidLeaf","label":"l"}`, "*models.MidLeaf", map[string]factory{"Top": top, "Mid": mid}},
		// a member with a map and no property
		{`{"kind":"Bare","x":{"x":1}}`, "*models.bare", map[string]factory{"Bare": bare}},
		{`{"kind":"BareLeaf","x":{"x":1}}`, "*models.BareLeaf", map[string]factory{"Bare": bare}},
		{`{"kind":"BareLeaf"}`, "*models.BareLeaf", map[string]factory{"Bare": bare}},
		{`{"kind":"MidBare","x":{"x":1}}`, "*models.midBare", map[string]factory{"Top": top, "MidBare": midBare}},
		{`{"kind":"MidBareLeaf","x":{"x":1}}`, "*models.MidBareLeaf", map[string]factory{"Top": top, "MidBare": midBare}},
		{`{"kind":"MidBareLeaf"}`, "*models.MidBareLeaf", map[string]factory{"Top": top, "MidBare": midBare}},
		{`{"kind":"BareTrue","x":"e"}`, "*models.bareTrue", map[string]factory{"BareTrue": bareTrue}},
		{`{"kind":"BareTrueLeaf","x":"e"}`, "*models.BareTrueLeaf", map[string]factory{"BareTrue": bareTrue}},
		{`{"kind":"MidBareTrue","x":"e"}`, "*models.midBareTrue", map[string]factory{"Top": top, "MidBareTrue": midBareTrue}},
		{`{"kind":"MidBareTrueLeaf","x":"e"}`, "*models.MidBareTrueLeaf", map[string]factory{"Top": top, "MidBareTrue": midBareTrue}},
	} {
		for name, decode := range c.factories {
			t.Run(fmt.Sprintf("%s through %s", c.input, name), func(t *testing.T) {
				value, err := decode([]byte(c.input))
				if err != nil {
					t.Fatal(err)
				}
				if got := fmt.Sprintf("%T", value); got != c.want {
					t.Fatalf("decoded a %s, want a %s", got, c.want)
				}
				if err := value.(interface{ Validate(strfmt.Registry) error }).Validate(strfmt.Default); err != nil {
					t.Fatalf("validate: %v", err)
				}
				roundTrip(t, value, c.input)
			})
		}
	}

	// a value of the map that breaks its schema fails Validate, in the type and below it
	for _, c := range []struct {
		input  string
		decode factory
	}{
		{`{"kind":"Str","x":"abcd"}`, str},
		{`{"kind":"StrLeaf","x":"abcd"}`, str},
		{`{"kind":"Ref","x":{}}`, ref},
		{`{"kind":"RefLeaf","x":{}}`, ref},
		{`{"kind":"Anon","x":{}}`, anon},
		{`{"kind":"AnonLeaf","x":{}}`, anon},
		{`{"kind":"BareLeaf","x":{}}`, bare},
		{`{"kind":"MidBareLeaf","x":{}}`, midBare},
	} {
		t.Run("invalid "+c.input, func(t *testing.T) {
			value, err := c.decode([]byte(c.input))
			if err != nil {
				t.Fatal(err)
			}
			if err := value.(interface{ Validate(strfmt.Registry) error }).Validate(strfmt.Default); err == nil {
				t.Fatalf("validate %s: no error", c.input)
			}
		})
	}

	// a value of the wrong JSON type fails to decode
	for _, c := range []struct {
		input  string
		decode factory
	}{
		{`{"kind":"Str","x":1}`, str},
		{`{"kind":"Mid","x":"one"}`, mid},
		{`{"kind":"ImpLeaf","x":"yes"}`, top},
	} {
		t.Run("wrong type "+c.input, func(t *testing.T) {
			if _, err := c.decode([]byte(c.input)); err == nil {
				t.Fatalf("decode %s: no error", c.input)
			}
		})
	}
}

// TestBaseMemberMapHolder checks the polymorphic types held by a property and an array.
func TestBaseMemberMapHolder(t *testing.T) {
	input := `{"anon":{"kind":"AnonLeaf","x":{"n":1}},"ref":{"kind":"Ref","x":{"x":1}},` +
		`"str":{"kind":"StrLeaf","size":1,"x":"a"},"strs":[{"kind":"Str","y":"b"},{"kind":"StrLeaf","z":"c"}],` +
		`"top":{"kind":"MidLeaf","x":1}}`
	var holder Holder
	if err := json.Unmarshal([]byte(input), &holder); err != nil {
		t.Fatal(err)
	}
	if err := holder.Validate(strfmt.Default); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if got := fmt.Sprintf("%T", holder.Top()); got != "*models.MidLeaf" {
		t.Fatalf("top is a %s, want a *models.MidLeaf", got)
	}
	roundTrip(t, &holder, input)
}

func roundTrip(t *testing.T, value any, input string) {
	t.Helper()
	output, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(output), `"x"`); n != strings.Count(input, `"x"`) {
		t.Fatalf("got %s: the key x %d times, want %d", output, n, strings.Count(input, `"x"`))
	}
	var want, got map[string]any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip: got %s, want %s", output, input)
	}
}
