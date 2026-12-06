// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package cli

import (
	"bytes"
	"strings"
	"testing"
)

// The completion of an enum flag used to decode the enum into []string at runtime,
// and panicked on an integer enum.
func TestEnumFlagCompletion(t *testing.T) {
	for _, tc := range []struct {
		flag string
		want []string
	}{
		{flag: "--level", want: []string{"1", "2"}},
		{flag: "--mode", want: []string{"fast", "slow"}},
	} {
		t.Run(tc.flag, func(t *testing.T) {
			root, err := MakeRootCmd()
			if err != nil {
				t.Fatalf("make root command: %v", err)
			}

			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs([]string{"__complete", "operations", "listItems", tc.flag, ""})
			if err := root.Execute(); err != nil {
				t.Fatalf("complete %s: %v", tc.flag, err)
			}

			got := strings.Split(strings.TrimSpace(out.String()), "\n")
			if len(got) < len(tc.want) {
				t.Fatalf("unexpected completion for %s: %q", tc.flag, out.String())
			}
			for i, want := range tc.want {
				if got[i] != want {
					t.Fatalf("unexpected completion for %s: %q", tc.flag, out.String())
				}
			}
		})
	}
}
