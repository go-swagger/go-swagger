// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import "testing"

// TestDeepCopyAdditionalProperties checks that --with-deep-copy copies the map of a subtype, inherited or its own.
func TestDeepCopyAdditionalProperties(t *testing.T) {
	t.Run("inherited from the base type", func(t *testing.T) {
		in := &Component{Name: "n", ObjectAdditionalProperties: map[string]any{"extra": "e"}}
		out := in.DeepCopy()
		out.ObjectAdditionalProperties["extra"] = "changed"
		if in.ObjectAdditionalProperties["extra"] != "e" {
			t.Fatalf("the copy shares the map of the original: %v", in.ObjectAdditionalProperties)
		}
	})

	t.Run("its own", func(t *testing.T) {
		in := &Square{Square: map[string]string{"extra": "e"}}
		out := in.DeepCopy()
		out.Square["extra"] = "changed"
		if in.Square["extra"] != "e" {
			t.Fatalf("the copy shares the map of the original: %v", in.Square)
		}
	})
}
