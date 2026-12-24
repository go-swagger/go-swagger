// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"reflect"
	"testing"
	"time"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/testdata/enhancements/deep-copy/ext"
)

// newItem returns an Item with a value in each property that holds a reference.
func newItem() *Item {
	id := int64(1)
	nickname := "nickname"
	when := strfmt.Date(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC))
	p0 := 1.5
	buffer := ext.Buffer("buffer ref")

	dog := &Dog{Toys: []string{"ball"}}
	dog.SetTags([]string{"tag"})
	friend := &Dog{Toys: []string{"stick"}}
	dog.SetFriend(friend)

	item := &Item{
		ID:            &id,
		Name:          "item",
		Nickname:      &nickname,
		When:          &when,
		Payload:       strfmt.Base64("payload"),
		Tags:          []string{"tag"},
		Matrix:        [][]int64{{1, 2}},
		Labels:        map[string]string{"key": "value"},
		Children:      []*Child{{Name: "child", Scores: []float64{1}}, nil},
		ChildByName:   map[string]Child{"child": {Scores: []float64{2}}},
		Child:         &Child{Scores: []float64{3}},
		OptionalChild: nil,
		Value:         Value{Raw: []string{"raw"}},
		Anything:      map[string]any{"key": []any{"value"}},
		Point:         Point{P0: &p0, P1: []string{"p1"}},
		Extra:         &Extra{Extra: map[string][]string{"key": {"value"}}},
		Names:         Names{"name"},
		Dictionary:    Dictionary{"key": {"value"}},
		Buffer:        ext.Buffer("buffer"),
		BufferRef:     &buffer,
		Plain:         ext.Plain{Values: []string{"shared"}},
	}
	item.SetPet(dog)
	item.SetPetList([]Pet{&Dog{Toys: []string{"bone"}}, nil})

	return item
}

func TestDeepCopy(t *testing.T) {
	item := newItem()
	want := newItem()

	copied := item.DeepCopy()
	if !reflect.DeepEqual(item, copied) {
		t.Fatalf("the copy differs from the original:\n%#v\n%#v", item, copied)
	}

	// change every reference held by the copy
	*copied.ID = 2
	*copied.Nickname = "changed"
	*copied.When = strfmt.Date(time.Time{})
	copied.Payload[0] = 'X'
	copied.Tags[0] = "changed"
	copied.Matrix[0][0] = 9
	copied.Labels["key"] = "changed"
	copied.Children[0].Scores[0] = 9
	copied.ChildByName["child"].Scores[0] = 9
	copied.Child.Scores[0] = 9
	copied.Value.Raw[0] = "changed"
	copied.Anything.(map[string]any)["key"].([]any)[0] = "changed"
	*copied.Point.P0 = 9
	copied.Point.P1[0] = "changed"
	copied.Extra.Extra["key"][0] = "changed"
	copied.Names[0] = "changed"
	copied.Dictionary["key"][0] = "changed"
	copied.Buffer[0] = 'X'
	(*copied.BufferRef)[0] = 'X'
	dog := copied.Pet().(*Dog)
	dog.Toys[0] = "changed"
	dog.Tags()[0] = "changed"
	dog.Friend().(*Dog).Toys[0] = "changed"
	copied.PetList()[0].(*Dog).Toys[0] = "changed"

	// Plain has no deep copy method: the copy shares its slice
	if &copied.Plain.Values[0] != &item.Plain.Values[0] {
		t.Error("an external type with no deep copy method should be assigned")
	}

	if !reflect.DeepEqual(item, want) {
		t.Errorf("changing the copy changed the original:\n%#v\n%#v", item, want)
	}
}

func TestDeepCopyComposed(t *testing.T) {
	composed := &Composed{Child: Child{Scores: []float64{1}}, Notes: []string{"note"}}
	copied := composed.DeepCopy()
	copied.Scores[0] = 9
	copied.Notes[0] = "changed"

	if composed.Scores[0] != 1 || composed.Notes[0] != "note" {
		t.Errorf("changing the copy changed the original: %#v", composed)
	}
}

func TestDeepCopyNil(t *testing.T) {
	var item *Item
	if item.DeepCopy() != nil {
		t.Error("the copy of a nil *Item should be nil")
	}

	var names Names
	if names.DeepCopy() != nil {
		t.Error("the copy of a nil Names should be nil")
	}

	if deepCopyPet(nil) != nil {
		t.Error("the copy of a nil Pet should be nil")
	}
}
