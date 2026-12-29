// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command completion-scripts renders the shell completion scripts of swagger with
// github.com/spf13/cobra, into cmd/swagger/internal/app/completion.
//
// The swagger binary embeds these scripts (swagger completion) and answers their
// requests (swagger __complete) with the completions of its go-flags parser. Rendering
// them here keeps cobra out of the dependencies of swagger.
//
// Run it from the root of the repository, after a cobra upgrade in this module's go.mod:
//
//	go run -C hack/completion-scripts . ../../cmd/swagger/internal/app/completion
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
)

const (
	cobraModule = "github.com/spf13/cobra"
	wantArgs    = 2     // program name and target directory
	scriptMode  = 0o644 // committed scripts are plain files
)

func main() {
	if len(os.Args) != wantArgs {
		log.Fatal("usage: completion-scripts {target directory}")
	}
	target := os.Args[1]

	root := &cobra.Command{Use: "swagger"}
	for _, script := range []struct {
		file string
		gen  func(io.Writer) error
	}{
		{"swagger.bash", func(w io.Writer) error { return root.GenBashCompletionV2(w, true) }},
		{"swagger.zsh", root.GenZshCompletion},
		{"swagger.fish", func(w io.Writer) error { return root.GenFishCompletion(w, true) }},
		{"swagger.ps1", root.GenPowerShellCompletionWithDesc},
	} {
		var buf bytes.Buffer
		if err := script.gen(&buf); err != nil {
			log.Fatal(err)
		}

		pth := filepath.Join(target, script.file)
		if err := os.WriteFile(pth, withHeader(buf.String()), scriptMode); err != nil { //nolint:gosec // dev tool: the developer names the target directory
			log.Fatal(err)
		}
		log.Println("wrote", pth) //nolint:gosec // dev tool: the developer names the target directory
	}
}

// withHeader inserts the attribution header after the first line of the script.
//
// The first line stays in place: zsh requires "#compdef" there.
func withHeader(script string) []byte {
	first, rest, _ := strings.Cut(script, "\n")
	header := fmt.Sprintf(`# SPDX-FileCopyrightText: Copyright 2013-2023 The Cobra Authors
# SPDX-License-Identifier: Apache-2.0
#
# Rendered by hack/completion-scripts with %s %s. Do not edit.
`, cobraModule, cobraVersion())

	return []byte(first + "\n" + header + rest)
}

func cobraVersion() string {
	info, ok := debug.ReadBuildInfo()
	if ok {
		for _, dep := range info.Deps {
			if dep.Path == cobraModule {
				return dep.Version
			}
		}
	}

	return "(unknown version)"
}
