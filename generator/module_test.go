// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/mod/modfile"

	templatesrepo "github.com/go-openapi/codegen/templates-repo"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// withApp gives g an app on an empty templates repository: initModule renders nothing.
func withApp(t *testing.T, g *GenOpts) *GenOpts {
	t.Helper()

	templates, err := templatesrepo.New()
	require.NoError(t, err)

	g.templates = templates
	require.NoError(t, g.buildApp())

	return g
}

func TestInitModule(t *testing.T) {
	readModule := func(t *testing.T, dir string) string {
		t.Helper()

		content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		require.NoError(t, err)

		return modfile.ModulePath(content)
	}

	t.Run("should write nothing when the option is not set", func(t *testing.T) {
		dir := t.TempDir()
		g := withApp(t, NewGenOpts(WithTarget(dir)))

		require.NoError(t, g.initModule())
		assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
	})

	t.Run("should name the module after the target directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "my_api")
		require.NoError(t, os.Mkdir(dir, 0o700))
		g := withApp(t, NewGenOpts(WithTarget(dir), WithInitModule("")))

		require.NoError(t, g.initModule())
		assert.EqualT(t, "my-api", readModule(t, dir))
	})

	t.Run("should declare the module path given", func(t *testing.T) {
		dir := t.TempDir()
		g := withApp(t, NewGenOpts(WithTarget(dir), WithInitModule("example.com/petstore")))

		require.NoError(t, g.initModule())
		assert.EqualT(t, "example.com/petstore", readModule(t, dir))
	})

	t.Run("with a target already in a module", func(t *testing.T) {
		enclosing := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(enclosing, "go.mod"), []byte("module example.com/outer\n\ngo 1.26\n"), 0o600))
		dir := filepath.Join(enclosing, "gen")
		require.NoError(t, os.Mkdir(dir, 0o700))

		t.Run("should write nothing when no module path is given", func(t *testing.T) {
			g := withApp(t, NewGenOpts(WithTarget(dir), WithInitModule("")))

			require.NoError(t, g.initModule())
			assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
		})

		t.Run("should fail when a module path is given", func(t *testing.T) {
			g := withApp(t, NewGenOpts(WithTarget(dir), WithInitModule("example.com/inner")))

			err := g.initModule()
			require.Error(t, err)
			assert.StringContainsT(t, err.Error(), `already in module "example.com/outer"`)
			assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
		})
	})

	t.Run("should reject an invalid module path", func(t *testing.T) {
		dir := t.TempDir()
		g := withApp(t, NewGenOpts(WithTarget(dir), WithInitModule("not a module!")))

		require.Error(t, g.initModule())
		assert.FileNotExists(t, filepath.Join(dir, "go.mod"))
	})

	t.Run("should write nothing when dumping template data", func(t *testing.T) {
		dir := t.TempDir()
		g := withApp(t, NewGenOpts(WithTarget(dir), WithInitModule("")))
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

func TestTidyModule(t *testing.T) {
	// tidyFixture writes a module example.com/app in a new directory, with a package in gen. go.mod requires
	// example.com/dep, which no file imports, from a local replace: go mod tidy drops the requirement, and needs no
	// network to do so.
	tidyFixture := func(t *testing.T) (root, gen string) {
		t.Helper()

		parent := t.TempDir()
		root = filepath.Join(parent, "app")
		gen = filepath.Join(root, "gen")
		dep := filepath.Join(parent, "dep")
		require.NoError(t, os.MkdirAll(gen, 0o700))
		require.NoError(t, os.MkdirAll(dep, 0o700))

		require.NoError(t, os.WriteFile(filepath.Join(dep, "go.mod"), []byte("module example.com/dep\n\ngo 1.25\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte(
			"module example.com/app\n\ngo 1.25\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n",
		), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(gen, "gen.go"), []byte("package gen\n\nimport _ \"strings\"\n"), 0o600))

		return root, gen
	}

	requires := func(t *testing.T, root string) []string {
		t.Helper()

		content, err := os.ReadFile(filepath.Join(root, "go.mod"))
		require.NoError(t, err)
		mod, err := modfile.Parse("go.mod", content, nil)
		require.NoError(t, err)

		paths := make([]string, 0, len(mod.Require))
		for _, r := range mod.Require {
			paths = append(paths, r.Mod.Path)
		}

		return paths
	}

	needsGo := func(t *testing.T) {
		t.Helper()

		if _, err := exec.LookPath("go"); err != nil {
			t.Skip("go mod tidy needs the go command")
		}
		t.Setenv("GOPROXY", "off")
		t.Setenv("GOFLAGS", "")
	}

	t.Run("should tidy the module enclosing the target", func(t *testing.T) {
		needsGo(t)
		root, gen := tidyFixture(t)

		var reported []Diagnostic
		g := withApp(t, NewGenOpts(WithTarget(gen), WithTidy()))
		g.diagnostics = newDiagnostics(func(d Diagnostic) { reported = append(reported, d) })

		require.NoError(t, g.tidyModule())
		assert.Empty(t, requires(t, root), "go mod tidy drops the requirement no file imports")

		require.Len(t, reported, 1)
		assert.EqualT(t, CodeModule, reported[0].Code)
		assert.StringContainsT(t, reported[0].Message, "example.com/app")
	})

	t.Run("should tidy under a go.work that does not list the module", func(t *testing.T) {
		needsGo(t)
		root, gen := tidyFixture(t)
		other := filepath.Join(filepath.Dir(root), "other")
		require.NoError(t, os.MkdirAll(other, 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(other, "go.mod"), []byte("module example.com/other\n\ngo 1.25\n"), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(root), "go.work"), []byte("go 1.25\n\nuse ./other\n"), 0o600))

		require.NoError(t, withApp(t, NewGenOpts(WithTarget(gen), WithTidy())).tidyModule())
		assert.Empty(t, requires(t, root))
	})

	t.Run("should do nothing when not asked or when nothing is written", func(t *testing.T) {
		noModule := t.TempDir()

		for name, g := range map[string]*GenOpts{
			"no --tidy":   NewGenOpts(WithTarget(noModule)),
			"--dump-data": NewGenOpts(WithTarget(noModule), WithTidy(), func(g *GenOpts) { g.DumpData = true }),
			"verify":      NewGenOpts(WithTarget(noModule), WithTidy(), func(g *GenOpts) { g.VerifyFile = func(string, []byte) {} }),
			"markdown":    NewGenOpts(WithTarget(noModule), WithTidy(), func(g *GenOpts) { g.skipImports = true }),
		} {
			require.NoErrorf(t, g.tidyModule(), "%s", name)
		}
	})

	t.Run("should fail when no module encloses the target", func(t *testing.T) {
		err := withApp(t, NewGenOpts(WithTarget(t.TempDir()), WithTidy())).tidyModule()
		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot tidy the module")
	})

	t.Run("should not tidy after a failed run", func(t *testing.T) {
		g := withApp(t, NewGenOpts(WithTarget(t.TempDir()), WithTidy()))
		g.diagnostics = newDiagnostics(nil)

		runErr := errors.New("run failed")
		assert.ErrorIs(t, g.finish(runErr), runErr, "finish returns the error of the run, not a tidy error")
	})
}

func TestDisplayPath(t *testing.T) {
	wd := t.TempDir()
	t.Chdir(wd)
	outside := t.TempDir()

	assert.EqualT(t, "./", displayPath(wd))
	assert.EqualT(t, filepath.Join("gen", "models"), displayPath(filepath.Join(wd, "gen", "models")))
	assert.EqualT(t, outside, displayPath(outside))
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
