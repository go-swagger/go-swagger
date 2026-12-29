// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

const (
	payloadAnimal = `{"kind":"Animal","name":"Tom","nick":"t","age":3,"tags":["a"],"friend":{"kind":"Dog","name":"Rex","bark":"woof"},"pack":[{"kind":"Mammal","name":"Kit","legs":4}],"byName":{"x":{"kind":"Animal","name":"Bo"}}}`
	payloadMammal = `{"kind":"Mammal","name":"Kit","legs":4,"friend":{"kind":"Animal","name":"Tom"}}`
	payloadDog    = `{"kind":"Dog","name":"Rex","legs":4,"bark":"woof"}`
)

// prune drops nulls: arrays without x-omitempty marshal as null.
func prune(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if e = prune(e); e == nil {
				delete(x, k)
				continue
			}
			x[k] = e
		}
	case []any:
		for i := range x {
			x[i] = prune(x[i])
		}
	}
	return v
}

func same(t *testing.T, want string, got []byte) {
	t.Helper()
	var w, g any
	_ = json.Unmarshal([]byte(want), &w)
	_ = json.Unmarshal(got, &g)
	wb, _ := json.Marshal(prune(w))
	gb, _ := json.Marshal(prune(g))
	if string(wb) != string(gb) {
		t.Fatalf("round trip:\n want %s\n got  %s", wb, gb)
	}
}

// TestBaseNamePayload checks that a value whose discriminator names the base type or an intermediate type decodes
// with all its fields, validates, and marshals back to the same JSON.
func TestBaseNamePayload(t *testing.T) {
	for name, input := range map[string]string{"animal": payloadAnimal, "mammal": payloadMammal, "dog": payloadDog} {
		t.Run("top "+name, func(t *testing.T) {
			v, err := UnmarshalAnimal(bytes.NewBufferString(input), runtime.JSONConsumer())
			if err != nil {
				t.Fatal(err)
			}
			if err := v.Validate(strfmt.Default); err != nil {
				t.Fatalf("validate: %v", err)
			}
			out, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			same(t, input, out)
		})
	}
	zoo := `{"star":` + payloadAnimal + `,"all":[` + payloadAnimal + `,` + payloadMammal + `,` + payloadDog + `],"byPen":{"a":` + payloadMammal + `}}`
	t.Run("zoo", func(t *testing.T) {
		var z Zoo
		if err := json.Unmarshal([]byte(zoo), &z); err != nil {
			t.Fatal(err)
		}
		out, _ := json.Marshal(z)
		same(t, zoo, out)
	})
	pens := `{"a":` + payloadAnimal + `,"b":` + payloadMammal + `}`
	t.Run("pens", func(t *testing.T) {
		var p Pens
		if err := json.Unmarshal([]byte(pens), &p); err != nil {
			t.Fatal(err)
		}
		out, _ := json.Marshal(p)
		same(t, pens, out)
	})
	t.Run("validates a base-name value", func(t *testing.T) {
		v, err := UnmarshalAnimal(bytes.NewBufferString(`{"kind":"Animal","name":"T"}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		if err := v.Validate(strfmt.Default); err == nil || !strings.Contains(err.Error(), "name in body should be at least 2") {
			t.Fatalf("unexpected: %v", err)
		}
	})
	t.Run("validates an intermediate value", func(t *testing.T) {
		v, err := UnmarshalAnimal(bytes.NewBufferString(`{"kind":"Mammal","name":"Kit","legs":5}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		if err := v.Validate(strfmt.Default); err == nil || !strings.Contains(err.Error(), "legs in body should be less than or equal to 4") {
			t.Fatalf("unexpected: %v", err)
		}
	})
	t.Run("a base type with additionalProperties", func(t *testing.T) {
		for _, input := range []string{
			`{"shapeType":"Shape","label":"s","color":"red"}`,
			`{"shapeType":"Square","label":"s","side":2,"color":"red"}`,
		} {
			v, err := UnmarshalShape(bytes.NewBufferString(input), runtime.JSONConsumer())
			if err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			same(t, input, out)
		}
	})
	t.Run("a discriminator of a named type", func(t *testing.T) {
		for _, input := range []string{`{"vehicleType":"Vehicle","wheels":2}`, `{"vehicleType":"Car","wheels":4,"seats":5}`} {
			v, err := UnmarshalVehicle(bytes.NewBufferString(input), runtime.JSONConsumer())
			if err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			same(t, input, out)
		}
	})
	t.Run("a tuple element", func(t *testing.T) {
		const input = `[` + payloadMammal + `,"x"]`
		var l Labelled
		if err := json.Unmarshal([]byte(input), &l); err != nil {
			t.Fatal(err)
		}
		out, err := json.Marshal(l)
		if err != nil {
			t.Fatal(err)
		}
		same(t, input, out)
	})
	t.Run("required name on a base-name value", func(t *testing.T) {
		v, err := UnmarshalAnimal(bytes.NewBufferString(`{"kind":"Animal"}`), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		if err := v.Validate(strfmt.Default); err == nil || !strings.Contains(err.Error(), "name in body is required") {
			t.Fatalf("unexpected: %v", err)
		}
	})
}
