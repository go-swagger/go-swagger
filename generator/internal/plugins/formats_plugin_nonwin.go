// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package plugins

import (
	"fmt"
	"plugin"
)

func loadFormatsPlugin(pluginPath string) (map[string]map[string]string, error) {
	loaded, err := plugin.Open(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("could not open the template plugin %q: %w", pluginPath, err)
	}

	symbol, lookupErr := loaded.Lookup("Formats")
	if lookupErr == nil {
		formats, ok := symbol.(func() map[string]map[string]string)
		if !ok {
			return nil, fmt.Errorf(
				"formats of the template plugin %q is a %T, want func() map[string]map[string]string: %w",
				pluginPath, symbol, ErrInvalidPlugin,
			)
		}

		return formats(), nil
	}

	return map[string]map[string]string{}, nil
}
