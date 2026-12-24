// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"testing"

	"github.com/go-openapi/runtime"
)

// TestObjectAsAny checks the default rendering: an object without properties is any, unless x-go-map is true.
func TestObjectAsAny(t *testing.T) {
	var holder Holder
	holder.Free = 1      // any
	holder.Required = 1  // any
	holder.Forbidden = 1 // any
	holder.Untyped = 1   // any
	holder.ForcedMap = map[string]any{"a": 1}

	var free Free = 1
	var forced FreeMap = map[string]any{"a": 1}
	var anyType FreeAny = 1
	_, _, _ = free, forced, anyType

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
