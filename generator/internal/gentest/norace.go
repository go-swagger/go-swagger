// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !race

package gentest

// raceEnabled is true when the tests run under the race detector.
//
// [BuildPlugin] must then build the plugin with -race too.
const raceEnabled = false
