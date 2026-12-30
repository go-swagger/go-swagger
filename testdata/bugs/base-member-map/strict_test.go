// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/go-openapi/runtime"
)

// TestBaseMemberMapStrict checks, with --strict-additional-properties, that a key is kept when the map of the type or
// of one of its ancestors allows it, and rejected when no type of the hierarchy has a map.
func TestBaseMemberMapStrict(t *testing.T) {
	str := func(d string) (any, error) { return UnmarshalStr(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }
	top := func(d string) (any, error) { return UnmarshalTop(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }
	bare := func(d string) (any, error) { return UnmarshalBare(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }
	bareTrue := func(d string) (any, error) { return UnmarshalBareTrue(bytes.NewReader([]byte(d)), runtime.JSONConsumer()) }

	for _, c := range []struct {
		input  string
		decode func(string) (any, error)
	}{
		{`{"kind":"Str","hash":"h","x":"a"}`, str},
		{`{"kind":"StrLeaf","size":1,"x":"a"}`, str},
		{`{"kind":"Mid","tag":"t","x":1}`, top},
		{`{"kind":"MidLeaf","label":"l","x":1}`, top},
		{`{"kind":"ImpLeaf","note":"n","x":true}`, top},
		{`{"kind":"BareLeaf","x":{"x":1}}`, bare},
		{`{"kind":"MidBareLeaf","x":{"x":1}}`, top},
		{`{"kind":"BareTrueLeaf","x":"e"}`, bareTrue},
		{`{"kind":"MidBareTrueLeaf","x":"e"}`, top},
	} {
		t.Run("keeps "+c.input, func(t *testing.T) {
			value, err := c.decode(c.input)
			if err != nil {
				t.Fatal(err)
			}
			output, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(output, []byte(`"x":`)) {
				t.Fatalf("got %s: the key x is lost", output)
			}
		})
	}

	for _, c := range []struct {
		input  string
		decode func(string) (any, error)
	}{
		{`{"kind":"Top","x":1}`, top},
	} {
		t.Run("rejects "+c.input, func(t *testing.T) {
			if _, err := c.decode(c.input); err == nil {
				t.Fatalf("decode %s: no error", c.input)
			}
		})
	}

	var holder Holder
	if err := json.Unmarshal([]byte(`{"top":{"kind":"Top"},"zzz":1}`), &holder); err == nil {
		t.Fatal("holder: an unknown key is accepted")
	}
}
