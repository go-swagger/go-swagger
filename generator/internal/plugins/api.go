// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package plugins

import (
	"text/template"

	"github.com/go-openapi/strfmt"
)

// LoadFuncMap returns the functions a go plugin adds to the ones templates may call.
//
// The plugin has to export:
//
//	func AddFuncs(f template.FuncMap)
//
// which puts any number of functions in the map it is handed. A function named after one the
// generator provides replaces it.
//
// The plugin is handed a map of its own rather than the one the generator built, so that what it
// contributes is known, and merged deliberately.
func LoadFuncMap(pluginPath string) (template.FuncMap, error) {
	return loadFuncMapPlugin(pluginPath)
}

// ApplyFormats lets a plugin register the Go types of its formats in registry.
//
// The plugin has to export:
//
//	func RegisterFormats(registry strfmt.ExtendedRegistry) error
//
// which adds each format with [strfmt.Registry.Add] or [strfmt.ExtendedRegistry.AddNumber].
// The registry then checks the default values and the examples of those formats.
//
// ApplyFormats returns false when the plugin exports no RegisterFormats.
func ApplyFormats(pluginPath string, registry strfmt.ExtendedRegistry) (bool, error) {
	return applyFormatsPlugin(pluginPath, registry)
}
