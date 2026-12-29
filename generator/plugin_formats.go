// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"slices"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/generator/internal/plugins"
)

// formatRecorder keeps the names of the formats that a plugin adds: a registry can't list them.
type formatRecorder struct {
	strfmt.ExtendedRegistry

	added []pluginFormat
}

// pluginFormat identifies a format in the registry that the plugin filled.
type pluginFormat struct {
	name        string
	swaggerType string
}

// Add a string format to the registry.
func (r *formatRecorder) Add(name string, format strfmt.Format, validator strfmt.Validator) bool {
	r.record(name, str)

	return r.ExtendedRegistry.Add(name, format, validator)
}

// AddNumber adds a format for a "number" or an "integer" to the registry.
func (r *formatRecorder) AddNumber(swaggerType, name string, format strfmt.NumberFormat, validator strfmt.Validator) error {
	if err := r.ExtendedRegistry.AddNumber(swaggerType, name, format, validator); err != nil {
		return err
	}
	r.record(name, swaggerType)

	return nil
}

// DelByName removes a format from the registry.
func (r *formatRecorder) DelByName(name string) bool {
	r.forget(name)

	return r.ExtendedRegistry.DelByName(name)
}

func (r *formatRecorder) record(name, swaggerType string) {
	r.forget(name)
	r.added = append(r.added, pluginFormat{name: name, swaggerType: swaggerType})
}

func (r *formatRecorder) forget(name string) {
	normalized := strfmt.DefaultNameNormalizer(name)
	r.added = slices.DeleteFunc(r.added, func(format pluginFormat) bool {
		return strfmt.DefaultNameNormalizer(format.name) == normalized
	})
}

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

// loadPluginFormats returns the registry to put the formats of the configuration file on, and the formats that the plugin
// added to it.
//
// The plugin gets a copy of the default registry. Without a plugin, or if it only adds template functions, there is nothing
// to copy.
func (g *GenOpts) loadPluginFormats() (strfmt.ExtendedRegistry, []pluginFormat, error) { //nolint:ireturn // the registry is an interface by design
	if g.TemplatePlugin == "" {
		return g.formatRegistry(), nil, nil
	}

	recorder := &formatRecorder{ExtendedRegistry: cloneFormats()}
	registered, err := plugins.ApplyFormats(g.TemplatePlugin, recorder)
	if err != nil {
		return nil, nil, err
	}
	if !registered {
		return g.formatRegistry(), nil, nil
	}

	return recorder.ExtendedRegistry, recorder.added, nil
}

func cloneFormats() strfmt.ExtendedRegistry { //nolint:ireturn // the registry is an interface by design
	return strfmt.NewFormats().(strfmt.ExtendedRegistry) //nolint:forcetypeassert // every registry built by strfmt implements it
}
