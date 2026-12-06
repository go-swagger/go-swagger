// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	yaml "go.yaml.in/yaml/v3"
)

func TestNullableEmbeddedExternalType(t *testing.T) {
	var zero Stamp

	b, err := json.Marshal(zero)
	if err != nil {
		t.Fatalf("marshal zero Stamp: %v", err)
	}
	if string(b) != "null" {
		t.Fatalf("expected a zero Stamp to marshal as null, got %s", b)
	}

	if err := zero.Validate(nil); err != nil {
		t.Fatalf("validate zero Stamp: %v", err)
	}

	var decoded Stamp
	if err := json.Unmarshal([]byte(`"2024-01-02T03:04:05Z"`), &decoded); err != nil {
		t.Fatalf("unmarshal into a zero Stamp: %v", err)
	}
	if decoded.Time == nil || !decoded.Equal(time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("unexpected decoded Stamp: %v", decoded.Time)
	}

	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil {
		t.Fatalf("unmarshal null into a Stamp: %v", err)
	}
	if decoded.Time != nil {
		t.Fatalf("expected null to reset the embedded value, got %v", decoded.Time)
	}
}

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

func TestJSONStringWithYAMLTags(t *testing.T) {
	balance := int64(42)
	a := Account{Balance: &balance, Rate: 1.5}

	j, err := json.Marshal(a)
	if err != nil {
		t.Fatalf("json marshal: %v", err)
	}
	if string(j) != `{"balance":"42","rate":"1.5"}` {
		t.Fatalf("unexpected json: %s", j)
	}

	y, err := yaml.Marshal(a)
	if err != nil {
		t.Fatalf("yaml marshal: %v", err)
	}

	var back Account
	if err := yaml.Unmarshal(y, &back); err != nil {
		t.Fatalf("yaml unmarshal: %v", err)
	}
	if back.Balance == nil || *back.Balance != 42 || back.Rate != 1.5 {
		t.Fatalf("yaml round trip lost values: %s", y)
	}
}
