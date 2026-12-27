// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"context"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/codegen/genapp"
	"github.com/go-openapi/testify/v2/require"
)

// execTimeout limits each go command. A "go test -race" may take more than a minute on a CI runner.
const execTimeout = 5 * time.Minute

// GoExecInDir executes a go commands from a target current directory.
//
// It returns a test runner func(*testing.T).
//
// Typical usage:
//
//	t.Run("should execute mycommand", gentest.GoExecInDir(folder, args))
func GoExecInDir(target string, args ...string) func(*testing.T) {
	return ExecInDir(target, "go", args...)
}

func ExecInDir(target string, command string, args ...string) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		ctx, cancel := context.WithTimeout(t.Context(), execTimeout)
		defer cancel()

		cmd := exec.CommandContext(ctx, command, args...)
		cmd.Dir = target
		p, err := cmd.CombinedOutput()
		require.NoErrorf(t, err, "unexpected error: %s: %v\n%s", cmd.String(), err, string(p))
	}
}

var sanitizer = strings.NewReplacer(
	"(", "-",
	")", "-",
	".", "-",
	"_", "-",
	"\\", "/",
	":", "-",
	" ", "-",
)

func SanitizeGoModPath(pth string) string {
	return path.Clean(sanitizer.Replace(filepath.Base(pth)))
}

type GoModOption func(o *goModOptions)

type goModOptions struct {
	moduleName string
}

func WithGoModuleName(name string) GoModOption {
	return func(o *goModOptions) {
		o.moduleName = name
	}
}

func GoModInit(pth string, opts ...GoModOption) func(*testing.T) {
	var o goModOptions
	for _, apply := range opts {
		apply(&o)
	}

	if o.moduleName == "" {
		o.moduleName = SanitizeGoModPath(pth)
	}

	return func(t *testing.T) {
		t.Helper()

		t.Run(fmt.Sprintf("should initialize go.mod for %q", o.moduleName), func(t *testing.T) {
			require.NoError(t, genapp.InitModule(pth, genapp.WithModulePath(o.moduleName)))
		})
	}
}

// GoModTidy runs go mod tidy in pth, with [genapp.TidyModule].
//
// It first requires the go-openapi modules at the versions this test binary is built with, so the generated code
// builds against the dependencies go-swagger pins (possibly unreleased pseudo-versions), not the latest releases.
// go mod tidy drops the requirements the generated code does not import.
func GoModTidy(pth string) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		t.Run("should tidy go.mod", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), execTimeout)
			defer cancel()

			if requires := pinnedRequires(); len(requires) > 0 {
				require.NoError(t, genapp.EditModule(pth, requires...))
			}

			require.NoError(t, genapp.TidyModule(ctx, pth))
		})
	}
}

// GoModReplace points the module src at the directory dst, in the go.mod in pth.
func GoModReplace(pth, src, dst string) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		t.Run("should replace in go.mod", func(t *testing.T) {
			require.NoError(t, genapp.EditModule(pth, genapp.WithReplace(src, dst, "")))
		})
	}
}

func GoBuild(pth string) func(*testing.T) {
	return func(t *testing.T) {
		t.Helper()

		t.Run("should build go", func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), execTimeout)
			defer cancel()

			mod := exec.CommandContext(ctx, "go", "build")
			mod.Dir = pth
			output, err := mod.CombinedOutput()
			require.NoErrorf(t, err, "go build returned: %s", string(output))
		})
	}
}

// pinnedRequires returns a [genapp.WithRequire] option for each go-openapi module this test binary depends on, at
// the version it is built with, or a [genapp.WithReplace] option for a module replaced in go.mod.
//
// It skips a module replaced by a relative path, or built from a workspace at "(devel)".
func pinnedRequires() []genapp.ModOption {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}

	var requires []genapp.ModOption
	for _, dep := range info.Deps {
		if !strings.HasPrefix(dep.Path, "github.com/go-openapi/") {
			continue
		}
		if replaced := dep.Replace; replaced != nil {
			switch {
			case filepath.IsAbs(replaced.Path): // a local directory: its version is "(devel)"
				requires = append(requires, genapp.WithReplace(dep.Path, replaced.Path, ""))
			case !strings.HasPrefix(replaced.Path, "."):
				requires = append(requires, genapp.WithReplace(dep.Path, replaced.Path, replaced.Version))
			}

			continue
		}
		if dep.Version == "(devel)" {
			continue
		}
		requires = append(requires, genapp.WithRequire(dep.Path, dep.Version, false))
	}

	return requires
}
