// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package models

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/go-openapi/runtime"
)

func TestChildTypeRoundTrip(t *testing.T) {
	raw := []byte(`{"type":"childType","id":"abc","parentProp":"p","childProp":"c"}`)
	got, err := UnmarshalParentType(bytes.NewReader(raw), runtime.JSONConsumer())
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	child, ok := got.(*ChildType)
	if !ok {
		t.Fatalf("got %T, want *ChildType", got)
	}
	if child.ID() != "abc" {
		t.Fatalf("id=%q", child.ID())
	}
	if child.ParentProp() != "p" {
		t.Fatalf("parentProp=%q", child.ParentProp())
	}
	if child.ChildProp != "c" {
		t.Fatalf("childProp=%q", child.ChildProp)
	}
	if child.Type() != "childType" {
		t.Fatalf("type=%q", child.Type())
	}

	encoded, err := json.Marshal(child)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	again, err := UnmarshalParentType(bytes.NewReader(encoded), runtime.JSONConsumer())
	if err != nil {
		t.Fatalf("re-unmarshal %s: %v", encoded, err)
	}
	roundTripped, ok := again.(*ChildType)
	if !ok {
		t.Fatalf("got %T, want *ChildType", again)
	}
	if roundTripped.ID() != "abc" || roundTripped.ParentProp() != "p" || roundTripped.ChildProp != "c" {
		t.Fatalf("round trip lost fields: json=%s", encoded)
	}

	var asInterface ParentType = child
	if asInterface.Type() != "childType" {
		t.Fatalf("interface type=%q", asInterface.Type())
	}
}
