// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"reflect"
	"testing"
	"unsafe"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const maxDepth = 10

var modelsPackage = reflect.TypeFor[Cat]().PkgPath()

// TestDeepCopyMatrix fills each holder, copies it, and checks that the copy is equal and shares no reference.
//
// The generator test writes the variable holders, a pointer to each generated type, in another file.
func TestDeepCopyMatrix(t *testing.T) {
	for _, holder := range holders {
		original := reflect.ValueOf(holder)
		t.Run(original.Type().Elem().Name(), func(t *testing.T) {
			fill(original.Elem(), 0)

			method := original.MethodByName("DeepCopy")
			require.TrueT(t, method.IsValid(), "no DeepCopy method")
			copied := method.Call(nil)[0]
			if copied.Kind() != reflect.Pointer {
				original = original.Elem() // a named slice or map
			}
			require.Equal(t, original.Interface(), copied.Interface())

			before, after := make(map[uintptr]string), make(map[uintptr]string)
			collect(original, before, "")
			collect(copied, after, "")
			require.NotEmpty(t, before)
			for address, path := range after {
				assert.NotContains(t, before, address, "shared reference at %s", path)
			}
		})
	}
}

// fill sets a value that is not zero in every field, private ones included.
func fill(v reflect.Value, depth int) {
	if depth > maxDepth {
		return
	}
	if !v.CanSet() {
		v = reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	}

	switch v.Kind() {
	case reflect.Pointer:
		value := reflect.New(v.Type().Elem())
		fill(value.Elem(), depth+1)
		v.Set(value)
	case reflect.Slice:
		value := reflect.MakeSlice(v.Type(), 1, 1)
		fill(value.Index(0), depth+1)
		v.Set(value)
	case reflect.Map:
		value, elem := reflect.MakeMap(v.Type()), reflect.New(v.Type().Elem()).Elem()
		fill(elem, depth+1)
		value.SetMapIndex(reflect.ValueOf("k"), elem)
		v.Set(value)
	case reflect.Interface:
		cat := reflect.ValueOf(new(Cat))
		switch {
		case v.NumMethod() == 0:
			v.Set(reflect.ValueOf(map[string]any{"k": []any{"x"}}))
		case cat.Type().Implements(v.Type()):
			fill(cat.Elem(), depth+1)
			v.Set(cat)
		}
	case reflect.Struct:
		if isForeign(v.Type()) {
			return
		}
		for i := range v.NumField() {
			fill(v.Field(i), depth+1)
		}
	case reflect.String:
		v.SetString("a")
	case reflect.Int64:
		v.SetInt(1)
	}
}

// collect records the address of each pointer, slice and map held by v, with its path.
func collect(v reflect.Value, addresses map[uintptr]string, path string) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() && v.Elem().Type().Size() > 0 {
			addresses[v.Pointer()] = path
			collect(v.Elem(), addresses, path)
		}
	case reflect.Interface:
		if !v.IsNil() {
			collect(v.Elem(), addresses, path)
		}
	case reflect.Slice:
		if v.Len() > 0 {
			addresses[v.Pointer()] = path
		}
		for i := range v.Len() {
			collect(v.Index(i), addresses, path+"[]")
		}
	case reflect.Map:
		if !v.IsNil() {
			addresses[v.Pointer()] = path
		}
		for _, key := range v.MapKeys() {
			collect(v.MapIndex(key), addresses, path+"{}")
		}
	case reflect.Struct:
		if isForeign(v.Type()) {
			return
		}
		for i := range v.NumField() {
			if name := v.Type().Field(i).Name; name != "loc" { // the *time.Location of a type defined from strfmt.Date
				collect(v.Field(i), addresses, path+"."+name)
			}
		}
	}
}

// isForeign tells whether a struct type comes from another package, such as time.Time in strfmt.
func isForeign(t reflect.Type) bool {
	return t.PkgPath() != "" && t.PkgPath() != modelsPackage
}
