// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package plugins

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestApplyFormats(t *testing.T) {
	registry := strfmt.NewFormats().(strfmt.ExtendedRegistry) //nolint:forcetypeassert // every registry built by strfmt implements it

	t.Run("should register the formats of the plugin", func(t *testing.T) {
		plugin := gentest.BuildPlugin(t, "./testdata/plugins/formats")

		registered, err := ApplyFormats(plugin, registry)
		require.NoError(t, err)
		assert.TrueT(t, registered)
		assert.TrueT(t, registry.ContainsName("sku"))
		assert.TrueT(t, registry.Validates("sku", "K1"))
		assert.FalseT(t, registry.Validates("sku", "nope"))
		assert.FalseT(t, strfmt.Default.ContainsName("sku"), "the plugin must not change the default registry")

		_, known := registry.FormatType("number", "amount")
		assert.TrueT(t, known)
		assert.TrueT(t, registry.Validates("amount", "1.25"))
		assert.FalseT(t, registry.Validates("amount", "1.234"))
	})

	t.Run("should leave a plugin that only adds functions", func(t *testing.T) {
		plugin := gentest.BuildPlugin(t, "./testdata/plugins/funcs")

		registered, err := ApplyFormats(plugin, strfmt.NewFormats().(strfmt.ExtendedRegistry)) //nolint:forcetypeassert // every registry built by strfmt implements it
		require.NoError(t, err)
		assert.FalseT(t, registered)
	})

	t.Run("should accept a plugin that only registers formats", func(t *testing.T) {
		plugin := gentest.BuildPlugin(t, "./testdata/plugins/formats")

		funcs, err := LoadFuncMap(plugin)
		require.NoError(t, err)
		assert.Empty(t, funcs)
	})

	t.Run("should fail on RegisterFormats with another signature", func(t *testing.T) {
		plugin := gentest.BuildPlugin(t, "./testdata/plugins/badformats")

		_, err := ApplyFormats(plugin, strfmt.NewFormats().(strfmt.ExtendedRegistry)) //nolint:forcetypeassert // every registry built by strfmt implements it
		require.Error(t, err)
		assert.ErrorContains(t, err, "want func(strfmt.ExtendedRegistry) error")
	})

	t.Run("should fail on a plugin that is not there", func(t *testing.T) {
		_, err := ApplyFormats(filepath.Join(t.TempDir(), "nowhere.so"), registry)
		require.Error(t, err)
		assert.ErrorContains(t, err, "could not open the plugin")
	})
}
