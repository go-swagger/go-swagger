// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/mod/modfile"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestInitModule(t *testing.T) {
	defer discardOutput()()

	readModule := func(t *testing.T, dir string) string {
		t.Helper()

		content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		require.NoError(t, err)

		return modfile.ModulePath(content)
	}

	t.Run("should write nothing when the option is not set", func(t *testing.T) {
		dir := t.TempDir()
		g := NewGenOpts(WithTarget(dir))

		require.NoError(t, g.initModule())
		assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
	})

	t.Run("should name the module after the target directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "my_api")
		require.NoError(t, os.Mkdir(dir, 0o700))
		g := NewGenOpts(WithTarget(dir), WithInitModule(""))

		require.NoError(t, g.initModule())
		assert.EqualT(t, "my-api", readModule(t, dir))
	})

	t.Run("should declare the module path given", func(t *testing.T) {
		dir := t.TempDir()
		g := NewGenOpts(WithTarget(dir), WithInitModule("example.com/petstore"))

		require.NoError(t, g.initModule())
		assert.EqualT(t, "example.com/petstore", readModule(t, dir))
	})

	t.Run("with a target already in a module", func(t *testing.T) {
		enclosing := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(enclosing, "go.mod"), []byte("module example.com/outer\n\ngo 1.26\n"), 0o600))
		dir := filepath.Join(enclosing, "gen")
		require.NoError(t, os.Mkdir(dir, 0o700))

		t.Run("should write nothing when no module path is given", func(t *testing.T) {
			g := NewGenOpts(WithTarget(dir), WithInitModule(""))

			require.NoError(t, g.initModule())
			assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
		})

		t.Run("should fail when a module path is given", func(t *testing.T) {
			g := NewGenOpts(WithTarget(dir), WithInitModule("example.com/inner"))

			err := g.initModule()
			require.Error(t, err)
			assert.StringContainsT(t, err.Error(), `already in module "example.com/outer"`)
			assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
		})
	})

	t.Run("should reject an invalid module path", func(t *testing.T) {
		dir := t.TempDir()
		g := NewGenOpts(WithTarget(dir), WithInitModule("not a module!"))

		require.Error(t, g.initModule())
		assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
	})

	t.Run("should write nothing when dumping template data", func(t *testing.T) {
		dir := t.TempDir()
		g := NewGenOpts(WithTarget(dir), WithInitModule(""))
		g.DumpData = true

		require.NoError(t, g.initModule())
		assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
	})

	t.Run("should write the go.mod during Prepare, before any import path is resolved", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "gen")
		g := NewGenOpts(ForServer(),
			WithSpec(filepath.Join("..", "testdata", "codegen", "simplesearch.yml")),
			WithTarget(dir),
			WithInitModule("example.com/search"),
		)
		g.EnsureTarget = true

		require.NoError(t, g.Prepare())
		assert.EqualT(t, "example.com/search", readModule(t, dir))

		base, err := g.LanguageOpts.BaseImport(dir)
		require.NoError(t, err)
		assert.EqualT(t, "example.com/search", base)
	})
}

func TestDefaultModulePath(t *testing.T) {
	for _, tc := range []struct {
		target string
		want   string
	}{
		{target: filepath.Join("a", "petstore"), want: "petstore"},
		{target: filepath.Join("a", "pet_store"), want: "pet-store"},
		{target: filepath.Join("a", "pet store"), want: "pet-store"},
		{target: filepath.Join("a", "pet:store"), want: "pet-store"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			got, err := DefaultModulePath(tc.target)
			require.NoError(t, err)
			assert.EqualT(t, tc.want, got)
		})
	}
}
