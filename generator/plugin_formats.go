// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
	"fmt"
	"slices"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/generator/internal/plugins"
)

// formatRecorder keeps the names of the formats that a plugin or [WithFormats] adds: a registry can't list them.
type formatRecorder struct {
	strfmt.ExtendedRegistry

	added []pluginFormat
}

// pluginFormat identifies a format in the registry of a [formatRecorder].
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

// check returns an error for each format that generated code can't register, because it can't name the Go type or the validator.
//
// The path of the plugin may be empty.
func (r *formatRecorder) check(pluginPath string) error {
	var errs []error
	for _, format := range r.added {
		if err := r.checkFormat(format, pluginPath); err != nil {
			errs = append(errs, fmt.Errorf("%w: format %q: %w", errPluginFormat, format.name, err))
		}
	}

	return errors.Join(errs...)
}

func (r *formatRecorder) checkFormat(format pluginFormat, pluginPath string) error {
	if strfmt.DefaultNameNormalizer(format.name) == binary {
		return errBinaryFormat
	}

	goFormat, ok := r.GoFormat(format.swaggerType, format.name)
	switch {
	case !ok:
		return errors.New("the Go type must be exported, and not generic")
	case goFormat.PkgName == "main":
		return fmt.Errorf("the Go type %s is in package main, which generated code can't import: declare it in another package", goFormat.GoType)
	case goFormat.Validator == "":
		return errors.New("the validator must be an exported function, for generated code to call it: " +
			"it can't be a closure, a method or a generic function")
	case plugins.IsMainPackage(goFormat.ValidatorPkgPath, pluginPath):
		return fmt.Errorf("the validator %s is in package main, which generated code can't import: declare it in another package",
			goFormat.Validator)
	}

	return nil
}

// RegistryWithPlugin returns the formats used to validate a spec.
//
// The functions of register, then the plugin, add their formats to a copy of [strfmt.Default], so the default values and the
// examples of those formats are checked. With an empty path and no function, it returns [strfmt.Default].
//
// The plugin exports:
//
//	func RegisterFormats(registry strfmt.ExtendedRegistry) error
//
// It returns an error if generated code can't use one of the formats: the Go type and the validator, an exported function, must be
// in packages that generated code can import.
func RegistryWithPlugin(pluginPath string, register ...func(strfmt.ExtendedRegistry) error) (strfmt.Registry, error) {
	if pluginPath == "" && len(register) == 0 {
		return strfmt.Default, nil
	}

	recorder, fromPlugin, err := registerFormats(pluginPath, register)
	if err != nil {
		return nil, err
	}
	if pluginPath != "" && !fromPlugin {
		return nil, fmt.Errorf("the plugin %q exports no RegisterFormats", pluginPath)
	}

	return recorder.ExtendedRegistry, nil
}

// CheckPlugin loads a plugin, and returns an error if it does not load or if generated code can't use one of its formats.
func CheckPlugin(pluginPath string) error {
	if _, err := plugins.LoadFuncMap(pluginPath); err != nil {
		return err
	}
	_, _, err := registerFormats(pluginPath, nil)

	return err
}

// loadFormats returns the registry to put the formats of the configuration file on, and the formats that [WithFormats] and
// the plugin added to it.
//
// They get a copy of the default registry. When nothing registers a format, there is nothing to copy.
func (g *GenOpts) loadFormats() (strfmt.ExtendedRegistry, []pluginFormat, error) { //nolint:ireturn // the registry is an interface by design
	if g.TemplatePlugin == "" && len(g.registerFormats) == 0 {
		return g.formatRegistry(), nil, nil
	}

	recorder, fromPlugin, err := registerFormats(g.TemplatePlugin, g.registerFormats)
	if err != nil {
		return nil, nil, err
	}
	if !fromPlugin && len(g.registerFormats) == 0 {
		return g.formatRegistry(), nil, nil
	}

	return recorder.ExtendedRegistry, recorder.added, nil
}

// registerFormats calls the functions of register, then the one of the plugin, on a copy of the default registry, and checks the
// formats that they add. The path of the plugin may be empty. fromPlugin is false when the plugin exports no RegisterFormats.
func registerFormats(pluginPath string, register []func(strfmt.ExtendedRegistry) error) (recorder *formatRecorder, fromPlugin bool, err error) {
	registry, ok := strfmt.CloneRegistry(strfmt.Default)
	if !ok { // a program that uses this package may replace the default registry
		return nil, false, fmt.Errorf("can't copy strfmt.Default, a %T that strfmt did not build", strfmt.Default)
	}
	recorder = &formatRecorder{ExtendedRegistry: registry}
	for _, add := range register {
		if err = add(recorder); err != nil {
			return nil, false, fmt.Errorf("could not register formats: %w", err)
		}
	}

	if pluginPath != "" {
		fromPlugin, err = plugins.ApplyFormats(pluginPath, recorder)
		if err != nil {
			return nil, false, err
		}
	}

	return recorder, fromPlugin, recorder.check(pluginPath)
}
