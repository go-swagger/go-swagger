// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yamlflags

import (
	"os"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestFlags(t *testing.T) {
	const doc = "swagger: '2.0'\ninfo:\n  title: first\n  title: second\n  version: yes\npaths: {}\n"

	// without an extension, loads parses the document after the loader returns it
	for _, name := range []string{"spec.yaml", "spec"} {
		t.Run("with file "+name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			require.NoError(t, os.WriteFile(path, []byte(doc), 0o600))

			t.Run("should reject a repeated key by default", func(t *testing.T) {
				_, err := parse(t).Spec(path)
				require.ErrorContains(t, err, `[4:3] mapping key "title" already defined at [3:3]`)
			})

			t.Run("should keep the first value with --allow-duplicate-keys", func(t *testing.T) {
				loaded, err := parse(t, "--allow-duplicate-keys").Spec(path)
				require.NoError(t, err)
				assert.EqualT(t, "first", loaded.Spec().Info.Title)
				assert.EqualT(t, "yes", loaded.Spec().Info.Version)
			})

			t.Run("should read yes as true with --yaml11", func(t *testing.T) {
				_, err := parse(t, "--allow-duplicate-keys", "--yaml11").Spec(path)
				require.ErrorContains(t, err, "bool") // the version is no longer a string
			})
		})
	}
}

func parse(t *testing.T, args ...string) Flags {
	t.Helper()

	var f Flags
	_, err := flags.ParseArgs(&f, args)
	require.NoError(t, err)

	return f
}
