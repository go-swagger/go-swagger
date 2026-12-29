// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package generator

import (
	"net/netip"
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
	pkgPluginFixture    = "./internal/plugins/testdata/plugins/pkgformats"

	pluginFormatsFixture = "../testdata/enhancements/plugin-formats"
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

// TestPluginFormats_Run generates a server with the formats of a plugin, then sends it values of each format.
//
// The names of the packages conflict: one is named "errors", and two are named "custom".
func TestPluginFormats_Run(t *testing.T) {
	t.Parallel()

	const module = "github.com/go-swagger/go-swagger"
	root, err := filepath.Abs("..")
	require.NoError(t, err)

	target := t.TempDir()
	gentest.GoModInit(target, gentest.WithGoModuleName("example.com/plugin-formats"))(t)
	gentest.GoModReplace(target, module, root)(t)
	require.NoError(t, os.CopyFS(filepath.Join(target, "formatstest"), os.DirFS(filepath.Join(pluginFormatsFixture, "formatstest"))))

	cfg, err := ReadConfig(filepath.Join(pluginFormatsFixture, "config.yaml"))
	require.NoError(t, err)
	o := NewGenOpts(
		ForServer(), WithSpec(filepath.Join(pluginFormatsFixture, "swagger.yaml")), WithTarget(target), WithViper(cfg),
		WithTemplatePlugin(gentest.BuildPlugin(t, pkgPluginFixture)),
	)
	o.ValidateSpec = true
	require.NoError(t, GenerateServer("formats", nil, nil, o))

	gentest.GoModTidy(target)(t)
	gentest.GoExecInDir(target, "vet", "./...")(t)
	gentest.GoExecInDir(target, "test", "./...")(t)
}

func TestPluginFormats_Conflicts(t *testing.T) {
	t.Parallel()

	t.Run("two packages with the same name", func(t *testing.T) {
		t.Parallel()

		o := NewGenOpts(ForServer(), WithTemplatePlugin(gentest.BuildPlugin(t, pkgPluginFixture)))
		err := o.Seed()
		require.ErrorIs(t, err, errPluginFormat)
		assert.ErrorContains(t, err, `the same name "custom": declare the format in the configuration file with an alias`)
	})

	t.Run("the configuration file replaces a Go type of package main", func(t *testing.T) {
		t.Parallel()

		o := pluginFormatOpts(t, gentest.BuildPlugin(t, formatPluginFixture), "sku", "default: K1")
		o.Viper = formatConfig(t, `formats:
  - {format: sku, type: string, go_type: SKU, package: example.com/custom}
  - {format: price, type: number, go_type: Amount, package: example.com/custom, aliases: [amount]}
`)
		require.NoError(t, validatePluginSpec(t, o))
		require.Len(t, o.CustomFormats(), 2)
		assert.EqualT(t, "custom.SKU", o.CustomFormats()[0].GoType)
	})
}

// TestFormatRecorder checks the list of formats after a plugin replaced or removed some of them.
func TestFormatRecorder(t *testing.T) {
	t.Parallel()

	recorder := &formatRecorder{ExtendedRegistry: cloneFormats()}
	isValid := func(string) bool { return true }
	recorder.Add("ip-addr", new(netip.Addr), isValid)
	recorder.Add("host", new(netip.Addr), isValid)
	recorder.Add("ipaddr", new(netip.Addr), isValid)
	recorder.DelByName("host")
	require.Error(t, recorder.AddNumber("number", "nothing", nil, isValid))

	assert.Equal(t, []pluginFormat{{name: "ipaddr", swaggerType: str}}, recorder.added)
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
