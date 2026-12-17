// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands/generate"
)

func TestGenerateSupport(t *testing.T) {
	t.Run("should generate support with Responder", testGenerateSupport(false))
	t.Run("should generate support with StrictResponder", testGenerateSupport(true))
}

func testGenerateSupport(strict bool) func(*testing.T) {
	return func(t *testing.T) {
		specs := []string{
			"tasklist.basic.yml",
		}

		base := t.TempDir()

		for i, spec := range specs {
			t.Run(spec, func(t *testing.T) {
				pth := filepath.Join(testBase(), "testdata/codegen", spec)
				generated := filepath.Join(base, "codegen-"+strconv.Itoa(i))
				require.NoError(t, os.MkdirAll(generated, fs.ModePerm))

				m := &generate.Support{}
				if i == 0 {
					m.Shared.CopyrightFile = flags.Filename(filepath.Join(testBase(), "LICENSE"))
				}
				_, _ = flags.Parse(m)
				m.Shared.Spec = flags.Filename(pth)
				m.Shared.Target = flags.Filename(generated)
				m.Shared.StrictResponders = strict

				t.Run("go mod", gomodinit(generated))

				require.NoError(t, m.Execute([]string{}))
			})
		}
	}
}

func TestGenerateSupportImplementationPackage(t *testing.T) {
	const implementation = "example.com/impl"
	spec := flags.Filename(filepath.Join(testBase(), "testdata/codegen/impl.yml"))

	configureFiles := func(t *testing.T, target string) []string {
		t.Helper()

		files, err := filepath.Glob(filepath.Join(target, "restapi", "*configure_*.go"))
		require.NoError(t, err)

		return files
	}

	serverTarget := t.TempDir()
	t.Run("go mod for server", gomodinit(serverTarget))
	server := &generate.Server{}
	_, err := flags.ParseArgs(server, []string{"--implementation-package", implementation})
	require.NoError(t, err)
	server.Shared.Spec = spec
	server.Shared.Target = flags.Filename(serverTarget)
	require.NoError(t, server.Execute(nil))

	supportTarget := t.TempDir()
	t.Run("go mod for support", gomodinit(supportTarget))
	support := &generate.Support{}
	_, err = flags.ParseArgs(support, []string{"--implementation-package", implementation})
	require.NoError(t, err)
	support.Shared.Spec = spec
	support.Shared.Target = flags.Filename(supportTarget)
	require.NoError(t, support.Execute(nil))

	want := configureFiles(t, serverTarget)
	got := configureFiles(t, supportTarget)
	require.Len(t, want, 1)
	require.Len(t, got, 1)
	assert.EqualT(t, filepath.Base(want[0]), filepath.Base(got[0]))
	assert.TrueT(t, strings.HasPrefix(filepath.Base(got[0]), "auto_configure_"))

	content, err := os.ReadFile(got[0])
	require.NoError(t, err)
	assert.StringContainsT(t, string(content), implementation)
}

func TestServerPackageFlags(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		command  any
		accepted []string
		rejected []string
	}{
		{"server", &generate.Server{}, []string{"server-package", "implementation-package", "with-auth-context", "with-auth", "with-auth-request", "main-package"}, nil},
		{"support", &generate.Support{}, []string{"server-package", "implementation-package", "with-auth-context", "with-auth", "with-auth-request"}, []string{"main-package"}},
		{"operation", &generate.Operation{}, []string{"server-package"}, []string{"implementation-package", "with-auth-context", "with-auth", "with-auth-request", "main-package"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			parser := flags.NewParser(tc.command, flags.None)
			for _, name := range tc.accepted {
				assert.NotNil(t, parser.FindOptionByLongName(name), name)
			}
			for _, name := range tc.rejected {
				assert.Nil(t, parser.FindOptionByLongName(name), name)
			}
		})
	}
}
