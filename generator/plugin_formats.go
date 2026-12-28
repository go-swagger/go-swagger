// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/generator/internal/plugins"
)

// RegistryWithPlugin returns the formats used to validate a spec.
//
// An empty path returns [strfmt.Default]. Otherwise the plugin registers its formats in a copy of that registry,
// so the default values and the examples of those formats are checked.
//
// The plugin exports:
//
//	func RegisterFormats(registry strfmt.ExtendedRegistry) error
func RegistryWithPlugin(pluginPath string) (strfmt.Registry, error) {
	if pluginPath == "" {
		return strfmt.Default, nil
	}

	registry := cloneFormats()
	registered, err := plugins.ApplyFormats(pluginPath, registry)
	if err != nil {
		return nil, err
	}
	if !registered {
		return nil, fmt.Errorf("the plugin %q exports no RegisterFormats", pluginPath)
	}

	return registry, nil
}

// resolvePluginFormats registers the formats of the plugin in a copy of the default registry.
//
// A plugin that only adds template functions leaves the registry unchanged.
func (g *GenOpts) resolvePluginFormats() error {
	if g.TemplatePlugin == "" {
		return nil
	}

	registry := cloneFormats()
	registered, err := plugins.ApplyFormats(g.TemplatePlugin, registry)
	if err != nil {
		return err
	}
	if registered {
		g.formats = registry
	}

	return nil
}

func cloneFormats() strfmt.ExtendedRegistry { //nolint:ireturn // the registry is an interface by design
	return strfmt.NewFormats().(strfmt.ExtendedRegistry) //nolint:forcetypeassert // every registry built by strfmt implements it
}
