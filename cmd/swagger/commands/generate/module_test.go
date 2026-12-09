// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate_test

import (
	"os"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"
	"golang.org/x/mod/modfile"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands/generate"
)

func TestGenerate_InitModule(t *testing.T) {
	spec := filepath.Join(testBase(), "testdata/codegen", "todolist.simpleheader.yml")

	modulePath := func(t *testing.T, dir string) string {
		t.Helper()

		content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		require.NoError(t, err)

		return modfile.ModulePath(content)
	}

	t.Run("--init-module names the module after the target", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "todo_models")

		m := &generate.Model{}
		_, err := flags.ParseArgs(m, []string{"--spec", spec, "--target", target, "--ensure-target", "--init-module"})
		require.NoError(t, err)

		require.NoError(t, m.Execute(nil))
		assert.EqualT(t, "todo-models", modulePath(t, target))
		assert.DirExists(t, filepath.Join(target, "models"))
	})

	t.Run("--module-path alone implies --init-module", func(t *testing.T) {
		target := t.TempDir()

		m := &generate.Model{}
		_, err := flags.ParseArgs(m, []string{"--spec", spec, "--target", target, "--module-path", "example.com/todo"})
		require.NoError(t, err)

		require.NoError(t, m.Execute(nil))
		assert.EqualT(t, "example.com/todo", modulePath(t, target))
	})
}
