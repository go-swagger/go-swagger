// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"slices"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// TestPolymorphicInlineAllOf checks the validations nested in the properties of a polymorphic type, which are read with accessors.
func TestPolymorphicInlineAllOf(t *testing.T) {
	for _, c := range []struct {
		value string
		want  string // the validation error, empty when the value is valid
	}{
		{`{"type":"Derived","host":{"name":"abc","kind":"a","tags":["abc"]},"extra":{"name":"abc"}}`, ""},
		{`{"type":"Derived","host":{"name":"long"}}`, "host.name in body should be at most 3 chars long"},
		{`{"type":"Derived","host":{"kind":"c"}}`, "host.kind in body should be one of [a b]"},
		{`{"type":"Derived","host":{"tags":["abc","long"]}}`, "host.tags.1 in body should be at most 3 chars long"},
		{`{"type":"Derived","host":{"dict":{"k":["long"]}}}`, "host.dict.k.0 in body should be at most 3 chars long"},
		{`{"type":"Derived","host":{"deep":{"name":"long"}}}`, "host.deep.name in body should be at most 3 chars long"},
		{`{"type":"Derived","dict":{"k":["long"]}}`, "dict.k.0 in body should be at most 3 chars long"},
		{`{"type":"Derived","extra":{"name":"long"}}`, "extra.name in body should be at most 3 chars long"},
	} {
		t.Run(c.value, func(t *testing.T) {
			value, err := UnmarshalConfig(strings.NewReader(c.value), runtime.JSONConsumer())
			if err != nil {
				t.Fatal(err)
			}

			err = value.Validate(strfmt.Default)
			switch {
			case c.want == "" && err != nil:
				t.Errorf("unexpected error: %v", err)
			case c.want != "" && err == nil:
				t.Errorf("expected error %q", c.want)
			case c.want != "" && !slices.Contains(strings.Split(err.Error(), "\n"), c.want):
				t.Errorf("expected error %q, got: %v", c.want, err)
			}
		})
	}
}
