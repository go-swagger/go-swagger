// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command formats is a plugin that adds a swagger format.
package main

// Formats returns the formats this plugin adds.
func Formats() map[string]map[string]string {
	return map[string]map[string]string{
		"currency": {
			"type":    "string",
			"go_type": "strfmt.Currency",
			"strfmt":  "true",
		},
	}
}
