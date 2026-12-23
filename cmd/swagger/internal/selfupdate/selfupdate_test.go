// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package selfupdate

import (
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
)

// fakeGitHub serves a release the way github.com does: a redirect from /releases/latest, and assets under
// /releases/download/{tag}/.
type fakeGitHub struct {
	latest    string            // the Location header of /releases/latest
	assets    map[string][]byte // keyed by "{tag}/{asset}"
	requested []string
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requested = append(f.requested, r.Method+" "+r.URL.Path)

	if r.URL.Path == "/releases/latest" {
		if f.latest == "" {
			w.WriteHeader(http.StatusOK)

			return
		}
		w.Header().Set("Location", f.latest)
		w.WriteHeader(http.StatusFound)

		return
	}

	key, ok := strings.CutPrefix(r.URL.Path, "/releases/download/")
	if !ok {
		http.NotFound(w, r)

		return
	}

	body, ok := f.assets[key]
	if !ok {
		http.NotFound(w, r)

		return
	}

	_, _ = w.Write(body)
}

// release adds a release with one binary per platform and its checksums file.
func (f *fakeGitHub) release(tag string, binaries map[string][]byte) {
	if f.assets == nil {
		f.assets = make(map[string][]byte)
	}

	var checksums strings.Builder
	for name, body := range binaries {
		f.assets[tag+"/"+name] = body
		fmt.Fprintf(&checksums, "%x  %s\n", sha256.Sum256(body), name)
	}
	fmt.Fprintf(&checksums, "%x  %s\n", sha256.Sum256([]byte("source")), "go-swagger-source.tar.gz")
	f.assets[tag+"/"+ChecksumsAsset] = []byte(checksums.String())
}

func newFake(t *testing.T) (*fakeGitHub, *Updater, string) {
	t.Helper()

	fake := &fakeGitHub{}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)

	return fake, New(WithBaseURL(server.URL+"/"), WithHTTPClient(server.Client())), server.URL
}

func TestLatest(t *testing.T) {
	t.Run("should read the tag from an absolute redirect", func(t *testing.T) {
		fake, updater, base := newFake(t)
		fake.latest = base + "/releases/tag/v0.40.1"

		tag, err := updater.Latest(t.Context())
		require.NoError(t, err)
		assert.EqualT(t, "v0.40.1", tag)
		assert.Equal(t, []string{"HEAD /releases/latest"}, fake.requested)
	})

	t.Run("should read the tag from a relative redirect", func(t *testing.T) {
		fake, updater, _ := newFake(t)
		fake.latest = "/releases/tag/v0.40.1"

		tag, err := updater.Latest(t.Context())
		require.NoError(t, err)
		assert.EqualT(t, "v0.40.1", tag)
	})

	for _, location := range []string{"", "/releases/tag/latest", "/login?return_to=releases", "/releases/v0.40.1"} {
		t.Run(fmt.Sprintf("should reject redirect %q", location), func(t *testing.T) {
			fake, updater, _ := newFake(t)
			fake.latest = location

			_, err := updater.Latest(t.Context())
			require.ErrorIs(t, err, ErrNoRelease)
		})
	}
}

