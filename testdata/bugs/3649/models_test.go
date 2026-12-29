// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// the fields have the types of the packages that the models import
var _ = Event{
	Start:      new(strfmt.DateTime),
	At:         strfmt.DateTime{},
	SameAlias:  strfmt.DateTime{},
	OtherAlias: strfmt.DateTime{},
	Moment:     strfmt.DateTime{},
	Wrapped:    Wrapped{DateTime: strfmt.DateTime{}},
	List:       []strfmt.DateTime{},
	ByName:     map[string]strfmt.DateTime{},
	Native:     strfmt.DateTime{},
	Failure:    errors.Validation{},
	File:       runtime.File{},
}

func TestRoundTrip(t *testing.T) {
	const at = "2026-12-29T10:20:30.000Z"

	var event Event
	doc := strings.ReplaceAll(`{"start":AT,"at":AT,"sameAlias":AT,"otherAlias":AT,"moment":AT,"wrapped":AT,"list":[AT],"byName":{"a":AT}}`,
		"AT", `"`+at+`"`)
	if err := json.Unmarshal([]byte(doc), &event); err != nil {
		t.Fatal(err)
	}
	if err := event.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}

	for name, got := range map[string]strfmt.DateTime{
		"start": *event.Start, "at": event.At, "sameAlias": event.SameAlias, "otherAlias": event.OtherAlias,
		"moment": event.Moment, "wrapped": event.Wrapped.DateTime, "list": event.List[0], "byName": event.ByName["a"],
	} {
		if got.String() != at {
			t.Errorf("%s: got %s, want %s", name, got, at)
		}
	}
}

func TestRequired(t *testing.T) {
	err := new(Event).Validate(strfmt.Default)
	if err == nil || !strings.Contains(err.Error(), "start in body is required") {
		t.Errorf("got %v, want an error on start", err)
	}
}
