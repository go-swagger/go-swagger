// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/go-openapi/testify/v2/require"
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

	built := filepath.Join(t.TempDir(), "funcs.so")

	args := []string{"build", "-buildmode=plugin"}
	if raceEnabled {
		// a plugin built without the detector cannot be loaded by a program built with it
		args = append(args, "-race")
	}
	args = append(args, "-o", built, srcDir)

	build := exec.CommandContext(t.Context(), "go", args...)
	out, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the plugin fixture: %s", out)

	return built
}
