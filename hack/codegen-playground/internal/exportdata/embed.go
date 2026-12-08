// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build exportdata

package exportdata

import _ "embed"

// Zip holds one entry per package, named after its import path, written by [golang.org/x/tools/go/gcexportdata].
//
//go:embed exports.zip
var Zip []byte
