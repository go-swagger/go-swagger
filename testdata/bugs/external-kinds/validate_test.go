// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"context"
	"errors"
	"testing"

	"github.com/go-openapi/strfmt"
)

var errLevel = errors.New("bad level")

type LevelType string

func (l LevelType) Validate(strfmt.Registry) error {
	if l == "bad" {
		return errLevel
	}

	return nil
}

func (l LevelType) ContextValidate(context.Context, strfmt.Registry) error { return nil }

type LevelsType []string

func (l LevelsType) Validate(strfmt.Registry) error {
	if len(l) > 1 {
		return errLevel
	}

	return nil
}

func (l LevelsType) ContextValidate(context.Context, strfmt.Registry) error { return nil }

type DateType struct{ Bad bool }

func (d DateType) Validate(strfmt.Registry) error {
	if d.Bad {
		return errLevel
	}

	return nil
}

func (d DateType) ContextValidate(context.Context, strfmt.Registry) error { return nil }

func TestValidate(t *testing.T) {
	type validatable interface{ Validate(strfmt.Registry) error }

	for name, value := range map[string]validatable{
		"array":              &Holder{Levels: LevelsType{"a"}},
		"map":                &Holder{Index: map[string]LevelType{"a": "good"}},
		"allOf, with format": &Dated{},
	} {
		if err := value.Validate(strfmt.Default); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

	for name, value := range map[string]validatable{
		"array":              &Holder{Levels: LevelsType{"a", "b"}},
		"map":                &Holder{Index: map[string]LevelType{"a": "bad"}},
		"map, by alias":      &Holder{IndexRef: map[string]LevelRef{"a": "bad"}},
		"nested map":         &Holder{Nested: map[string]map[string]LevelType{"a": {"b": "bad"}}},
		"allOf, with format": &Dated{DateType: DateType{Bad: true}},
	} {
		if err := value.Validate(strfmt.Default); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
