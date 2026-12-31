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
)

// TestBaseMemberMapObjectAsMap checks, with --with-object-as-map, that a member with type: object only is a map that
// keeps the undeclared keys of a base or intermediate type and of the types below it.
func TestBaseMemberMapObjectAsMap(t *testing.T) {
	obj := func(d string) (any, error) { return UnmarshalObj(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }
	top := func(d string) (any, error) { return UnmarshalTop(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }
	midObj := func(d string) (any, error) { return UnmarshalMidObj(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }

	for _, c := range []struct {
		input  string
		decode func(string) (any, error)
	}{
		{`{"kind":"Obj","x":"e","y":{"z":1}}`, obj},
		{`{"kind":"ObjLeaf","x":"e"}`, obj},
		{`{"kind":"MidObj","x":"e"}`, top},
		{`{"kind":"MidObj","x":"e"}`, midObj},
		{`{"kind":"MidObjLeaf","x":"e"}`, top},
		{`{"kind":"MidObjLeaf","x":"e"}`, midObj},
		{`{"kind":"BareTrueLeaf","x":"e"}`, func(d string) (any, error) {
			return UnmarshalBareTrue(bytes.NewReader([]byte(d)), runtime.JSONConsumer())
		}},
	} {
		t.Run(c.input, func(t *testing.T) {
			value, err := c.decode(c.input)
			if err != nil {
				t.Fatal(err)
			}
			output, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			var want, got map[string]any
			if err := json.Unmarshal([]byte(c.input), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(output, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round trip: got %s, want %s", output, c.input)
			}
		})
	}
}
