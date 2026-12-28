// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-openapi/validate"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const formatPluginFixture = "./internal/plugins/testdata/plugins/formats"

func TestPluginFormats_ValidateSpec(t *testing.T) {
	plugin := gentest.BuildPlugin(t, formatPluginFixture)

	t.Run("should reject a default the registered type refuses", func(t *testing.T) {
		err := validatePluginSpec(t, pluginFormatOpts(t, plugin, "sku", "default: nope"))
		require.Error(t, err)
		assert.ErrorContains(t, err, "sku")
	})

	t.Run("should accept a default the registered type accepts", func(t *testing.T) {
		require.NoError(t, validatePluginSpec(t, pluginFormatOpts(t, plugin, "sku", "default: K1")))
	})

	t.Run("should warn about an example the registered type refuses", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "sku", "example: nope")
		require.NoError(t, opts.Prepare())

		doc, err := loads.Spec(opts.Spec)
		require.NoError(t, err)
		result, _ := validate.NewSpecValidator(doc.Schema(), opts.formatRegistry()).Validate(doc)
		require.TrueT(t, result.IsValid())
		require.NotEmpty(t, result.Warnings)
		assert.ErrorContains(t, result.Warnings[0], "sku")
	})

	t.Run("should check an alias of the configuration file", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "code", "default: nope")
		opts.Viper = formatConfig(t, "formats:\n  - format: sku\n    aliases: [code]\n    type: string\n    go_type: Addr\n    package: net/netip\n")

		err := validatePluginSpec(t, opts)
		require.Error(t, err)
		assert.ErrorContains(t, err, "code")
	})

	t.Run("should leave the default registry unchanged", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "sku", "default: K1")
		require.NoError(t, opts.Prepare())
		assert.FalseT(t, strfmt.Default.ContainsName("sku"))
		assert.TrueT(t, opts.formatRegistry().ContainsName("sku"))
	})
}

func TestRegistryWithPlugin(t *testing.T) {
	plugin := gentest.BuildPlugin(t, formatPluginFixture)

	registry, err := RegistryWithPlugin(plugin)
	require.NoError(t, err)
	assert.TrueT(t, registry.Validates("sku", "K1"))
	assert.FalseT(t, registry.Validates("sku", "nope"))

	_, err = RegistryWithPlugin(gentest.BuildPlugin(t, pluginFixture))
	require.Error(t, err)
	assert.ErrorContains(t, err, "exports no RegisterFormats")
}

func validatePluginSpec(t *testing.T, opts *GenOpts) error {
	t.Helper()

	require.NoError(t, opts.Prepare())
	_, err := newSpecAnalyzer(opts).ValidateAndFlatten()

	return err
}

func pluginFormatOpts(t *testing.T, plugin, format, value string) *GenOpts {
	t.Helper()

	spec := "swagger: \"2.0\"\ninfo:\n  title: formats\n  version: \"1\"\npaths: {}\ndefinitions:\n  Item:\n    type: object\n    properties:\n      code:\n        type: string\n        format: " + format + "\n        " + value + "\n"
	path := filepath.Join(t.TempDir(), "swagger.yaml")
	require.NoError(t, os.WriteFile(path, []byte(spec), 0o600))

	opts := NewGenOpts(ForServer(), WithSpec(path), WithTarget(t.TempDir()), WithTemplatePlugin(plugin))
	opts.ValidateSpec = true

	return opts
}

func formatConfig(t *testing.T, content string) *viper.Viper {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	cfg, err := ReadConfig(path)
	require.NoError(t, err)

	return cfg
}
