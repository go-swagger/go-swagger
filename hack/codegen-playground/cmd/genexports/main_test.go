// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/hack/codegen-playground/internal/play"
)

const (
	presetDir = "../../presets"
	docSite   = "../../../../docs/doc-site"
)

// knownBroken lists the preset/action pairs whose output does not compile, because of a generator defect. The test
// requires them to keep failing: remove the entry when the defect is fixed.
var knownBroken = map[string]string{
	"polymorphism.yaml/cli": "generate cli treats a discriminated base type as a struct",
}

var (
	exportsOnce sync.Once
	exportsZip  []byte
	errExports  error
)

// exports writes the export data as the doc build does, once per test binary.
func exports(t *testing.T) []byte {
	t.Helper()
	if testing.Short() {
		t.Skip("generates every preset and loads the export data of ~50 packages")
	}

	exportsOnce.Do(func() {
		imports, err := collect(presetDir)
		if err != nil {
			errExports = err
			return
		}
		for _, p := range baseline {
			imports[p] = true
		}
		paths := make([]string, 0, len(imports))
		for p := range imports {
			paths = append(paths, p)
		}
		sort.Strings(paths)

		zipPath := filepath.Join(t.TempDir(), "exports.zip") // read into memory before the first test ends
		if errExports = write(zipPath, paths); errExports != nil {
			return
		}
		exportsZip, errExports = os.ReadFile(zipPath)
	})
	require.NoError(t, errExports)

	return exportsZip
}

