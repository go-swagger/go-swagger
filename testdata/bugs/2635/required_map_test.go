// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"testing"

	"github.com/go-openapi/strfmt"
)

func TestRequiredMapValues(t *testing.T) {
	valid := []string{
		`{"template_data": {}}`,
		`{"template_data": {"some_field": ""}}`,
		`{"template_data": {"some_field": 0}}`,
		`{"template_data": {"some_field": false}}`,
		`{"template_data": {"some_field": {}}}`,
		`{"template_data": {"some_field": []}}`,
		`{"template_data": {"some_field": {"a": 1}}}`,
	}
	for _, body := range valid {
		var m Model
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatalf("%s: unmarshal: %v", body, err)
		}
		if err := m.Validate(strfmt.Default); err != nil {
			t.Errorf("%s: expected valid, got: %v", body, err)
		}
	}

	invalid := []string{
		`{}`,
		`{"template_data": null}`,
		`{"template_data": {"some_field": null}}`,
	}
	for _, body := range invalid {
		var m Model
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatalf("%s: unmarshal: %v", body, err)
		}
		if err := m.Validate(strfmt.Default); err == nil {
			t.Errorf("%s: expected a validation error", body)
		}
	}
}
