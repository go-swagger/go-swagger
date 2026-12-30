// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/go-openapi/strfmt"
)

// The generator writes the cases in cases_test.go, next to this file: see generator/hierarchy_matrix_test.go.

type factory func([]byte) (any, error)

type decodeCase struct {
	input     string
	want      string // the Go type decoded
	factories []factory
}

type rejectCase struct {
	input   string
	factory factory
}

type holderCase struct {
	input string
	value func() any
}

// TestHierarchyMatrix decodes each type of each hierarchy through every factory above it, checks the Go type,
// validates it, and checks that it marshals back to its input. With --with-deep-copy, its copy marshals back to the
// input too.
func TestHierarchyMatrix(t *testing.T) {
	for _, c := range decodeCases {
		for i, decode := range c.factories {
			t.Run(fmt.Sprintf("%s through factory %d", c.input, i), func(t *testing.T) {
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
				assertRoundTrip(t, c.input, value)
				assertDeepCopy(t, c.input, value)
			})
		}
	}
}

// TestHierarchyMatrixReject checks that a factory rejects a value whose discriminators disagree.
func TestHierarchyMatrixReject(t *testing.T) {
	for i, c := range rejectCases {
		t.Run(fmt.Sprintf("%d %s", i, c.input), func(t *testing.T) {
			if value, err := c.factory([]byte(c.input)); err == nil {
				t.Fatalf("decoded a %T, want an error", value)
			}
		})
	}
}

// TestHierarchyMatrixHolders decodes a type with a property of each polymorphic type of a hierarchy.
func TestHierarchyMatrixHolders(t *testing.T) {
	for _, c := range holderCases {
		t.Run(c.input, func(t *testing.T) {
			value := c.value()
			if err := json.Unmarshal([]byte(c.input), value); err != nil {
				t.Fatal(err)
			}
			if err := value.(interface{ Validate(strfmt.Registry) error }).Validate(strfmt.Default); err != nil {
				t.Fatalf("validate: %v", err)
			}
			assertRoundTrip(t, c.input, value)
			assertDeepCopy(t, c.input, value)
		})
	}
}

func assertRoundTrip(t *testing.T, input string, value any) {
	t.Helper()

	output, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(output, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip: got %s, want %s", output, input)
	}
}

// assertDeepCopy checks the copy of value, when the models have a DeepCopy method (--with-deep-copy): it marshals back
// to the input, and shares no pointer, slice or map with value.
func assertDeepCopy(t *testing.T, input string, value any) {
	t.Helper()

	original := reflect.ValueOf(value)
	method := original.MethodByName("DeepCopy")
	if !method.IsValid() {
		return
	}
	copied := method.Call(nil)[0]
	assertRoundTrip(t, input, copied.Interface())

	pkg := original.Type().Elem().PkgPath()
	before, after := make(map[uintptr]string), make(map[uintptr]string)
	collect(original, before, "", pkg)
	collect(copied, after, "", pkg)
	for address, path := range after {
		if _, shared := before[address]; shared {
			t.Errorf("the copy shares %s with the original", path)
		}
	}
}

// collect records the address of each pointer, slice and map held by v, with its path. It does not enter the structs
// of other packages than pkg.
func collect(v reflect.Value, addresses map[uintptr]string, path, pkg string) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() && v.Elem().Type().Size() > 0 {
			addresses[v.Pointer()] = path
			collect(v.Elem(), addresses, path, pkg)
		}
	case reflect.Interface:
		if !v.IsNil() {
			collect(v.Elem(), addresses, path, pkg)
		}
	case reflect.Slice:
		if v.Len() > 0 {
			addresses[v.Pointer()] = path
		}
		for i := range v.Len() {
			collect(v.Index(i), addresses, fmt.Sprintf("%s[%d]", path, i), pkg)
		}
	case reflect.Map:
		if !v.IsNil() {
			addresses[v.Pointer()] = path
		}
		for _, key := range v.MapKeys() {
			collect(v.MapIndex(key), addresses, fmt.Sprintf("%s[%v]", path, key), pkg)
		}
	case reflect.Struct:
		if v.Type().PkgPath() != "" && v.Type().PkgPath() != pkg {
			return
		}
		for i := range v.NumField() {
			collect(v.Field(i), addresses, path+"."+v.Type().Field(i).Name, pkg)
		}
	}
}
