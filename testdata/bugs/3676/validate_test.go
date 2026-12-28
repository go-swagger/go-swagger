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

// TestOptionalInRequired checks that the properties of a required inline allOf are required only when it lists them.
func TestOptionalInRequired(t *testing.T) {
	for _, c := range []struct {
		value string
		want  string // the validation error, empty when the value is valid
	}{
		{`{"host":{"id":"a"}}`, ""},
		{`{"host":{"name":"a"}}`, "host.id in body is required"},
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
