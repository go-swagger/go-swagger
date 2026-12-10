// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestCmd_RelativeRefs_Issue2469 checks that validate and flatten resolve a relative $ref against the file that holds
// it, on every OS (#2469 was reported on Windows, where flatten accepted a spec that validate rejected).
//
// In testdata/bugs/2469, swagger.yaml refers to paths/test.yaml, which refers to models/Error.yaml. Resolved against
// paths/test.yaml, that is paths/models/Error.yaml: it does not exist, so the "invalid" spec must fail both commands.
// The "valid" spec refers to ../models/Error.yaml and must pass both.
//
// Each case runs with the spec given as a path from the test, and as swagger.yaml from the spec's folder, as in the
// report.
func TestCmd_RelativeRefs_Issue2469(t *testing.T) {
	base, err := filepath.Abs(filepath.Join(fixtureBase(), "bugs", "2469"))
	require.NoError(t, err)

	// The missing file, with either separator, ignoring case: on Windows, the $ref resolver lower-cases the path
	// it opens (d:\...\paths\models\error.yaml).
	missing := regexp.MustCompile(`(?i)paths[\\/]+models[\\/]+Error\.yaml`)

	commands := map[string]func(output string) executable{
		"validate": func(string) executable { return &ValidateSpec{} },
		"flatten": func(output string) executable {
			return &FlattenSpec{Format: "json", Output: flags.Filename(output)}
		},
		"flatten --with-expand": func(output string) executable {
			v := &FlattenSpec{Format: "json", Output: flags.Filename(output)}
			v.WithExpand = true

			return v
		},
	}

	for name, command := range commands {
		for _, from := range []string{"test folder", "spec folder"} {
			specPath := func(t *testing.T, tree string) string {
				t.Helper()

				if from == "spec folder" {
					t.Chdir(filepath.Join(base, tree))

					return "swagger.yaml"
				}

				return filepath.Join(base, tree, "swagger.yaml")
			}

			t.Run(name+" from the "+from, func(t *testing.T) {
				t.Run("should reject a $ref to a file that is not there", func(t *testing.T) {
					output := filepath.Join(t.TempDir(), "flat.json")
					err := command(output).Execute([]string{specPath(t, "invalid")})
					require.Error(t, err)
					assert.Truef(t, missing.MatchString(err.Error()),
						"the error should name paths/models/Error.yaml, got: %v", err)

					_, statErr := os.Stat(output)
					assert.Truef(t, os.IsNotExist(statErr), "no flattened spec should be written")
				})

				t.Run("should accept the same spec with correct $ref's", func(t *testing.T) {
					output := filepath.Join(t.TempDir(), "flat.json")
					require.NoError(t, command(output).Execute([]string{specPath(t, "valid")}))

					if name == "validate" {
						return
					}

					flat, err := os.ReadFile(output)
					require.NoError(t, err)
					for _, ref := range regexp.MustCompile(`"\$ref":\s*"([^"]*)"`).FindAllStringSubmatch(string(flat), -1) {
						assert.Truef(t, strings.HasPrefix(ref[1], "#/"), "the flattened spec should hold only local $ref's, got %q", ref[1])
					}
					assert.StringContainsT(t, string(flat), `"message"`, "the Error model should be in the flattened spec")
				})
			})
		}
	}
}
