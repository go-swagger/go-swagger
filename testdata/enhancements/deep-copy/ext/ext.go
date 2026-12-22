// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

// Package ext holds external types for the x-go-type properties of fixture-2129.yaml.
package ext

// Buffer is an external type with a DeepCopyInto method: the generated DeepCopyInto calls it.
type Buffer []byte

// DeepCopyInto copies the receiver into out.
func (b *Buffer) DeepCopyInto(out *Buffer) {
	*out = append(Buffer(nil), *b...)
}

// Plain is an external type with no deep copy method: the generated DeepCopyInto assigns it.
type Plain struct {
	Values []string
}
