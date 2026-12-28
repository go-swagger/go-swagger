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

// TestInlineObjectPath checks the path in the validation errors of nested inline objects.
func TestInlineObjectPath(t *testing.T) {
	for _, c := range []struct {
		value string
		want  string // the validation error, empty when the value is valid
	}{
		{`{"deep":{"inner":{"name":"abc"}}}`, ""},
		{`{"deep":{"inner":{"name":"long"}}}`, "deep.inner.name in body should be at most 3 chars long"},
		{`{"deep":{"inner":{"tags":["long"]}}}`, "deep.inner.tags.0 in body should be at most 3 chars long"},
		{`{"byName":{"k":{"sub":{"name":"long"}}}}`, "byName.k.sub.name in body should be at most 3 chars long"},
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
