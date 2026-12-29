// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package errors holds the Go type of a format, in a package that has the name of a package that generated code imports.
package errors

import "fmt"

// IsCode validates the format "code".
func IsCode(text string) bool { return text != "" && text[0] == 'E' }

// Code is a reference that starts with "E".
type Code string

func (v Code) String() string { return string(v) }

// MarshalText writes the reference.
func (v Code) MarshalText() ([]byte, error) { return []byte(v), nil }

// UnmarshalText reads a reference.
func (v *Code) UnmarshalText(text []byte) error {
	if len(text) == 0 || text[0] != 'E' {
		return fmt.Errorf("must start with E: %q", text)
	}
	*v = Code(text)

	return nil
}
