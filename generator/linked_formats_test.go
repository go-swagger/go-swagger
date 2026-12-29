// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// registerDay adds a format with a Go type and a validator that no plugin of the tests has: with -coverpkg, go test changes the
// packages of this module in the test binary, and Go would reject a plugin with the same package.
func registerDay(registry strfmt.ExtendedRegistry) error {
	registry.Add("day", new(strfmt.Date), strfmt.IsDate)

	return nil
}

func TestWithFormats(t *testing.T) {
	t.Parallel()

	const spec = `swagger: "2.0"
info: {title: formats, version: "1"}
paths:
  /items:
    get:
      operationId: getItems
      parameters:
        - {name: from, in: query, type: string, format: day, default: DEFAULT}
      responses: {200: {description: ok}}
`
	options := func(t *testing.T, value string, extra ...Option) *GenOpts {
		t.Helper()

		path := filepath.Join(t.TempDir(), "swagger.yaml")
		require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(spec, "DEFAULT", value)), 0o600))
		o := NewGenOpts(append([]Option{ForServer(), WithSpec(path), WithTarget(t.TempDir())}, extra...)...)
		o.ValidateSpec = true

		return o
	}
	validateSpec := func(t *testing.T, o *GenOpts) error {
		t.Helper()
		require.NoError(t, o.Prepare())
		_, err := newSpecAnalyzer(o).ValidateAndFlatten()

		return err
	}

	t.Run("should check a default with the registered format", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, validateSpec(t, options(t, "2026-01-01", WithFormats(registerDay))))
		require.ErrorContains(t, validateSpec(t, options(t, "nope", WithFormats(registerDay))), "day")
		require.NoError(t, validateSpec(t, options(t, "nope")), "the format is unknown without the option")
	})

	t.Run("should generate code with the Go type", func(t *testing.T) {
		t.Parallel()

		o := options(t, "2026-01-01", WithFormats(registerDay))
		require.NoError(t, o.Prepare())
		assert.Equal(t, []GenFormat{{Name: "day", SwaggerType: str, GoType: "strfmt.Date", Validator: "strfmt.IsDate"}}, o.CustomFormats())
		assert.FalseT(t, strfmt.Default.ContainsName("day"))
	})

	t.Run("should let the last registration win", func(t *testing.T) {
		t.Parallel()

		o := options(t, "2026-01-01", WithFormats(registerDay, func(registry strfmt.ExtendedRegistry) error {
			registry.Add("day", new(netip.Prefix), strfmt.IsHostname)

			return nil
		}))
		require.NoError(t, o.Prepare())
		require.Len(t, o.CustomFormats(), 1)
		assert.EqualT(t, "netip.Prefix", o.CustomFormats()[0].GoType)
		assert.EqualT(t, "strfmt.IsHostname", o.CustomFormats()[0].Validator)
	})

	t.Run("should return the error of a registration", func(t *testing.T) {
		t.Parallel()

		failure := errors.New("no database")
		register := func(strfmt.ExtendedRegistry) error { return failure }
		require.ErrorIs(t, options(t, "x", WithFormats(register)).Prepare(), failure)

		_, err := RegistryWithPlugin("", register)
		require.ErrorIs(t, err, failure)
	})
}

// hidden is a Go type that generated code can't name.
type hidden struct{ netip.Addr }

func (h *hidden) UnmarshalText(text []byte) error { return h.Addr.UnmarshalText(text) }

func isAny(string) bool { return true }

func TestWithFormats_Unusable(t *testing.T) {
	t.Parallel()

	const notExported = "the validator must be an exported function"
	for name, tc := range map[string]struct {
		format    strfmt.Format
		validator strfmt.Validator
		want      string
	}{
		"unexported Go type":  {new(hidden), strfmt.IsHostname, "the Go type must be exported"},
		"unexported function": {new(netip.Addr), isAny, notExported},
		"closure":             {new(netip.Addr), func(text string) bool { return text != "" }, notExported},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			register := func(registry strfmt.ExtendedRegistry) error {
				registry.Add("my-format", tc.format, tc.validator)

				return nil
			}
			_, err := RegistryWithPlugin("", register)
			require.ErrorIs(t, err, errPluginFormat)
			require.ErrorContains(t, err, `format "my-format": `+tc.want)
			require.ErrorContains(t, NewGenOpts(ForServer(), WithFormats(register)).Seed(), tc.want)
		})
	}

	t.Run("binary", func(t *testing.T) {
		t.Parallel()

		_, err := RegistryWithPlugin("", func(registry strfmt.ExtendedRegistry) error {
			registry.Add("binary", new(netip.Addr), strfmt.IsHostname)

			return nil
		})
		require.ErrorIs(t, err, errBinaryFormat)
	})
}

func TestRegistryWithPlugin_NoPlugin(t *testing.T) {
	t.Parallel()

	registry, err := RegistryWithPlugin("")
	require.NoError(t, err)
	assert.TrueT(t, registry == strfmt.Default)

	registry, err = RegistryWithPlugin("", registerDay)
	require.NoError(t, err)
	assert.TrueT(t, registry.Validates("day", "2026-01-01"))
	assert.FalseT(t, registry.Validates("day", "nope"))
	assert.FalseT(t, strfmt.Default.ContainsName("day"))
}

func TestWithTemplateFuncs(t *testing.T) {
	t.Parallel()

	o := NewGenOpts(ForServer(), WithTemplateFuncs(
		func(funcs template.FuncMap) { funcs["shout"] = strings.ToUpper },
		func(funcs template.FuncMap) { funcs["pascalize"] = func(string) string { return "replaced" } },
	))
	require.NoError(t, o.Seed())
	require.NoError(t, o.buildTemplates(o.scope()...))
	withTemplate(t, o, "funcsuser", `{{ shout "hello" }} {{ pascalize "hello" }}`)

	var buf bytes.Buffer
	require.NoError(t, o.templates.MustGet("funcsuser").Execute(&buf, nil))
	assert.EqualT(t, "HELLO replaced", buf.String())
}
