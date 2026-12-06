// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package specs

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/require"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
)

func TestSpec_Issue1429(t *testing.T) {
	defer gentest.DiscardOutput()()

	// acknowledge fix in go-openapi/spec
	specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "1429", "swagger-1429.yaml")
	_, err := loads.Spec(specPath)
	require.NoError(t, err)

	opts := testOptions()
	opts.Spec = specPath
	_, err = NewAnalyzer(opts).ValidateAndFlatten()
	require.NoError(t, err)

	// more aggressive fixture on $refs, with validation errors, but flatten ok
	specPath = filepath.Join("..", "..", "..", "testdata", "bugs", "1429", "swagger.yaml")
	specDoc, err := loads.Spec(specPath)
	require.NoError(t, err)

	opts.Spec = specPath
	opts.FlattenOpts.BasePath = specDoc.SpecFilePath()
	opts.FlattenOpts.Spec = analysis.New(specDoc.Spec())
	opts.FlattenOpts.Minimal = true
	err = analysis.Flatten(*opts.FlattenOpts)
	require.NoError(t, err)

	specDoc, _ = loads.Spec(specPath) // needs reload
	opts.FlattenOpts.Spec = analysis.New(specDoc.Spec())
	opts.FlattenOpts.Minimal = false
	err = analysis.Flatten(*opts.FlattenOpts)
	require.NoError(t, err)
}

func TestSpec_Issue2527(t *testing.T) {
	defer gentest.DiscardOutput()()

	t.Run("spec should be detected as invalid", func(t *testing.T) {
		specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2527", "swagger.yml")
		_, err := loads.Spec(specPath)
		require.NoError(t, err)

		opts := testOptions()
		opts.Spec = specPath
		opts.ValidateSpec = true // test options skip validation by default
		_, err = NewAnalyzer(opts).ValidateAndFlatten()
		require.Error(t, err)
	})

	t.Run("fixed spec should be detected as valid", func(t *testing.T) {
		specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2527", "swagger-fixed.yml")
		_, err := loads.Spec(specPath)
		require.NoError(t, err)

		opts := testOptions()
		opts.Spec = specPath
		opts.ValidateSpec = true
		_, err = NewAnalyzer(opts).ValidateAndFlatten()
		require.NoError(t, err)
	})
}

func TestSpec_Issue1621(t *testing.T) {
	defer gentest.DiscardOutput()()

	// acknowledge fix in go-openapi/spec
	specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "1621", "fixture-1621.yaml")
	_, err := loads.Spec(specPath)
	require.NoError(t, err)

	opts := testOptions()
	opts.Spec = specPath
	opts.ValidateSpec = true
	_, err = NewAnalyzer(opts).ValidateAndFlatten()
	require.NoError(t, err)
}

func TestSpec_Issue1614(t *testing.T) {
	defer gentest.DiscardOutput()()

	// acknowledge fix in go-openapi/spec
	specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "1614", "gitea.json")
	_, err := loads.Spec(specPath)
	require.NoError(t, err)

	opts := testOptions()
	opts.Spec = specPath
	opts.ValidateSpec = true
	_, err = NewAnalyzer(opts).ValidateAndFlatten()
	require.NoError(t, err)
}

func Test_AnalyzeSpec_Issue2216(t *testing.T) {
	defer gentest.DiscardOutput()()

	t.Run("single-swagger-file", func(t *testing.T) {
		specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2216", "swagger-single.yml")

		opts := testOptions()
		opts.Spec = specPath
		opts.ValidateSpec = true
		opts.PropertiesSpecOrder = true
		_, _, err := NewAnalyzer(opts).Analyze()
		require.NoError(t, err)
	})

	t.Run("splitted-swagger-file", func(t *testing.T) {
		specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2216", "swagger.yml")

		opts := testOptions()
		opts.Spec = specPath
		opts.ValidateSpec = true
		opts.PropertiesSpecOrder = true
		_, _, err := NewAnalyzer(opts).Analyze()
		require.NoError(t, err)
	})
}

func TestSpec_Issue2113(t *testing.T) {
	defer gentest.DiscardOutput()()

	// acknowledge fix in go-openapi/spec
	specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2113", "base.yaml")
	_, err := loads.Spec(specPath)
	require.NoError(t, err)

	opts := testOptions()
	opts.Spec = specPath
	opts.ValidateSpec = true
	_, err = NewAnalyzer(opts).ValidateAndFlatten()
	require.NoError(t, err)
}

func TestSpec_Issue2743(t *testing.T) {
	defer gentest.DiscardOutput()()

	// acknowledge fix in go-openapi/spec
	t.Run("should NOT flatten invalid spec that used to work", func(t *testing.T) {
		specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2743", "working", "spec.yaml")
		_, err := loads.Spec(specPath)
		require.NoError(t, err)

		opts := testOptions()
		opts.Spec = specPath
		opts.ValidateSpec = true
		_, err = NewAnalyzer(opts).ValidateAndFlatten()
		require.Error(t, err)
	})

	t.Run("should flatten valid spec that used NOT to work", func(t *testing.T) {
		specPath := filepath.Join("..", "..", "..", "testdata", "bugs", "2743", "not-working", "spec.yaml")
		_, err := loads.Spec(specPath)
		require.NoError(t, err)

		opts := testOptions()
		opts.Spec = specPath
		opts.ValidateSpec = true
		_, err = NewAnalyzer(opts).ValidateAndFlatten()
		require.NoError(t, err)
	})
}

// testOptions returns the analyzer options that go-swagger uses by default: minimal flattening, no validation.
func testOptions() Options {
	return Options{
		FlattenOpts: &analysis.FlattenOpts{
			Minimal: true,
			Verbose: true,
		},
	}
}
