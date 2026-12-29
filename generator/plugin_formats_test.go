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

const (
	formatPluginFixture = "./internal/plugins/testdata/plugins/formats"
	netPluginFixture    = "./internal/plugins/testdata/plugins/netformats"
)

func TestPluginFormats_ValidateSpec(t *testing.T) {
	plugin := gentest.BuildPlugin(t, netPluginFixture)

	t.Run("should reject a default the registered type refuses", func(t *testing.T) {
		err := validatePluginSpec(t, pluginFormatOpts(t, plugin, "ip-addr", "default: nope"))
		require.Error(t, err)
		assert.ErrorContains(t, err, "ip-addr")
	})

	t.Run("should accept a default the registered type accepts", func(t *testing.T) {
		require.NoError(t, validatePluginSpec(t, pluginFormatOpts(t, plugin, "ip-addr", "default: 127.0.0.1")))
	})

	t.Run("should warn about an example the registered type refuses", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "ip-addr", "example: nope")
		require.NoError(t, opts.Prepare())

		doc, err := loads.Spec(opts.Spec)
		require.NoError(t, err)
		result, _ := validate.NewSpecValidator(doc.Schema(), opts.formatRegistry()).Validate(doc)
		require.TrueT(t, result.IsValid())
		require.NotEmpty(t, result.Warnings)
		assert.ErrorContains(t, result.Warnings[0], "example")
	})

	t.Run("should refuse a Go type declared in the plugin's main package", func(t *testing.T) {
		opts := pluginFormatOpts(t, gentest.BuildPlugin(t, formatPluginFixture), "sku", "default: K1")
		err := opts.Prepare()
		require.Error(t, err)
		assert.ErrorContains(t, err, "package main")
	})

	t.Run("should check an alias of the configuration file", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "code", "default: nope")
		opts.Viper = formatConfig(t, "formats:\n  - format: sku\n    aliases: [code]\n    type: string\n    go_type: Addr\n    package: net/netip\n")

		err := validatePluginSpec(t, opts)
		require.Error(t, err)
		assert.ErrorContains(t, err, "code")
	})

	t.Run("should leave the default registry unchanged", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "ip-addr", "default: 127.0.0.1")
		require.NoError(t, opts.Prepare())
		assert.FalseT(t, strfmt.Default.ContainsName("ip-addr"))
		assert.TrueT(t, opts.formatRegistry().ContainsName("ip-addr"))
	})
}

func TestConfigAlias_KeepsKnownFormat(t *testing.T) {
	opts := pluginFormatOpts(t, "", "date", "default: not-a-date")
	opts.TemplatePlugin = ""
	opts.Viper = formatConfig(t, "formats:\n  - format: sku\n    aliases: [date]\n    type: string\n    go_type: Addr\n    package: net/netip\n")

	err := validatePluginSpec(t, opts)
	require.Error(t, err)
	assert.ErrorContains(t, err, "date")
}

func TestPluginFormats_GeneratedCode(t *testing.T) {
	plugin := gentest.BuildPlugin(t, netPluginFixture)
	target := t.TempDir()
	gentest.GoModInit(target, gentest.WithGoModuleName("example.com/plugin-formats"))(t)

	opts := pluginFormatOpts(t, plugin, "ip-addr", "default: 127.0.0.1")
	opts.Target = target
	require.NoError(t, GenerateServer("formats", nil, nil, opts))

	require.NoError(t, os.WriteFile(filepath.Join(target, "restapi", "plugin_format_test.go"), []byte(`package restapi

import (
	"net/netip"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/strfmt"

	"example.com/plugin-formats/models"
	"example.com/plugin-formats/restapi/operations"
)

func TestPluginFormatIsRegistered(t *testing.T) {
	doc, err := loads.Embedded(SwaggerJSON, SwaggerJSON)
	if err != nil {
		t.Fatal(err)
	}
	operations.NewFormatsAPI(doc)

	if !strfmt.Default.ContainsName("ip-addr") {
		t.Fatal("generated code should register the format of the plugin")
	}

	addr := netip.MustParseAddr("127.0.0.1")
	item := models.Item{Code: &addr}
	if err := item.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}
}
`), 0o600))

	gentest.GoModTidy(target)(t)
	gentest.GoExecInDir(target, "test", "./restapi")(t)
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

	spec := "swagger: \"2.0\"\ninfo:\n  title: formats\n  version: \"1\"\npaths:\n  /items:\n    get:\n      operationId: getItem\n      responses:\n        200:\n          description: ok\n          schema:\n            $ref: '#/definitions/Item'\ndefinitions:\n  Item:\n    type: object\n    properties:\n      code:\n        type: string\n        format: " + format + "\n        " + value + "\n"
	path := filepath.Join(t.TempDir(), "swagger.yaml")
	require.NoError(t, os.WriteFile(path, []byte(spec), 0o600))

	var options []Option
	options = append(options, ForServer(), WithSpec(path), WithTarget(t.TempDir()))
	if plugin != "" {
		options = append(options, WithTemplatePlugin(plugin))
	}
	opts := NewGenOpts(options...)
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
