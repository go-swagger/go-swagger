// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package generator

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const pluginFixture = "./internal/plugins/testdata/plugins/funcs"

func TestTemplatePlugin(t *testing.T) {
	plugin := gentest.BuildPlugin(t, pluginFixture)

	t.Run("should let a template call a function the plugin adds", func(t *testing.T) {
		opts := opts(t)
		opts.TemplatePlugin = plugin
		require.NoError(t, opts.buildTemplates(opts.scope()...))

		withTemplate(t, opts, "pluginuser", `{{ shoutFromPlugin "hello" }}`)

		var buf bytes.Buffer
		require.NoError(t, opts.templates.MustGet("pluginuser").Execute(&buf, nil))
		assert.EqualT(t, "HELLO", buf.String())
	})

	t.Run("should let a plugin replace a function the generator provides", func(t *testing.T) {
		opts := opts(t)
		opts.TemplatePlugin = plugin
		require.NoError(t, opts.buildTemplates(opts.scope()...))

		withTemplate(t, opts, "pluginoverride", `{{ pascalize "hello world" }}`)

		var buf bytes.Buffer
		require.NoError(t, opts.templates.MustGet("pluginoverride").Execute(&buf, nil))
		assert.EqualT(t, "PascalizedByThePlugin", buf.String())
	})

	t.Run("should reach the templates the generator ships", func(t *testing.T) {
		// the repository is built again with the functions of the plugin, so a template parsed
		// before it was loaded calls them too
		opts := opts(t)
		opts.TemplatePlugin = plugin
		require.NoError(t, opts.buildTemplates(opts.scope()...))

		assert.TrueT(t, opts.templates.Has("model"), "the templates shipped are still there")
	})
}

func TestTemplatePluginErrors(t *testing.T) {
	t.Run("should fail to build templates with a plugin that is not there", func(t *testing.T) {
		opts := opts(t)
		opts.TemplatePlugin = filepath.Join(t.TempDir(), "nowhere.so")

		require.Error(t, opts.buildTemplates(opts.scope()...))
	})
}
