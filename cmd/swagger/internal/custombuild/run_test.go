// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package custombuild

import (
	"bytes"
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

var errCheck = errors.New("the plugin does not load")

const (
	customSource = `package custom

import (
	"strings"
	"text/template"

	"github.com/go-openapi/strfmt"
)

type SKU string

func (s SKU) String() string                { return string(s) }
func (s SKU) MarshalText() ([]byte, error)  { return []byte(s), nil }
func (s *SKU) UnmarshalText(b []byte) error { *s = SKU(b); return nil }

func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("sku", new(SKU), IsSKU)

	return nil
}

func IsSKU(text string) bool { return strings.HasPrefix(text, "K") }

func AddFuncs(funcs template.FuncMap) { funcs["shout"] = strings.ToUpper }
`

	wrongSource = `package wrong

import "github.com/go-openapi/strfmt"

func RegisterFormats(registry strfmt.Registry) {}
`

	// The validator of this package has no name.
	closureSource = `package closure

import (
	"net/netip"

	"github.com/go-openapi/strfmt"
)

func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("ip-addr", new(netip.Addr), func(text string) bool { return text != "" })

	return nil
}
`

	specSource = `swagger: "2.0"
info: {title: shop, version: "1"}
paths:
  /items:
    get:
      operationId: listItems
      responses: {200: {description: ok, schema: {$ref: '#/definitions/Item'}}}
definitions:
  Item:
    type: object
    properties:
      code: {type: string, format: sku, default: VALUE}
`
)

// TestBuild_Run builds a swagger and a plugin from the source of this repository, and runs commands with both.
//
//nolint:paralleltest // the steps share the binaries
func TestBuild_Run(t *testing.T) {
	root, err := filepath.Abs("../../../..")
	require.NoError(t, err)
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)
	shop := writeFiles(t, map[string]string{
		"go.mod":           shopGoMod(t, root),
		"go.sum":           string(sums),
		"custom/custom.go": customSource,
		"wrong/wrong.go":   wrongSource,
		"closure/c.go":     closureSource,
		"bad.yaml":         strings.ReplaceAll(specSource, "VALUE", "X1"),
		"good.yaml":        strings.ReplaceAll(specSource, "VALUE", "K1"),
	})

	// a template that calls the function of the package
	model, err := os.ReadFile(filepath.Join(root, "generator", "templates", "model.gotmpl"))
	require.NoError(t, err)
	templates := writeFiles(t, map[string]string{"model.gotmpl": string(model) + "\n// {{ shout \"custom template\" }}\n"})
	generated := filepath.Join(shop, "models", "item.go")

	bin := t.TempDir()
	exe := ""
	if runtime.GOOS == "windows" {
		exe = ".exe"
	}

	t.Run("should show the expected signature when it is wrong", func(t *testing.T) {
		b := Builder{Dir: shop, Packages: []string{"./wrong"}, Output: filepath.Join(bin, "wrong"), Source: root}
		err := b.Build(t.Context())
		require.Error(t, err)
		require.ErrorContains(t, err, "cannot use custom0.RegisterFormats")
		require.ErrorContains(t, err, registerFormatsSignature)
	})

	const noName = `format "ip-addr": the validator must be an exported function`
	t.Run("should not write a swagger with a format that generated code can't use", func(t *testing.T) {
		b := Builder{Dir: shop, Packages: []string{"./closure"}, Output: filepath.Join(bin, "closure"), Source: root}
		require.ErrorContains(t, b.Build(t.Context()), noName)
		entries, err := os.ReadDir(bin)
		require.NoError(t, err)
		assert.Empty(t, entries)
	})

	custom := filepath.Join(bin, "swagger-shop") + exe
	b := Builder{Dir: shop, Packages: []string{"./custom"}, Output: filepath.Join(bin, "swagger-shop"), Source: root}
	require.NoError(t, b.Build(t.Context()))

	t.Run("should use the linked formats", func(t *testing.T) {
		out, err := runIn(t, shop, custom, "validate", "bad.yaml")
		require.Error(t, err, out)
		assert.StringContainsT(t, out, "code")

		out, err = runIn(t, shop, custom, "validate", "good.yaml")
		require.NoError(t, err, out)
		assert.StringNotContainsT(t, out, "is not known")

		out, err = runIn(t, shop, custom, "generate", "model", "-f", "good.yaml", "-t", ".")
		require.NoError(t, err, out)
		model, err := os.ReadFile(generated)
		require.NoError(t, err)
		assert.StringContainsT(t, string(model), "custom.SKU")

		out, err = runIn(t, shop, custom, "generate", "client", "-f", "good.yaml", "-t", ".", "--skip-models")
		require.NoError(t, err, out)
		client, err := filepath.Glob(filepath.Join(shop, "client", "operations", "*.go"))
		require.NoError(t, err)
		var code strings.Builder
		for _, file := range client {
			data, err := os.ReadFile(file)
			require.NoError(t, err)
			code.Write(data)
		}
		assert.StringContainsT(t, code.String(), `registry.Add("sku", new(custom.SKU), custom.IsSKU)`)
	})

	t.Run("should use the linked template functions", func(t *testing.T) {
		out, err := runIn(t, shop, custom, "generate", "model", "-f", "good.yaml", "-t", ".", "-T", templates)
		require.NoError(t, err, out)
		assertFileContains(t, generated, "// CUSTOM TEMPLATE")
	})

	t.Run("should list the packages and not update itself", func(t *testing.T) {
		out, err := runIn(t, shop, custom, "version")
		require.NoError(t, err, out)
		assert.StringContainsT(t, out, "package: example.com/shop/custom")

		out, err = runIn(t, shop, custom, "self-update")
		require.Error(t, err, out)
		assert.StringContainsT(t, out, "built by swagger build")
	})

	t.Run("should build a plugin that the running swagger loads", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("go plugins are not supported on windows")
		}
		if out, err := runIn(t, root, "go", "env", "CGO_ENABLED"); err != nil || strings.TrimSpace(out) != "1" {
			t.Skip("go plugins need cgo")
		}

		swagger, plugin := filepath.Join(bin, "swagger"), filepath.Join(bin, "custom.so")
		out, err := runIn(t, root, "go", "build", "-trimpath", "-o", swagger, "./cmd/swagger")
		require.NoError(t, err, out)
		out, err = runIn(t, shop, swagger, "build", "--with", "./custom", "--plugin", "-o", plugin)
		require.NoError(t, err, out)

		out, err = runIn(t, shop, swagger, "validate", "-p", plugin, "bad.yaml")
		require.Error(t, err, out)
		assert.StringContainsT(t, out, "must be of type sku")
		out, err = runIn(t, shop, swagger, "validate", "-p", plugin, "good.yaml")
		require.NoError(t, err, out)

		require.NoError(t, os.Remove(generated))
		out, err = runIn(t, shop, swagger, "generate", "model", "-f", "good.yaml", "-t", ".", "-T", templates, "-p", plugin)
		require.NoError(t, err, out)
		assertFileContains(t, generated, "// CUSTOM TEMPLATE")

		// the same build in this process, on top of the plugin, with an error of the check
		info, err := buildinfo.ReadFile(swagger)
		require.NoError(t, err)
		before, err := os.ReadFile(plugin)
		require.NoError(t, err)
		var logs strings.Builder
		b := Builder{
			Dir: shop, Packages: []string{"./custom"}, Output: plugin, Plugin: true, Info: info, Keep: true,
			Logf: func(format string, args ...any) { fmt.Fprintf(&logs, format, args...) },
			CheckPlugin: func(path string) error {
				assert.FileExists(t, path)
				assert.NotEqual(t, plugin, path)

				return errCheck
			},
		}
		require.ErrorIs(t, b.Build(t.Context()), errCheck)
		after, err := os.ReadFile(plugin)
		require.NoError(t, err)
		assert.TrueT(t, bytes.Equal(before, after), "the plugin must not change when the check fails")

		_, kept, ok := strings.Cut(logs.String(), "the generated module is in ")
		require.TrueT(t, ok, logs.String())
		assert.FileExists(t, filepath.Join(kept, mainFile))
		require.NoError(t, os.RemoveAll(kept))

		out, err = runIn(t, shop, swagger, "build", "--with", "./closure", "--plugin", "-o", plugin+".new")
		require.Error(t, err, out)
		assert.StringContainsT(t, out, noName)
		assert.FileNotExists(t, plugin+".new")
	})
}

func assertFileContains(t *testing.T, path, want string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.StringContainsT(t, string(data), want)
}

// shopGoMod returns the go.mod of a module that requires strfmt like the module at root does.
func shopGoMod(t *testing.T, root string) string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	require.NoError(t, err)
	file, err := modfile.Parse("go.mod", data, nil)
	require.NoError(t, err)

	var content strings.Builder
	content.WriteString("module example.com/shop\n\ngo " + file.Go.Version + "\n\nrequire (\n")
	for _, r := range file.Require {
		fmt.Fprintf(&content, "\t%s %s // indirect\n", r.Mod.Path, r.Mod.Version)
	}

	content.WriteString(")\n")
	for _, r := range file.Replace {
		if r.New.Version == "" && !filepath.IsAbs(r.New.Path) {
			r.New.Path = filepath.Join(root, r.New.Path)
		}
		fmt.Fprintf(&content, "\nreplace %s %s => %s %s\n", r.Old.Path, r.Old.Version, r.New.Path, r.New.Version)
	}

	return content.String()
}

func runIn(t *testing.T, dir, name string, args ...string) (string, error) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.CombinedOutput()

	return string(out), err
}
