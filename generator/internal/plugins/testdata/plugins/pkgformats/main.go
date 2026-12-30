// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command pkgformats is a plugin that registers Go types from packages with conflicting names.
package main

import (
	"net/netip"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/testdata/enhancements/custom-formats/custom"
	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/addr"
	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/errors"
	parts "github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/parts/custom"
)

// RegisterFormats adds a number format and three string formats to the registry.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("code", new(errors.Code), errors.IsCode)
	registry.Add("part", new(parts.Part), parts.IsPart)
	registry.Add("private-ip", new(netip.Addr), addr.IsPrivate)

	return registry.AddNumber("number", "decimal", new(custom.Decimal), custom.IsDecimal)
}
