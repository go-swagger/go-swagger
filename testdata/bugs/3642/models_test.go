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
	"github.com/go-openapi/strfmt"
)

const cat = `{"petType":"Cat","lives":9,` +
	`"toys":[{"label":"ball"}],` +
	`"bowls":{"water":{"size":2}},` +
	`"shelves":[[{"slot":"top"}]],` +
	`"namedToys":[{"label":"mouse"}]}`

// TestHoistedTypesOfABaseType checks that the inline types hoisted from the properties of a base type are declared
// once, and that a subtype reads and writes them.
func TestHoistedTypesOfABaseType(t *testing.T) {
	// the hoisted types are declared: this file does not build otherwise
	var (
		_ PetToysItems0
		_ PetBowlsAnon
		_ PetShelvesItems0
		_ Toy
	)

	t.Run("a subtype reads back what it writes", func(t *testing.T) {
		value, err := UnmarshalPet(bytes.NewBufferString(cat), runtime.JSONConsumer())
		if err != nil {
			t.Fatal(err)
		}
		c, ok := value.(*Cat)
		if !ok {
			t.Fatalf("want a *Cat, got %T", value)
		}
		if c.Toys()[0].Label != "ball" || c.Bowls()["water"].Size != 2 || c.Shelves()[0][0].Slot != "top" ||
			c.NamedToys()[0].Label != "mouse" {
			t.Fatalf("lost a value: %#v", c)
		}
		if err := c.Validate(strfmt.Default); err != nil {
			t.Fatalf("unexpected validation error: %v", err)
		}

		out, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		var want, got any
		if err := json.Unmarshal([]byte(cat), &want); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		w, _ := json.Marshal(want)
		g, _ := json.Marshal(got)
		if string(w) != string(g) {
			t.Fatalf("round trip:\n want %s\n got  %s", w, g)
		}
	})

	for name, input := range map[string]string{
		"toys.0.label":      `{"petType":"Cat","toys":[{"label":"b"}]}`,
		"bowls.water.size":  `{"petType":"Cat","bowls":{"water":{"size":-1}}}`,
		"namedToys.0.label": `{"petType":"Cat","namedToys":[{"label":"m"}]}`,
	} {
		t.Run("validates "+name, func(t *testing.T) {
			value, err := UnmarshalPet(bytes.NewBufferString(input), runtime.JSONConsumer())
			if err != nil {
				t.Fatal(err)
			}
			err = value.Validate(strfmt.Default)
			if err == nil || !strings.Contains(err.Error(), name+" in body should be") {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
