// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package addr holds the validator of a format with a Go type of the standard library.
package addr

import "net/netip"

// IsPrivate validates an IP address of a private network. The Go type, netip.Addr, reads any address.
func IsPrivate(text string) bool {
	addr, err := netip.ParseAddr(text)

	return err == nil && addr.IsPrivate()
}
