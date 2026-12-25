// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package plugins

import "fmt"

func loadFormatsPlugin(pluginPath string) (map[string]map[string]string, error) {
	return nil, fmt.Errorf(
		"the template plugin %q cannot be loaded: go plugins are not supported on windows: %w",
		pluginPath, ErrInvalidPlugin,
	)
}
