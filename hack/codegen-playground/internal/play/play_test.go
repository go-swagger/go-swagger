// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package play

import (
	"log"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const todoPreset = "../../presets/todo-list.yaml"

func TestRun(t *testing.T) {
	t.Run("validate a valid spec", func(t *testing.T) {
		env := Run(Config{Action: "validate", Spec: todoPreset})
		require.True(t, env.OK)
		require.Empty(t, env.Files)
		require.False(t, env.Build.Checked)
	})

	for _, action := range []string{"model", "server", "client", "cli", "operation", "support"} {
		t.Run("generate "+action, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			env := Run(Config{Action: action, Spec: todoPreset, Out: out})

			require.True(t, env.OK, "%v", env.Diagnostics)
			require.NotEmpty(t, env.Files)
			require.Contains(t, env.Files, "go.mod", "--init-module writes the go.mod")
			require.Contains(t, env.Args, "--init-module")
			require.Contains(t, env.Args, "--restricted")
			require.False(t, env.Build.Checked)
			require.Equal(t, "no export data in this build", env.Build.Reason)
			require.True(t, slices.ContainsFunc(env.Diagnostics, func(d Diagnostic) bool {
				return d.Severity == SeverityInfo && d.Source == SourceGenerate && d.Code == "codegen.summary"
			}), "the generator diagnostics are collected: %v", env.Diagnostics)
			require.Len(t, env.Timings, 1)
			require.Equal(t, StepGenerate, env.Timings[0].Name)
			require.Positive(t, env.Timings[0].Ms)
			for _, f := range env.Files {
				require.FileExists(t, filepath.Join(out, filepath.FromSlash(f)))
			}
		})
	}

	t.Run("generator warnings carry their code and location", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		env := Run(Config{Action: "model", Spec: "../../../../testdata/bugs/1787/fixture-1787.yaml", Out: out})
		require.True(t, env.OK, "%v", env.Diagnostics)
		require.Contains(t, env.Diagnostics, Diagnostic{
			Severity: SeverityWarning, Source: SourceGenerate, Code: "codegen.undecodable-media", Location: "/paths/~1text-array/get",
			Message: `operation "textArray" produces only text/plain, which cannot decode the object, array or map schema of ` +
				`response(s) 200. If the server sends JSON, add application/json to "produces"`,
		})
	})

	t.Run("generate markdown", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		env := Run(Config{Action: "markdown", Spec: todoPreset, Out: out})
		require.True(t, env.OK, "%v", env.Diagnostics)
		require.Equal(t, []string{"API.md"}, env.Files)
		require.Equal(t, "no Go code", env.Build.Reason)
	})

	t.Run("extra flags reach the generator", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		env := Run(Config{Action: "model", Spec: todoPreset, Out: out, Args: []string{"--model-package", "entities"}})
		require.True(t, env.OK, "%v", env.Diagnostics)
		require.Contains(t, env.Files, "entities/task.go")
	})

	t.Run("keep-spec-order works with --rooted and no temp dir", func(t *testing.T) {
		work := t.TempDir()
		data, err := os.ReadFile(todoPreset)
		require.NoError(t, err)
		spec := filepath.Join(work, "spec.yaml")
		require.NoError(t, os.WriteFile(spec, data, filePerm)) //nolint:gosec // spec is below the test's own TempDir
		out := filepath.Join(t.TempDir(), "out")

		t.Setenv("TMPDIR", filepath.Join(work, "missing")) // as under WASI, where there is no /tmp
		env := Run(Config{Action: "model", Spec: spec, Out: out, Args: []string{"--keep-spec-order"}})
		require.True(t, env.OK, "%v", env.Diagnostics)
	})

	t.Run("output from a previous run is removed", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "out")
		require.NoError(t, os.MkdirAll(out, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(out, "stale.go"), []byte("package stale"), 0o600))

		env := Run(Config{Action: "model", Spec: todoPreset, Out: out})
		require.True(t, env.OK)
		require.NotContains(t, env.Files, "stale.go")
	})

	t.Run("invalid spec yields one diagnostic per problem", func(t *testing.T) {
		spec := filepath.Join(t.TempDir(), "spec.yaml")
		require.NoError(t, os.WriteFile(spec, []byte(`swagger: "2.0"
info: {title: bad, version: "1"}
paths:
  /a/{id}:
    get:
      responses:
        200: {description: ok, schema: {$ref: "#/definitions/Missing"}}
`), 0o600))

		for _, action := range []string{"validate", "server"} {
			env := Run(Config{Action: action, Spec: spec, Out: filepath.Join(t.TempDir(), "out")})
			require.False(t, env.OK, action)
			require.GreaterOrEqual(t, len(env.Diagnostics), 2, "%s: %v", action, env.Diagnostics)
			for _, d := range env.Diagnostics {
				if d.Severity == SeverityError {
					assert.Equal(t, SourceValidate, d.Source, "%s: %v", action, d)
				}
			}
		}
	})

	t.Run("restricted mode refuses a $ref to a loopback address", func(t *testing.T) {
		spec := filepath.Join(t.TempDir(), "spec.yaml")
		require.NoError(t, os.WriteFile(spec, []byte(`swagger: "2.0"
info: {title: remote, version: "1"}
paths: {}
definitions:
  Pet: {$ref: "http://127.0.0.1:1/pet.json#/Pet"}
`), 0o600))

		env := Run(Config{Action: "model", Spec: spec, Out: filepath.Join(t.TempDir(), "out")})
		require.False(t, env.OK)
		errs := slices.DeleteFunc(slices.Clone(env.Diagnostics), func(d Diagnostic) bool { return d.Severity != SeverityError })
		require.Len(t, errs, 1)
		require.Contains(t, errs[0].Message, "blocked dial to a non-public address")
	})

	t.Run("the YAML flags reach every action", func(t *testing.T) {
		spec := filepath.Join(t.TempDir(), "spec.yaml")
		require.NoError(t, os.WriteFile(spec, []byte(`swagger: "2.0"
info: {title: yaml, version: "1"}
paths:
  /pets:
    get: {operationId: getPets, responses: {"204": {description: done}}}
definitions:
  Pet:
    type: object
    type: object
    properties:
      tame: {type: boolean, default: yes}
`), 0o600))

		for _, action := range Actions {
			run := func(args ...string) Envelope {
				return Run(Config{Action: action, Spec: spec, Out: filepath.Join(t.TempDir(), "out"), Args: args})
			}

			env := run()
			require.False(t, env.OK, action)
			require.Contains(t, env.Diagnostics[len(env.Diagnostics)-1].Message, `[9:5] mapping key "type" already defined at [8:5]`, action)

			// YAML 1.2 reads the default as the string "yes", YAML 1.1 as true
			env = run("--allow-duplicate-keys")
			require.False(t, env.OK, action)
			require.Equal(t, SourceValidate, env.Diagnostics[len(env.Diagnostics)-1].Source, action)

			env = run("--allow-duplicate-keys", "--yaml11")
			require.True(t, env.OK, "%s: %v", action, env.Diagnostics)
		}
	})

	t.Run("validate rejects an unknown flag", func(t *testing.T) {
		env := Run(Config{Action: ActionValidate, Spec: todoPreset, Args: []string{"--no-such-flag"}})
		require.False(t, env.OK)
		require.Len(t, env.Diagnostics, 1)
		require.Equal(t, SourceArgs, env.Diagnostics[0].Source)
	})

	t.Run("unknown action", func(t *testing.T) {
		env := Run(Config{Action: "deploy", Spec: todoPreset})
		require.False(t, env.OK)
		require.Len(t, env.Diagnostics, 1)
		require.Equal(t, SourceArgs, env.Diagnostics[0].Source)
	})

	t.Run("unknown flag", func(t *testing.T) {
		env := Run(Config{Action: "model", Spec: todoPreset, Out: filepath.Join(t.TempDir(), "out"), Args: []string{"--no-such-flag"}})
		require.False(t, env.OK)
		require.Len(t, env.Diagnostics, 1)
		require.Equal(t, SourceArgs, env.Diagnostics[0].Source)
		require.Contains(t, env.Diagnostics[0].Message, "no-such-flag")
	})

	t.Run("the standard logger is restored", func(t *testing.T) {
		before := log.Writer()
		_ = Run(Config{Action: "validate", Spec: todoPreset})
		require.Equal(t, before, log.Writer())
	})
}
