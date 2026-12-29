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
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

func sameJSON(t *testing.T, want string, got []byte) {
	t.Helper()
	var w, g any
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(w, g) {
		t.Fatalf("round trip: got %s, want %s", got, want)
	}
}

// TestImplicitIntermediate checks that every type of a hierarchy decodes through its root and through each
// intermediate type above it, as its own Go type, and encodes back to the same JSON.
func TestImplicitIntermediate(t *testing.T) {
	animal := func(d []byte) (any, error) { return UnmarshalAnimal(bytes.NewReader(d), runtime.JSONConsumer()) }
	mammal := func(d []byte) (any, error) { return UnmarshalMammal(bytes.NewReader(d), runtime.JSONConsumer()) }
	dog := func(d []byte) (any, error) { return UnmarshalDog(bytes.NewReader(d), runtime.JSONConsumer()) }
	shape := func(d []byte) (any, error) { return UnmarshalShape(bytes.NewReader(d), runtime.JSONConsumer()) }
	polygon := func(d []byte) (any, error) { return UnmarshalPolygon(bytes.NewReader(d), runtime.JSONConsumer()) }
	quad := func(d []byte) (any, error) { return UnmarshalQuadrilateral(bytes.NewReader(d), runtime.JSONConsumer()) }

	for _, c := range []struct {
		input     string
		want      string // the Go type, as %T prints it
		factories map[string]func([]byte) (any, error)
	}{
		{`{"kind":"Animal","name":"a"}`, "*models.animal", map[string]func([]byte) (any, error){"Animal": animal}},
		{`{"kind":"Mammal","name":"a","legs":4}`, "*models.mammal", map[string]func([]byte) (any, error){"Animal": animal, "Mammal": mammal}},
		{`{"kind":"Cat","name":"a","legs":4,"lives":9}`, "*models.Cat", map[string]func([]byte) (any, error){"Animal": animal, "Mammal": mammal}},
		{`{"kind":"Dog","name":"a","legs":4,"bark":"w"}`, "*models.dog", map[string]func([]byte) (any, error){"Animal": animal, "Mammal": mammal, "Dog": dog}},
		{`{"kind":"Puppy","name":"a","legs":4,"bark":"w","age":1}`, "*models.Puppy", map[string]func([]byte) (any, error){"Animal": animal, "Mammal": mammal, "Dog": dog}},
		{`{"type":"shape"}`, "*models.shape", map[string]func([]byte) (any, error){"Shape": shape}},
		{`{"type":"polygon","sides":5}`, "*models.polygon", map[string]func([]byte) (any, error){"Shape": shape, "Polygon": polygon}},
		{`{"type":"quad.Class","sides":4,"right":true}`, "*models.quadrilateral", map[string]func([]byte) (any, error){"Shape": shape, "Polygon": polygon, "Quad": quad}},
		{`{"type":"square","sides":4,"right":true,"side":2}`, "*models.Square", map[string]func([]byte) (any, error){"Shape": shape, "Polygon": polygon, "Quad": quad}},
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
				if v, ok := value.(interface{ Validate(strfmt.Registry) error }); ok {
					if err := v.Validate(strfmt.Default); err != nil {
						t.Fatalf("validate: %v", err)
					}
				}
				output, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				sameJSON(t, c.input, output)
			})
		}
	}

	t.Run("properties typed with an intermediate type", func(t *testing.T) {
		const input = `{"mammal":{"kind":"Puppy","legs":4,"bark":"w","age":1},` +
			`"dogs":[{"kind":"Dog","bark":"w"},{"kind":"Puppy","age":2}],` +
			`"quads":{"a":{"type":"square","side":2},"b":{"type":"quad.Class","right":true}}}`
		var zoo Zoo
		if err := json.Unmarshal([]byte(input), &zoo); err != nil {
			t.Fatal(err)
		}
		if _, ok := zoo.Mammal().(*Puppy); !ok {
			t.Fatalf("mammal: got %T, want a *Puppy", zoo.Mammal())
		}
		if _, ok := zoo.Dogs()[1].(*Puppy); !ok {
			t.Fatalf("dogs[1]: got %T, want a *Puppy", zoo.Dogs()[1])
		}
		if _, ok := zoo.Quads["a"].(*Square); !ok {
			t.Fatalf("quads.a: got %T, want a *Square", zoo.Quads["a"])
		}
		if err := zoo.Validate(strfmt.Default); err != nil {
			t.Fatalf("validate: %v", err)
		}
		output, err := json.Marshal(zoo)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, input, output)
	})
}
