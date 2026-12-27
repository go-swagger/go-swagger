// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands/generate"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const (
	defaultAPIPackage    = "operations"
	defaultClientPackage = "client"
	defaultModelPackage  = "models"
)

func TestGenerateAndBuild(t *testing.T) {
	// This test generates and actually compiles the output
	// of generated clients.
	//
	// We run this in parallel now. Therefore it is no more
	// possible to assert the output on stdout.
	//
	// NOTE: test cases are randomized (map)
	t.Parallel()

	cases := map[string]struct {
		spec string
	}{
		"issue 844": {
			"../testdata/bugs/844/swagger.json",
		},
		"issue 844 (with params)": {
			"../testdata/bugs/844/swagger-bis.json",
		},
		"issue 1216": {
			"../testdata/bugs/1216/swagger.yml",
		},
		"issue 2111": {
			"../testdata/bugs/2111/fixture-2111.yaml",
		},
		"issue 2278": {
			"../testdata/bugs/2278/fixture-2278.yaml",
		},
		"issue 2163": {
			"../testdata/enhancements/2163/fixture-2163.yaml",
		},
		"issue 1771": {
			"../testdata/enhancements/1771/fixture-1771.yaml",
		},
		"polymorphic containers": {
			"../testdata/codegen/polymorphism/map-of-base-type.yaml",
		},
		"three-level polymorphic hierarchy": {
			"../testdata/codegen/polymorphism/three-level-hierarchy.yaml",
		},
		"root type composed with allOf": {
			"../testdata/codegen/polymorphism/composed-root.yaml",
		},
	}

	t.Run("build client", func(t *testing.T) {
		// This test builds a client as a go module outside of the go source tree.
		//
		// It needs a go mod initialized and a go mod tidy sync, which slows down the test
		// a bit but simulates more realistically a full-fledged build with modules.
		for name, toPin := range cases {
			cas := toPin

			t.Run(name, func(t *testing.T) {
				t.Parallel()

				specPath := filepath.Clean(filepath.FromSlash(cas.spec))
				generatedLocation := filepath.Join(t.TempDir(), filepath.Base(specPath), "generated")
				t.Run(fmt.Sprintf("building client in %q", generatedLocation), func(t *testing.T) {
					require.NoError(t, os.MkdirAll(generatedLocation, fs.ModePerm))

					module := gentest.SanitizeGoModPath(generatedLocation)
					t.Run(fmt.Sprintf("should initialize module %q", module),
						gentest.GoModInit(generatedLocation, gentest.WithGoModuleName(module)),
					)

					t.Run("should build client", func(t *testing.T) {
						require.NoError(t, newTestClient(specPath, generatedLocation).Execute(nil))
					})

					t.Run("should tidy go mod", gentest.GoModTidy(generatedLocation))
					t.Run("should build client", gentest.GoExecInDir(generatedLocation, "build", "./..."))
				})
			})
		}
	})
}

func TestGenerateAndBuildPackageOptions(t *testing.T) {
	// The client and the cli import the client, cli, operations and models packages: their paths follow the package
	// options, not the default layout.
	t.Parallel()

	const spec = "../testdata/bugs/client-packages/fixture-client-packages.yaml"

	clientWith := func(configure func(*generate.Client)) func(string, string) func(*testing.T) {
		return func(specPath, target string) func(*testing.T) {
			return func(t *testing.T) {
				c := newTestClient(specPath, target)
				configure(c)
				require.NoError(t, c.Execute(nil))
			}
		}
	}
	cliWith := func(configure func(*generate.Cli)) func(string, string) func(*testing.T) {
		return func(specPath, target string) func(*testing.T) {
			return func(t *testing.T) {
				c := &generate.Cli{Client: *newTestClient(specPath, target), CliAppName: "cli", CliPackage: "cli"}
				configure(c)
				require.NoError(t, c.Execute(nil))
			}
		}
	}

	cases := map[string]func(string, string) func(*testing.T){
		"client with --client-package": clientWith(func(c *generate.Client) {
			c.ClientPackage = "users"
		}),
		"client with nested --client-package, --api-package and --model-package": clientWith(func(c *generate.Client) {
			c.ClientPackage = "foo/bar"
			c.Operations.APIPackage = "ops"
			c.Models.ModelPackage = "dto"
		}),
		"client with --client-package and --skip-tag-packages": clientWith(func(c *generate.Client) {
			c.ClientPackage = "users"
			c.Operations.SkipTagPackages = true
		}),
		"cli with nested --cli-package, --client-package and --model-package": cliWith(func(c *generate.Cli) {
			c.CliPackage = "tools/mycli"
			c.ClientPackage = "foo/bar"
			c.Models.ModelPackage = "dto"
		}),
		"cli with --client-package and --api-package": cliWith(func(c *generate.Cli) {
			c.ClientPackage = "users"
			c.Operations.APIPackage = "ops"
		}),
	}

	for name, generateIn := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			specPath := filepath.Clean(filepath.FromSlash(spec))
			generatedLocation := filepath.Join(t.TempDir(), "generated")
			require.NoError(t, os.MkdirAll(generatedLocation, fs.ModePerm))

			module := gentest.SanitizeGoModPath(generatedLocation)
			t.Run("should initialize module", gentest.GoModInit(generatedLocation, gentest.WithGoModuleName(module)))
			t.Run("should generate", generateIn(specPath, generatedLocation))
			t.Run("should tidy go mod", gentest.GoModTidy(generatedLocation))
			t.Run("should build", gentest.GoExecInDir(generatedLocation, "build", "./..."))
		})
	}
}

func newTestClient(input, output string) *generate.Client {
	c := &generate.Client{}

	c.DefaultScheme = "http"
	c.DefaultProduces = "application/json"
	c.Shared.Spec = flags.Filename(input)
	c.Shared.Target = flags.Filename(output)
	c.Operations.APIPackage = defaultAPIPackage
	c.Models.ModelPackage = defaultModelPackage
	c.ClientPackage = defaultClientPackage

	return c
}
