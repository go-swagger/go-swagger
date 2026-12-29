// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

type validatable interface {
	Validate(strfmt.Registry) error
}

// roundTrip decodes input into value, checks that the map holds the key extra, then checks that value encodes back
// to input. A value of 4 characters for extra must fail validation (maxLength: 3).
func roundTrip(t *testing.T, input string, decode func([]byte) (validatable, error), extra func(validatable) any) {
	t.Helper()

	value, err := decode([]byte(input))
	if err != nil {
		t.Fatalf("decode %s: %v", input, err)
	}
	if got := extra(value); got == nil {
		t.Fatalf("decode %s: the map of additional properties lost the key extra", input)
	}
	if err := value.Validate(strfmt.Default); err != nil {
		t.Fatalf("validate %s: %v", input, err)
	}

	output, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode %s: %v", input, err)
	}
	var want, got any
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

// invalid decodes input, which has a value too long for the key extra, and expects validation to fail.
func invalid(t *testing.T, input string, decode func([]byte) (validatable, error)) {
	t.Helper()

	value, err := decode([]byte(input))
	if err != nil {
		t.Fatalf("decode %s: %v", input, err)
	}
	if err := value.Validate(strfmt.Default); err == nil {
		t.Fatalf("validate %s: expected an error on the key extra", input)
	}
}

func decodeInto[T any, PT interface {
	*T
	validatable
}]() func([]byte) (validatable, error) {
	return func(data []byte) (validatable, error) {
		var value T
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}

		return PT(&value), nil
	}
}

// TestMapFieldName checks the types whose map of additional properties is renamed: each property keeps its name,
// the map keeps the other keys, and its values are validated.
func TestMapFieldName(t *testing.T) {
	t.Run("Plain", func(t *testing.T) {
		decode := decodeInto[Plain]()
		roundTrip(t, `{"plain":"p","extra":"abc"}`, decode, func(v validatable) any {
			p := v.(*Plain)
			if p.Plain != "p" {
				t.Errorf("property plain: got %q", p.Plain)
			}
			return mapValue(p.PlainAdditionalProperties)
		})
		invalid(t, `{"plain":"p","extra":"abcd"}`, decode)
	})

	t.Run("Named", func(t *testing.T) {
		decode := decodeInto[Named]()
		roundTrip(t, `{"other":"o","extra":"abc"}`, decode, func(v validatable) any {
			n := v.(*Named)
			if n.Named != "o" {
				t.Errorf("property other: got %q", n.Named)
			}
			return mapValue(n.NamedAdditionalProperties)
		})
		invalid(t, `{"other":"o","extra":"abcd"}`, decode)
	})

	t.Run("Anon", func(t *testing.T) {
		decode := decodeInto[Anon]()
		roundTrip(t, `{"anon":"a","extra":{"x":"abc"}}`, decode, func(v validatable) any {
			a := v.(*Anon)
			if a.Anon != "a" {
				t.Errorf("property anon: got %q", a.Anon)
			}
			return mapValue(a.AnonAdditionalProperties)
		})
		invalid(t, `{"anon":"a","extra":{"x":"abcd"}}`, decode)
	})

	t.Run("Refd", func(t *testing.T) {
		decode := decodeInto[Refd]()
		roundTrip(t, `{"refd":"r","extra":{"x":"abc"}}`, decode, func(v validatable) any {
			r := v.(*Refd)
			if r.Refd != "r" {
				t.Errorf("property refd: got %q", r.Refd)
			}
			return mapValue(r.RefdAdditionalProperties)
		})
		invalid(t, `{"refd":"r","extra":{"x":"abcd"}}`, decode)
	})

	t.Run("Square", func(t *testing.T) {
		decode := decodeShape
		roundTrip(t, `{"shape":"Square","side":2,"extra":"abc"}`, decode, func(v validatable) any {
			s, ok := v.(*Square)
			if !ok {
				t.Fatalf("got %T, want *Square", v)
			}
			if s.Shape() != "Square" || s.Side != 2 {
				t.Errorf("properties: got %q and %d", s.Shape(), s.Side)
			}
			return mapValue(s.ShapeAdditionalProperties)
		})
		invalid(t, `{"shape":"Square","side":2,"extra":"abcd"}`, decode)
	})

	t.Run("Shape", func(t *testing.T) {
		roundTrip(t, `{"shape":"Shape","extra":"abc"}`, decodeShape, func(v validatable) any {
			s, ok := v.(*shape)
			if !ok {
				t.Fatalf("got %T, want *shape", v)
			}
			return mapValue(s.ShapeAdditionalProperties)
		})
		invalid(t, `{"shape":"Shape","extra":"abcd"}`, decodeShape)
	})

	t.Run("Dog", func(t *testing.T) {
		decode := func(data []byte) (validatable, error) {
			return UnmarshalAnimal(bytes.NewReader(data), runtime.JSONConsumer())
		}
		roundTrip(t, `{"kind":"Dog","animal":"a","bark":"b","extra":"abc"}`, decode, func(v validatable) any {
			d, ok := v.(*Dog)
			if !ok {
				t.Fatalf("got %T, want *Dog", v)
			}
			if d.Animal() != "a" || d.Bark != "b" {
				t.Errorf("properties: got %q and %q", d.Animal(), d.Bark)
			}
			return mapValue(d.AnimalAdditionalProperties)
		})
		invalid(t, `{"kind":"Dog","animal":"a","extra":"abcd"}`, decode)
	})

	t.Run("Child", func(t *testing.T) {
		decode := func(data []byte) (validatable, error) {
			return UnmarshalBase(bytes.NewReader(data), runtime.JSONConsumer())
		}
		roundTrip(t, `{"kind":"Child","base":"b","extra":"abc"}`, decode, func(v validatable) any {
			c, ok := v.(*Child)
			if !ok {
				t.Fatalf("got %T, want *Child", v)
			}
			if c.Base != "b" {
				t.Errorf("property base: got %q", c.Base)
			}
			return mapValue(c.BaseAdditionalProperties)
		})
		invalid(t, `{"kind":"Child","base":"b","extra":"abcd"}`, decode)
	})
}

func decodeShape(data []byte) (validatable, error) {
	return UnmarshalShape(bytes.NewReader(data), runtime.JSONConsumer())
}

// mapValue returns the value of the key extra, or nil.
func mapValue[V any](m map[string]V) any {
	v, ok := m["extra"]
	if !ok {
		return nil
	}

	return v
}