func TestDownload(t *testing.T) {
	binaries := map[string][]byte{
		"swagger_linux_amd64":       []byte("linux binary"),
		"swagger_windows_arm64.exe": []byte("windows binary"),
	}

	t.Run("should download the binary of the platform", func(t *testing.T) {
		fake, updater, _ := newFake(t)
		fake.release("v0.40.0", binaries)

		got, err := updater.Download(t.Context(), "v0.40.0", "linux", "amd64")
		require.NoError(t, err)
		assert.Equal(t, []byte("linux binary"), got)

		got, err = updater.Download(t.Context(), "v0.40.0", "windows", "arm64")
		require.NoError(t, err)
		assert.Equal(t, []byte("windows binary"), got)
	})

	t.Run("should reject a binary that does not match its checksum", func(t *testing.T) {
		fake, updater, _ := newFake(t)
		fake.release("v0.40.0", binaries)
		fake.assets["v0.40.0/swagger_linux_amd64"] = []byte("tampered")

		_, err := updater.Download(t.Context(), "v0.40.0", "linux", "amd64")
		require.ErrorIs(t, err, ErrChecksum)
	})

	t.Run("should reject a platform without an entry in the checksums file", func(t *testing.T) {
		fake, updater, _ := newFake(t)
		fake.release("v0.40.0", binaries)

		_, err := updater.Download(t.Context(), "v0.40.0", "plan9", "386")
		require.ErrorIs(t, err, ErrChecksum)
		assert.StringContainsT(t, err.Error(), "swagger_plan9_386")
	})

	t.Run("should reject a malformed checksum", func(t *testing.T) {
		fake, updater, _ := newFake(t)
		fake.release("v0.40.0", binaries)
		fake.assets["v0.40.0/"+ChecksumsAsset] = []byte("abcd  swagger_linux_amd64\n")

		_, err := updater.Download(t.Context(), "v0.40.0", "linux", "amd64")
		require.ErrorIs(t, err, ErrChecksum)
	})

	t.Run("should fail on a missing release", func(t *testing.T) {
		_, updater, _ := newFake(t)

		_, err := updater.Download(t.Context(), "v9.9.9", "linux", "amd64")
		require.ErrorIs(t, err, ErrDownload)
	})

	t.Run("should fail on a missing binary", func(t *testing.T) {
		fake, updater, _ := newFake(t)
		fake.release("v0.40.0", binaries)
		delete(fake.assets, "v0.40.0/swagger_linux_amd64")

		_, err := updater.Download(t.Context(), "v0.40.0", "linux", "amd64")
		require.ErrorIs(t, err, ErrDownload)
	})
}

func TestAssetName(t *testing.T) {
	assert.EqualT(t, "swagger_linux_amd64", AssetName("linux", "amd64"))
	assert.EqualT(t, "swagger_darwin_arm64", AssetName("darwin", "arm64"))
	assert.EqualT(t, "swagger_windows_amd64.exe", AssetName("windows", "amd64"))
}

// TestAssetNameMatchesRelease pins AssetName to the name of the single binary archive in .goreleaser.yaml. goreleaser
// adds the .exe extension on windows.
func TestAssetNameMatchesRelease(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "..", "..", "..", ".goreleaser.yaml"))
	require.NoError(t, err)

	// a checkout on windows may have CRLF line endings
	text := strings.ReplaceAll(string(config), "\r\n", "\n")

	_, archive, found := strings.Cut(text, "id: release-single-binary")
	require.TrueT(t, found)
	assert.StringContainsT(t, archive, "name_template: swagger_{{ .Os }}_{{ .Arch }}\n")
}

func TestCanonical(t *testing.T) {
	for _, tc := range []struct {
		version string
		want    string
	}{
		{"v0.38.0", "v0.38.0"},
		{"0.38.0", "v0.38.0"},
		{" v0.38.0\n", "v0.38.0"},
		{"v0.38.0-3-gabc1234", "v0.38.0"},
		{"v0.39.0-rc1", "v0.39.0-rc1"},
		{"v0.0.0-20261201120000-abcdef123456", "v0.0.0-20261201120000-abcdef123456"},
	} {
		t.Run(tc.version, func(t *testing.T) {
			got, err := Canonical(tc.version)
			require.NoError(t, err)
			assert.EqualT(t, tc.want, got)
		})
	}

	for _, version := range []string{"", "dev", "latest", "v1.2.3.4"} {
		t.Run(fmt.Sprintf("should reject %q", version), func(t *testing.T) {
			_, err := Canonical(version)
			require.ErrorIs(t, err, ErrVersion)
		})
	}
}

func TestNewer(t *testing.T) {
	for _, tc := range []struct {
		current, candidate string
		want               bool
	}{
		{"v0.38.0", "v0.39.0", true},
		{"v0.38.0", "v0.38.0", false},
		{"v0.39.0", "v0.38.0", false},
		{"v0.38.0-3-gabc1234", "v0.38.0", false},
		{"v0.38.0-3-gabc1234", "v0.38.1", true},
		{"v0.39.0-rc1", "v0.39.0", true},
		{"0.9.0", "v0.10.0", true},
	} {
		t.Run(tc.current+" to "+tc.candidate, func(t *testing.T) {
			got, err := Newer(tc.current, tc.candidate)
			require.NoError(t, err)
			assert.EqualT(t, tc.want, got)
		})
	}

	_, err := Newer("dev", "v0.38.0")
	require.ErrorIs(t, err, ErrVersion)
}
