// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
)

// GenerateMarkdown builds a markdown documentation from a swagger specification.
//
// At this moment, the whole spec generates a single target document.
func GenerateMarkdown(modelNames, operationIDs []string, opts *GenOpts) error {
	// sanitize folder vs filename inputs
	if opts.MarkdownOutput == "" {
		opts.MarkdownOutput = "markdown.md"
	}

	if filepath.Clean(opts.Target) != "." {
		opts.MarkdownOutput = filepath.Join(opts.Target, opts.MarkdownOutput)
	}

	opts.Target = filepath.Dir(opts.MarkdownOutput)

	// build the machinery and resolve the default sections up front, so the
	// markdown-specific section layout below overrides a fully-defaulted plan.
	// newAppGenerator's Prepare then keeps these (machinery/sections are built
	// once) and only normalizes paths and loads templates.
	opts.buildMachinery()
	if err := opts.resolveSections(); err != nil {
		return err
	}

	// the output path is resolved against the target, so the spec and the target are
	// resolved here rather than left to Prepare. Both steps run exactly once.
	if err := opts.normalizePath(); err != nil {
		return err
	}
	if err := opts.ensureTarget(); err != nil {
		return err
	}
	MarkdownSectionOpts(opts, opts.MarkdownOutput)

	generator, err := newAppGenerator("", modelNames, operationIDs, opts)
	if err != nil {
		return err
	}

	return generator.GenerateMarkdown()
}

func (a *appGenerator) GenerateMarkdown() error {
	app, err := a.makeCodegenApp()
	if err != nil {
		return err
	}

	if a.DumpData {
		return dumpData(os.Stdout, app)
	}

	return newRenderer(a.GenOpts).renderApplication(&app)
}
