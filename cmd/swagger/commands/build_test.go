// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"bytes"
	"path/filepath"
	"runtime/debug"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/linked"
)

func TestBuildVersion(t *testing.T) {
	t.Parallel()

	const pseudo = "v0.38.1-0.20261229162059-27e337ad1d27"
	for _, tc := range []struct{ name, version, commit, module, want string }{
		{"release", "v0.39.0", "27e337a", "", "v0.39.0"},
		{"release without v", "0.39.0", "27e337a", "", "v0.39.0"},
		{"git describe", "v0.38.0-3-g27e337a", "27e337a", "", "27e337a"},
		{"docker image of master", "dev", "27e337a", "", "27e337a"},
		{"go install", "", "", "v0.39.0", "v0.39.0"},
		{"clean checkout", "", "", pseudo, pseudo},
		{"checkout with changes", "", "", pseudo + "+dirty", ""},
		{"no version", "", "", "", ""},
	} {
		assert.EqualTf(t, tc.want, buildVersion(tc.version, tc.commit, tc.module), "%s", tc.name)
	}
}

func TestBuildModule(t *testing.T) {
	t.Parallel()

	swagger := &debug.Module{Path: swaggerModule, Version: "v0.39.0"}
	custom := debug.Module{Path: swaggerModule + "/cmd/swagger/custom", Version: "(devel)"}

	assert.EqualT(t, "v0.39.0", buildModule(&debug.BuildInfo{Main: *swagger}).Version)
	assert.EqualT(t, "v0.39.0", buildModule(&debug.BuildInfo{Main: custom, Deps: []*debug.Module{swagger}}).Version)

	fromSource := &debug.Module{Path: swaggerModule, Version: "v0.0.0", Replace: &debug.Module{Path: "/src"}}
	assert.Nil(t, buildModule(&debug.BuildInfo{Main: custom, Deps: []*debug.Module{fromSource}}))
}

func TestCmd_Build_Arguments(t *testing.T) {
	t.Parallel()

	err := (&Build{With: []string{"./a"}, Output: "swagger-shop"}).Execute([]string{"./b"})
	require.ErrorContains(t, err, "--with")
}

func TestCmd_Build_Error(t *testing.T) {
	t.Parallel()

	output := filepath.Join(t.TempDir(), "swagger-shop")
	err := (&Build{With: []string{"./does-not-exist"}, Output: flags.Filename(output)}).Execute(nil)
	require.ErrorContains(t, err, "swagger build: ")
	require.ErrorContains(t, err, "does-not-exist")
	assert.FileNotExists(t, output)
}

//nolint:paralleltest // linked.Set changes a package variable
func TestLinkedPackages(t *testing.T) {
	linked.Set(linked.Package{Path: "example.com/shop/custom"})
	t.Cleanup(func() { linked.Set() })

	var out bytes.Buffer
	require.NoError(t, (&PrintVersion{out: &out}).Execute(nil))
	assert.StringContainsT(t, out.String(), "package: example.com/shop/custom")

	withVersion(t, "v0.38.0")
	out.Reset()
	require.NoError(t, (&PrintVersion{out: &out, Check: true, updater: releaseServer(t)}).Execute(nil))
	assert.StringContainsT(t, out.String(), customUpgradeHint)

	require.ErrorContains(t, (&SelfUpdate{Force: true}).Execute(nil), customUpgradeHint)
}
