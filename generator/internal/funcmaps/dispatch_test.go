// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package funcmaps

import (
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/language"
)

// namingModes returns the language options of both naming modes.
func namingModes() map[string]func() *language.Options {
	return map[string]func() *language.Options{
		"default": func() *language.Options { return language.GolangOpts() },
		"legacy": func() *language.Options {
			lang := language.GolangOpts()
			lang.UseLegacyNaming()

			return lang
		},
	}
}

// TestDefaultFuncMap_Naming checks that the functions that build names call the language options, in both modes.
func TestDefaultFuncMap_Naming(t *testing.T) {
	const input = "get +1 pets/{id} by type"

	for mode, newLang := range namingModes() {
		t.Run(mode, func(t *testing.T) {
			lang := newLang()
			fm := DefaultFuncMap(lang, false)
			mangler := lang.Mangler

			for name, want := range map[string]string{
				"pascalize":     mangler.ExportedName(input),
				"camelize":      mangler.CamelName(input),
				"humanize":      mangler.HumanName(input),
				"dasherize":     mangler.CommandName(input),
				"varname":       lang.MangleVarName(input),
				"snakize":       lang.MangleFileName(input),
				"toPackageName": lang.ManglePackageName(input, ""),
				"toPackagePath": filepath.FromSlash(lang.ManglePackagePath(input, "")),
				"mediaGoName":   mangler.ExportedName(strings.ReplaceAll(input, "*", "Star")),
			} {
				assert.EqualTf(t, want, render(t, fm, "{{ "+name+" . }}", input), "%s", name)
			}
		})
	}

	t.Run("legacy and default should differ", func(t *testing.T) {
		modes := namingModes()

		assert.EqualT(t, "PlusOne", render(t, DefaultFuncMap(modes["default"](), false), "{{ pascalize . }}", "+1"))
		assert.EqualT(t, "Plus1", render(t, DefaultFuncMap(modes["legacy"](), false), "{{ pascalize . }}", "+1"))
	})
}

func TestDefaultFuncMap_Imports(t *testing.T) {
	fm := DefaultFuncMap(language.GolangOpts(), false)
	imports := map[string]string{"fmt": "fmt", "myalias": "github.com/example/pkg"}

	got := render(t, fm, "{{ imports . }}", imports)
	assert.EqualT(t, render(t, fm, "{{ import . }}", imports), got)
	assert.EqualT(t, "\t\"fmt\"\n\tmyalias \"github.com/example/pkg\"", got)
}

func TestDefaultFuncMap_GoSwagger(t *testing.T) {
	fm := DefaultFuncMap(language.GolangOpts(), false)

	t.Run("hasInsecure and hasSecure should check the schemes", func(t *testing.T) {
		for _, tc := range []struct {
			schemes            []string
			insecure, isSecure string
		}{
			{schemes: []string{"http"}, insecure: "true", isSecure: "false"},
			{schemes: []string{"WS"}, insecure: "true", isSecure: "false"},
			{schemes: []string{"https"}, insecure: "false", isSecure: "true"},
			{schemes: []string{"wss"}, insecure: "false", isSecure: "true"},
			{schemes: []string{"http", "https"}, insecure: "true", isSecure: "true"},
		} {
			assert.EqualT(t, tc.insecure, render(t, fm, "{{ hasInsecure . }}", tc.schemes))
			assert.EqualT(t, tc.isSecure, render(t, fm, "{{ hasSecure . }}", tc.schemes))
		}
	})

	t.Run("httpStatus should use the runtime status texts", func(t *testing.T) {
		assert.EqualT(t, "OK", render(t, fm, "{{ httpStatus . }}", 200))
		assert.EqualT(t, "Enhance Your Calm", render(t, fm, "{{ httpStatus . }}", 420))
		assert.EqualT(t, "Status 999", render(t, fm, "{{ httpStatus . }}", 999))
	})

	t.Run("cleanupEnumVariant should spell out symbols", func(t *testing.T) {
		assert.EqualT(t,
			"2-Dot-4Ghz-Plus--Dash--Hashtag--Equal--Bang--Tilde--GreaterThan--LessThan--Star--Slash-x",
			cleanupEnumVariant("2.4Ghz+-#=!~><*/x"))
		assert.EqualT(t, "Nr2Dot4Ghz", render(t,
			DefaultFuncMap(namingModes()["legacy"](), false), "{{ pascalize (cleanupEnumVariant .) }}", "2.4Ghz"))
	})
}

func TestDefaultFuncMap_Debug(t *testing.T) {
	fm := DefaultFuncMap(language.GolangOpts(), false)

	t.Run("assert should fail the template on a false assertion", func(t *testing.T) {
		assert.EqualT(t, "", render(t, fm, `{{ assert "never" true }}`, nil))

		tpl, err := template.New("test").Funcs(fm).Parse(`{{ assert "bad data" false }}`)
		require.NoError(t, err)

		var b strings.Builder
		err = tpl.Execute(&b, nil)
		require.Error(t, err)
		assert.StringContainsT(t, err.Error(), "bad data")
	})

	t.Run("inspect should render a value", func(t *testing.T) {
		assert.StringContainsT(t, render(t, fm, "{{ inspect . }}", map[string]int{"a": 1}), `"a":1`)
	})
}

func TestDefaultFuncMap_Builtins(t *testing.T) {
	fm := DefaultFuncMap(language.GolangOpts(), true)

	// sprig defines its own slice, with another signature.
	assert.MapNotContainsT(t, fm, "slice")
}

func render(t *testing.T, fm template.FuncMap, text string, data any) string {
	t.Helper()

	tpl, err := template.New("test").Funcs(fm).Parse(text)
	require.NoError(t, err)

	var b strings.Builder
	require.NoError(t, tpl.Execute(&b, data))

	return b.String()
}
