// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"
)

type validatable interface {
	Validate(formats strfmt.Registry) error
}

// TestNestedEnum checks each nested property against its own enum: several share the name "mode".
func TestNestedEnum(t *testing.T) {
	config := func() validatable { return new(Config) }
	byName := func() validatable { return new(ByName) }

	for _, c := range []struct {
		target  func() validatable
		value   string
		errPath string // empty when the value is valid
	}{
		{config, `{"mode":"fast"}`, ""},
		{config, `{"mode":"one"}`, "mode"},
		{config, `{"rich":{"mode":"red"}}`, ""},
		{config, `{"rich":{"mode":"fast"}}`, "rich.mode"},
		{config, `{"host":{"isolation":"process"}}`, ""},
		{config, `{"host":{"isolation":"x"}}`, "host.isolation"},
		{config, `{"host":{"mode":"two"}}`, ""},
		{config, `{"host":{"mode":"fast"}}`, "host.mode"},
		{config, `{"host":{"isolation":"default","tags":["red"]}}`, ""},
		{config, `{"host":{"isolation":"default","tags":["red","one"]}}`, "host.tags.1"},
		{config, `{"host":{"isolation":"default","limits":{"cpu":2}}}`, ""},
		{config, `{"host":{"isolation":"default","limits":{"cpu":3}}}`, "host.limits.cpu"},
		{config, `{"host":{"isolation":"default","deep":{"mode":"low"}}}`, ""},
		{config, `{"host":{"isolation":"default","deep":{"mode":"one"}}}`, "host.deep.mode"},
		{config, `{"list":[{"mode":"three"},{"mode":"four"}]}`, ""},
		{config, `{"list":[{"mode":"three"},{"mode":"fast"}]}`, "list.1.mode"},
		{byName, `{"a":{"mode":"five"}}`, ""},
		{byName, `{"a":{"mode":"one"}}`, "a.mode"},
	} {
		t.Run(c.value, func(t *testing.T) {
			value := c.target()
			if err := json.Unmarshal([]byte(c.value), value); err != nil {
				t.Fatal(err)
			}

			err := value.Validate(strfmt.Default)
			switch {
			case c.errPath == "" && err != nil:
				t.Errorf("unexpected error: %v", err)
			case c.errPath != "" && err == nil:
				t.Errorf("expected an error at %s", c.errPath)
			case c.errPath != "" && !strings.Contains(err.Error(), c.errPath+" in body should be one of"):
				t.Errorf("expected an error at %s, got: %v", c.errPath, err)
			}
		})
	}
}
