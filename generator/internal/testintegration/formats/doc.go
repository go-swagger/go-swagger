// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package formats tests the servers generated with formats that Go code registers.
//
// The tests can't be in package generator, where others load a plugin with the same Go types: with -coverpkg, go test
// changes the packages of these types in the test binary only, and Go rejects the plugin.
package formats
