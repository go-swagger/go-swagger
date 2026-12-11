// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package goident

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestIsIdentifier(t *testing.T) {
	valid := []string{"Foo", "foo", "_foo", "fooBar", "Föö", "ID", "f1"}
	for _, s := range valid {
		assert.Truef(t, IsIdentifier(s), "expected %q to be a valid Go identifier", s)
	}

	invalid := []string{
		"",                      // empty
		"_",                     // blank identifier
		"1foo",                  // leading digit
		"foo bar",               // space
		"foo.bar",               // dotted
		"foo-bar",               // dash
		"func",                  // keyword
		"type",                  // keyword
		"foo\nbar",              // newline
		"foo`bar",               // backtick
		"}; func init(){}; var", // injection payload
	}
	for _, s := range invalid {
		assert.Falsef(t, IsIdentifier(s), "expected %q to be rejected", s)
	}
}

func TestIsQualifiedType(t *testing.T) {
	valid := []string{"MyType", "pkg.MyType", "strfmt.DateTime"}
	for _, s := range valid {
		assert.Truef(t, IsQualifiedType(s), "expected %q to be a valid qualified type", s)
	}

	invalid := []string{
		"",
		".",
		"pkg.",
		".Type",
		"pkg..Type",
		"[]byte",                        // composite is not a bare qualified ident
		"map[string]int",                // composite
		"Type } ; func init(){} ; type", // injection payload
		"Type\n}\nfunc init(){}",        // newline breakout
	}
	for _, s := range invalid {
		assert.Falsef(t, IsQualifiedType(s), "expected %q to be rejected", s)
	}
}

func TestIsBuiltinType(t *testing.T) {
	valid := []string{"string", "bool", "int32", "uint64", "float64", "byte", "rune", "[]byte"}
	for _, s := range valid {
		assert.Truef(t, IsBuiltinType(s), "expected %q to be a builtin type", s)
	}

	invalid := []string{
		"",
		"String",                // not predeclared
		"any",                   // an interface: use hints.kind instead
		"error",                 // an interface
		"[]string",              // only []byte is allowed among composites
		"[] byte",               // not the exact spelling
		"[]byte;func init(){}",  // injection payload
		"string\nfunc init(){}", // newline breakout
		"pkg.string",            // qualified
	}
	for _, s := range invalid {
		assert.Falsef(t, IsBuiltinType(s), "expected %q to be rejected", s)
	}
}

func TestValidateGoIdentifierExtension(t *testing.T) {
	require.NoError(t, validateGoIdentifierExtension("MyName"))
	require.Error(t, validateGoIdentifierExtension("My Name"))
	require.Error(t, validateGoIdentifierExtension("`; func init(){}"))
}

func TestSanitizeNameOverride(t *testing.T) {
	for _, tc := range []struct {
		value, want string
		ok          bool
	}{
		{value: "", want: "", ok: true},
		{value: "MyName", want: "MyName", ok: true},
		{value: "My Name", want: "", ok: false},
		{value: "`; func init(){}", want: "", ok: false},
	} {
		name, ok := SanitizeNameOverride(tc.value)
		assert.Equal(t, tc.want, name)
		assert.Equal(t, tc.ok, ok)
	}
}
