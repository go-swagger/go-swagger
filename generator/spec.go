// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"

	"github.com/go-swagger/go-swagger/generator/internal/specs"
)

// newSpecAnalyzer builds a spec analyzer from the options of opts.
//
// The analyzer shares opts.FlattenOpts and sets its BasePath, Spec and PathLoaderWithOptions.
func newSpecAnalyzer(opts *GenOpts) *specs.Analyzer {
	return specs.NewAnalyzer(specs.Options{
		Spec:                  opts.Spec,
		FlattenOpts:           opts.FlattenOpts,
		AcceptDefinitionsOnly: opts.AcceptDefinitionsOnly,
		ValidateSpec:          opts.ValidateSpec,
		PropertiesSpecOrder:   opts.PropertiesSpecOrder,
		Rooted:                opts.Rooted,
		Restricted:            opts.Restricted,
	})
}

// analyzeSpec loads, validates, flattens and analyzes the spec of opts.
//
// With PropertiesSpecOrder, it sets opts.Spec to the temporary copy of the spec that carries the x-order extensions.
func analyzeSpec(opts *GenOpts) (*loads.Document, *analysis.Spec, error) {
	analyzer := newSpecAnalyzer(opts)
	specDoc, analyzed, err := analyzer.Analyze()
	opts.Spec = analyzer.SpecPath()

	return specDoc, analyzed, err
}

// WithAutoXOrder amends the spec to specify property order as they appear
// in the spec (supports yaml documents only).
//
// It writes the amended spec to a temporary file and returns its path.
func WithAutoXOrder(specPath string) string {
	return specs.WithAutoXOrder(specPath)
}
