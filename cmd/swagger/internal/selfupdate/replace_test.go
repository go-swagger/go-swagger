// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package selfupdate

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestReplace(t *testing.T) {
	for _, moveAside := range []bool{false, true} {
		name := "rename over"
		if moveAside {
			name = "move aside"
		}

		t.Run(name, func(t *testing.T) {
			t.Run("should write the new binary with the mode of the old one", func(t *testing.T) {
				exe := writeExe(t, "old binary", 0o750)

				require.NoError(t, replace(exe, []byte("new binary"), moveAside))

				content, err := os.ReadFile(exe)
				require.NoError(t, err)
				assert.EqualT(t, "new binary", string(content))

				if runtime.GOOS != "windows" {
					info, err := os.Stat(exe)
					require.NoError(t, err)
					assert.EqualT(t, os.FileMode(0o750), info.Mode().Perm())
				}

				assertNoTemp(t, exe)
			})

			t.Run("should fail on a missing binary", func(t *testing.T) {
				exe := filepath.Join(t.TempDir(), "swagger")

				require.Error(t, replace(exe, []byte("new binary"), moveAside))
				assertNoTemp(t, exe)
			})
		})
	}

	t.Run("move aside after a previous update", func(t *testing.T) {
		t.Run("should replace the .old file of a previous update", func(t *testing.T) {
			exe := writeExe(t, "old binary", 0o755)
			require.NoError(t, os.WriteFile(exe+oldSuffix, []byte("older binary"), 0o600))

			require.NoError(t, replace(exe, []byte("new binary"), true))

			old, err := os.ReadFile(exe + oldSuffix)
			require.NoError(t, err)
			assert.EqualT(t, "old binary", string(old))
		})

		t.Run("should keep the old binary when the .old file cannot be removed", func(t *testing.T) {
			exe := writeExe(t, "old binary", 0o755)
			// a directory that is not empty cannot be removed by os.Remove
			require.NoError(t, os.MkdirAll(filepath.Join(exe+oldSuffix, "busy"), 0o755))

			require.Error(t, replace(exe, []byte("new binary"), true))

			content, err := os.ReadFile(exe)
			require.NoError(t, err)
			assert.EqualT(t, "old binary", string(content))
			assertNoTemp(t, exe)
		})
	})
}

// TestReplaceRunningBinary renames the running test binary, as Replace does on Windows. Windows refuses to overwrite
// or delete a running executable, but allows to rename it: this test fails on the first rename otherwise.
func TestReplaceRunningBinary(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	exe, err = filepath.EvalSymlinks(exe)
	require.NoError(t, err)

	if _, statErr := os.Stat(exe + oldSuffix); statErr == nil {
		t.Skipf("%s exists", exe+oldSuffix)
	}

	require.NoError(t, replace(exe, []byte("new binary"), true))
	t.Cleanup(func() {
		// put the running binary back: the new file is not running, so it can be overwritten
		require.NoError(t, os.Rename(exe+oldSuffix, exe))
	})

	content, err := os.ReadFile(exe)
	require.NoError(t, err)
	assert.EqualT(t, "new binary", string(content))
}

func TestRemoveOld(t *testing.T) {
	exe := writeExe(t, "binary", 0o755)
	require.NoError(t, RemoveOld(exe))

	require.NoError(t, os.WriteFile(exe+oldSuffix, []byte("old binary"), 0o600))
	require.NoError(t, RemoveOld(exe))
	assert.FileNotExists(t, exe+oldSuffix)
}

func writeExe(t *testing.T, content string, mode os.FileMode) string {
	t.Helper()

	exe := filepath.Join(t.TempDir(), "swagger")
	require.NoError(t, os.WriteFile(exe, []byte(content), mode))
	require.NoError(t, os.Chmod(exe, mode))

	return exe
}

// assertNoTemp checks that replace left no temporary file next to exe.
func assertNoTemp(t *testing.T, exe string) {
	t.Helper()

	matches, err := filepath.Glob(filepath.Join(filepath.Dir(exe), ".*.update-*"))
	require.NoError(t, err)
	assert.Empty(t, matches)
}
