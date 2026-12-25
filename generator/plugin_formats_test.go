// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestGenerateModels_PluginFormat_Issue972(t *testing.T) {
	plugin := gentest.BuildPlugin(t, "./internal/plugins/testdata/plugins/formats")

	target := t.TempDir()
	gentest.GoModInit(target)(t)

	opts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/732/fixture-732.yaml"), WithTarget(target))
	opts.ExcludeSpec = true
	opts.TemplatePlugin = plugin
	require.NoError(t, GenerateModels(nil, opts))

	src, err := os.ReadFile(filepath.Join(target, defaultModelPackage, "money.go"))
	require.NoError(t, err)
	assertInCode(t, "strfmt.Currency", string(src))
}
