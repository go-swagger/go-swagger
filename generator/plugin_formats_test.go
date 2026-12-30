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

	mainValidatorFixture = "./internal/plugins/testdata/plugins/mainvalidator"
)

func TestPluginFormats_ValidateSpec(t *testing.T) {
	plugin := gentest.BuildPlugin(t, netPluginFixture)

	t.Run("should reject a default the registered type refuses", func(t *testing.T) {
		err := validatePluginSpec(t, pluginFormatOpts(t, plugin, "ip-addr", "default: nope"))
		require.Error(t, err)
		assert.ErrorContains(t, err, "ip-addr")
	})

	t.Run("should accept a default the registered type accepts", func(t *testing.T) {
		require.NoError(t, validatePluginSpec(t, pluginFormatOpts(t, plugin, "ip-addr", "default: 10.0.0.1")))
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

	t.Run("should check an alias of the configuration file", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "code", "default: nope")
		opts.Viper = formatConfig(t, "formats:\n  - format: sku\n    aliases: [code]\n    type: string\n    go_type: Addr\n    package: net/netip\n")

		err := validatePluginSpec(t, opts)
		require.Error(t, err)
		assert.ErrorContains(t, err, "code")
	})

	t.Run("should leave the default registry unchanged", func(t *testing.T) {
		opts := pluginFormatOpts(t, plugin, "ip-addr", "default: 10.0.0.1")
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

// TestPluginFormats_Run sends values of each format to a server generated with the formats of a plugin.
func TestPluginFormats_Run(t *testing.T) {
	t.Parallel()

	gentest.RunFormatsServer(t, "..", func(target, fixture string) error {
		cfg, err := ReadConfig(filepath.Join(fixture, "config.yaml"))
		require.NoError(t, err)
		o := NewGenOpts(
			ForServer(), WithSpec(filepath.Join(fixture, "swagger.yaml")), WithTarget(target), WithViper(cfg),
			WithTemplatePlugin(gentest.BuildPlugin(t, pkgPluginFixture)),
		)
		o.ValidateSpec = true

		return GenerateServer("formats", nil, nil, o)
	})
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

	t.Run("the configuration file replaces a validator", func(t *testing.T) {
		t.Parallel()

		o := pluginFormatOpts(t, gentest.BuildPlugin(t, netPluginFixture), "sku", "default: 10.0.0.1")
		o.Viper = formatConfig(t, `formats:
  - {format: sku, type: string, go_type: SKU, package: example.com/custom, validator: IsSKU}
  - {format: ip-addr, type: string, go_type: Addr, package: net/netip}
`)
		require.NoError(t, validatePluginSpec(t, o))
		assert.Equal(t, []GenFormat{
			{Name: "sku", SwaggerType: str, GoType: "custom.SKU", Validator: "custom.IsSKU"},
			{Name: "ip-addr", SwaggerType: str, GoType: "netip.Addr", Validator: "addr.IsPrivate"},
		}, o.CustomFormats(), "the second entry keeps the validator of the plugin")
	})
}

// TestFormatRecorder checks the list of formats after a plugin replaced or removed some of them.
func TestFormatRecorder(t *testing.T) {
	t.Parallel()

	registry, ok := strfmt.CloneRegistry(strfmt.Default)
	require.TrueT(t, ok)
	recorder := &formatRecorder{ExtendedRegistry: registry}
	isValid := func(string) bool { return true }
	recorder.Add("ip-addr", new(netip.Addr), isValid)
	recorder.Add("host", new(netip.Addr), isValid)
	recorder.Add("ipaddr", new(netip.Addr), isValid)
	recorder.DelByName("host")
	require.Error(t, recorder.AddNumber("number", "nothing", nil, isValid))

	assert.Equal(t, []pluginFormat{{name: "ipaddr", swaggerType: str}}, recorder.added)
}

func TestRegistryWithPlugin(t *testing.T) {
	registry, err := RegistryWithPlugin(gentest.BuildPlugin(t, netPluginFixture))
	require.NoError(t, err)
	assert.TrueT(t, registry.Validates("sku", "10.0.0.1"))
	assert.FalseT(t, registry.Validates("sku", "nope"))

	_, err = RegistryWithPlugin(gentest.BuildPlugin(t, pluginFixture))
	require.Error(t, err)
	assert.ErrorContains(t, err, "exports no RegisterFormats")
}

func TestCheckPlugin(t *testing.T) {
	require.NoError(t, CheckPlugin(gentest.BuildPlugin(t, pluginFixture)), "a plugin with functions only")
	require.NoError(t, CheckPlugin(gentest.BuildPlugin(t, netPluginFixture)), "a plugin with formats only")
	require.ErrorIs(t, CheckPlugin(gentest.BuildPlugin(t, formatPluginFixture)), errPluginFormat)
	require.ErrorContains(t, CheckPlugin(filepath.Join(t.TempDir(), "nowhere.so")), "nowhere.so")
}

// TestPluginFormats_PackageMain checks that a plugin with declarations that generated code can't import fails when it is loaded.
func TestPluginFormats_PackageMain(t *testing.T) {
	for name, tc := range map[string]struct {
		fixture string
		want    []string
	}{
		"Go types":  {formatPluginFixture, []string{`format "sku": the Go type SKU is in package main`, `format "amount": the Go type Amount`}},
		"validator": {mainValidatorFixture, []string{`format "ip-addr": the validator IsAddr is in package main`}},
	} {
		t.Run(name, func(t *testing.T) {
			plugin := gentest.BuildPlugin(t, tc.fixture)
			_, err := RegistryWithPlugin(plugin)
			errs := map[string]error{
				"validate": err,
				"generate": pluginFormatOpts(t, plugin, "date", "example: 2026-01-01").Prepare(), // the spec does not use the formats
			}
			for command, err := range errs {
				require.ErrorIs(t, err, errPluginFormat, command)
				for _, want := range tc.want {
					require.ErrorContains(t, err, want, command)
				}
			}
		})
	}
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
