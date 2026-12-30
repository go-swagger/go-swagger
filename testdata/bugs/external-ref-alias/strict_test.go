// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"strings"
	"testing"
)

// With --strict-additional-properties, a struct that embeds an external type rejects the keys that this type ignores.
func TestStrict(t *testing.T) {
	const (
		known   = `{"Host":"example.com"}`
		unknown = `{"Host":"example.com","Hots":"typo"}`
	)

	for name, value := range map[string]any{
		"URLRef":         new(URLRef),
		"URLRefRef":      new(URLRefRef),
		"ComposedURLRef": new(ComposedURLRef),
	} {
		if err := json.Unmarshal([]byte(known), value); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if err := json.Unmarshal([]byte(unknown), value); err == nil || !strings.Contains(err.Error(), `unknown field "Hots"`) {
			t.Errorf("%s: got %v, want an error on Hots", name, err)
		}
	}

	var holder Holder
	if err := json.Unmarshal([]byte(`{"url":`+unknown+`}`), &holder); err == nil || !strings.Contains(err.Error(), `unknown field "Hots"`) {
		t.Errorf("Holder: got %v, want an error on Hots", err)
	}

	// additionalProperties: true
	var open OpenURLRef
	if err := json.Unmarshal([]byte(unknown), &open); err != nil || open.Host != "example.com" {
		t.Errorf("OpenURLRef: got %+v, %v", open, err)
	}

	// time.Time has its own UnmarshalJSON
	var stamp StampRef
	if err := json.Unmarshal([]byte(`"2020-01-02T03:04:05Z"`), &stamp); err != nil || stamp.Year() != 2020 {
		t.Errorf("StampRef: got %+v, %v", stamp, err)
	}
}
