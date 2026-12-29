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
)

func decodeAnimal(data string) (any, error) {
	return UnmarshalAnimal(bytes.NewReader([]byte(data)), runtime.JSONConsumer())
}

func decodeOwner(data string) (any, error) {
	var owner Owner
	err := json.Unmarshal([]byte(data), &owner)

	return &owner, err
}

func decodeConstant(data string) (any, error) {
	var constant Constant
	err := json.Unmarshal([]byte(data), &constant)

	return &constant, err
}

func decodeSum(data string) (any, error) {
	var sum Sum
	err := json.Unmarshal([]byte(data), &sum)

	return &sum, err
}

func decodeExpression(data string) (any, error) {
	return UnmarshalExpression(bytes.NewReader([]byte(data)), runtime.JSONConsumer())
}

// TestStrictPolymorphic checks that, with --strict-additional-properties, every type of a polymorphic hierarchy
// accepts its declared keys and rejects the others, unless a map keeps them.
func TestStrictPolymorphic(t *testing.T) {
	for _, c := range []struct {
		name   string
		decode func(string) (any, error)
		valid  string
	}{
		{"Animal", decodeAnimal, `{"kind":"Animal","name":"a"}`},
		{"Dog", decodeAnimal, `{"kind":"Dog","name":"a","bark":"w"}`},
		{"Mammal", decodeAnimal, `{"kind":"Mammal","name":"a","legs":4}`},
		{"Cat", decodeAnimal, `{"kind":"Cat","name":"a","legs":4,"lives":9}`},
		{"Fish", decodeAnimal, `{"kind":"Fish","name":"a","fins":2}`},
		{"Owner", decodeOwner, `{"pet":{"kind":"Dog","bark":"w"},"since":"2020"}`},
		{"Owner.pet", decodeOwner, `{"pet":{"kind":"Cat","lives":9}}`},
		{"Expression", decodeExpression, `{"__type":"Expression"}`},
		{"Constant", decodeExpression, `{"__type":"Constant","value":1}`},
		{"Constant alone", decodeConstant, `{"__type":"Constant","value":1}`},
		{"Sum alone", decodeSum, `{"__type":"Sum","value":1,"other":2}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := c.decode(c.valid); err != nil {
				t.Fatalf("decode %s: %v", c.valid, err)
			}

			// the unknown key goes in the innermost object
			unknown := c.valid[:len(c.valid)-1] + `,"extra":"e"}`
			if strings.HasSuffix(c.valid, "}}") {
				unknown = c.valid[:len(c.valid)-2] + `,"extra":"e"}}`
			}
			_, err := c.decode(unknown)
			if err == nil || !strings.Contains(err.Error(), `unknown field "extra"`) {
				t.Fatalf("decode %s: got %v, want unknown field \"extra\"", unknown, err)
			}
		})
	}

	t.Run("Bird keeps the unknown keys in its map", func(t *testing.T) {
		input := `{"kind":"Bird","wings":2,"extra":"e"}`
		animal, err := decodeAnimal(input)
		if err != nil {
			t.Fatalf("decode %s: %v", input, err)
		}
		output, err := json.Marshal(animal)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(output), `"extra":"e"`) {
			t.Fatalf("round trip: got %s, want the key extra", output)
		}
	})
}
