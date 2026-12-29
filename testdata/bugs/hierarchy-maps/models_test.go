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

// TestHierarchyMaps checks that a type of a hierarchy with maps at several levels decodes through its root and
// through its intermediate type, keeps the keys that no type declares, and writes them back once.
func TestHierarchyMaps(t *testing.T) {
	object := func(d []byte) (any, error) { return UnmarshalObject(bytes.NewReader(d), runtime.JSONConsumer()) }
	base := func(d []byte) (any, error) { return UnmarshalBase(bytes.NewReader(d), runtime.JSONConsumer()) }
	page := func(d []byte) (any, error) { return UnmarshalPage(bytes.NewReader(d), runtime.JSONConsumer()) }

	for _, c := range []struct {
		input     string
		want      string
		factories map[string]func([]byte) (any, error)
	}{
		{`{"type":"Object","x":"e"}`, "*models.object", map[string]func([]byte) (any, error){"Object": object}},
		{`{"type":"Base","hash":"h","x":"e"}`, "*models.base", map[string]func([]byte) (any, error){"Object": object, "Base": base}},
		{`{"type":"Commit","hash":"h","repo":"r","x":"e"}`, "*models.Commit", map[string]func([]byte) (any, error){"Object": object, "Base": base}},
		{`{"type":"Tag","hash":"h","label":"l","x":"e"}`, "*models.Tag", map[string]func([]byte) (any, error){"Object": object, "Base": base}},
		{`{"type":"Page","next":"n","x":"e"}`, "*models.page", map[string]func([]byte) (any, error){"Object": object, "Page": page}},
		{`{"type":"PagedItems","next":"n","values":["v"],"x":"e"}`, "*models.PagedItems", map[string]func([]byte) (any, error){"Object": object, "Page": page}},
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
				output, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if n := strings.Count(string(output), `"x"`); n != 1 {
					t.Fatalf("got %s: the extra key %d times, want 1", output, n)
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
}
