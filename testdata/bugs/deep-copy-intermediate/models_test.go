// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/go-openapi/runtime"
)

// TestDeepCopyIntermediate copies values of a root, an intermediate and a leaf type, and checks that the copies hold
// the same values and share no slice with the original.
func TestDeepCopyIntermediate(t *testing.T) {
	for _, input := range []string{
		`{"kind":"Animal","tags":["a"]}`,
		`{"kind":"Mammal","tags":["a"],"legs":[4]}`,
		`{"kind":"Dog","tags":["a"],"legs":[4],"bark":"woof"}`,
		`{"kind":"Bird","tags":["a"],"wings":2}`,
		`{"kind":"Ally","tags":["a"]}`,
		`{"kind":"Puppy","tags":["a"],"name":"p"}`,
	} {
		t.Run(input, func(t *testing.T) {
			value, err := UnmarshalAnimal(bytes.NewBufferString(input), runtime.JSONConsumer())
			if err != nil {
				t.Fatal(err)
			}

			zoo := &Zoo{}
			zoo.SetStar(value)
			zoo.SetAll([]Animal{value})
			if mammal, ok := value.(Mammal); ok {
				zoo.SetMammals([]Mammal{mammal})
			}
			copied := zoo.DeepCopy()

			want, err := json.Marshal(zoo)
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(copied)
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != string(got) {
				t.Fatalf("copy:\n want %s\n got  %s", want, got)
			}

			if copied.Star() == value || copied.All()[0] == value {
				t.Fatalf("%T: the copy shares the value", value)
			}
			copied.Star().Tags()[0] = "changed"
			copied.All()[0].Tags()[0] = "changed"
			if value.Tags()[0] != "a" {
				t.Fatalf("%T: the copy shares the tags", value)
			}
			if mammal, ok := value.(Mammal); ok {
				copied.Mammals()[0].Legs()[0] = 0
				if mammal.Legs()[0] != 4 {
					t.Fatalf("%T: the copy shares the legs", value)
				}
			}
		})
	}
}
