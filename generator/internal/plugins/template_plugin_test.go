// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package plugins

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestLoadFuncMap(t *testing.T) {
	t.Run("should read the functions a plugin adds", func(t *testing.T) {
		plugin := gentest.BuildPlugin(t, "./testdata/plugins/funcs")

		funcs, err := LoadFuncMap(plugin)
		require.NoError(t, err)

		assert.Contains(t, funcs, "shoutFromPlugin")
		assert.Contains(t, funcs, "pascalize")
		assert.Len(t, funcs, 2, "a plugin is handed a map of its own, so only what it adds comes back")
	})

	t.Run("should fail on a plugin that is not there", func(t *testing.T) {
		_, err := LoadFuncMap(filepath.Join(t.TempDir(), "nowhere.so"))
		require.Error(t, err)
		assert.ErrorContains(t, err, "could not open the template plugin")
	})

	t.Run("should fail on a file that is not a plugin", func(t *testing.T) {
		notAPlugin := filepath.Join(t.TempDir(), "notaplugin.so")
		require.NoError(t, os.WriteFile(notAPlugin, []byte("not a plugin at all"), 0o600))

		_, err := LoadFuncMap(notAPlugin)
		require.Error(t, err)
		assert.ErrorContains(t, err, "could not open the template plugin")
	})
}
