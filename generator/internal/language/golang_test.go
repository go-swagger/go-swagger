// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package language

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// manglers builds the go language options once per mangler, so a test runs the same cases with each of them.
func manglers() []struct {
	name   string
	legacy bool
	opts   func() *Options
} {
	return []struct {
		name   string
		legacy bool
		opts   func() *Options
	}{
		{name: "codegen", opts: func() *Options { return GolangOpts() }},
		{name: "legacy", legacy: true, opts: func() *Options {
			o := GolangOpts()
			o.UseLegacyNaming()

			return o
		}},
	}
}

// expected holds what each mangler gives for a case.
type expected struct {
	codegen, legacy string
}

func (e expected) of(legacy bool) string {
	if legacy {
		return e.legacy
	}

	return e.codegen
}

func TestGolang_MangleFileName(t *testing.T) {
	t.Parallel()

	for _, m := range manglers() {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			o := m.opts()
			for _, v := range []struct {
				tested string
				want   expected
			}{
				{tested: "aFileEndingInOsNameWindows", want: expected{
					codegen: "a_file_ending_in_os_name_windows_swagger", legacy: "a_file_ending_in_os_name_windows_swagger",
				}},
				{tested: "aFileEndingInOsNameWindowsAmd64", want: expected{
					codegen: "a_file_ending_in_os_name_windows_amd64_swagger", legacy: "a_file_ending_in_os_name_windows_amd64_swagger",
				}},
				{tested: "aFileEndingInTest", want: expected{
					codegen: "a_file_ending_in_test_swagger", legacy: "a_file_ending_in_test_swagger",
				}},
				{tested: "get pet by ID", want: expected{codegen: "get_pet_by_id", legacy: "get_pet_by_id"}},
				{tested: "v1.Pod", want: expected{codegen: "v1_pod", legacy: "v1_pod"}},
				{tested: "../x", want: expected{codegen: "dot_dot_slash_x", legacy: "x"}},
			} {
				assert.EqualTf(t, v.want.of(m.legacy), o.MangleFileName(v.tested), "MangleFileName(%q)", v.tested)
			}
		})
	}

	t.Run("without the go file name rules", func(t *testing.T) {
		t.Parallel()

		o := &Options{}
		o.Init()
		o.UseLegacyNaming()
		res := o.MangleFileName("aFileEndingInOsNameWindows")
		assert.TrueT(t, strings.HasSuffix(res, "_windows"))
	})
}

func TestGolang_ManglePackage(t *testing.T) {
	t.Parallel()

	const defaultPackage = "default"

	for _, m := range manglers() {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			o := m.opts()
			for _, v := range []struct {
				tested string
				path   expected
				name   expected
			}{
				{tested: "", path: expected{defaultPackage, defaultPackage}, name: expected{defaultPackage, defaultPackage}},
				{tested: "select", path: expected{"select_swagger", "select_default"}, name: expected{"select_swagger", "select_default"}},
				{tested: "x", path: expected{"x", "x"}, name: expected{"x", "x"}},
				{tested: "a/b/c-d/e_f/g", path: expected{"a/b/c-d/e_f/g", "a/b/c-d/e_f/g"}, name: expected{"g", "g"}},
				{tested: "a/b/c-d/e_f/g-h", path: expected{"a/b/c-d/e_f/g_h", "a/b/c-d/e_f/g_h"}, name: expected{"g_h", "g_h"}},
				{tested: "a/b/c-d/e_f/2A", path: expected{"a/b/c-d/e_f/two_a", "a/b/c-d/e_f/nr2_a"}, name: expected{"two_a", "nr2_a"}},
				{tested: "a/b/c-d/e_f/#", path: expected{"a/b/c-d/e_f/hash", "a/b/c-d/e_f/hash_tag"}, name: expected{"hash", "hash_tag"}},
				{tested: "#help", path: expected{"hash_help", "hash_tag_help"}, name: expected{"hash_help", "hash_tag_help"}},
				{tested: "vendor", path: expected{"vendor_swagger", "vendor_swagger"}, name: expected{"vendor_swagger", "vendor_swagger"}},
				{tested: "internal", path: expected{"internal_swagger", "internal_swagger"}, name: expected{"internal_swagger", "internal_swagger"}},
				{tested: "main", path: expected{"main_swagger", "main"}, name: expected{"main_swagger", "main"}},
				{tested: "v2", path: expected{"version2", "v2"}, name: expected{"version2", "v2"}},
				{tested: "abc_linux", path: expected{"abc_linux", "abc_linux"}, name: expected{"abc_linux", "abc_linux"}},
			} {
				assert.EqualTf(t, v.path.of(m.legacy), o.ManglePackagePath(v.tested, defaultPackage), "ManglePackagePath(%q)", v.tested)
				assert.EqualTf(t, v.name.of(m.legacy), o.ManglePackageName(v.tested, defaultPackage), "ManglePackageName(%q)", v.tested)
			}
		})
	}
}

