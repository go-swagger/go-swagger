// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package play

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	flags "github.com/jessevdk/go-flags"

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

// TestFlagCatalog parses every flag of the options panel with each action it is offered for, so the panel cannot
// offer a flag the swagger command rejects.
func TestFlagCatalog(t *testing.T) {
	raw, err := os.ReadFile("../../web/src/lib/flags.json")
	require.NoError(t, err)

	var cat catalog
	require.NoError(t, json.Unmarshal(raw, &cat))
	require.NotEmpty(t, cat.Groups)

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
							_, err = flags.NewParser(data, flags.None).ParseArgs([]string{v})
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
