// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"math"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestIntegerBounds(t *testing.T) {
	valid := []struct {
		name   string
		bounds Bounds
	}{
		{"int64 max", Bounds{Limits: ptr[int64](math.MaxInt64)}},
		{"int64 min", Bounds{Limits: ptr[int64](math.MinInt64)}},
		{"exclusive min above int64 min", Bounds{ExclusiveMin: math.MinInt64 + 1}},
		{"uint64 max", Bounds{Huge: math.MaxUint64}},
		{"unsigned above a negative min", Bounds{NegativeUnsigned: 5}},
		{"fraction low", Bounds{Fraction: 1}},
		{"fraction high", Bounds{Fraction: 10}},
		{"fraction exclusive low", Bounds{FractionExclusive: 1}},
		{"fraction exclusive high", Bounds{FractionExclusive: 10}},
	}
	for _, tc := range valid {
		t.Run("should accept "+tc.name, func(t *testing.T) {
			if err := tc.bounds.Validate(nil); err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}

	invalid := []struct {
		name   string
		bounds Bounds
	}{
		{"exclusive int64 min", Bounds{ExclusiveMin: math.MinInt64}},
		{"fraction below", Bounds{Fraction: -1}},
		{"fraction above", Bounds{Fraction: 11}},
		{"fraction exclusive above", Bounds{FractionExclusive: 11}},
	}
	for _, tc := range invalid {
		t.Run("should reject "+tc.name, func(t *testing.T) {
			if err := tc.bounds.Validate(nil); err == nil {
				t.Fatal("expected a validation error")
			}
		})
	}
}
