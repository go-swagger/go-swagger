// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command netformats is a plugin that registers a format whose Go type generated code can import.
package main

import (
	"net/netip"

	"github.com/go-openapi/strfmt"
)

// RegisterFormats adds the ip-addr format to the registry.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	isAddr := func(text string) bool {
		_, err := netip.ParseAddr(text)

		return err == nil
	}
	registry.Add("ip-addr", new(netip.Addr), isAddr)
	registry.Add("sku", new(netip.Addr), isAddr)

	return nil
}
