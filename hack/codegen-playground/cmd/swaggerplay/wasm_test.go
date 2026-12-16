// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/hack/codegen-playground/internal/play"
)

// TestWASI builds swaggerplay for wasip1 and runs it under wazero, with the work directory mounted as /work.
//
// When internal/exportdata/exports.zip exists, the build embeds it and the test also expects the type check to pass.
func TestWASI(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a 40 MB wasm module and compiles it: about 30 s")
	}

	tmp := t.TempDir()
	wasm := filepath.Join(tmp, "swaggerplay.wasm")

	_, err := os.Stat("../../internal/exportdata/exports.zip")
	withExports := err == nil
	args := []string{"build", "-o", wasm}
	if withExports {
		args = append(args, "-tags", "exportdata")
	}
	cmd := exec.CommandContext(t.Context(), "go", append(args, ".")...) //nolint:gosec // fixed arguments, built by the test
	cmd.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	work := filepath.Join(tmp, "work")
	require.NoError(t, os.MkdirAll(work, 0o755))
	spec, err := os.ReadFile("../../presets/todo-list.yaml")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(work, "spec.yaml"), spec, 0o600)) //nolint:gosec // work is a test temp dir

	ctx := context.Background()
	bin, err := os.ReadFile(wasm)
	require.NoError(t, err)

	r := wazero.NewRuntime(ctx)
	defer r.Close(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, r)
	mod, err := r.CompileModule(ctx, bin)
	require.NoError(t, err)

	run := func(action string, args ...string) play.Envelope {
		var stdout, stderr bytes.Buffer
		cfg := wazero.NewModuleConfig().
			WithArgs(append([]string{"swaggerplay", "-action", action}, args...)...).
			WithStdout(&stdout).WithStderr(&stderr).
			WithFSConfig(wazero.NewFSConfig().WithDirMount(work, "/work")).
			WithSysWalltime().WithSysNanotime().
			WithName("")
		_, err := r.InstantiateModule(ctx, mod, cfg)
		require.NoError(t, err, stderr.String())

		var env play.Envelope
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &env), stdout.String())

		return env
	}

	t.Run("validate", func(t *testing.T) {
		env := run("validate")
		require.True(t, env.OK, "%v", env.Diagnostics)
		require.NotNil(t, env.Runtime, "the memory figures")
		require.Positive(t, env.Runtime.Sys)
		require.Len(t, env.Timings, 1)
		require.Equal(t, play.StepValidate, env.Timings[0].Name)
	})

	t.Run("server", func(t *testing.T) {
		env := run("server")
		require.True(t, env.OK, "%v", env.Diagnostics)
		require.Contains(t, env.Files, "restapi/configure_private_to_do_list.go")
		require.FileExists(t, filepath.Join(work, "out", "restapi", "configure_private_to_do_list.go"))

		if !withExports {
			require.False(t, env.Build.Checked)
			return
		}
		require.True(t, env.Build.Checked)
		require.True(t, env.Build.OK, "%v", env.Diagnostics)
		require.Equal(t, 5, env.Build.Packages)
		require.Len(t, env.Timings, 2)
		require.Equal(t, play.StepTypecheck, env.Timings[1].Name)
	})

	t.Run("model with --keep-spec-order, with no /tmp", func(t *testing.T) {
		env := run("model", "--", "--keep-spec-order")
		require.True(t, env.OK, "%v", env.Diagnostics)
	})
}
