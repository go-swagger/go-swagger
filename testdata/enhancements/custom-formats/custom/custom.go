// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package custom holds the Go types of the formats in config.yaml.
package custom

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// Decimal is a decimal number, written in JSON as a number.
type Decimal struct {
	value big.Rat
}

// IsDecimal validates the format "decimal": it has at most 2 decimals.
func IsDecimal(text string) bool {
	_, decimals, _ := strings.Cut(text, ".")

	return len(decimals) <= 2
}

func (d Decimal) String() string {
	return strings.TrimSuffix(strings.TrimRight(d.value.FloatString(6), "0"), ".")
}

// MarshalJSON writes a JSON number.
func (d Decimal) MarshalJSON() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalJSON reads a JSON number.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	if _, ok := d.value.SetString(string(data)); !ok {
		return fmt.Errorf("not a decimal: %s", data)
	}

	return nil
}

// Cmp compares two decimals.
func (d Decimal) Cmp(other Decimal) int {
	return d.value.Cmp(&other.value)
}

// IsMultipleOf tells if d is a multiple of factor.
func (d Decimal) IsMultipleOf(factor Decimal) bool {
	return factor.value.Sign() != 0 && new(big.Rat).Quo(&d.value, &factor.value).IsInt()
}

// SKU is a reference that starts with "K".
type SKU string

func (s SKU) String() string { return string(s) }

// MarshalText writes the reference.
func (s SKU) MarshalText() ([]byte, error) { return []byte(s), nil }

// UnmarshalText rejects a reference that does not start with "K".
func (s *SKU) UnmarshalText(text []byte) error {
	if !strings.HasPrefix(string(text), "K") {
		return errors.New("not a SKU")
	}
	*s = SKU(text)

	return nil
}

// Cents is an amount in cents.
type Cents int64

func (c Cents) String() string { return strconv.FormatInt(int64(c), 10) }

// MarshalJSON writes a JSON number.
func (c Cents) MarshalJSON() ([]byte, error) { return []byte(c.String()), nil }

// UnmarshalJSON reads a JSON integer.
func (c *Cents) UnmarshalJSON(data []byte) error {
	value, err := strconv.ParseInt(string(data), 10, 64)
	*c = Cents(value)

	return err
}

// Timestamp is a time in RFC 822 format, unlike strfmt.DateTime.
type Timestamp struct {
	time.Time
}

func (t Timestamp) String() string { return t.Format(time.RFC822) }

// MarshalText writes the time.
func (t Timestamp) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

// MarshalJSON hides the method of time.Time.
func (t Timestamp) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(t.String())), nil }

// UnmarshalText reads the time.
func (t *Timestamp) UnmarshalText(text []byte) (err error) {
	t.Time, err = time.Parse(time.RFC822, string(text))

	return err
}

// UnmarshalJSON hides the method of time.Time.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	text, err := strconv.Unquote(string(data))
	if err != nil {
		return err
	}

	return t.UnmarshalText([]byte(text))
}
