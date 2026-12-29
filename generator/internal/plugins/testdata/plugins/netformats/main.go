// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command netformats is a plugin that registers a format whose Go type generated code can import.
package main

import (
	"net/netip"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/addr"
)

// RegisterFormats adds the ip-addr format to the registry.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("ip-addr", new(netip.Addr), addr.IsPrivate)
	registry.Add("sku", new(netip.Addr), addr.IsPrivate)

	return nil
}
