// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate_test

import (
	"path/filepath"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands/generate"
)

// TestMarkdownSite parses the command line as swagger does: "site" is an optional subcommand of "markdown".
func TestMarkdownSite(t *testing.T) {
	spec := filepath.Join(testBase(), "testdata", "enhancements", "markdown-site", "swagger.yaml")

	run := func(t *testing.T, args ...string) error {
		t.Helper()

		markdown := &generate.Markdown{}
		parser := flags.NewParser(nil, flags.None)
		cmd, err := parser.AddCommand("markdown", "", "", markdown)
		require.NoError(t, err)
		cmd.SubcommandsOptional = true
		_, err = cmd.AddCommand("site", "", "", generate.NewMarkdownSite(markdown))
		require.NoError(t, err)

		_, err = parser.ParseArgs(append([]string{"markdown"}, args...))

		return err
	}

	for name, args := range map[string][]string{
		"with options after site":          {"site", "--spec", spec},
		"with options before site":         {"--spec", spec, "site"},
		"with the spec passed as argument": {"site", spec},
	} {
		t.Run(name, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "api")
			require.NoError(t, run(t, append([]string{"--target", target, "--ensure-target"}, args...)...))

			require.FileExists(t, filepath.Join(target, "_index.md"))
			require.FileExists(t, filepath.Join(target, "models", "_index.md"))
		})
	}

	t.Run("should still write a single file without site", func(t *testing.T) {
		target := t.TempDir()
		require.NoError(t, run(t, "--target", target, spec))

		require.FileExists(t, filepath.Join(target, "markdown.md"))
		require.FileNotExists(t, filepath.Join(target, "_index.md"))
	})

	t.Run("should reject --output", func(t *testing.T) {
		require.ErrorContains(t, run(t, "site", "--output", "api.md", spec), "--target")
	})
}
