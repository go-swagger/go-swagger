// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"github.com/go-openapi/codegen/genapp"

	"github.com/go-swagger/go-swagger/generator/internal/language"
)

// buildApp resolves the import path of the target, then builds the [genapp.GoGenApp] that renders
// and writes every file of the run.
//
// Prepare calls it once the target, its go.mod, the templates and the formatting options are
// settled. The app holds no state: the goroutines of a parallel run share it.
//
// The app writes under [GenOpts.Target]. go-swagger decides per template whether to format, so the
// app formats every target, whatever its extension, unless the call passes [genapp.Unformatted].
//
// A failure to resolve the import path does not fail buildApp: the app then formats without local
// import groups, and [renderer.writeTo] returns the error for any file it would format. A run with
// skipImports, such as markdown, uses no import path.
func (g *GenOpts) buildApp() error {
	g.resolveImportPath()

	formatOpts := []language.FormatOption{language.WithGoFumpt(g.Formatting.GoFumpt.Enabled)}
	if !g.skipImports && g.importPathErr == nil && g.importPath != "" {
		formatOpts = append(formatOpts, language.WithFormatLocalPrefixes(g.importPath))
	}

	outputPath := g.Target
	if outputPath == "" {
		outputPath = "."
	}

	app, err := genapp.New(
		genapp.WithTemplates(g.templates),
		genapp.WithOutputPath(outputPath),
		genapp.WithFormatOptions(language.GoFormatOptions(formatOpts...)...),
		genapp.WithSkipFormatFunc(func(string) bool { return false }),
	)
	if err != nil {
		return err
	}

	g.app = app

	return nil
}

// resolveImportPath resolves the import path of [GenOpts.Target] with [language.Options.BaseImport], for
// [GenOpts.targetImport].
func (g *GenOpts) resolveImportPath() {
	g.importPath, g.importPathErr = g.LanguageOpts.BaseImport(g.Target)
}

// targetImport returns the import path of [GenOpts.Target], as Prepare resolved it.
func (g *GenOpts) targetImport() (string, error) {
	return g.importPath, g.importPathErr
}