// TestPresetsBuild requires each preset to type-check with each Go action, with every import covered.
func TestPresetsBuild(t *testing.T) {
	zip := exports(t)

	specs, err := filepath.Glob(filepath.Join(presetDir, "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, specs)

	for _, spec := range specs {
		for _, action := range actions {
			t.Run(filepath.Base(spec)+"/"+action, func(t *testing.T) {
				env := play.Run(play.Config{Action: action, Spec: spec, Out: filepath.Join(t.TempDir(), "out"), Exports: zip})
				require.True(t, env.OK, "%v", env.Diagnostics)
				require.True(t, env.Build.Checked, env.Build.Reason)
				require.Empty(t, env.Build.NotChecked)

				if reason, ok := knownBroken[filepath.Base(spec)+"/"+action]; ok {
					require.False(t, env.Build.OK, "fixed? remove it from knownBroken: %s", reason)
					t.Logf("known broken: %s (%d type errors)", reason, len(env.Diagnostics))

					return
				}
				require.True(t, env.Build.OK, "%v", env.Diagnostics)
			})
		}
	}
}

// TestAuthFlagsBuild requires the output of the authentication options to type-check. No preset has a security scheme.
func TestAuthFlagsBuild(t *testing.T) {
	zip := exports(t)

	spec := filepath.Join(t.TempDir(), "spec.yaml")
	require.NoError(t, os.WriteFile(spec, []byte(`swagger: "2.0"
info: {title: auth, version: "1"}
securityDefinitions:
  key: {type: apiKey, in: header, name: X-Key}
  login: {type: basic}
  oauth: {type: oauth2, flow: application, tokenUrl: "https://example.com/token", scopes: {read: read pets}}
paths:
  /pets:
    get:
      operationId: getPets
      security: [{key: []}, {login: []}, {oauth: [read]}]
      responses: {"204": {description: done}}
`), 0o600))

	for _, tc := range []struct{ action, flag string }{
		{"server", "--with-auth"},
		{"server", "--with-auth-context"},
		{"server", "--with-auth-request"},
		{"client", "--with-auth"},
		{"cli", "--with-auth"},
	} {
		t.Run(tc.action+" "+tc.flag, func(t *testing.T) {
			env := play.Run(play.Config{
				Action: tc.action, Spec: spec, Out: filepath.Join(t.TempDir(), "out"), Args: []string{tc.flag}, Exports: zip,
			})
			require.True(t, env.OK, "%v", env.Diagnostics)
			require.Empty(t, env.Build.NotChecked)
			require.True(t, env.Build.OK, "%v", env.Diagnostics)
		})
	}
}

// TestPanelFlagsBuild requires the output of options no preset exercises to type-check, with every import covered.
func TestPanelFlagsBuild(t *testing.T) {
	zip := exports(t)

	for _, tc := range []struct{ action, flag string }{
		{"model", "--validation-constants"},
		{"model", "--rooted-error-path"},
		{"server", "--api-package=ops"},
		{"server", "--server-package=srv"},
		{"server", "--main-package=petstore"},
		{"server", "--exclude-spec"},
		{"server", "--compatibility-mode=intermediate"},
		{"server", "--with-go-run"},
		{"server", "--skip-support"},
		{"server", "--default-consumes=application/xml"},
		{"client", "--default-produces=application/xml"},
		{"cli", "--cli-package=petcli"},
	} {
		t.Run(tc.action+" "+tc.flag, func(t *testing.T) {
			env := play.Run(play.Config{
				Action: tc.action, Spec: filepath.Join(presetDir, "petstore.yaml"), Out: filepath.Join(t.TempDir(), "out"),
				Args: []string{tc.flag}, Exports: zip,
			})
			require.True(t, env.OK, "%v", env.Diagnostics)
			require.Empty(t, env.Build.NotChecked)
			require.True(t, env.Build.OK, "%v", env.Diagnostics)
		})
	}
}

var (
	tryShortcode = regexp.MustCompile(`\{\{<\s*try\s+(.*?)\s*>\}\}`)
	tryParam     = regexp.MustCompile(`(\w+)="([^"]*)"`)
)

// docLink is one {{< try >}} shortcode of the doc site. See the shortcode for its parameters.
type docLink struct {
	where  string
	params map[string]string
}

// TestDocLinks runs every "Try it in the playground" link of the doc site, both runs of an A/B link, and requires
// the output to type-check and to hold the file the link opens.
func TestDocLinks(t *testing.T) {
	zip := exports(t)

	links := docLinks(t)
	require.NotEmpty(t, links)

	for _, link := range links {
		t.Run(link.where, func(t *testing.T) {
			p := link.params
			for name := range p {
				require.Contains(t, []string{"preset", "action", "args", "flip", "from", "open", "label"}, name)
			}
			action := cmp.Or(p["action"], "model")
			require.Contains(t, actions, action)

			b, bFiles := run(t, zip, p["preset"], action, p["args"]+" "+p["flip"])
			if p["open"] != "" {
				require.Contains(t, b.Files, p["open"])
			}
			if p["flip"] != "" || p["from"] != "" {
				_, aFiles := run(t, zip, cmp.Or(p["from"], p["preset"]), action, p["args"])
				require.NotEqual(t, aFiles, bFiles, "A and B generate the same code: the link shows no diff")
				if p["open"] != "" {
					require.NotEqual(t, aFiles[p["open"]], bFiles[p["open"]], "the link opens %s, which does not change", p["open"])
				}
			}
		})
	}
}

// run generates preset and returns the envelope and the generated files by path.
func run(t *testing.T, zip []byte, preset, action, args string) (play.Envelope, map[string]string) {
	t.Helper()

	spec := filepath.Join(presetDir, preset+".yaml")
	if _, err := os.Stat(spec); err != nil {
		spec = filepath.Join(presetDir, "doc", preset+".yaml")
	}
	require.FileExists(t, spec, "no preset or doc spec named %q", preset)
	require.NotContains(t, args, `"`, "a link cannot quote its flags")

	out := filepath.Join(t.TempDir(), "out")
	env := play.Run(play.Config{Action: action, Spec: spec, Out: out, Args: strings.Fields(args), Exports: zip})
	require.True(t, env.OK, "%s %s %s: %v", action, preset, args, env.Diagnostics)
	require.True(t, env.Build.OK, "%s %s %s: %v", action, preset, args, env.Diagnostics)

	files := make(map[string]string, len(env.Files))
	for _, f := range env.Files {
		data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(f)))
		require.NoError(t, err)
		files[f] = string(data)
	}

	return env, files
}

func docLinks(t *testing.T) []docLink {
	t.Helper()

	var links []docLink
	site := os.DirFS(docSite)
	err := fs.WalkDir(site, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		data, err := fs.ReadFile(site, path)
		if err != nil {
			return err
		}
		for i, m := range tryShortcode.FindAllStringSubmatch(string(data), -1) {
			params := make(map[string]string)
			for _, kv := range tryParam.FindAllStringSubmatch(m[1], -1) {
				params[kv[1]] = kv[2]
			}
			links = append(links, docLink{where: fmt.Sprintf("%s/%d", path, i+1), params: params})
		}

		return nil
	})
	require.NoError(t, err)
	slices.SortFunc(links, func(a, b docLink) int { return strings.Compare(a.where, b.where) })

	return links
}
