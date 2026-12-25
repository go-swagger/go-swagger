// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package play

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands"
)

// catalog mirrors web/src/lib/flags.json, the options the playground shows.
type catalog struct {
	Groups []struct {
		Title string `json:"title"`
		Flags []struct {
			Flag    string   `json:"flag"`
			Kind    string   `json:"kind"`
			Choices []string `json:"choices"`
			Default string   `json:"default"`
			Actions []string `json:"actions"`
		} `json:"flags"`
	} `json:"groups"`
}

func readCatalog(t *testing.T) catalog {
	t.Helper()

	raw, err := os.ReadFile("../../web/src/lib/flags.json")
	require.NoError(t, err)

	var cat catalog
	require.NoError(t, json.Unmarshal(raw, &cat))
	require.NotEmpty(t, cat.Groups)

	return cat
}

// notInPanel lists the flags the options panel leaves out, with the reason. A key is a flag, or flag/action when the
// panel offers the flag for other actions only.
var notInPanel = map[string]string{
	"spec":        "set by the playground",
	"target":      "set by the playground",
	"output":      "set by the playground",
	"restricted":  "set by the playground",
	"rooted":      "set by the playground",
	"init-module": "set by the playground",

	"template-dir":    "names a file the playground does not have",
	"config-file":     "names a file the playground does not have",
	"copyright-file":  "names a file the playground does not have",
	"template-plugin": "names a file the playground does not have",

	"allow-template-override": "only for custom templates",
	"with-sprig":              "only for custom templates",
	"dump-data":               "writes to stdout, which carries the envelope",

	"ensure-target":           "the output directory always exists",
	"regenerate-configureapi": "the output directory is always empty",
	"parallel":                "wasm runs on one thread",
	"tidy":                    "runs the go command, which wasm can't do",
	"colorized":               "formats stderr, which the playground does not show",
	"quiet":                   "formats stderr, which the playground does not show",
	"min-severity":            "filters stderr, which the playground does not show",

	"with-expand":           "same as --with-flatten=expand",
	"with-enum-ci":          "same as --with-model-enum-ci",
	"with-context":          "deprecated, no effect",
	"with-custom-formatter": "deprecated, no effect on the output",

	"name/model":              "selects models there, as --model does",
	"existing-models/model":   "no effect on models",
	"return-errors/model":     "no effect without a server",
	"return-errors/client":    "no effect without a server",
	"return-errors/cli":       "no effect without a server",
	"strict-responders/model": "no effect without a server",

	"strict-responders/client": "no effect without a server",
	"strict-responders/cli":    "no effect without a server",
	"template/model":           "no effect on models",
	"template/cli":             "the CLI does not compile against a stratoscale client",
}

// TestFlagCatalogComplete requires every visible flag of the commands behind the panel to be in the panel, or in
// notInPanel.
func TestFlagCatalogComplete(t *testing.T) {
	offered := make(map[string]bool)
	for _, g := range readCatalog(t).Groups {
		for _, f := range g.Flags {
			for _, action := range f.Actions {
				offered[f.Flag+"/"+action] = true
			}
		}
	}

	parser, err := newParser(nil)
	require.NoError(t, err)
	_, err = parser.AddCommand(ActionValidate, "", "", &commands.ValidateSpec{})
	require.NoError(t, err)

	used := make(map[string]bool)
	for _, action := range []string{ActionValidate, "model", "server", "client", "cli", ActionMarkdown} {
		cmd := parser.Find(action)
		require.NotNil(t, cmd, action)

		for _, flag := range longFlags(cmd.Group) {
			key := flag + "/" + action
			_, skipFlag := notInPanel[flag]
			_, skipAction := notInPanel[key]
			used[flag] = used[flag] || skipFlag
			used[key] = used[key] || skipAction

			if skipFlag || skipAction {
				assert.False(t, offered[key], "--%s is in the panel for %s: remove it from notInPanel", flag, action)
				continue
			}
			assert.True(t, offered[key], "--%s is missing for %s: add it to flags.json or to notInPanel", flag, action)
		}
	}

	for key := range notInPanel {
		assert.True(t, used[key], "notInPanel[%q] matches no flag: remove it", key)
	}
}

// longFlags returns the long names of the visible flags of g and its subgroups.
func longFlags(g *flags.Group) []string {
	var names []string
	for _, o := range g.Options() {
		if o.LongName != "" && !o.Hidden {
			names = append(names, o.LongNameWithNamespace())
		}
	}
	for _, sub := range g.Groups() {
		names = append(names, longFlags(sub)...)
	}

	return names
}

// TestFlagCatalog parses every flag of the options panel with each action it is offered for, so the panel cannot
// offer a flag the swagger command rejects.
func TestFlagCatalog(t *testing.T) {
	cat := readCatalog(t)

	seen := make(map[string]bool)
	for _, g := range cat.Groups {
		for _, f := range g.Flags {
			require.False(t, seen[f.Flag], "flag %q listed twice", f.Flag)
			seen[f.Flag] = true
			require.NotEmpty(t, f.Actions, f.Flag)

			var values []string
			switch f.Kind {
			case "bool":
				values = []string{"--" + f.Flag}
			case "string", "list":
				values = []string{"--" + f.Flag + "=x"}
			case "choice":
				require.Contains(t, f.Choices, f.Default, f.Flag)
				for _, c := range f.Choices {
					if c == "" { // the empty choice passes no flag
						continue
					}
					values = append(values, "--"+f.Flag+"="+c)
				}
			default:
				t.Fatalf("flag %q: unknown kind %q", f.Flag, f.Kind)
			}

			for _, action := range f.Actions {
				require.True(t, slices.Contains(Actions, action), "flag %q: unknown action %q", f.Flag, action)
				for _, v := range values {
					if action == ActionValidate {
						// both the command and its copy here must know the flag
						for _, data := range []any{&commands.ValidateSpec{}, &validateFlags{}} {
							_, err := flags.NewParser(data, flags.None).ParseArgs([]string{v})
							require.NoError(t, err, "%s %s", action, v)
						}

						continue
					}
					parser, err := newParser(nil)
					require.NoError(t, err)
					var ran string
					parser.CommandHandler = func(_ flags.Commander, _ []string) error {
						ran = parser.Active.Name
						return nil
					}
					_, err = parser.ParseArgs([]string{action, v})
					require.NoError(t, err, "%s %s", action, v)
					require.Equal(t, action, ran)
				}
			}
		}
	}
}
