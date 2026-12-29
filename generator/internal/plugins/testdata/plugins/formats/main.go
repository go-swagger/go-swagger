// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command formats is a plugin that registers the Go types of two formats.
//
// It is here for the tests of the plugin loader.
package main

import (
	"strings"

	"github.com/go-openapi/strfmt"
)

// SKU is a reference that starts with "K".
type SKU string

func (s SKU) String() string { return string(s) }

func (s SKU) MarshalText() ([]byte, error) { return []byte(s), nil }

func (s *SKU) UnmarshalText(text []byte) error {
	*s = SKU(text)

	return nil
}

// Amount is a number with at most two decimals.
type Amount struct {
	text string
}

func (a Amount) String() string {
	if a.text == "" {
		return "0"
	}

	return a.text
}

func (a Amount) MarshalJSON() ([]byte, error) { return []byte(a.String()), nil }

func (a *Amount) UnmarshalJSON(data []byte) error {
	a.text = string(data)

	return nil
}

// RegisterFormats adds the formats of this plugin to the registry.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("sku", new(SKU), func(text string) bool { return strings.HasPrefix(text, "K") })

	return registry.AddNumber("number", "amount", new(Amount), func(text string) bool {
		_, decimals, found := strings.Cut(text, ".")

		return !found || len(decimals) <= 2
	})
}
