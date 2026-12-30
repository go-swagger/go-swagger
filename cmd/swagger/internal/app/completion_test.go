// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package app

import (
	"bytes"
	"io"
	"runtime"
	"strconv"
	"strings"
	"testing"

	flags "github.com/jessevdk/go-flags"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestBashCompletionArgs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		env   map[string]string
		args  []string
		isCmp bool
	}{
		{name: "not completing", env: map[string]string{}},
		{
			name: "swagger completion script sets GO_FLAGS_COMPLETION",
			env:  map[string]string{"COMP_LINE": "swagger gen", "COMP_POINT": "11", goFlagsCompletion: "1"},
		},
		{name: "commands", env: compEnv("swagger "), args: []string{""}, isCmp: true},
		{name: "partial word", env: compEnv("swagger gen"), args: []string{"gen"}, isCmp: true},
		{name: "after a word", env: compEnv("swagger generate  "), args: []string{"generate", ""}, isCmp: true},
		{
			name:  "cursor inside the line",
			env:   map[string]string{"COMP_LINE": "swagger generate server", "COMP_POINT": "12"},
			args:  []string{"gene"},
			isCmp: true,
		},
		{
			name:  "no COMP_POINT",
			env:   map[string]string{"COMP_LINE": "swagger serve --fl"},
			args:  []string{"serve", "--fl"},
			isCmp: true,
		},
		{name: "blank line", env: map[string]string{"COMP_LINE": "  ", "COMP_POINT": "2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args, ok := bashCompletionArgs(func(key string) string { return tc.env[key] })
			require.Equal(t, tc.isCmp, ok)
			assert.Equal(t, tc.args, args)
		})
	}
}

