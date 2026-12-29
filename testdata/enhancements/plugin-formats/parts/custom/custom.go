// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package custom holds the Go type of a format, in a package that has the same name as another one.
package custom

import "fmt"

// Part is a reference that starts with "P".
type Part string

func (v Part) String() string { return string(v) }

// MarshalText writes the reference.
func (v Part) MarshalText() ([]byte, error) { return []byte(v), nil }

// UnmarshalText reads a reference.
func (v *Part) UnmarshalText(text []byte) error {
	if len(text) == 0 || text[0] != 'P' {
		return fmt.Errorf("must start with P: %q", text)
	}
	*v = Part(text)

	return nil
}
