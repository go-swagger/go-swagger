// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package play

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/gcexportdata"
	"golang.org/x/tools/go/packages"

	"github.com/go-openapi/testify/v2/require"
)

// exportsFor writes an export data zip for the given packages, as genexports does.
func exportsFor(t *testing.T, paths ...string) []byte {
	t.Helper()

	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes}, paths...)
	require.NoError(t, err)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, pkg := range pkgs {
		require.Empty(t, pkg.Errors)
		w, err := zw.Create(pkg.PkgPath)
		require.NoError(t, err)
		require.NoError(t, gcexportdata.Write(w, nil, pkg.Types))
	}
	require.NoError(t, zw.Close())

	return buf.Bytes()
}

// writeTree writes files (path relative to the root → content) below a new directory and returns it.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	}

	return root
}

func TestTypecheck(t *testing.T) {
	exports := exportsFor(t, "fmt", "strings")

	const models = `package models

import "strings"

type Name string

func (n Name) Upper() string { return strings.ToUpper(string(n)) }
`

	t.Run("clean tree builds", func(t *testing.T) {
		out := writeTree(t, map[string]string{
			"models/name.go": models,
			"main.go": `package main

import (
	"fmt"

	"example.com/play/models"
)

func main() { fmt.Println(models.Name("x").Upper()) }
`,
		})

		build, diags := typecheck(out, DefaultModule, exports)
		require.Empty(t, diags)
		require.True(t, build.Checked)
		require.True(t, build.OK)
		require.Equal(t, 2, build.Packages)
		require.Empty(t, build.NotChecked)
	})

	t.Run("planted errors come with file and line", func(t *testing.T) {
		out := writeTree(t, map[string]string{
			"models/name.go": models + `
var _ int64 = 9223372036854775808

func mismatch() int64 { var s string = "x"; return s }
`,
		})

		build, diags := typecheck(out, DefaultModule, exports)
		require.True(t, build.Checked)
		require.False(t, build.OK)
		require.Len(t, diags, 2)

		require.Equal(t, "models/name.go", diags[0].File)
		require.Equal(t, 9, diags[0].Line)
		require.Contains(t, diags[0].Message, "overflows")
		require.Equal(t, SourceTypecheck, diags[0].Source)

		require.Equal(t, 11, diags[1].Line)
		require.Contains(t, diags[1].Message, "cannot use s")
	})

	t.Run("syntax error comes with file and line", func(t *testing.T) {
		out := writeTree(t, map[string]string{"models/name.go": "package models\n\nfunc broken( {\n"})

		build, diags := typecheck(out, DefaultModule, exports)
		require.False(t, build.OK)
		require.NotEmpty(t, diags)
		require.Equal(t, "models/name.go", diags[0].File)
		require.Equal(t, 3, diags[0].Line)
	})

	t.Run("an import with no export data is not checked, not failed", func(t *testing.T) {
		out := writeTree(t, map[string]string{
			"models/name.go": models,
			"models/money.go": `package models

import "github.com/acme/money"

type Price struct{ Amount money.Amount }
`,
			"restapi/api.go": `package restapi

import "example.com/play/models"

var P models.Price
`,
			"other/ok.go": `package other

import "fmt"

var _ = fmt.Sprint(1)
`,
			"other/bad.go": `package other

var _ int = "planted"
`,
		})

		build, diags := typecheck(out, DefaultModule, exports)
		require.True(t, build.Checked)
		require.Equal(t, []string{"github.com/acme/money"}, build.NotChecked)
		require.Len(t, diags, 1, "only the error in a package free of the missing import counts")
		require.Equal(t, "other/bad.go", diags[0].File)
	})

	t.Run("unreadable export data", func(t *testing.T) {
		build, diags := typecheck(t.TempDir(), DefaultModule, []byte("not a zip"))
		require.False(t, build.Checked)
		require.Contains(t, build.Reason, "unreadable export data")
		require.Empty(t, diags)
	})
}
