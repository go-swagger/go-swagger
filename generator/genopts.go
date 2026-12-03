// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

// loadTemplates loads the optional template plugin, the selected contrib
// templates and the custom template directory configured on the options.
func (g *GenOpts) loadTemplates() error {
	if g.TemplatePlugin != "" {
		if err := g.templates.LoadPlugin(g.TemplatePlugin); err != nil {
			return err
		}
	}

	if g.Template != "" {
		// set contrib templates
		if err := g.templates.LoadContrib(g.Template, embeddedAssets{}); err != nil {
			return err
		}
	}

	g.templates.SetAllowOverride(true) // CLI is deprecated: always allowed

	if g.TemplateDir != "" {
		// set custom templates
		if err := g.templates.LoadDir(g.TemplateDir); err != nil {
			return err
		}
	}

	return nil
}
