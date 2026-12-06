// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"strings"
	"testing"
)

func TestBaseTypeArrayWithNilElement(t *testing.T) {
	var k Kennel
	k.SetPets([]Pet{&Dog{}, nil})

	err := k.Validate(nil)
	if err == nil {
		t.Fatal("expected a nil element to fail validation")
	}
	if !strings.Contains(err.Error(), "pets.1 in body is required") {
		t.Fatalf("unexpected validation error: %v", err)
	}
}
