// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package exportdata holds the types of the packages generated code imports, as an export data zip.
//
// Zip is empty unless the module is built with the exportdata tag, after cmd/genexports has written exports.zip.
// Without it, the playground generates code but does not type-check it.
package exportdata
