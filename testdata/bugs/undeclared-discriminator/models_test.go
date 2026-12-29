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

func decodeExpression(data []byte) (Expression, error) {
	return UnmarshalExpression(bytes.NewReader(data), runtime.JSONConsumer())
}

// TestUndeclaredDiscriminator checks that a type writes its discriminator once when it is not a property, so that
// the value decodes back through its base type.
func TestUndeclaredDiscriminator(t *testing.T) {
	for _, input := range []string{`{"__type":"Expression"}`, `{"__type":"Literal","value":1}`} {
		t.Run("round trip "+input, func(t *testing.T) {
			value, err := decodeExpression([]byte(input))
			if err != nil {
				t.Fatal(err)
			}
			output, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			if string(output) != input {
				t.Fatalf("round trip: got %s, want %s", output, input)
			}
			if _, err := decodeExpression(output); err != nil {
				t.Fatalf("decode %s: %v", output, err)
			}
		})
	}

	// Sum embeds Constant: a Constant that wrote its discriminator would turn a Sum into a Constant
	t.Run("Sum does not marshal as a Constant", func(t *testing.T) {
		var sum Sum
		if err := json.Unmarshal([]byte(`{"value":1,"other":2}`), &sum); err != nil {
			t.Fatal(err)
		}
		output, err := json.Marshal(sum)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(output), `"Constant"`) {
			t.Fatalf("got %s: a Sum must not claim the type Constant", output)
		}
	})
}