func TestDefaultGoFormatFunc(t *testing.T) {
	o := GolangOpts()

	t.Run("should drop the imports the code does not use, third-party ones included", func(t *testing.T) {
		src := []byte(`package main

import (
	"bytes"
	"fmt"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/swag/conv"
)

func main() { fmt.Println(conv.Bool(true)) }
`)
		res, err := o.FormatContent("test.go", src)
		require.NoError(t, err)

		assert.StringContainsT(t, string(res), `"fmt"`)
		assert.StringContainsT(t, string(res), `"github.com/go-openapi/swag/conv"`)
		assert.StringNotContainsT(t, string(res), `"bytes"`)
		assert.StringNotContainsT(t, string(res), `"github.com/go-openapi/strfmt"`)
	})

	t.Run("should never add an import", func(t *testing.T) {
		src := []byte("package main\n\nfunc main() { fmt.Println() }\n")
		res, err := o.FormatContent("test.go", src)
		require.NoError(t, err)

		assert.StringNotContainsT(t, string(res), "import")
	})

	t.Run("should group the standard library, go-openapi, local prefixes and the rest", func(t *testing.T) {
		src := []byte(`package main

import (
	"github.com/spf13/cobra"
	"example.com/api/models"
	"github.com/go-openapi/runtime"
	"fmt"
)

var _ = []any{cobra.Command{}, models.X, runtime.JSONMime, fmt.Sprint}
`)
		res, err := o.FormatContent("test.go", src, WithFormatLocalPrefixes("example.com/api"))
		require.NoError(t, err)

		assert.StringContainsT(t, string(res), `import (
	"fmt"

	"github.com/go-openapi/runtime"

	"example.com/api/models"

	"github.com/spf13/cobra"
)`)
	})

	t.Run("should format a fragment", func(t *testing.T) {
		res, err := o.FormatContent("fragment.go", []byte("func f()   {\nreturn\n}\n"))
		require.NoError(t, err)

		assert.EqualT(t, "func f() {\n\treturn\n}\n", string(res))
	})

	t.Run("should apply the gofumpt rules only when asked", func(t *testing.T) {
		src := []byte("package main\n\nfunc f() {\n\n\tprintln()\n\n}\n")

		plain, err := o.FormatContent("test.go", src)
		require.NoError(t, err)
		assert.StringContainsT(t, string(plain), "{\n\n\tprintln()", "gofmt keeps the empty line")

		fumpt, err := o.FormatContent("test.go", src, WithGoFumpt(true))
		require.NoError(t, err)
		assert.StringContainsT(t, string(fumpt), "{\n\tprintln()\n}", "gofumpt drops the empty lines")
	})

	t.Run("should fail on code that does not parse", func(t *testing.T) {
		_, err := o.FormatContent("test.go", []byte("package main\n\nfunc {\n"))
		require.Error(t, err)
	})
}

func TestConfigureGoFumpt(t *testing.T) {
	t.Run("should take a language version and extra rules", func(t *testing.T) {
		require.NoError(t, ConfigureGoFumpt("go1.25", []string{"group_params"}))
		t.Cleanup(func() { _ = ConfigureGoFumpt("", nil) })
	})

	t.Run("should reject a rule gofumpt does not know", func(t *testing.T) {
		require.Error(t, ConfigureGoFumpt("", []string{"no_such_rule"}))
	})
}

func TestRelPathToRelGoPath(t *testing.T) {
	assert.EqualT(t, "", relPathToRelGoPath("/base", "."))
	assert.EqualT(t, "/sub/pkg", relPathToRelGoPath("/base", "/base/sub/pkg"))
	assert.EqualT(t, "/pkg", relPathToRelGoPath("/base", "/base/pkg"))
}

func TestCheckPrefixAndFetchRelativePath(t *testing.T) {
	ok, rel := CheckPrefixAndFetchRelativePath("/home/user/go/src/mypackage", "/home/user/go/src")
	assert.TrueT(t, ok)
	assert.EqualT(t, "mypackage", rel)

	ok, _ = CheckPrefixAndFetchRelativePath("/other/path", "/home/user/go/src")
	assert.FalseT(t, ok)
}

