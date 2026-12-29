// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

func equalJSON(t *testing.T, want string, value any) {
	t.Helper()

	got, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if err := json.Unmarshal([]byte(want), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(got, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("got %s, want %s", got, want)
	}
}

// TestRoundTrip checks that each property keeps its own JSON key.
func TestRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		value any
		data  string
	}{
		{new(Plain), `{"my-prop":"abc","my_prop":3,"myProp2":true}`},
		{new(Inline), `{"my-prop":{"a":"x"},"my_prop":{"b":3},"my.prop":[{"c":"d"}],"my-enum":"one","my_enum":"two"}`},
		{new(Composed), `{"other":"o","my-prop":"abc","my_prop":3,"my.prop":["d"]}`},
		{new(GoName), `{"my-prop":"abc","z":3}`},
		{new(Dog), `{"my_kind":"Dog","my-kind":"k","my-prop":"abc","my_prop":[{"my_kind":"Animal","my-kind":"n","my-prop":"d","my_prop":[]}],"myProp2":"m","bark-1":"w","bark_1":4}`},
	} {
		if err := json.Unmarshal([]byte(tc.data), tc.value); err != nil {
			t.Errorf("%T: %v", tc.value, err)

			continue
		}
		equalJSON(t, tc.data, tc.value)
		if err := tc.value.(runtime.Validatable).Validate(strfmt.Default); err != nil {
			t.Errorf("%T: %v", tc.value, err)
		}
	}
}

func TestFields(t *testing.T) {
	plain := Plain{MyProp: "abc", MyProp2: true}
	err := plain.Validate(strfmt.Default)
	if err == nil || !strings.Contains(err.Error(), "my_prop") {
		t.Errorf("expected an error on the required my_prop, got %v", err)
	}

	goName := GoName{MyProp: 3, MyProp2: "abc"}
	equalJSON(t, `{"my-prop":"abc","z":3}`, goName)

	enums := Inline{MyEnum: InlineMyEnumOne, MyEnum2: InlineMyEnum2Two}
	if err := enums.Validate(strfmt.Default); err != nil {
		t.Error(err)
	}

	var animal Animal = new(Dog)
	if animal.MyKind() != "Dog" {
		t.Errorf("got the discriminator %q", animal.MyKind())
	}
	animal.SetMyKind2("k")
	if animal.MyKind2() != "k" {
		t.Errorf("got %q", animal.MyKind2())
	}
}
