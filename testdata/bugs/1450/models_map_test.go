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

// TestObjectAsMap checks the rendering with --with-object-as-map: an object without properties is map[string]any,
// unless x-go-map is false, additionalProperties is false, or the schema has no type.
func TestObjectAsMap(t *testing.T) {
	var holder Holder
	holder.Free = map[string]any{"a": 1}
	holder.Required = map[string]any{"a": 1}
	holder.List = []map[string]any{{"a": 1}}
	holder.Nested = map[string]map[string]any{"a": {"b": 1}}
	holder.ForcedMap = map[string]any{"a": 1}
	holder.Forbidden = 1 // any
	holder.Untyped = 1   // any

	var free Free = map[string]any{"a": 1}
	var anyType FreeAny = 1
	_, _ = free, anyType

	var site WithObject
	if err := json.Unmarshal([]byte(`{"name":"x","extra":"y"}`), &site); err != nil {
		t.Fatal(err)
	}

	if site.Name != "x" || site.AO1["extra"] != "y" {
		t.Fatalf("expected the name and the extra key, got %+v", site)
	}

	// a subtype declares the map, but its JSON methods do not fill it yet
	var sub SubObject
	sub.AO1 = map[string]any{"a": 1}

	assertSubtype(t)
}

// assertSubtype decodes a subtype whose other allOf member has no type.
func assertSubtype(t *testing.T) {
	t.Helper()

	var _ Base = &SubNoType{}

	base, err := UnmarshalBase(bytes.NewReader([]byte(`{"kind":"SubNoType"}`)), runtime.JSONConsumer())
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := base.(*SubNoType); !ok {
		t.Fatalf("expected *SubNoType, got %T", base)
	}
}
