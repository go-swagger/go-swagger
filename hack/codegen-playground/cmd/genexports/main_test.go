// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/hack/codegen-playground/internal/play"
)

// knownBroken lists the preset/action pairs whose output does not compile, because of a generator defect. The test
// requires them to keep failing: remove the entry when the defect is fixed.
var knownBroken = map[string]string{
	"polymorphism.yaml/cli": "generate cli treats a discriminated base type as a struct",
}

// TestPresetsBuild writes the export data as the doc build does, then requires each preset to type-check with each
// Go action, with every import covered.
func TestPresetsBuild(t *testing.T) {
	if testing.Short() {
		t.Skip("generates every preset twice and loads the export data of ~50 packages")
	}

	imports, err := collect("../../presets")
	require.NoError(t, err)
	for _, p := range baseline {
		imports[p] = true
	}
	paths := make([]string, 0, len(imports))
	for p := range imports {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	zipPath := filepath.Join(t.TempDir(), "exports.zip")
	require.NoError(t, write(zipPath, paths))
	exports, err := os.ReadFile(zipPath)
	require.NoError(t, err)

	specs, err := filepath.Glob("../../presets/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, specs)

	for _, spec := range specs {
		for _, action := range actions {
			t.Run(filepath.Base(spec)+"/"+action, func(t *testing.T) {
				env := play.Run(play.Config{Action: action, Spec: spec, Out: filepath.Join(t.TempDir(), "out"), Exports: exports})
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
