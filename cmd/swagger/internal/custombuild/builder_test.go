// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package custombuild

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"testing"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const funcsSource = `package custom

import "text/template"

func AddFuncs(funcs template.FuncMap) { funcs["one"] = func() int { return 1 } }
`

// writeFiles writes files in a new directory. The packages only import the standard library, so go needs no network.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()

	dir, err := filepath.EvalSymlinks(t.TempDir()) // go list resolves the links of the temporary directory of macOS
	require.NoError(t, err)
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}

	return dir
}

func parseGoMod(t *testing.T, content []byte) (file *modfile.File, required map[string]string, replaced map[module.Version]module.Version) {
	t.Helper()

	file, err := modfile.Parse("go.mod", content, nil)
	require.NoError(t, err)
	required = make(map[string]string)
	for _, r := range file.Require {
		required[r.Mod.Path] = r.Mod.Version
	}
	replaced = make(map[module.Version]module.Version)
	for _, r := range file.Replace {
		replaced[r.Old] = r.New
	}

	return file, required, replaced
}

func TestManifest_Swagger(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"my shop/go.mod": `module example.com/shop/v2

go 1.25.0

replace (
	example.com/fork => example.com/ours v1.2.3
	example.com/near v1.0.0 => ../near
	github.com/go-swagger/go-swagger => ../old-swagger
)
`,
	})
	shop := filepath.Join(dir, "my shop")
	user := &modules{main: []goModule{{Path: "example.com/shop/v2", Dir: shop, GoMod: filepath.Join(shop, "go.mod"), GoVersion: "1.25.0"}}}
	packages := []userPackage{
		{Module: &goModule{Path: "example.com/shop/v2"}},
		{Module: &goModule{Path: "example.com/lib", Version: "v1.4.0"}},
	}

	t.Run("from a version", func(t *testing.T) {
		t.Parallel()

		content, err := manifest{path: commandPath + "/custom", user: user, packages: packages, version: "v0.39.0"}.render()
		require.NoError(t, err)
		file, required, replaced := parseGoMod(t, content)

		assert.EqualT(t, commandPath+"/custom", file.Module.Mod.Path)
		assert.EqualT(t, "1.25.0", file.Go.Version)
		assert.Equal(t, map[string]string{
			"example.com/shop/v2": "v2.0.0", "example.com/lib": "v1.4.0", swaggerModule: "v0.39.0",
		}, required)
		assert.Equal(t, map[module.Version]module.Version{
			{Path: "example.com/shop/v2"}:                 {Path: shop},
			{Path: "example.com/fork"}:                    {Path: "example.com/ours", Version: "v1.2.3"},
			{Path: "example.com/near", Version: "v1.0.0"}: {Path: filepath.Join(dir, "near")},
		}, replaced)
	})

	t.Run("from a directory", func(t *testing.T) {
		t.Parallel()

		content, err := manifest{path: commandPath + "/custom", user: user, packages: packages, version: "v0.39.0", source: dir}.render()
		require.NoError(t, err)
		_, required, replaced := parseGoMod(t, content)

		assert.EqualT(t, "v0.0.0", required[swaggerModule])
		assert.Equal(t, module.Version{Path: dir}, replaced[module.Version{Path: swaggerModule}])
	})
}

func TestManifest_Plugin(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": "module example.com/shop\n\ngo 1.25.0\n\nreplace example.com/pinned v1.1.0 => ./pinned\n",
	})
	content, err := manifest{
		path:     commandPath + "/plugin",
		user:     &modules{main: []goModule{{Path: "example.com/shop", Dir: dir, GoMod: filepath.Join(dir, "go.mod")}}},
		packages: []userPackage{{Module: &goModule{Path: "example.com/shop"}}},
		pinned: []*debug.Module{
			{Path: "example.com/pinned", Version: "v1.0.0"},
			{Path: "example.com/forked", Version: "v1.0.0", Replace: &debug.Module{Path: "example.com/fork", Version: "v1.0.1"}},
			{Path: "example.com/local", Version: "v0.0.0", Replace: &debug.Module{Path: dir, Version: "(devel)"}},
		},
		excluded: []module.Version{{Path: "example.com/pinned", Version: "v1.1.0"}},
	}.render()
	require.NoError(t, err)
	file, required, replaced := parseGoMod(t, content)

	assert.Equal(t, map[string]string{
		"example.com/shop": "v0.0.0", "example.com/pinned": "v1.0.0", "example.com/forked": "v1.0.0", "example.com/local": "v0.0.0",
	}, required)
	assert.Equal(t, map[module.Version]module.Version{
		{Path: "example.com/shop"}:   {Path: dir},
		{Path: "example.com/forked"}: {Path: "example.com/fork", Version: "v1.0.1"},
		{Path: "example.com/local"}:  {Path: dir},
	}, replaced)
	require.Len(t, file.Exclude, 1)
	assert.EqualT(t, "v1.1.0", file.Exclude[0].Mod.Version)
}

