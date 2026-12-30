// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

// RunFormatsServer generates a server from the fixture testdata/enhancements/plugin-formats, then sends it values of each format.
//
// The names of the packages of the Go types conflict: one is named "errors", and two are named "custom".
//
// The path root leads to the root of the repository. The function generate writes the server in target, from the spec and the
// configuration file in fixture.
func RunFormatsServer(t *testing.T, root string, generate func(target, fixture string) error) {
	t.Helper()

	root, err := filepath.Abs(root)
	require.NoError(t, err)
	fixture := filepath.Join(root, "testdata", "enhancements", "plugin-formats")

	target := t.TempDir()
	GoModInit(target, WithGoModuleName("example.com/plugin-formats"))(t)
	GoModReplace(target, "github.com/go-swagger/go-swagger", root)(t)
	require.NoError(t, os.CopyFS(filepath.Join(target, "formatstest"), os.DirFS(filepath.Join(fixture, "formatstest"))))

	require.NoError(t, generate(target, fixture))

	GoModTidy(target)(t)
	GoExecInDir(target, "vet", "./...")(t)
	GoExecInDir(target, "test", "./...")(t)
}
