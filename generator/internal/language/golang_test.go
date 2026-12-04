// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package language

import (
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestGolang_MangleFileName(t *testing.T) {
	o := &Options{}
	o.Init()
	res := o.MangleFileName("aFileEndingInOsNameWindows")
	assert.TrueT(t, strings.HasSuffix(res, "_windows"))

	o = GolangOpts()
	res = o.MangleFileName("aFileEndingInOsNameWindows")
	assert.TrueT(t, strings.HasSuffix(res, "_windows_swagger"))
	res = o.MangleFileName("aFileEndingInOsNameWindowsAmd64")
	assert.TrueT(t, strings.HasSuffix(res, "_windows_amd64_swagger"))
	res = o.MangleFileName("aFileEndingInTest")
	assert.TrueT(t, strings.HasSuffix(res, "_test_swagger"))
}

func TestGolang_ManglePackage(t *testing.T) {
	const defaultPackage = "default"
	o := GolangOpts()

	for _, v := range []struct {
		tested       string
		expectedPath string
		expectedName string
	}{
		{tested: "", expectedPath: defaultPackage, expectedName: defaultPackage},
		{tested: "select", expectedPath: "select_default", expectedName: "select_default"},
		{tested: "x", expectedPath: "x", expectedName: "x"},
		{tested: "a/b/c-d/e_f/g", expectedPath: "a/b/c-d/e_f/g", expectedName: "g"},
		{tested: "a/b/c-d/e_f/g-h", expectedPath: "a/b/c-d/e_f/g_h", expectedName: "g_h"},
		{tested: "a/b/c-d/e_f/2A", expectedPath: "a/b/c-d/e_f/nr2_a", expectedName: "nr2_a"},
		{tested: "a/b/c-d/e_f/#", expectedPath: "a/b/c-d/e_f/hash_tag", expectedName: "hash_tag"},
		{tested: "#help", expectedPath: "hash_tag_help", expectedName: "hash_tag_help"},
		{tested: "vendor", expectedPath: "vendor_swagger", expectedName: "vendor_swagger"},
		{tested: "internal", expectedPath: "internal_swagger", expectedName: "internal_swagger"},
	} {
		res := o.ManglePackagePath(v.tested, defaultPackage)
		assert.EqualT(t, v.expectedPath, res)
		res = o.ManglePackageName(v.tested, defaultPackage)
		assert.EqualT(t, v.expectedName, res)
	}
}

// Go literal initializer func.
func TestGolang_SliceInitializer(t *testing.T) {
	o := GolangOpts()
	goSliceInitializer := o.ArrayInitializerFunc

	a0 := []any{"a", "b"}
	res, err := goSliceInitializer(a0)
	require.NoError(t, err)
	assert.EqualT(t, `{"a","b",}`, res)

	a1 := []any{[]any{"a", "b"}, []any{"c", "d"}}
	res, err = goSliceInitializer(a1)
	require.NoError(t, err)
	assert.EqualT(t, `{{"a","b",},{"c","d",},}`, res)

	a2 := map[string]any{"a": "y", "b": "z"}
	res, err = goSliceInitializer(a2)
	require.NoError(t, err)
	assert.EqualT(t, `{"a":"y","b":"z",}`, res)

	_, err = goSliceInitializer(struct {
		A string `json:"a"`
		B func() string
	}{A: "good", B: func() string { return "" }})
	require.Error(t, err)

	a3 := []any{}
	res, err = goSliceInitializer(a3)
	require.NoError(t, err)
	assert.EqualT(t, `{}`, res)
}

func TestGolang_Imports(t *testing.T) {
	o := GolangOpts()

	// empty map: returns ""
	assert.Empty(t, o.Imports(map[string]string{}))

	// unaliased import (name matches last path component)
	res := o.Imports(map[string]string{"fmt": "fmt"})
	assert.StringContainsT(t, res, `"fmt"`)

	// aliased import (name differs from last path component)
	res = o.Imports(map[string]string{"myalias": "github.com/example/pkg"})
	assert.StringContainsT(t, res, `myalias "github.com/example/pkg"`)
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
