// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

// builtPlugins keeps one build of each fixture. A plugin package can be loaded from one file only.
var (
	builtPluginsMu sync.Mutex
	builtPlugins   = map[string]string{}
)

// BuildPlugin builds the go plugin in the package at srcDir and returns the path of the built file.
//
// srcDir is relative to the package of the calling test, e.g. "./testdata/plugins/funcs".
//
// A go plugin has to be built by the toolchain that loads it, with the same flags, so tests build
// their fixture instead of shipping one. BuildPlugin skips the test on windows, where go plugins
// are not supported.
func BuildPlugin(t *testing.T, srcDir string) string {
	t.Helper()

	if runtime.GOOS == "windows" {
		t.Skip("go plugins are not supported on windows")
	}

	builtPluginsMu.Lock()
	defer builtPluginsMu.Unlock()
	if built, ok := builtPlugins[srcDir]; ok {
		return built
	}

	// The file must outlive the test that built it: a plugin package loads from one file only.
	// RemovePlugins deletes it.
	dir, err := os.MkdirTemp("", "goswagger-plugin-") //nolint:usetesting // t.TempDir is removed when that test ends
	require.NoError(t, err)
	built := filepath.Join(dir, "plugin.so")

	args := []string{"build", "-buildmode=plugin"}
	if raceEnabled {
		// a plugin built without the detector cannot be loaded by a program built with it
		args = append(args, "-race")
	}
	args = append(args, "-o", built, srcDir)

	build := exec.CommandContext(t.Context(), "go", args...)
	out, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the plugin fixture: %s", out)
	builtPlugins[srcDir] = built

	return built
}

// RemovePlugins deletes the files that [BuildPlugin] built. Call it from TestMain, once all the tests have run.
func RemovePlugins() {
	builtPluginsMu.Lock()
	defer builtPluginsMu.Unlock()

	for srcDir, built := range builtPlugins {
		_ = os.RemoveAll(filepath.Dir(built))
		delete(builtPlugins, srcDir)
	}
}
