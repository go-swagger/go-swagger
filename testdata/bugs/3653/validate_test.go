// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"reflect"
	"testing"

	"go.yaml.in/yaml/v3"
)

// TestYAMLKeys checks that yaml.v3 accepts the types with fields that cannot all be inlined: it panics when two fields
// of a struct have the same key.
func TestYAMLKeys(t *testing.T) {
	for _, value := range []any{new(Open), new(SameMap), new(WithSameKey), new(WithPair)} {
		if _, err := yaml.Marshal(value); err != nil {
			t.Errorf("%T: %v", value, err)
		}
	}
}

// TestYAMLInline writes and reads types composed with allOf, generated with --struct-tags yaml.
func TestYAMLInline(t *testing.T) {
	item := Item{Named: Named{Name: "box"}, Size: 2}
	holder := &Holder{Item: &HolderItem{Named: Named{Name: "box"}, Size: 2}}
	withDict := WithDict{Dict: Dict{"k": "v"}, Size: 2}

	for name, c := range map[string]struct {
		value any
		want  string
	}{
		"struct":        {&item, "name: box\nsize: 2\n"},
		"$ref":          {&Config{Item: item}, "name: box\nsize: 2\n"},
		"nested struct": {&Nested{Item: item, Deep: 3}, "name: box\nsize: 2\ndeep: 3\n"},
		"property":      {holder, "item:\n    name: box\n    size: 2\n"},
		"map":           {&withDict, "size: 2\nk: v\n"},

		// not inlined
		"two maps":      {&TwoMaps{Dict: Dict{"k": "v"}, Counts: Counts{"c": 1}}, "counts:\n    c: 1\nk: v\n"},
		"map in struct": {&InDict{WithDict: withDict, Top: 1}, "withdict:\n    size: 2\n    k: v\ntop: 1\n"},
		"same key":      {&SameKey{Named: Named{Name: "a"}, Name: "b"}, "named:\n    name: a\nname: b\n"},
		"list":          {&WithList{List: List{"a"}, Size: 2}, "list:\n    - a\nsize: 2\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := yaml.Marshal(c.value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("expected %q, got %q", c.want, got)
			}

			read := reflect.New(reflect.TypeOf(c.value).Elem()).Interface()
			if err := yaml.Unmarshal(got, read); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(c.value, read) {
				t.Errorf("expected %+v, got %+v", c.value, read)
			}
		})
	}
}
