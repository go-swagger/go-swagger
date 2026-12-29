// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/generator/internal/plugins"
)

// formatRecorder notes the formats a plugin adds, so generated code can register the same names.
type formatRecorder struct {
	strfmt.ExtendedRegistry

	added []recordedFormat
}

type recordedFormat struct {
	name        string
	swaggerType string
}

func (r *formatRecorder) Add(name string, format strfmt.Format, validator strfmt.Validator) bool {
	added := r.ExtendedRegistry.Add(name, format, validator)
	r.added = append(r.added, recordedFormat{name: name, swaggerType: str})

	return added
}

func (r *formatRecorder) AddNumber(swaggerType, name string, format strfmt.NumberFormat, validator strfmt.Validator) error {
	if err := r.ExtendedRegistry.AddNumber(swaggerType, name, format, validator); err != nil {
		return err
	}
	r.added = append(r.added, recordedFormat{name: name, swaggerType: swaggerType})

	return nil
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

// resolvePluginFormats registers the formats of the plugin in a copy of the default registry.
//
// A plugin that only adds template functions leaves the registry unchanged.
func (g *GenOpts) resolvePluginFormats() error {
	if g.TemplatePlugin == "" {
		return nil
	}

	registry := cloneFormats()
	recorder := &formatRecorder{ExtendedRegistry: registry}
	registered, err := plugins.ApplyFormats(g.TemplatePlugin, recorder)
	if err != nil {
		return err
	}
	if !registered {
		return nil
	}

	formats, err := g.describePluginFormats(registry, recorder.added)
	if err != nil {
		return err
	}
	g.formats = registry
	g.pluginFormats = formats

	return nil
}

// describePluginFormats turns the formats a plugin registered into the entries generated code registers.
//
// The Go type must live in a package generated code can import. A type of the plugin's own main package cannot.
func (g *GenOpts) describePluginFormats(registry strfmt.ExtendedRegistry, added []recordedFormat) ([]GenFormat, error) {
	formats := make([]GenFormat, 0, len(added))
	seen := make(map[string]struct{}, len(added))
	for _, recorded := range added {
		normalized := strfmt.DefaultNameNormalizer(recorded.name)
		if _, dup := seen[normalized]; dup {
			continue
		}
		seen[normalized] = struct{}{}

		goFormat, ok := registry.GoFormat(recorded.swaggerType, recorded.name)
		if !ok {
			return nil, fmt.Errorf("the plugin registered format %q, but generated code cannot name its Go type", recorded.name)
		}
		if goFormat.PkgName == "main" || goFormat.PkgPath == "" {
			return nil, fmt.Errorf("format %q: the Go type %s is declared in package main, which generated code cannot import", recorded.name, goFormat.GoType)
		}

		pkgName, err := g.formatPackageName(FormatOpts{Package: goFormat.PkgPath})
		if err != nil {
			return nil, fmt.Errorf("format %q: %w", recorded.name, err)
		}
		goFormat.PkgName = pkgName

		formats = append(formats, GenFormat{
			Name:        recorded.name,
			SwaggerType: recorded.swaggerType,
			GoType:      qualifiedGoType(goFormat),
			Package:     goFormat.PkgPath,
			PackageName: pkgName,
		})
	}

	return formats, nil
}

func cloneFormats() strfmt.ExtendedRegistry { //nolint:ireturn // the registry is an interface by design
	return strfmt.NewFormats().(strfmt.ExtendedRegistry) //nolint:forcetypeassert // every registry built by strfmt implements it
}
