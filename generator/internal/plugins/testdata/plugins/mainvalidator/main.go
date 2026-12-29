// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command mainvalidator is a plugin with a validator that generated code can't import.
package main

import (
	"net/netip"

	"github.com/go-openapi/strfmt"
)

// IsAddr validates an IP address.
func IsAddr(text string) bool {
	_, err := netip.ParseAddr(text)

	return err == nil
}

// RegisterFormats adds the ip-addr format to the registry.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("ip-addr", new(netip.Addr), IsAddr)

	return nil
}
