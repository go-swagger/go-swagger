// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// TestTwoBaseTypes decodes a definition with two base types: each member holds a value of its own hierarchy.
func TestTwoBaseTypes(t *testing.T) {
	for _, c := range []struct {
		input   string
		pet     string
		toy     string
		invalid bool
	}{
		{input: `{"petType":"Pet","toyType":"Toy"}`, pet: "*models.pet", toy: "*models.toy"},
		{input: `{"packSize":3,"petType":"Dog","size":2,"toyType":"Ball"}`, pet: "*models.Dog", toy: "*models.Ball"},
		{input: `{"petType":"RoboDog","toyType":"RoboDog"}`, invalid: true}, // RoboDog belongs to neither hierarchy
		{input: `{"toyType":"Toy"}`, invalid: true},
	} {
		t.Run(c.input, func(t *testing.T) {
			robot := &RoboDog{}
			err := json.Unmarshal([]byte(c.input), robot)
			if c.invalid {
				if err == nil {
					t.Fatalf("decoded %s", c.input)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%T %T", robot.Pet, robot.Toy); got != c.pet+" "+c.toy {
				t.Fatalf("got %s, want %s %s", got, c.pet, c.toy)
			}
			if err := robot.Validate(strfmt.Default); err != nil {
				t.Fatal(err)
			}
			assertRoundTrip(t, c.input, robot)

			kennel := &Kennel{}
			input := `{"robot":` + c.input + `,"robots":[` + c.input + `]}`
			if err := json.Unmarshal([]byte(input), kennel); err != nil {
				t.Fatal(err)
			}
			if err := kennel.Validate(strfmt.Default); err != nil {
				t.Fatal(err)
			}
			assertRoundTrip(t, input, kennel)
		})
	}

	if _, err := UnmarshalPet(bytes.NewBufferString(`{"petType":"RoboDog"}`), runtime.JSONConsumer()); err == nil {
		t.Fatal("UnmarshalPet decoded RoboDog, which is out of its hierarchy")
	}
}

func assertRoundTrip(t *testing.T, input string, value any) {
	t.Helper()

	out, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(want) != fmt.Sprint(got) {
		t.Fatalf("round trip:\n want %s\n got  %s", input, out)
	}
}
