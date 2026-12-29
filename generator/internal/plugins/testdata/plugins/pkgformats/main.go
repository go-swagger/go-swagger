// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command pkgformats is a plugin that registers Go types from packages with conflicting names.
package main

import (
	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/testdata/enhancements/custom-formats/custom"
	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/errors"
	parts "github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/parts/custom"
)

// RegisterFormats adds a number format and two string formats to the registry.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	startsWith := func(first byte) strfmt.Validator {
		return func(text string) bool { return text != "" && text[0] == first }
	}
	registry.Add("code", new(errors.Code), startsWith('E'))
	registry.Add("part", new(parts.Part), startsWith('P'))

	return registry.AddNumber("number", "decimal", new(custom.Decimal), custom.IsDecimal)
}