func TestNewerVersions(t *testing.T) {
	t.Parallel()

	dir := writeFiles(t, map[string]string{
		"go.mod": `module example.com/main

go 1.25.0

require (
	example.com/a v1.0.0
	example.com/b v1.0.0
	example.com/c v1.0.0
)

replace (
	example.com/a => ./a
	example.com/b => ./b
	example.com/c => ./c
)
`,
		"a/go.mod": "module example.com/a\n",
		"b/go.mod": "module example.com/b\n\nrequire example.com/a v1.2.0\n",
		"c/go.mod": "module example.com/c\n\nrequire example.com/a v1.1.0\n",
	})
	newer, err := newerVersions(t.Context(), dir, []string{"GOWORK=off"}, []*debug.Module{
		{Path: "example.com/a", Version: "v1.0.0"},
		{Path: "example.com/b", Version: "v1.0.0"},
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []module.Version{
		{Path: "example.com/a", Version: "v1.1.0"},
		{Path: "example.com/a", Version: "v1.2.0"},
	}, newer)
}

func TestFindModules_Workspace(t *testing.T) {
	t.Setenv("GOWORK", "")

	dir := writeFiles(t, map[string]string{
		"go.work":          "go 1.25.0\n\nuse (\n\t./shop\n\t./lib\n)\n\nreplace example.com/x => ./from-work\n",
		"shop/go.mod":      "module example.com/shop\n\ngo 1.24.0\n\nreplace example.com/x => ./from-shop\n",
		"lib/go.mod":       "module example.com/lib\n\ngo 1.25.0\n",
		"lib/go.sum":       "example.com/y v1.0.0 h1:abc=\n",
		"lib/lib/funcs.go": funcsSource,
	})
	found, err := findModules(t.Context(), filepath.Join(dir, "shop"))
	require.NoError(t, err)
	require.Len(t, found.main, 2)
	assert.EqualT(t, "1.25.0", found.goVersion())
	assert.StringContainsT(t, string(found.sums("")), "example.com/y v1.0.0")

	replaced, err := found.replacements()
	require.NoError(t, err)
	assert.Equal(t, map[module.Version]module.Version{
		{Path: "example.com/x"}: {Path: filepath.Join(dir, "from-work")},
	}, replaced)

	packages, err := findPackages(t.Context(), filepath.Join(dir, "shop"), []string{"example.com/lib/lib"})
	require.NoError(t, err)
	require.Len(t, packages, 1)
	assert.TrueT(t, packages[0].HasFuncs)
	assert.FalseT(t, packages[0].HasFormats)
}

func TestBuild_Errors(t *testing.T) {
	t.Setenv("GOWORK", "off")

	dir := writeFiles(t, map[string]string{
		"go.mod":                    "module example.com/shop\n\ngo 1.25.0\n",
		"custom/funcs.go":           funcsSource,
		"empty/empty.go":            "package empty\n\ntype T struct{}\n\nfunc (T) AddFuncs() {}\n",
		"program/main.go":           "package main\n\nfunc main() {}\n",
		"internal/private/funcs.go": funcsSource,
		"swagger.yaml":              "swagger: '2.0'",
		"swagger.yaml.exe":          "swagger: '2.0'",
	})
	static := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "GOOS", Value: "linux"}, {Key: "CGO_ENABLED", Value: "0"}}}
	windows := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "GOOS", Value: "windows"}, {Key: "CGO_ENABLED", Value: "1"}}}
	output := filepath.Join(t.TempDir(), "swagger")
	spec := filepath.Join(dir, "swagger.yaml")
	if runtime.GOOS == "windows" {
		spec += ".exe" // the builder adds it
	}

	for name, tc := range map[string]struct {
		builder Builder
		want    string
	}{
		"no package":             {Builder{Dir: dir, Output: output}, "a package is required"},
		"unknown package":        {Builder{Dir: dir, Output: output, Packages: []string{"example.com/shop/nope"}}, "example.com/shop/nope"},
		"no function":            {Builder{Dir: dir, Output: output, Packages: []string{"./empty"}}, registerFormatsSignature},
		"main package":           {Builder{Dir: dir, Output: output, Packages: []string{"./program"}}, "it is a main package"},
		"internal package":       {Builder{Dir: dir, Output: output, Packages: []string{"./internal/private"}}, "it is internal"},
		"standard library":       {Builder{Dir: dir, Output: output, Packages: []string{"fmt"}}, "it belongs to no module"},
		"no module":              {Builder{Dir: t.TempDir(), Output: output, Packages: []string{"./custom"}}, "go.mod"},
		"development build":      {Builder{Dir: dir, Output: output, Packages: []string{"./custom"}}, "--source"},
		"source is not a source": {Builder{Dir: dir, Output: output, Packages: []string{"./custom"}, Source: dir}, "no source of go-swagger"},
		"no output":              {Builder{Dir: dir, Packages: []string{"./custom"}, Version: "v0.39.0"}, "an output file is required"},
		"output is a spec":       {Builder{Dir: dir, Output: spec, Packages: []string{"./custom"}, Version: "v0.39.0"}, "is not a Go binary"},
		"output is a directory":  {Builder{Dir: dir, Output: dir, Packages: []string{"./custom"}, Version: "v0.39.0"}, "is a directory"},
		"plugin, no build info":  {Builder{Dir: dir, Output: output, Packages: []string{"./custom"}, Plugin: true}, "no build info"},
		"plugin, no cgo":         {Builder{Dir: dir, Output: output, Packages: []string{"./custom"}, Plugin: true, Info: static}, "without cgo"},
		"plugin, not on windows": {Builder{Dir: dir, Output: output, Packages: []string{"./custom"}, Plugin: true, Info: windows}, "not supported on windows"},
	} {
		t.Run(name, func(t *testing.T) {
			err := tc.builder.Build(t.Context())
			require.Error(t, err)
			require.ErrorContains(t, err, tc.want)
			assert.FileNotExists(t, output)
		})
	}

	t.Run("no go command", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		b := Builder{Dir: dir, Output: output, Packages: []string{"./custom"}, Version: "v0.39.0"}
		require.ErrorContains(t, b.Build(t.Context()), "needs the go command")
	})
}

