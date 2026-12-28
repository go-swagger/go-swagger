// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package plugins

import (
	"fmt"
	"plugin"
	"sync"

	"github.com/go-openapi/strfmt"
)

// openedPlugins keeps a plugin after the first Open. A second Open of the same file fails.
var (
	openedPluginsMu sync.Mutex
	openedPlugins   = map[string]*plugin.Plugin{}
)

func openPlugin(pluginPath string) (*plugin.Plugin, error) {
	openedPluginsMu.Lock()
	defer openedPluginsMu.Unlock()

	if loaded, ok := openedPlugins[pluginPath]; ok {
		return loaded, nil
	}

	loaded, err := plugin.Open(pluginPath)
	if err != nil {
		return nil, err
	}
	openedPlugins[pluginPath] = loaded

	return loaded, nil
}

func applyFormatsPlugin(pluginPath string, registry strfmt.ExtendedRegistry) (bool, error) {
	loaded, err := openPlugin(pluginPath)
	if err != nil {
		return false, fmt.Errorf("could not open the plugin %q: %w", pluginPath, err)
	}

	return registerPluginFormats(pluginPath, loaded, registry)
}

func registerPluginFormats(pluginPath string, loaded *plugin.Plugin, registry strfmt.ExtendedRegistry) (bool, error) {
	symbol, err := loaded.Lookup("RegisterFormats")
	if err != nil {
		return false, nil //nolint:nilerr // a plugin without RegisterFormats is not a format plugin
	}

	register, isFormatRegistry := symbol.(func(strfmt.ExtendedRegistry) error)
	if !isFormatRegistry {
		return false, fmt.Errorf(
			"RegisterFormats of the plugin %q is a %T, want func(strfmt.ExtendedRegistry) error: %w",
			pluginPath, symbol, ErrInvalidPlugin,
		)
	}

	if err := register(registry); err != nil {
		return false, fmt.Errorf("the plugin %q could not register its formats: %w", pluginPath, err)
	}

	return true, nil
}

func pluginRegistersFormats(loaded *plugin.Plugin, pluginPath string) (bool, error) {
	symbol, err := loaded.Lookup("RegisterFormats")
	if err != nil {
		return false, nil //nolint:nilerr // a plugin without RegisterFormats is not a format plugin
	}

	if _, isFormatRegistry := symbol.(func(strfmt.ExtendedRegistry) error); !isFormatRegistry {
		return false, fmt.Errorf(
			"RegisterFormats of the plugin %q is a %T, want func(strfmt.ExtendedRegistry) error: %w",
			pluginPath, symbol, ErrInvalidPlugin,
		)
	}

	return true, nil
}
