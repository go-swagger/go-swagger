// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build stress

package generator

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

// These tests generate code with GenOpts.Parallel set to 1 and to 8, then compare the outputs file by file.
//
// They are meant to run with -race. Run them with:
//
//	go test -race -tags stress -run Parallel ./generator/
//
// They are too heavy for every pull request and run in the weekly workflow only.

const (
	stressSize     = 40
	stressParallel = 8
	stressModule   = "example.com/stress"
)

// TestParallelGenerate checks that parallel rendering produces the same files as sequential rendering.
//
// The spec has tuple bodies and tuple definitions.
// Building a tuple adds an anonymous struct to the shared spec (see makeNewStruct),
// so a build running concurrently with another one races on the spec definitions.
func TestParallelGenerate(t *testing.T) {
	defer discardOutput()()

	spec := tupleSpec(t, stressSize)

	cases := []struct {
		name     string
		newOpts  func() *GenOpts
		generate func(*GenOpts) error
	}{
		{
			name:    "operation",
			newOpts: func() *GenOpts { return NewGenOpts(ForServer()) },
			generate: func(o *GenOpts) error {
				return GenerateServerOperation(nil, o)
			},
		},
		{
			name:    "model",
			newOpts: func() *GenOpts { return NewGenOpts(ForModel()) },
			generate: func(o *GenOpts) error {
				return GenerateDefinition(nil, o)
			},
		},
		{
			name:    "server",
			newOpts: func() *GenOpts { return NewGenOpts(ForServer()) },
			generate: func(o *GenOpts) error {
				return GenerateServer("stress", nil, nil, o)
			},
		},
		{
			name:    "client",
			newOpts: func() *GenOpts { return NewGenOpts(ForClient()) },
			generate: func(o *GenOpts) error {
				return GenerateClient("stress", nil, nil, o)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := func(t *testing.T, parallel int) map[string][]byte {
				t.Helper()

				// configure_xxx.go records the target and spec paths in a go:generate line.
				// Both runs use the same layout below their temporary directory, so these paths match.
				target := filepath.Join(t.TempDir(), "gen")
				specPath := filepath.Join(target, "tuples.json")
				require.NoError(t, os.MkdirAll(target, 0o750))
				require.NoError(t, os.WriteFile(specPath, spec, 0o600))
				t.Run("go mod init", gentest.GoModInit(target, gentest.WithGoModuleName(stressModule)))

				// GenOpts is finalized once by Prepare: build a fresh instance for each run.
				opts := tc.newOpts()
				opts.Spec = specPath
				opts.Target = target
				opts.ValidateSpec = false
				opts.Parallel = parallel
				ensureMachinery(t, opts)

				require.NoError(t, tc.generate(opts))

				return readTree(t, target)
			}

			want := run(t, 1)
			require.NotEmpty(t, want)

			got := run(t, stressParallel)
			require.Len(t, got, len(want))
			for name, content := range want {
				assert.Equalf(t, string(content), string(got[name]), "file %s differs with parallel: %d", name, stressParallel)
			}
		})
	}
}

// tupleSpec returns a spec with n operations with a tuple body, and n tuple definitions.
func tupleSpec(t *testing.T, n int) []byte {
	t.Helper()

	tuple := func() map[string]any {
		return map[string]any{
			"type": "array",
			"items": []any{
				map[string]any{"type": "string"},
				map[string]any{"type": "integer"},
				map[string]any{"type": "object", "properties": map[string]any{"x": map[string]any{"type": "string"}}},
			},
		}
	}

	paths := make(map[string]any, n)
	definitions := make(map[string]any, n)
	for i := range n {
		paths[fmt.Sprintf("/t%d", i)] = map[string]any{
			"post": map[string]any{
				"operationId": fmt.Sprintf("postT%d", i),
				"parameters": []any{
					map[string]any{"name": "body", "in": "body", "required": true, "schema": tuple()},
				},
				"responses": map[string]any{"200": map[string]any{"description": "ok"}},
			},
		}
		definitions[fmt.Sprintf("T%d", i)] = tuple()
	}

	doc := map[string]any{
		"swagger":     "2.0",
		"info":        map[string]any{"title": "tuples", "version": "1"},
		"paths":       paths,
		"definitions": definitions,
	}
	buf, err := json.Marshal(doc)
	require.NoError(t, err)

	return buf
}

// readTree reads all generated go files below root, keyed by their path relative to root.
func readTree(t *testing.T, root string) map[string][]byte {
	t.Helper()

	files := make(map[string][]byte)
	tree := os.DirFS(root)
	require.NoError(t, fs.WalkDir(tree, ".", func(pth string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(pth) != ".go" {
			return err
		}

		content, err := fs.ReadFile(tree, pth)
		if err != nil {
			return err
		}
		files[pth] = content

		return nil
	}))

	return files
}
