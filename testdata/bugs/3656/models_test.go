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

var (
	viaBase factory = func(d []byte) (any, error) { return UnmarshalBase(bytes.NewReader(d), runtime.JSONConsumer()) }
	viaSub  factory = func(d []byte) (any, error) { return UnmarshalSub(bytes.NewReader(d), runtime.JSONConsumer()) }
	viaMid  factory = func(d []byte) (any, error) { return UnmarshalMid(bytes.NewReader(d), runtime.JSONConsumer()) }
	viaDeep factory = func(d []byte) (any, error) { return UnmarshalDeep(bytes.NewReader(d), runtime.JSONConsumer()) }
)

// TestSwitchedDiscriminators checks that each type of a hierarchy whose intermediate types declare discriminators of
// their own decodes through every factory above it, validates, and writes every discriminator back with its value.
func TestSwitchedDiscriminators(t *testing.T) {
	for _, c := range []struct {
		input     string
		want      string
		factories map[string]factory
	}{
		{`{"kind":"Base","id":"i"}`, "*models.base", map[string]factory{"Base": viaBase}},
		{`{"kind":"Other","other":"o"}`, "*models.Other", map[string]factory{"Base": viaBase}},
		{`{"kind":"sub","name":"sub","extra":"e"}`, "*models.sub", map[string]factory{"Base": viaBase, "Sub": viaSub}},
		{`{"kind":"X","name":"X","x":"x"}`, "*models.X", map[string]factory{"Base": viaBase, "Sub": viaSub}},
		{`{"kind":"why","name":"why","y":"yy"}`, "*models.Why", map[string]factory{"Base": viaBase, "Sub": viaSub}},
		{`{"kind":"Mid","name":"Mid","mid":"m"}`, "*models.mid", map[string]factory{"Base": viaBase, "Sub": viaSub, "Mid": viaMid}},
		{`{"kind":"Bottom","name":"Bottom","mid":"m","bottom":1}`, "*models.Bottom", map[string]factory{"Base": viaBase, "Sub": viaSub, "Mid": viaMid}},
		{`{"kind":"deep.Class","name":"deep.Class","tag":"deep.Class","depth":2}`, "*models.deep", map[string]factory{"Base": viaBase, "Sub": viaSub, "Deep": viaDeep}},
		{`{"kind":"Leaf","name":"Leaf","tag":"Leaf","depth":3,"leaf":true}`, "*models.Leaf", map[string]factory{"Base": viaBase, "Sub": viaSub, "Deep": viaDeep}},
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
				assertRoundTrip(t, c.input, value)
			})
		}
	}
}

// TestSwitchedDiscriminatorsReject checks that a payload whose discriminators disagree, or that lacks the
// discriminator of its level, does not decode.
func TestSwitchedDiscriminatorsReject(t *testing.T) {
	for _, c := range []struct {
		input     string
		factories map[string]factory
	}{
		{`{"kind":"X","name":"why","y":"yy"}`, map[string]factory{"Base": viaBase}},
		{`{"kind":"X","name":"why","y":"yy"}`, map[string]factory{"Sub": viaSub}},
		{`{"kind":"sub"}`, map[string]factory{"Base": viaBase, "Sub": viaSub}},
		{`{"kind":"Leaf","name":"Leaf","tag":"deep.Class"}`, map[string]factory{"Base": viaBase, "Sub": viaSub}},
		{`{"kind":"Leaf","name":"Leaf"}`, map[string]factory{"Deep": viaDeep}},
	} {
		for name, decode := range c.factories {
			t.Run(fmt.Sprintf("%s through %s", c.input, name), func(t *testing.T) {
				value, err := decode([]byte(c.input))
				if err == nil {
					t.Fatalf("decoded a %T, want an error", value)
				}
			})
		}
	}
}

// TestSwitchedDiscriminatorsValidate checks that a leaf under a switched discriminator validates its own properties.
func TestSwitchedDiscriminatorsValidate(t *testing.T) {
	value, err := viaBase([]byte(`{"kind":"why","name":"why","y":"y"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := value.(interface{ Validate(strfmt.Registry) error }).Validate(strfmt.Default); err == nil {
		t.Fatal("y is shorter than 2: want a validation error")
	}
}

// TestSwitchedDiscriminatorsHolder checks the properties that hold values of each polymorphic type.
func TestSwitchedDiscriminatorsHolder(t *testing.T) {
	const input = `{
		"base": {"kind":"Leaf","name":"Leaf","tag":"Leaf","leaf":true},
		"sub": {"kind":"Bottom","name":"Bottom","bottom":1},
		"deep": {"kind":"deep.Class","name":"deep.Class","tag":"deep.Class"},
		"subs": [{"kind":"X","name":"X"}, {"kind":"why","name":"why","y":"yy"}],
		"byName": {"a": {"kind":"Mid","name":"Mid"}}
	}`

	var holder Holder
	if err := json.Unmarshal([]byte(input), &holder); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		value any
		want  string
	}{
		{holder.Base(), "*models.Leaf"},
		{holder.Sub(), "*models.Bottom"},
		{holder.Deep(), "*models.deep"},
		{holder.Subs()[0], "*models.X"},
		{holder.Subs()[1], "*models.Why"},
		{holder.ByName["a"], "*models.mid"},
	} {
		if got := fmt.Sprintf("%T", c.value); got != c.want {
			t.Errorf("decoded a %s, want a %s", got, c.want)
		}
	}
	if err := holder.Validate(strfmt.Default); err != nil {
		t.Fatalf("validate: %v", err)
	}
	assertRoundTrip(t, input, &holder)
}

func assertRoundTrip(t *testing.T, input string, value any) {
	t.Helper()

	output, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var want, got map[string]any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip: got %s, want %s", output, strings.Join(strings.Fields(input), ""))
	}
}
