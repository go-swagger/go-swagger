// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestEmbeddedSpec_FlattenIsStable checks that the flattened spec captured for a server is the same on every run.
//
// eve-online used to embed a different spec from one generation to the next.
func TestEmbeddedSpec_FlattenIsStable(t *testing.T) {
	defer discardOutput()()

	specPath := filepath.Join("..", "testdata", "bugs", "1062", "eve-online-esi.json")

	capture := func(t *testing.T) []byte {
		t.Helper()

		opts := testGenOpts(t)
		opts.Spec = specPath

		gen, err := newAppGenerator("eve", nil, nil, opts)
		require.NoError(t, err)
		require.NotEmpty(t, gen.flatSpec)

		return gen.flatSpec
	}

	first := capture(t)
	for range 3 {
		assert.Equal(t, string(first), string(capture(t)))
	}
}

// TestEmbeddedSpec_NoCodegenDefinitions checks that the embedded spec is the spec as flattened, without the
// definitions model generation adds for anonymous structs.
func TestEmbeddedSpec_NoCodegenDefinitions(t *testing.T) {
	defer discardOutput()()

	opts := testGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "codegen", "anonymous-items.yaml")

	gen, err := newAppGenerator("anonymous", nil, nil, opts)
	require.NoError(t, err)
	captured := string(gen.flatSpec)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	// the fixture must make model generation add definitions, else this test checks nothing
	mutated, err := json.Marshal(gen.SpecDoc.Spec().Definitions)
	require.NoError(t, err)
	require.StringContainsT(t, string(mutated), "Items0", "model generation should have added definitions to the spec")

	assert.Equal(t, generateReadableSpec(gen.flatSpec), app.FlatSwaggerJSON)
	assert.Equal(t, captured, string(gen.flatSpec), "building models should not change the captured spec")
	assert.StringNotContainsT(t, app.FlatSwaggerJSON, "Items0")
}
