// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"
)

// TestNestedArrayEnum validates enums on the items of nested arrays, at every depth.
func TestNestedArrayEnum(t *testing.T) {
	red, blue := BoardGridItemsRed, "blue"

	valid := []*Board{
		{Grid: [][]string{{BoardGridItemsRed, BoardGridItemsGreen}, {}}},
		{Cube: [][][]int64{{{1, 2}, {2}}}},
		{Sparse: [][]*string{{&red, nil}}},
	}
	for i, b := range valid {
		if err := b.Validate(strfmt.Default); err != nil {
			t.Errorf("valid board %d: unexpected error: %v", i, err)
		}
	}

	invalid := []struct {
		board *Board
		path  string
	}{
		{&Board{Grid: [][]string{{"red"}, {"red", "blue"}}}, "grid.1.1"},
		{&Board{Cube: [][][]int64{{{1}, {2, 3}}}}, "cube.0.1.1"},
		{&Board{Sparse: [][]*string{{&red, &blue}}}, "sparse.0.1"},
	}
	for _, c := range invalid {
		err := c.board.Validate(strfmt.Default)
		if err == nil || !strings.Contains(err.Error(), c.path) {
			t.Errorf("expected an enum error at %s, got: %v", c.path, err)
		}
	}

	if err := (Grid{{GridItemsGreen}}).Validate(strfmt.Default); err != nil {
		t.Errorf("valid grid: unexpected error: %v", err)
	}
	if err := (Grid{{"green", "blue"}}).Validate(strfmt.Default); err == nil || !strings.Contains(err.Error(), "0.1") {
		t.Errorf("expected an enum error at 0.1, got: %v", err)
	}
}
