// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"os"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands/generate"
)

// TestYAMLFlags checks every command that loads a spec applies --allow-duplicate-keys and --yaml11 to the root document
// and to the documents that a $ref reaches.
func TestYAMLFlags(t *testing.T) {
	const (
		header = "swagger: '2.0'\ninfo:\n  title: test\n  version: '1'\n"
		paths  = "paths:\n  /pets:\n    get:\n      operationId: getPets\n      responses:\n        200:\n" +
			"          description: OK\n          schema:\n            $ref: "
		repeated = "type: object\n    description: first\n    description: second\n"
	)

	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		return path
	}

	root := write("root.yaml", header+paths+"'#/definitions/Pet'\ndefinitions:\n  Pet:\n    "+repeated)
	write("pet.yaml", "definitions:\n  Pet:\n    "+repeated)
	remote := write("remote.yaml", header+paths+"'pet.yaml#/definitions/Pet'\n")
	octal := write("octal.yaml", header+paths+"'#/definitions/Pet'\ndefinitions:\n  Pet:\n    type: object\n    properties:\n"+
		"      mode:\n        type: integer\n        default: 0777\n")
	other := write("other.yaml", header+"paths: {}\n")

	output := func(t *testing.T) string { t.Helper(); return filepath.Join(t.TempDir(), "out.json") }
	run := func(cmd flags.Commander, args ...string) error {
		rest, err := flags.ParseArgs(cmd, args)
		if err != nil {
			return err
		}

		return cmd.Execute(rest)
	}

	// specs are the documents to load: diff, mixin and "generate spec" do not follow a $ref
	for _, tc := range []struct {
		name   string
		specs  []string
		writes bool
		run    func(t *testing.T, out, spec string, args ...string) error
	}{
		{"validate", []string{root, remote}, false, func(_ *testing.T, _, spec string, args ...string) error {
			return run(&ValidateSpec{}, append(args, spec)...)
		}},
		{"expand", []string{root, remote}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&ExpandSpec{}, append(args, "--output", out, spec)...)
		}},
		{"flatten", []string{root, remote}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&FlattenSpec{}, append(args, "--output", out, spec)...)
		}},
		{"mixin primary", []string{root}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&MixinSpec{}, append(args, "--output", out, spec, other)...)
		}},
		{"mixin", []string{root}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&MixinSpec{}, append(args, "--output", out, other, spec)...)
		}},
		{"mixin with spec order", []string{root}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&MixinSpec{}, append(args, "--keep-spec-order", "--output", out, other, spec)...)
		}},
		{"diff", []string{root}, false, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&DiffCommand{}, append(args, "--dest", out, spec, spec)...)
		}},
		{"serve", []string{root, remote}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return serveTo(out, func(s *ServeCmd) ([]byte, error) { return s.loadSpec(spec, s.DocLoader(), nil) }, args...)
		}},
		{"serve with watch", []string{root, remote}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return serveTo(out, func(s *ServeCmd) ([]byte, error) {
				return s.loadSpec(spec, newRecordingLoader(s.DocLoader()).Load, nil)
			}, args...)
		}},
		{"generate spec", []string{root}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&generate.SpecFile{}, append(args, "--quiet", "--input", spec, "--output", out, "./initcmd")...)
		}},
		{"generate markdown", []string{root, remote}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&generate.Markdown{}, append(args, "--quiet", "--target", filepath.Dir(out), "--output", out, "--spec", spec)...)
		}},
		{"generate markdown with spec order", []string{root, remote}, true, func(_ *testing.T, out, spec string, args ...string) error {
			return run(&generate.Markdown{},
				append(args, "--quiet", "--keep-spec-order", "--target", filepath.Dir(out), "--output", out, "--spec", spec)...)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, spec := range tc.specs {
				t.Run(filepath.Base(spec), func(t *testing.T) {
					require.ErrorContains(t, tc.run(t, output(t), spec), `mapping key "description" already defined`)

					out := output(t)
					require.NoError(t, tc.run(t, out, spec, "--allow-duplicate-keys"))
					if !tc.writes {
						return
					}
					b, err := os.ReadFile(out)
					require.NoError(t, err)
					assert.StringContainsT(t, string(b), "first")
					assert.StringNotContainsT(t, string(b), "second")
				})
			}

			// 0777 is 777 in YAML 1.2, and 511 in YAML 1.1
			for want, args := range map[string][]string{"777": nil, "511": {"--yaml11"}} {
				out := output(t)
				require.NoError(t, tc.run(t, out, octal, args...))
				if !tc.writes {
					continue
				}
				b, err := os.ReadFile(out)
				require.NoError(t, err)
				assert.StringContainsT(t, string(b), want)
			}
		})
	}
}

func serveTo(out string, load func(*ServeCmd) ([]byte, error), args ...string) error {
	s := &ServeCmd{}
	if _, err := flags.ParseArgs(s, append(args, "--flatten")); err != nil {
		return err
	}
	b, err := load(s)
	if err != nil {
		return err
	}

	return os.WriteFile(out, b, 0o600)
}