func TestPluginSettings(t *testing.T) {
	t.Parallel()

	flags, env := pluginSettings(&debug.BuildInfo{
		GoVersion: "go1.27.5 X:nodwarf5",
		Settings: []debug.BuildSetting{
			{Key: "-buildmode", Value: "exe"},
			{Key: "-tags", Value: "osusergo,netgo"},
			{Key: "-trimpath", Value: "true"},
			{Key: "CGO_ENABLED", Value: "1"},
			{Key: "GOARCH", Value: "amd64"},
			{Key: "GOAMD64", Value: "v1"},
			{Key: "vcs", Value: "git"},
		},
	})
	assert.Equal(t, []string{"-tags=osusergo,netgo", "-trimpath=true"}, flags)
	assert.Equal(t, []string{"CGO_ENABLED=1", "GOARCH=amd64", "GOAMD64=v1", "GOTOOLCHAIN=go1.27.5"}, env)

	_, env = pluginSettings(&debug.BuildInfo{GoVersion: "devel go1.28-0a1b2c3"})
	assert.Empty(t, env)
}

func TestRenderMain(t *testing.T) {
	t.Parallel()

	formats := userPackage{ImportPath: "example.com/formats", HasFormats: true}
	funcs := userPackage{ImportPath: "example.com/funcs", HasFuncs: true}

	for i, tc := range []struct {
		plugin   bool
		packages []userPackage
		want     []string
		unwanted []string
	}{
		{false, []userPackage{formats, funcs}, []string{"custom0.RegisterFormats", "custom1.AddFuncs"}, []string{"custom0.AddFuncs", "custom1.RegisterFormats"}},
		{true, []userPackage{formats}, []string{"func RegisterFormats(", "custom0.RegisterFormats"}, []string{"AddFuncs", "text/template"}},
		{true, []userPackage{funcs}, []string{"func AddFuncs(", "custom0.AddFuncs"}, []string{"RegisterFormats", "strfmt"}},
		{true, []userPackage{formats, funcs}, []string{"custom0.RegisterFormats", "custom1.AddFuncs"}, []string{"custom0.AddFuncs"}},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()

			source, err := renderMain(tc.packages, tc.plugin)
			require.NoError(t, err)
			for _, want := range tc.want {
				assert.StringContainsT(t, string(source), want)
			}
			for _, unwanted := range tc.unwanted {
				assert.StringNotContainsT(t, string(source), unwanted)
			}
		})
	}
}

func TestCheck_OtherSystem(t *testing.T) {
	t.Parallel()

	var logs string
	b := Builder{Logf: func(format string, args ...any) { logs = fmt.Sprintf(format, args...) }}
	require.NoError(t, b.check(t.Context(), "does-not-exist", &modules{target: "plan9/mips"}))
	assert.StringContainsT(t, logs, "plan9/mips")

	require.ErrorContains(t, b.check(t.Context(), filepath.Join(t.TempDir(), "nope"), &modules{target: runtime.GOOS + "/" + runtime.GOARCH}), "does not start")
}

func TestSourceDir_InSwagger(t *testing.T) {
	t.Parallel()

	source, err := new(Builder).sourceDir(&modules{main: []goModule{{Path: swaggerModule, Dir: "/src/go-swagger"}}})
	require.NoError(t, err)
	assert.EqualT(t, "/src/go-swagger", source)
}

func TestOutputPath_Windows(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{"swagger-shop": "swagger-shop.exe", "swagger-shop.exe": "swagger-shop.exe"} {
		output, err := (&Builder{Output: filepath.Join(t.TempDir(), name)}).outputPath(&modules{exe: ".exe"})
		require.NoError(t, err)
		assert.EqualT(t, want, filepath.Base(output))
	}
}
