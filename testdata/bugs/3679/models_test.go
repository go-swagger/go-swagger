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

	"github.com/go-openapi/strfmt"
)

const dog = `{"kind":"Dog","bark":"woof"}`

// TestPolymorphicInInlineAllOf checks that a property declared as an inline allOf, with a member holding polymorphic
// values, reads back what it writes and validates its subtypes.
func TestPolymorphicInInlineAllOf(t *testing.T) {
	for name, input := range map[string]string{
		"stock":          `{"stock":{"pets":[` + dog + `]}}`,
		"inlineOne":      `{"inlineOne":{"one":` + dog + `}}`,
		"inlineMany":     `{"inlineMany":{"many":[` + dog + `]}}`,
		"inlineMap":      `{"inlineMap":{"byName":{"rex":` + dog + `}}}`,
		"inlineGrid":     `{"inlineGrid":{"grid":[[` + dog + `]]}}`,
		"inlineRequired": `{"inlineRequired":{"one":` + dog + `}}`,
		"inlineNested":   `{"inlineNested":{"many":[` + dog + `]}}`,
		"inlineMixed":    `{"inlineMixed":{"label":"l","many":[` + dog + `],"note":"n"}}`,
		"namedMember":    `{"namedMember":{"one":` + dog + `,"many":[` + dog + `],"byName":{"rex":` + dog + `},"grid":[[` + dog + `]]}}`,
		"plainInline":    `{"plainInline":{"label":"l"}}`,
		"inlineInItems":  `{"inlineInItems":[{"many":[` + dog + `]}]}`,
		"inlineInMap":    `{"inlineInMap":{"a":{"many":[` + dog + `]}}}`,
	} {
		t.Run("Shop."+name, func(t *testing.T) {
			var shop Shop
			roundTrip(t, input, &shop)
			if err := shop.Validate(strfmt.Default); err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}

	t.Run("TopInline", func(t *testing.T) {
		roundTrip(t, `{"many":[`+dog+`],"one":`+dog+`}`, &TopInline{})
	})

	t.Run("TopMixed", func(t *testing.T) {
		roundTrip(t, `{"one":`+dog+`,"many":[`+dog+`],"byName":{"rex":`+dog+`},"grid":[[`+dog+`]],"more":[`+dog+`]}`, &TopMixed{})
	})

	t.Run("decodes the subtype", func(t *testing.T) {
		var shop Shop
		if err := json.Unmarshal([]byte(`{"stock":{"pets":[`+dog+`]}}`), &shop); err != nil {
			t.Fatal(err)
		}
		pets := shop.Stock.Pets()
		if len(pets) != 1 {
			t.Fatalf("want 1 pet, got %d", len(pets))
		}
		if d, ok := pets[0].(*Dog); !ok || d.Bark != "woof" {
			t.Fatalf("want a *Dog that barks woof, got %#v", pets[0])
		}
	})

	for name, input := range map[string]string{
		"inlineOne.one.bark":        `{"inlineOne":{"one":{"kind":"Dog","bark":"w"}}}`,
		"inlineMany.many.0.bark":    `{"inlineMany":{"many":[{"kind":"Dog","bark":"w"}]}}`,
		"inlineMap.byName.rex.bark": `{"inlineMap":{"byName":{"rex":{"kind":"Dog","bark":"w"}}}}`,
		"inlineGrid.grid.0.0.bark":  `{"inlineGrid":{"grid":[[{"kind":"Dog","bark":"w"}]]}}`,
		"inlineNested.many.0.bark":  `{"inlineNested":{"many":[{"kind":"Dog","bark":"w"}]}}`,
		"inlineMixed.many.0.bark":   `{"inlineMixed":{"many":[{"kind":"Dog","bark":"w"}]}}`,
	} {
		t.Run("validates "+name, func(t *testing.T) {
			var shop Shop
			if err := json.Unmarshal([]byte(input), &shop); err != nil {
				t.Fatal(err)
			}
			err := shop.Validate(strfmt.Default)
			if err == nil || !strings.Contains(err.Error(), name+" in body should be at least 2 chars long") {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}

	t.Run("validates a required polymorphic value", func(t *testing.T) {
		var shop Shop
		if err := json.Unmarshal([]byte(`{"inlineRequired":{}}`), &shop); err != nil {
			t.Fatal(err)
		}
		err := shop.Validate(strfmt.Default)
		if err == nil || !strings.Contains(err.Error(), "inlineRequired.one in body is required") {
			t.Fatalf("unexpected validation error: %v", err)
		}
	})

	t.Run("renders a single $ref as the $ref, and keeps the anonymous struct of an inline member", func(t *testing.T) {
		shop := reflect.TypeOf(Shop{})
		for name, want := range map[string]string{"NamedMember": "StockNamed", "PlainInline": ""} {
			field, ok := shop.FieldByName(name)
			if !ok {
				t.Fatalf("no field %s", name)
			}
			tpe := field.Type
			if tpe.Kind() == reflect.Pointer {
				tpe = tpe.Elem()
			}
			if tpe.Name() != want {
				t.Fatalf("%s: want the type %q, got %q", name, want, tpe.Name())
			}
		}
	})
}

func roundTrip(t *testing.T, input string, value any) {
	t.Helper()

	if err := json.Unmarshal([]byte(input), value); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var want, got any
	if err := json.Unmarshal([]byte(input), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	w, _ := json.Marshal(prune(want))
	g, _ := json.Marshal(prune(got))
	if string(w) != string(g) {
		t.Fatalf("round trip:\n want %s\n got  %s", w, g)
	}
}

// prune drops nulls and empty objects or arrays: properties without omitempty marshal as null or {}.
func prune(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			e = prune(e)
			if isEmpty(e) {
				delete(x, k)

				continue
			}
			x[k] = e
		}

		return x
	case []any:
		for i := range x {
			x[i] = prune(x[i])
		}

		return x
	default:
		return v
	}
}

func isEmpty(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case map[string]any:
		return len(x) == 0
	case []any:
		return len(x) == 0
	default:
		return false
	}
}