func TestEnclosingModule(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/outer\n\ngo 1.26\n"), 0o600))

	t.Run("should find the go.mod of a parent", func(t *testing.T) {
		dir := filepath.Join(root, "a", "b")
		require.NoError(t, os.MkdirAll(dir, 0o700))

		mod, modDir, err := EnclosingModule(dir)
		require.NoError(t, err)
		assert.EqualT(t, "example.com/outer", mod)
		assert.EqualT(t, root, modDir)
	})

	t.Run("should skip a go.mod that is not a file", func(t *testing.T) {
		dir := filepath.Join(root, "c")
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "go.mod"), 0o700))

		mod, modDir, err := EnclosingModule(dir)
		require.NoError(t, err)
		assert.EqualT(t, "example.com/outer", mod)
		assert.EqualT(t, root, modDir)
	})
}

func TestDefaultGoBaseImportErr_NoModule(t *testing.T) {
	t.Setenv("GOPATH", t.TempDir())
	target := t.TempDir()

	_, err := DefaultGoBaseImportErr(target)
	require.Error(t, err)
	assert.StringContainsT(t, err.Error(), "--init-module")
	assert.StringContainsT(t, err.Error(), `"go mod init"`)
}

func TestDefaultGoBaseImportErr_ModuleBeforeGoPath(t *testing.T) {
	const module = "example.com/mod"

	// layout returns a GOPATH, and a target in its src tree.
	layout := func(t *testing.T) (gopath, target string) {
		t.Helper()

		gopath = t.TempDir()
		target = filepath.Join(gopath, "src", "example.org", "project", "gen")
		require.NoError(t, os.MkdirAll(target, 0o700))

		return gopath, target
	}
	writeGoMod := func(t *testing.T, target, content string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(target), "go.mod"), []byte(content), 0o600))
	}
	// notADir returns a GOPATH that is a regular file: stat of its src fails with ENOTDIR on unix.
	notADir := func(t *testing.T) string {
		t.Helper()
		file := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(file, nil, 0o600))

		return file
	}
	noHome := func(t *testing.T) {
		t.Helper()
		for _, key := range []string{"GOPATH", "HOME", "USERPROFILE", "home"} {
			t.Setenv(key, "")
		}
	}

	t.Run("should prefer the module inside GOPATH", func(t *testing.T) {
		gopath, target := layout(t)
		writeGoMod(t, target, "module "+module+"\n")
		t.Setenv("GOPATH", gopath)

		base, err := DefaultGoBaseImportErr(target)
		require.NoError(t, err)
		assert.EqualT(t, module+"/gen", base)
	})

	t.Run("should use GOPATH without a go.mod", func(t *testing.T) {
		gopath, target := layout(t)
		t.Setenv("GOPATH", gopath)

		base, err := DefaultGoBaseImportErr(target)
		require.NoError(t, err)
		assert.EqualT(t, "example.org/project/gen", base)
	})

	t.Run("should use GOPATH when go.mod declares no module", func(t *testing.T) {
		gopath, target := layout(t)
		writeGoMod(t, target, "go 1.26\n")
		t.Setenv("GOPATH", gopath)

		base, err := DefaultGoBaseImportErr(target)
		require.NoError(t, err)
		assert.EqualT(t, "example.org/project/gen", base)
	})

	t.Run("should use the module when GOPATH is unusable", func(t *testing.T) {
		_, target := layout(t)
		writeGoMod(t, target, "module "+module+"\n")
		t.Setenv("GOPATH", notADir(t))

		base, err := DefaultGoBaseImportErr(target)
		require.NoError(t, err)
		assert.EqualT(t, module+"/gen", base)
	})

	t.Run("should use the module without GOPATH and home directory", func(t *testing.T) {
		_, target := layout(t)
		writeGoMod(t, target, "module "+module+"\n")
		noHome(t)

		base, err := DefaultGoBaseImportErr(target)
		require.NoError(t, err)
		assert.EqualT(t, module+"/gen", base)
	})

	t.Run("should return the GOPATH error without a go.mod", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("windows reports a path below a regular file as not found")
		}

		_, target := layout(t)
		gopath := notADir(t)
		t.Setenv("GOPATH", gopath)

		_, err := DefaultGoBaseImportErr(target)
		require.Error(t, err)
		assert.StringContainsT(t, err.Error(), gopath)
	})

	t.Run("should return the home directory error without a go.mod", func(t *testing.T) {
		_, target := layout(t)
		noHome(t)

		_, err := DefaultGoBaseImportErr(target)
		require.Error(t, err)
		assert.StringContainsT(t, err.Error(), "home dir")
	})
}