func TestDashOptions(t *testing.T) {
	// the items that go-flags returns on Windows
	windowsItems := func() []flags.Completion {
		return []flags.Completion{{Item: "/watch"}, {Item: "/p"}, {Item: "--spec=a.yaml"}}
	}

	for _, tc := range []struct {
		word string
		want []string
	}{
		{word: "--wa", want: []string{"--watch", "-p", "--spec=a.yaml"}},
		{word: "-", want: []string{"--watch", "-p", "--spec=a.yaml"}},
		{word: "/wa", want: []string{"/watch", "/p", "--spec=a.yaml"}},
		{word: "", want: []string{"/watch", "/p", "--spec=a.yaml"}},
	} {
		t.Run("word "+tc.word, func(t *testing.T) {
			items := windowsItems()
			dashOptions(items, tc.word)

			got := make([]string, 0, len(items))
			for _, item := range items {
				got = append(got, item.Item)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCompleteBashCommand(t *testing.T) {
	t.Setenv(goFlagsCompletion, "") // restored after completions sets it

	for _, tc := range []struct {
		line string
		want []string
	}{
		{line: "swagger ", want: []string{"build", "completion", "diff", "doc", "expand", "flatten", "generate", "init", "mixin", "self-update", "serve", "validate", "verify", "version"}},
		{line: "swagger generate s", want: []string{"server", "spec", "support"}},
		{line: "swagger serve --wa", want: []string{"--watch"}},
		{line: "swagger completion ", want: []string{"bash", "fish", "powershell", "zsh"}},
		{line: "swagger generate server --spec completion/swagger.b", want: []string{}}, // file names: left to bash
	} {
		t.Run(tc.line, func(t *testing.T) {
			args, ok := bashCompletionArgs(func(key string) string { return compEnv(tc.line)[key] })
			require.True(t, ok)

			var out bytes.Buffer
			require.NoError(t, completeBashCommand(newParser(t), args, &out))
			assert.Equal(t, tc.want, strings.Fields(out.String()))
		})
	}
}

func TestCompleteScriptRequest(t *testing.T) {
	t.Setenv(goFlagsCompletion, "")

	for _, tc := range []struct {
		name   string
		args   []string
		noDesc bool
		want   string
	}{
		{
			name: "subcommands with descriptions",
			args: []string{"generate", "s"},
			want: "server\tgenerate all the files for a server application\n" +
				"spec\tgenerate a swagger spec document from a go application\n" +
				"support\tgenerate supporting files like the http server and the api builder\n:0\n",
		},
		{name: "without descriptions", args: []string{"generate", "s"}, noDesc: true, want: "server\nspec\nsupport\n:0\n"},
		{name: "option", args: []string{"serve", "--wa"}, want: "--watch\treload the spec when its file, or with --flatten a file it references, changes\n:0\n"},
		{name: "file names are left to the shell", args: []string{"generate", "server", "--spec", "completion/swagger.b"}, want: ":0\n"},
		{name: "no completion", args: []string{"validate", ""}, want: ":0\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, completeScriptRequest(newParser(t), tc.args, tc.noDesc, &out))
			assert.Equal(t, tc.want, out.String())
		})
	}
}

func TestCompletionCommand(t *testing.T) {
	firstLines := map[string]string{
		"bash":       "# bash completion V2 for swagger",
		"zsh":        "#compdef swagger",
		"fish":       "# fish completion for swagger",
		"powershell": "# powershell completion for swagger",
	}

	for _, shell := range supportedShells() {
		t.Run(shell, func(t *testing.T) {
			for _, noDesc := range []bool{false, true} {
				var out bytes.Buffer
				cmd := completionCommand{NoDescriptions: noDesc, out: &out}
				cmd.Args.Shell = shellName(shell)
				require.NoError(t, cmd.Execute(nil))

				script := out.String()
				assert.True(t, strings.HasPrefix(script, firstLines[shell]))
				assert.Contains(t, script, "Rendered by hack/completion-scripts")

				// the script calls back swagger once, with or without descriptions
				request, other := " "+completeRequest+" ", " "+completeNoDescRequest+" "
				if noDesc {
					request, other = other, request
				}
				assert.Equal(t, 1, strings.Count(script, request))
				assert.NotContains(t, script, other)
			}
		})
	}

	t.Run("detects the shell from $SHELL", func(t *testing.T) {
		var out bytes.Buffer
		cmd := completionCommand{out: &out, getenv: func(string) string { return "/usr/bin/zsh" }}
		require.NoError(t, cmd.Execute(nil))
		assert.True(t, strings.HasPrefix(out.String(), "#compdef swagger"))
	})

	t.Run("rejects an unsupported shell", func(t *testing.T) {
		cmd := completionCommand{out: io.Discard, getenv: func(string) string { return "/bin/tcsh" }}
		err := cmd.Execute(nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `unsupported shell "tcsh"`)

		cmd = completionCommand{out: io.Discard}
		cmd.Args.Shell = "ksh"
		require.Error(t, cmd.Execute(nil))
	})
}

func TestDetectShell(t *testing.T) {
	for _, tc := range []struct {
		shell string
		want  string
	}{
		{shell: "/bin/bash", want: "bash"},
		{shell: "/usr/local/bin/fish", want: "fish"},
		{shell: `C:\Program Files\PowerShell\7\pwsh.exe`, want: "powershell"},
	} {
		if strings.Contains(tc.shell, `\`) && runtime.GOOS != "windows" {
			continue // filepath.Base splits on / only
		}
		got, err := detectShell(func(string) string { return tc.shell })
		require.NoError(t, err)
		assert.Equal(t, tc.want, got)
	}

	if runtime.GOOS != "windows" {
		_, err := detectShell(func(string) string { return "" })
		require.Error(t, err)
	}
}

func newParser(t *testing.T) *flags.Parser {
	t.Helper()
	var doc docCommand
	parser, err := register(&doc)
	require.NoError(t, err)

	return parser
}

func compEnv(line string) map[string]string {
	return map[string]string{"COMP_LINE": line, "COMP_POINT": strconv.Itoa(len(line))}
}
