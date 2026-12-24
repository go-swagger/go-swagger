// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/selfupdate"
)

const (
	testGOOS   = "linux"
	testGOARCH = "amd64"
)

// releaseServer serves releases v0.38.0 and v0.39.0 the way github.com does. v0.39.0 is the latest.
func releaseServer(t *testing.T) *selfupdate.Updater {
	t.Helper()

	asset := selfupdate.AssetName(testGOOS, testGOARCH)
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v0.39.0", http.StatusFound)
	})

	for _, tag := range []string{"v0.38.0", "v0.39.0"} {
		binary := []byte("swagger " + tag)
		mux.HandleFunc("/releases/download/"+tag+"/"+asset, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(binary)
		})
		mux.HandleFunc("/releases/download/"+tag+"/"+selfupdate.ChecksumsAsset, func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprintf(w, "%x  %s\n", sha256.Sum256(binary), asset)
		})
	}

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return selfupdate.New(selfupdate.WithBaseURL(server.URL), selfupdate.WithHTTPClient(server.Client()))
}

// withVersion sets the stamped version of the running binary for the duration of the test.
func withVersion(t *testing.T, version string) {
	t.Helper()

	saved := Version
	Version = version
	t.Cleanup(func() { Version = saved })
}

func installedBinary(t *testing.T, content string) string {
	t.Helper()

	exe := filepath.Join(t.TempDir(), "swagger")
	require.NoError(t, os.WriteFile(exe, []byte(content), 0o600))

	return exe
}

func newSelfUpdate(t *testing.T, exe string) (*SelfUpdate, *bytes.Buffer) {
	t.Helper()

	var out bytes.Buffer

	return &SelfUpdate{
		updater: releaseServer(t),
		exe:     exe,
		goos:    testGOOS,
		goarch:  testGOARCH,
		out:     &out,
	}, &out
}

func assertBinary(t *testing.T, exe, want string) {
	t.Helper()

	content, err := os.ReadFile(exe)
	require.NoError(t, err)
	assert.EqualT(t, want, string(content))
}

//nolint:paralleltest // the tests change the package variable Version
func TestCmd_SelfUpdate(t *testing.T) {
	t.Run("should install the latest release", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		exe := installedBinary(t, "swagger v0.38.0")
		cmd, out := newSelfUpdate(t, exe)

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger v0.39.0")
		assert.StringContainsT(t, out.String(), "with swagger v0.39.0")
	})

	t.Run("should do nothing when up to date", func(t *testing.T) {
		withVersion(t, "v0.39.0")
		exe := installedBinary(t, "swagger v0.39.0 local")
		cmd, out := newSelfUpdate(t, exe)

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger v0.39.0 local")
		assert.StringContainsT(t, out.String(), "already installed")
	})

	t.Run("should do nothing when the running build is after the latest release", func(t *testing.T) {
		withVersion(t, "v0.39.1-rc1")
		exe := installedBinary(t, "swagger rc")
		cmd, out := newSelfUpdate(t, exe)

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger rc")
		assert.StringContainsT(t, out.String(), "up to date")
	})

	t.Run("should reinstall the same release with --force", func(t *testing.T) {
		withVersion(t, "v0.39.0")
		exe := installedBinary(t, "swagger v0.39.0 local")
		cmd, _ := newSelfUpdate(t, exe)
		cmd.Force = true

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger v0.39.0")
	})

	t.Run("should install an older release with --version", func(t *testing.T) {
		withVersion(t, "v0.39.0")
		exe := installedBinary(t, "swagger v0.39.0")
		cmd, _ := newSelfUpdate(t, exe)
		cmd.Version = "0.38.0"

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger v0.38.0")
	})

	t.Run("should not replace the binary with --dry-run", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		exe := installedBinary(t, "swagger v0.38.0")
		cmd, out := newSelfUpdate(t, exe)
		cmd.DryRun = true

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger v0.38.0")
		assert.StringContainsT(t, out.String(), "dry run")
	})

	t.Run("should fail on a release without a binary for the platform", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		exe := installedBinary(t, "swagger v0.38.0")
		cmd, _ := newSelfUpdate(t, exe)
		cmd.goos = "plan9"

		err := cmd.Execute(nil)
		require.ErrorIs(t, err, ErrSelfUpdate)
		require.ErrorIs(t, err, selfupdate.ErrChecksum)
		assertBinary(t, exe, "swagger v0.38.0")
	})

	t.Run("should refuse a packaged binary", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		cmd, _ := newSelfUpdate(t, "/usr/bin/swagger")

		err := cmd.Execute(nil)
		require.ErrorIs(t, err, ErrSelfUpdate)
		assert.StringContainsT(t, err.Error(), "--force")
	})

	t.Run("should refuse a Homebrew binary", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		cmd, _ := newSelfUpdate(t, "/opt/homebrew/Cellar/go-swagger/0.38.0/bin/swagger")

		err := cmd.Execute(nil)
		require.ErrorIs(t, err, ErrSelfUpdate)
		assert.StringContainsT(t, err.Error(), "brew")
	})

	t.Run("should replace a build from source with the latest release", func(t *testing.T) {
		withVersion(t, "")
		exe := installedBinary(t, "dev")
		cmd, out := newSelfUpdate(t, exe)

		require.NoError(t, cmd.Execute(nil))
		assertBinary(t, exe, "swagger v0.39.0")
		assert.StringContainsT(t, out.String(), "with swagger v0.39.0")
	})
}

//nolint:paralleltest // the tests change the package variable Version
func TestCmd_VersionCheck(t *testing.T) {
	check := func(t *testing.T, exe string) string {
		t.Helper()

		var out bytes.Buffer
		cmd := &PrintVersion{Check: true, updater: releaseServer(t), exe: exe, out: &out}
		require.NoError(t, cmd.Execute(nil))

		return out.String()
	}

	t.Run("should print the version without --check", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		var out bytes.Buffer
		cmd := &PrintVersion{out: &out}

		require.NoError(t, cmd.Execute(nil))
		assert.EqualT(t, "version: v0.38.0\ncommit: "+Commit+"\n", out.String())
	})

	t.Run("should find a newer release", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		out := check(t, "/home/me/bin/swagger")

		assert.StringContainsT(t, out, "a newer release is available: v0.39.0")
		assert.StringContainsT(t, out, "swagger self-update")
	})

	t.Run("should give the upgrade command of a packaged binary", func(t *testing.T) {
		withVersion(t, "v0.38.0")
		out := check(t, "/usr/bin/swagger")

		assert.StringContainsT(t, out, "a newer release is available: v0.39.0")
		assert.FalseT(t, strings.Contains(out, "self-update"))
	})

	t.Run("should give the latest release to a build from source", func(t *testing.T) {
		withVersion(t, "")
		out := check(t, "/home/me/go/bin/swagger")

		assert.StringContainsT(t, out, "the latest release is v0.39.0")
		assert.StringContainsT(t, out, "swagger self-update")
	})

	t.Run("should be up to date", func(t *testing.T) {
		withVersion(t, "v0.39.0")
		out := check(t, "/home/me/bin/swagger")

		assert.StringContainsT(t, out, "swagger is up to date")
	})
}
