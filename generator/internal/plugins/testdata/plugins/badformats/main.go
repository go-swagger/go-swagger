// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command badformats exports RegisterFormats with the wrong signature.
package main

// RegisterFormats does not match the signature the loader expects.
func RegisterFormats() {}
