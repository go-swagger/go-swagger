// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package funcmaps

import (
	"math"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestIntegerBound(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bound  *float64
		goType string
		want   string
	}{
		{"nil bound", nil, "int64", ""},
		{"not an integer type", new(float64(10)), "float64", ""},
		{"small int", new(float64(10)), "int32", "10"},
		{"int64 min", new(float64(math.MinInt64)), "int64", "-9223372036854775808"},
		{"int64 max rounds to 2^63", new(float64(math.MaxInt64)), "int64", ""},
		{"below int64 min", new(-0x1p64), "int64", ""},
		{"exponent form", new(2.592e+06), "int64", "2592000"},
		{"fraction", new(10.5), "int64", ""},
		{"uint64 max rounds to 2^64", new(float64(math.MaxUint64)), "uint64", ""},
		{"largest uint64 below 2^64", new(float64(0x1p64 - 0x1p11)), "uint64", "18446744073709549568"},
		{"negative unsigned", new(float64(-1)), "uint32", ""},
		{"zero unsigned", new(float64(0)), "uint8", "0"},
		{"NaN", new(math.NaN()), "int64", ""},
		{"+Inf", new(math.Inf(1)), "int64", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.EqualT(t, tc.want, integerBound(tc.bound, tc.goType))
		})
	}
}

func TestFormatNumber(t *testing.T) {
	for _, tc := range []struct {
		name string
		n    *float64
		want string
	}{
		{"nil", nil, ""},
		{"zero", new(float64(0)), "0"},
		{"negative zero", new(math.Copysign(0, -1)), "0"},
		{"small integer", new(float64(15)), "15"},
		{"exponent form under %v", new(1e+06), "1000000"},
		{"int64 min", new(float64(math.MinInt64)), "-9223372036854775808"},
		{"int64 max rounds to 2^63", new(float64(math.MaxInt64)), "9223372036854775808"},
		{"uint64 max rounds to 2^64", new(float64(math.MaxUint64)), "18446744073709551616"},
		{"fraction", new(10.5), "10.5"},
		{"small fraction", new(1e-07), "0.0000001"},
		{"huge", new(1e300), "1e+300"},
		{"+Inf", new(math.Inf(1)), "+Inf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.EqualT(t, tc.want, formatNumber(tc.n))
		})
	}
}

func TestIntegerRangeChecks(t *testing.T) {
	t.Run("should skip a maximum no value can exceed", func(t *testing.T) {
		assert.TrueT(t, aboveIntegerRange(new(float64(math.MaxInt64)), "int64"))
		assert.TrueT(t, aboveIntegerRange(new(float64(math.MaxUint64)), "uint64"))
		assert.TrueT(t, aboveIntegerRange(new(math.Inf(1)), "int32"))
	})

	t.Run("should keep a maximum in range", func(t *testing.T) {
		assert.FalseT(t, aboveIntegerRange(nil, "int64"))
		assert.FalseT(t, aboveIntegerRange(new(float64(math.MaxInt64)), "float64"))
		assert.FalseT(t, aboveIntegerRange(new(float64(math.MaxInt64)), "uint64"))
		assert.FalseT(t, aboveIntegerRange(new(10.5), "int32"))
	})

	t.Run("should skip a minimum no value can be lower than", func(t *testing.T) {
		assert.TrueT(t, belowIntegerRange(new(float64(-1)), "uint32"))
		assert.TrueT(t, belowIntegerRange(new(-0.5), "uint64"))
		assert.TrueT(t, belowIntegerRange(new(-0x1p64), "int64"))
	})

	t.Run("should keep a minimum in range", func(t *testing.T) {
		assert.FalseT(t, belowIntegerRange(nil, "int64"))
		assert.FalseT(t, belowIntegerRange(new(float64(math.MinInt64)), "int64"))
		assert.FalseT(t, belowIntegerRange(new(float64(0)), "uint64"))
		assert.FalseT(t, belowIntegerRange(new(float64(-1)), "float32"))
	})
}
