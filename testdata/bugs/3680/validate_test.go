// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"
)

// TestInlineTuplePath checks that the validation errors of an inline tuple have the index of the element. A property
// named P0 keeps its name.
func TestInlineTuplePath(t *testing.T) {
	for _, c := range []struct {
		value string
		want  string // the validation error, empty when the value is valid
	}{
		{`{"pair":["a",{"P0":"a"},["a"],["a"],"a"]}`, ""},
		{`{"pair":["long",{"P0":"a"},["a"],["a"]]}`, "pair.0 in body should be at most 3 chars long"},
		{`{"pair":["a",{"P0":"long"},["a"],["a"]]}`, "pair.1.P0 in body should be at most 3 chars long"},
		{`{"pair":["a",{"P0":"a"},["a","long"],["a"]]}`, "pair.2.1 in body should be at most 3 chars long"},
		{`{"pair":["a",{"P0":"a"},["a"],["long"]]}`, "pair.3.0 in body should be at most 3 chars long"},
		{`{"pair":["a",{"P0":"a"},["a"],["a"],"a","long"]}`, "pair.5 in body should be at most 3 chars long"},
	} {
		t.Run(c.value, func(t *testing.T) {
			value := new(Config)
			if err := json.Unmarshal([]byte(c.value), value); err != nil {
				t.Fatal(err)
			}

			err := value.Validate(strfmt.Default)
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
