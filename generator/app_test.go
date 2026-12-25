// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestImportedPackages(t *testing.T) {
	spec := filepath.Join("..", "testdata", "codegen", "todolist.simple-fixed.yml")

	// own returns the paths of list under prefix.
	own := func(list []string, prefix string) []string {
		var found []string
		for _, pth := range list {
			if pth == prefix || strings.HasPrefix(pth, prefix+"/") {
				found = append(found, pth)
			}
		}

		return found
	}

	t.Run("should return nil before Prepare", func(t *testing.T) {
		assert.Nil(t, NewGenOpts(ForServer()).ImportedPackages())
	})

	for _, tc := range []struct {
		strategy string
		flags    string
		notFlags string
	}{
		{strategy: "go-flags", flags: "github.com/jessevdk/go-flags", notFlags: "github.com/spf13/pflag"},
		{strategy: "pflag", flags: "github.com/spf13/pflag", notFlags: "github.com/jessevdk/go-flags"},
	} {
		t.Run("should list the packages of other modules with "+tc.strategy, func(t *testing.T) {
			target := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(target, "go.mod"), []byte("module example.com/app\n"), 0o600))

			opts := NewGenOpts(ForServer(), WithSpec(spec), WithTarget(target))
			opts.FlagStrategy = tc.strategy
			require.NoError(t, GenerateServer("todo", nil, nil, opts))

			imports := opts.ImportedPackages()
			assert.Contains(t, imports, "github.com/go-openapi/runtime")
			assert.Contains(t, imports, "github.com/go-openapi/strfmt")
			assert.Contains(t, imports, tc.flags)
			assert.NotContains(t, imports, tc.notFlags)
			require.NotEmpty(t, own(opts.imports.Paths(), "example.com/app"), "the server imports its own packages")
			assert.Empty(t, own(imports, "example.com/app"), "the module's own packages need no requirement")
			for _, pth := range imports {
				assert.TrueTf(t, strings.Contains(strings.SplitN(pth, "/", 2)[0], "."), "%q is not a standard library package", pth)
			}
		})
	}

	t.Run("should leave out the packages of the target under GOPATH", func(t *testing.T) {
		gopath := t.TempDir()
		target := filepath.Join(gopath, "src", "example.org", "project", "gen")
		require.NoError(t, os.MkdirAll(target, 0o700))
		t.Setenv("GOPATH", gopath)

		opts := NewGenOpts(ForServer(), WithSpec(spec), WithTarget(target))
		require.NoError(t, GenerateServer("todo", nil, nil, opts))

		imports := opts.ImportedPackages()
		assert.Contains(t, imports, "github.com/go-openapi/runtime")
		require.NotEmpty(t, own(opts.imports.Paths(), "example.org/project/gen"), "the server imports its own packages")
		assert.Empty(t, own(imports, "example.org/project/gen"))
	})
}
