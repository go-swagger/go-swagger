// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
)

// TestPolymorphicAdditionalProperties checks that a subtype keeps the keys that no type of its hierarchy declares,
// in one map, whichever type allows additionalProperties.
func TestPolymorphicAdditionalProperties(t *testing.T) {
	t.Run("the base type allows additionalProperties", func(t *testing.T) {
		const input = `{"type":"Component","id":"i","name":"n","extra":42}`

		value, err := UnmarshalObject(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		component, ok := value.(*Component)
		if !ok {
			t.Fatalf("expected a *Component, got %T", value)
		}
		if len(component.ObjectAdditionalProperties) != 1 || component.ObjectAdditionalProperties["extra"] == nil {
			t.Fatalf("expected only extra in the map, got %v", component.ObjectAdditionalProperties)
		}
		assertSameJSON(t, input, component)
	})

	t.Run("an inline member of the subtype allows additionalProperties", func(t *testing.T) {
		const input = `{"kind":"Circle","radius":"r","extra":42}`

		value, err := UnmarshalShape(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		circle, ok := value.(*Circle)
		if !ok {
			t.Fatalf("expected a *Circle, got %T", value)
		}
		if circle.Radius != "r" || len(circle.CircleAO1P1.CircleAO1P1) != 1 || circle.CircleAO1P1.CircleAO1P1["extra"] != 42 {
			t.Fatalf("unexpected circle: %+v", circle)
		}
		assertSameJSON(t, input, circle)
	})

	t.Run("the subtype and its inline member allow additionalProperties: the subtype keeps the keys", func(t *testing.T) {
		const input = `{"kind":"Square","side":2,"extra":"s"}`

		value, err := UnmarshalShape(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		square, ok := value.(*Square)
		if !ok {
			t.Fatalf("expected a *Square, got %T", value)
		}
		if square.Side != 2 || len(square.Square) != 1 || square.Square["extra"] != "s" || len(square.SquareAO1P1.SquareAO1P1) != 0 {
			t.Fatalf("unexpected square: %+v", square)
		}
		assertSameJSON(t, input, square)
	})

	t.Run("the subtype allows additionalProperties next to allOf", func(t *testing.T) {
		const input = `{"eventType":"Click","x":3,"extra":"s"}`

		value, err := UnmarshalEvent(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		click, ok := value.(*Click)
		if !ok {
			t.Fatalf("expected a *Click, got %T", value)
		}
		if click.X != 3 || len(click.Click) != 1 || click.Click["extra"] != "s" {
			t.Fatalf("unexpected click: %+v", click)
		}
		assertSameJSON(t, input, click)
	})

	t.Run("the base type and the subtype allow additionalProperties: the subtype keeps the keys", func(t *testing.T) {
		const input = `{"species":"Dog","bark":"woof","extra":7}`

		value, err := UnmarshalAnimal(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		dog, ok := value.(*Dog)
		if !ok {
			t.Fatalf("expected a *Dog, got %T", value)
		}
		if len(dog.Dog) != 1 || dog.Dog["extra"] != 7 || len(dog.AnimalAdditionalProperties) != 0 {
			t.Fatalf("unexpected dog: %+v", dog)
		}
		assertSameJSON(t, input, dog)
	})

	t.Run("a value of the wrong type for the map is an error", func(t *testing.T) {
		const input = `{"species":"Dog","bark":"woof","extra":"x"}`

		_, err := UnmarshalAnimal(bytes.NewBufferString(input), runtime.JSONConsumer())
		if err == nil || !strings.Contains(err.Error(), "cannot unmarshal string") {
			t.Fatalf("expected a decoding error, got %v", err)
		}
	})

	t.Run("properties of a holder", func(t *testing.T) {
		const input = `{
			"object":{"type":"Component","name":"n","e1":1},
			"shapes":[{"kind":"Circle","radius":"r","e2":2}],
			"events":{"k":{"eventType":"Click","x":1,"e3":"s"}},
			"animal":{"species":"Puppy","age":2,"e4":true}
		}`

		var holder Holder
		if err := json.Unmarshal([]byte(input), &holder); err != nil {
			t.Fatal(err)
		}
		if _, ok := holder.Animal().(*Puppy); !ok {
			t.Fatalf("expected a *Puppy, got %T", holder.Animal())
		}
		assertSameJSON(t, input, holder)
	})
}

func assertSameJSON(t *testing.T, expected string, value any) {
	t.Helper()

	actual, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(actual, &got); err != nil {
		t.Fatal(err)
	}
	wantJSON, _ := json.Marshal(want)
	gotJSON, _ := json.Marshal(got)
	if string(wantJSON) != string(gotJSON) {
		t.Fatalf("expected %s, got %s", expected, actual)
	}
}
