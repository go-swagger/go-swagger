// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const rendererSource = "package models\n\nfunc   Pet()   {}\n"

// rendererOpts returns options generating into a new module, with one template named after tplOpts.
func rendererOpts(t *testing.T, tplOpts TemplateOpts) (*GenOpts, string) {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/petstore\n"), 0o600))

	opts := testGenOpts(t)
	opts.Target = dir
	withTemplate(t, opts, tplOpts.templateName(), rendererSource)

	return opts, dir
}

func TestRenderer_WriteTo(t *testing.T) {
	t.Run("should format and write a target under --target", func(t *testing.T) {
		tplOpts := TemplateOpts{Name: "pet", Source: "pet"}
		opts, dir := rendererOpts(t, tplOpts)

		require.NoError(t, newRenderer(opts).writeTo(&tplOpts, nil, filepath.Join(dir, "models"), "pet.go"))

		written, err := os.ReadFile(filepath.Join(dir, "models", "pet.go"))
		require.NoError(t, err)
		assert.EqualT(t, "package models\n\nfunc Pet() {}\n", string(written))
	})

	t.Run("should accept a relative --target and an absolute folder", func(t *testing.T) {
		tplOpts := TemplateOpts{Name: "pet", Source: "pet"}
		opts, dir := rendererOpts(t, tplOpts)
		t.Chdir(dir)
		opts.Target = "."
		require.NoError(t, opts.buildApp())
		opts.resolveImportPath()

		require.NoError(t, newRenderer(opts).writeTo(&tplOpts, nil, filepath.Join(dir, "models"), "pet.go"))
		assert.FileExists(t, filepath.Join(dir, "models", "pet.go"))
	})

	t.Run("should refuse a target outside --target", func(t *testing.T) {
		tplOpts := TemplateOpts{Name: "pet", Source: "pet"}
		opts, dir := rendererOpts(t, tplOpts)
		outside := t.TempDir()

		err := newRenderer(opts).writeTo(&tplOpts, nil, outside, "pet.go")
		require.Error(t, err)
		assert.ErrorContains(t, err, "must stay under --target")
		assert.FileNotExists(t, filepath.Join(outside, "pet.go"))

		err = newRenderer(opts).writeTo(&tplOpts, nil, filepath.Join(dir, ".."), "pet.go")
		require.Error(t, err)
		assert.ErrorContains(t, err, "must stay under --target")
	})

	t.Run("should write a literal path in the target folder", func(t *testing.T) {
		// generate markdown sets --target to the folder of --output
		tplOpts := TemplateOpts{Name: "doc", Source: "doc", SkipFormat: true, literalPaths: true}
		opts, _ := rendererOpts(t, tplOpts)
		output := t.TempDir()
		opts.Target = output
		require.NoError(t, opts.buildApp())
		opts.resolveImportPath()

		require.NoError(t, newRenderer(opts).writeTo(&tplOpts, nil, output, "api.md"))

		written, err := os.ReadFile(filepath.Join(output, "api.md"))
		require.NoError(t, err)
		assert.EqualT(t, rendererSource, string(written), "skip_format writes the template output as is")
	})

	t.Run("should keep a write-once target, with an info diagnostic", func(t *testing.T) {
		for _, verify := range []bool{false, true} {
			tplOpts := TemplateOpts{Name: "configure", Source: "configure", SkipExists: true}
			opts, dir := rendererOpts(t, tplOpts)
			target := filepath.Join(dir, "configure.go")
			require.NoError(t, os.WriteFile(target, []byte("package edited\n"), 0o600))

			var reported []Diagnostic
			opts.diagnostics = newDiagnostics(func(d Diagnostic) { reported = append(reported, d) })
			verified := false
			if verify {
				opts.VerifyFile = func(string, []byte) { verified = true }
			}

			require.NoError(t, newRenderer(opts).writeTo(&tplOpts, nil, dir, "configure.go"))

			kept, err := os.ReadFile(target)
			require.NoError(t, err)
			assert.EqualT(t, "package edited\n", string(kept))
			assert.FalseT(t, verified, "a kept file is not verified")
			assert.EqualT(t, int64(0), opts.diagnostics.written.Load(), "a kept file is not counted as written")

			require.Len(t, reported, 1)
			assert.EqualT(t, SeverityInfo, reported[0].Severity)
			assert.EqualT(t, CodeSkippedFile, reported[0].Code)
			assert.StringContainsT(t, reported[0].Message, strconv.Quote(target), "the message quotes the path")
		}
	})

	t.Run("should pass the formatted bytes to VerifyFile and write nothing", func(t *testing.T) {
		tplOpts := TemplateOpts{Name: "pet", Source: "pet"}
		opts, dir := rendererOpts(t, tplOpts)

		var (
			verified string
			content  []byte
		)
		opts.VerifyFile = func(path string, generated []byte) {
			verified = path
			content = generated
		}

		require.NoError(t, newRenderer(opts).writeTo(&tplOpts, nil, filepath.Join(dir, "models"), "pet.go"))

		assert.EqualT(t, filepath.Join(dir, "models", "pet.go"), verified)
		assert.EqualT(t, "package models\n\nfunc Pet() {}\n", string(content))
		assert.DirNotExists(t, filepath.Join(dir, "models"))
	})
}
