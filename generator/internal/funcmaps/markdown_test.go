// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package funcmaps

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/language"
)

func TestSlugify(t *testing.T) {
	// Cases from the behaviour of github-slugger, which GitHub uses for heading ids.
	for text, want := range map[string]string{
		"foo":                    "foo",
		"Foo Bar":                "foo-bar",
		"foo  bar":               "foo--bar",
		"foo-bar":                "foo-bar",
		"Foo & Bar":              "foo--bar",
		"foo.bar":                "foobar",
		"1.0.0":                  "100",
		"foo's":                  "foos",
		"_under_score_":          "_under_score_",
		"Hello: World":           "hello-world",
		"😄 emoji":                "-emoji",
		"Привет non-latin 你好":    "привет-non-latin-你好", //nolint:gosmopolitan // github-slugger keeps letters of any script
		"été":                   "été",                // a combining mark stays
		"x²":                     "x",                   // a superscript is not a decimal digit
		"Model: OwnerInfo":       "model-ownerinfo",
		"Operation: GetPets":     "operation-getpets",
		"GetPets 404 schema":     "getpets-404-schema",
		"GetPets default schema": "getpets-default-schema",
		"":                       "",
	} {
		assert.Equal(t, want, Slugify(text), text)
	}
}

func TestMarkdownTargets(t *testing.T) {
	funcs := MarkdownFuncMap(language.GolangOpts(), MarkdownAnchorsAttributes)
	title, ok := funcs["mdTitle"].(func(string, ...any) (string, error))
	require.True(t, ok)
	anchor, ok := funcs["mdAnchor"].(func(string, ...any) (string, error))
	require.True(t, ok)
	mode, ok := funcs["mdAnchors"].(func() string)
	require.True(t, ok)
	assert.Equal(t, MarkdownAnchorsAttributes, mode())

	for _, tc := range []struct {
		kind   string
		parts  []any
		title  string
		anchor string
	}{
		{kind: "model", parts: []any{"OwnerInfo"}, title: "Model: OwnerInfo", anchor: "model-ownerinfo"},
		{kind: "operation", parts: []any{"Pets.List"}, title: "Operation: PetsList", anchor: "operation-petslist"},
		{kind: "operation", parts: []any{"user"}, title: "Operation: User", anchor: "operation-user"},
		{kind: "response", parts: []any{"getPets", 404}, title: "GetPets 404", anchor: "getpets-404"},
		{kind: "response", parts: []any{"getPets", "default"}, title: "GetPets default", anchor: "getpets-default"},
		{kind: "schema", parts: []any{"getPets", 200}, title: "GetPets 200 schema", anchor: "getpets-200-schema"},
	} {
		t.Run(tc.title, func(t *testing.T) {
			got, err := title(tc.kind, tc.parts...)
			require.NoError(t, err)
			assert.Equal(t, tc.title, got)

			got, err = anchor(tc.kind, tc.parts...)
			require.NoError(t, err)
			assert.Equal(t, tc.anchor, got)
			assert.Equal(t, Slugify(tc.title), got, "an anchor is the slug of the github heading")
		})
	}

	t.Run("should reject what the templates should never pass", func(t *testing.T) {
		_, err := title("tag", "pet")
		require.ErrorContains(t, err, `unknown markdown target "tag"`)

		_, err = anchor("response", "getPets")
		require.ErrorContains(t, err, "takes 2 name part(s), got 1")
	})
}
