// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestPrintTags(t *testing.T) {
	type tagFixture struct {
		Title        string
		Schema       GenSchema
		ExpectedTags string
	}

	asJSON := mustGetAsJSON(t)
	mustJSON := func(in any) string {
		b, _ := asJSON(in)
		return b
	}

	testdata := []tagFixture{
		{
			Title: "no extra: default json",
			Schema: GenSchema{
				OriginalName: "field",
			},
			ExpectedTags: "`json:\"field\"`",
		},
		{
			Title: "no extra: default json, omitempty",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
			},
			ExpectedTags: "`json:\"field,omitempty\"`",
		},
		{
			Title: "no extra: default json, required, omitempty",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
				sharedValidations: sharedValidations{
					Required: true,
				},
			},
			ExpectedTags: "`json:\"field\"`",
		},
		{
			Title: "no extra: default json, omitempty, as JSON string",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
					IsJSONString:   true,
				},
			},
			ExpectedTags: "`json:\"field,omitempty,string\"`",
		},
		{
			Title: "with xml name",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
				sharedValidations: sharedValidations{
					Required: true,
				},
				XMLName: "xmlfield",
			},
			ExpectedTags: "`json:\"field\" xml:\"xmlfield\"`",
		},
		{
			Title: "with example (1/3)",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
				sharedValidations: sharedValidations{
					Required: true,
				},
				Example:    mustJSON("xyz"),
				StructTags: []string{"example"},
			},
			ExpectedTags: "`json:\"field\" example:\"\\\"xyz\\\"\"`",
		},
		{
			Title: "with example (2/3)",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
				sharedValidations: sharedValidations{
					Required: true,
				},
				Example:    mustJSON(15),
				StructTags: []string{"example"},
			},
			ExpectedTags: "`json:\"field\" example:\"15\"`",
		},
		{
			Title: "with example (3/3)",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
				sharedValidations: sharedValidations{
					Required: true,
				},
				Example: mustJSON(struct {
					A string `json:"a"`
					B int64  `json:"b"`
				}{A: "xyz", B: 12}),
				StructTags: []string{"example"},
			},
			ExpectedTags: "`json:\"field\" example:\"{\\\"a\\\":\\\"xyz\\\",\\\"b\\\":12}\"`",
		},
		{
			Title: "with example, xml, omitempty, custom tag",
			Schema: GenSchema{
				OriginalName: "field",
				resolvedType: resolvedType{
					IsEmptyOmitted: true,
				},
				Example:    mustJSON(15),
				StructTags: []string{"example"},
				XMLName:    "xmlfield,attr",
				CustomTag:  `metric:"on"`,
			},
			ExpectedTags: "`json:\"field,omitempty\" xml:\"xmlfield,attr,omitempty\" example:\"15\" metric:\"on\"`",
		},
		{
			Title: "with backticks",
			Schema: GenSchema{
				OriginalName: "field",
				Example: mustJSON(struct {
					A string `json:"a"`
					B int64  `json:"b"`
				}{A: "`xyz`", B: 12}),
				StructTags: []string{"example"},
				CustomTag:  "metric:\"`on`\"",
			},
			ExpectedTags: "\"json:\\\"field\\\" example:\\\"{\\\\\\\"a\\\\\\\":\\\\\\\"`xyz`\\\\\\\",\\\\\\\"b\\\\\\\":12}\\\" metric:\\\"`on`\\\"\"",
		},
		{
			Title: "with description",
			Schema: GenSchema{
				OriginalName: "field",
				Description:  "some description",
				StructTags:   []string{"description"},
			},
			ExpectedTags: "`json:\"field\" description:\"some description\"`",
		},
		{
			Title: "with multiline description",
			Schema: GenSchema{
				OriginalName: "field",
				Description:  "a\ndescription\nspanning\nmultiple\nlines",
				StructTags:   []string{"description"},
			},
			ExpectedTags: "\"json:\\\"field\\\" description:\\\"a\\\\ndescription\\\\nspanning\\\\nmultiple\\\\nlines\\\"\"",
		},
	}

	for _, toPin := range testdata {
		fixture := toPin
		t.Run(fixture.Title, func(t *testing.T) {
			require.EqualT(t, fixture.ExpectedTags, fixture.Schema.PrintTags())
		})
	}
}

func mustGetAsJSON(t *testing.T) func(any) (string, error) {
	t.Helper()

	opts := opts(t)
	funcMap := opts.funcMap
	asJSON, ok := funcMap["json"].(func(any) (string, error))
	require.TrueTf(t, ok, "internal error: asJSON function expected to be func(any) (string,error), but got %T", asJSON)
	require.NotNil(t, asJSON)

	return asJSON
}

// TestPrintTagsCustomTagContained verifies that an x-go-custom-tag value cannot
// break out of the generated struct-tag literal, whichever literal form is used.
//
// The whole tag (payload included) must render as a single, valid Go string
// literal. A backtick is the only terminator of a raw `...` literal, and
// strconv.Quote escapes everything (including ") in the double-quoted fallback,
// so neither a backtick nor an inner double quote can escape.
func TestPrintTagsCustomTagContained(t *testing.T) {
	for _, payload := range []string{
		`db:"a,b"`, // benign custom tag with inner double quotes
		"`; }; func init(){ println(\"PWNED\") }; type _ struct { _ string `", // backtick breakout attempt
		`"; }; func init(){}; var _ = "`,                                      // double-quote breakout attempt (no backtick)
		"db:\"x\" `nested` \"y\"",                                             // mix of backticks and double quotes
	} {
		s := GenSchema{OriginalName: "field"}
		s.CustomTag = payload

		tag := s.PrintTags()

		// Must parse as exactly one Go string literal (raw or interpreted): the
		// payload cannot have terminated the literal early.
		unq, err := strconv.Unquote(tag)
		require.NoErrorf(t, err, "PrintTags must emit a single valid Go string literal for %q, got: %s", payload, tag)

		// The payload is retained verbatim inside that single literal.
		assert.Containsf(t, unq, payload, "custom tag payload must be contained inside the literal: %s", tag)

		// A backtick in the payload forces the double-quoted form (a raw literal
		// cannot contain a backtick).
		if strings.Contains(payload, "`") {
			assert.Falsef(t, strings.HasPrefix(tag, "`"),
				"a custom tag containing a backtick must not render as a raw-backtick literal: %s", tag)
		}
	}
}
