// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package commands

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestCmd_ValidatePluginFormats(t *testing.T) {
	plugin := buildFormatPlugin(t, "../../../generator/internal/plugins/testdata/plugins/netformats")

	t.Run("should reject a default the plugin refuses", func(t *testing.T) {
		spec := writeValidateSpec(t, "default: nope")
		v := ValidateSpec{validatePlugin: validatePlugin{Plugin: flags.Filename(plugin)}}

		err := v.Execute([]string{spec})
		require.Error(t, err)
		assert.ErrorContains(t, err, "must be of type sku")
	})

	t.Run("should accept a default the plugin accepts", func(t *testing.T) {
		spec := writeValidateSpec(t, "default: 10.0.0.1")
		v := ValidateSpec{validatePlugin: validatePlugin{Plugin: flags.Filename(plugin)}}

		require.NoError(t, v.Execute([]string{spec}))
	})

	t.Run("should reject a plugin with its Go types in package main", func(t *testing.T) {
		plugin := buildFormatPlugin(t, "../../../generator/internal/plugins/testdata/plugins/formats")
		v := ValidateSpec{validatePlugin: validatePlugin{Plugin: flags.Filename(plugin)}}

		err := v.Execute([]string{writeValidateSpec(t, "default: K1")})
		require.ErrorContains(t, err, "the Go type SKU is in package main")
	})

	t.Run("should reject a plugin that registers no formats", func(t *testing.T) {
		spec := writeValidateSpec(t, "default: K1")
		plugin := buildFormatPlugin(t, "../../../generator/internal/plugins/testdata/plugins/funcs")
		v := ValidateSpec{validatePlugin: validatePlugin{Plugin: flags.Filename(plugin)}}

		err := v.Execute([]string{spec})
		require.Error(t, err)
		assert.ErrorContains(t, err, "exports no RegisterFormats")
	})
}

func buildFormatPlugin(t *testing.T, srcDir string) string {
	t.Helper()

	built := filepath.Join(t.TempDir(), "plugin.so")
	args := []string{"build", "-buildmode=plugin"}
	if raceEnabled {
		args = append(args, "-race")
	}
	args = append(args, "-o", built, srcDir)
	build := exec.CommandContext(t.Context(), "go", args...)
	out, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the plugin fixture: %s", out)

	return built
}

func writeValidateSpec(t *testing.T, value string) string {
	t.Helper()

	spec := "swagger: \"2.0\"\ninfo:\n  title: formats\n  version: \"1\"\npaths: {}\ndefinitions:\n  Item:\n    type: object\n    properties:\n      code:\n        type: string\n        format: sku\n        " + value + "\n"
	path := filepath.Join(t.TempDir(), "swagger.yaml")
	require.NoError(t, os.WriteFile(path, []byte(spec), 0o600))

	return path
}
