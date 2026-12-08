// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package funcmaps

import (
	"math"
	"strconv"
	"strings"
)

// The ranges of the integer validators as float64: math.MaxInt64 and math.MaxUint64 round up to these powers of 2.
const (
	twoPow63 = 0x1p63
	twoPow64 = 0x1p64
)

// integerRange returns the range [lo, hi) of the integer validator used for goType:
// validate.MinimumInt and MaximumInt take an int64, MinimumUint and MaximumUint a uint64.
//
// ok is false when goType is not an integer type.
func integerRange(goType string) (lo, hi float64, ok bool) {
	switch {
	case strings.HasPrefix(goType, "int"):
		return -twoPow63, twoPow63, true
	case strings.HasPrefix(goType, "uint"):
		return 0, twoPow64, true
	default:
		return 0, 0, false
	}
}

// integerBound returns bound as an integer literal for the integer validator of goType.
//
// It returns "" when bound is not an integer, or falls outside the range of the validator:
// the template then uses the float64 validator.
func integerBound(bound *float64, goType string) string {
	lo, hi, ok := integerRange(goType)
	if !ok || bound == nil {
		return ""
	}

	v := *bound
	if math.Trunc(v) != v || v < lo || v >= hi {
		return ""
	}

	// strconv.FormatFloat prints the shortest decimal that parses back to v, padded with zeros:
	// -2^63 would print as -9223372036854776000, which overflows int64. The conversion is exact.
	if lo < 0 {
		return strconv.FormatInt(int64(v), 10)
	}

	return strconv.FormatUint(uint64(v), 10)
}

// aboveIntegerRange returns true when no value of goType can exceed maximum, so the check is always met.
func aboveIntegerRange(maximum *float64, goType string) bool {
	_, hi, ok := integerRange(goType)

	return ok && maximum != nil && *maximum >= hi
}

// belowIntegerRange returns true when no value of goType can be lower than minimum, so the check is always met.
func belowIntegerRange(minimum *float64, goType string) bool {
	lo, _, ok := integerRange(goType)

	return ok && minimum != nil && *minimum < lo
}
