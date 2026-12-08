// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"strings"
	"testing"
	"time"
)

func TestExternalTypeNoValidationSkipsFormat(t *testing.T) {
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

	t.Run("should accept valid values", func(t *testing.T) {
		e := Event{At: &now, When: now}
		if err := e.Validate(nil); err != nil {
			t.Fatalf("unexpected validation error: %v", err)
		}
	})

	t.Run("should still check required", func(t *testing.T) {
		e := Event{When: now}
		err := e.Validate(nil)
		if err == nil || !strings.Contains(err.Error(), "at in body is required") {
			t.Fatalf("expected the required at to be checked, got: %v", err)
		}
	})
}
