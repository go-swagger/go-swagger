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
)

// TestIntermediateGoName decodes the types below an intermediate type renamed by x-go-name, through every factory
// above them.
func TestIntermediateGoName(t *testing.T) {
	root := func(d []byte) (any, error) { return UnmarshalRoot(bytes.NewReader(d), runtime.JSONConsumer()) }
	mid := func(d []byte) (any, error) { return UnmarshalMid(bytes.NewReader(d), runtime.JSONConsumer()) }
	i2 := func(d []byte) (any, error) { return UnmarshalI2(bytes.NewReader(d), runtime.JSONConsumer()) }
	junction := func(d []byte) (any, error) { return UnmarshalJunction(bytes.NewReader(d), runtime.JSONConsumer()) }
	j2 := func(d []byte) (any, error) { return UnmarshalJ2(bytes.NewReader(d), runtime.JSONConsumer()) }

	for _, c := range []struct {
		input     string
		want      string
		factories []func([]byte) (any, error)
	}{
		{`{"kind":"I2","i1":"a","i2":"b"}`, "*models.i2", []func([]byte) (any, error){root, mid, i2}},
		{`{"kind":"Leaf","i1":"a","i2":"b","l":"c"}`, "*models.Leaf", []func([]byte) (any, error){root, mid, i2}},
		{`{"kind":"J2","j1":"a","j2":"b"}`, "*models.j2", []func([]byte) (any, error){root, junction, j2}},
		{`{"kind":"End","j1":"a","j2":"b","e":"c"}`, "*models.End", []func([]byte) (any, error){root, junction, j2}},
	} {
		for i, decode := range c.factories {
			t.Run(fmt.Sprintf("%s through factory %d", c.input, i), func(t *testing.T) {
				value, err := decode([]byte(c.input))
				if err != nil {
					t.Fatal(err)
				}
				if got := fmt.Sprintf("%T", value); got != c.want {
					t.Fatalf("decoded a %s, want a %s", got, c.want)
				}
				output, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				var want, got map[string]any
				_ = json.Unmarshal([]byte(c.input), &want)
				_ = json.Unmarshal(output, &got)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("round trip: got %s, want %s", output, c.input)
				}
			})
		}
	}
}
