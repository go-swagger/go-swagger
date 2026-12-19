// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
)

func TestCheckServerRoutes(t *testing.T) {
	t.Parallel()

	analyzed := func(t *testing.T, fixture string) *analysis.Spec {
		t.Helper()

		doc, err := loads.Spec(fixture)
		require.NoError(t, err)

		return analysis.New(doc.Spec())
	}
	opts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/1858/fixture-1858.yaml"), WithTarget(t.TempDir()))
	require.NoError(t, opts.Prepare())

	t.Run("should accept different methods on paths that differ by a trailing slash", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, checkServerRoutes(opts, analyzed(t, "../testdata/bugs/1858/fixture-1858.yaml"), nil))
	})

	sameMethod := analyzed(t, "../testdata/bugs/1858/fixture-1858-same-method.yaml")

	t.Run("should reject the same method on paths that differ by a trailing slash", func(t *testing.T) {
		t.Parallel()

		err := checkServerRoutes(opts, sameMethod, nil)
		require.ErrorIs(t, err, errSameRoute)
		assert.StringContainsT(t, err.Error(), `"GetBanana" (GET /fruit/banana) and "GetBananaSlash" (GET /fruit/banana/)`)
		assert.StringContainsT(t, err.Error(), `(GET /linkers/{key}/values) and`)
		assert.StringContainsT(t, err.Error(), `(GET /linkers/{key}/values/)`)
		assert.StringNotContainsT(t, err.Error(), "PostBanana")
	})

	t.Run("should check only the selected operations", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, checkServerRoutes(opts, sameMethod, []string{"GetBanana", "PostBanana"}))
		require.ErrorIs(t, checkServerRoutes(opts, sameMethod, []string{"GetBanana", "GetBananaSlash"}), errSameRoute)
	})

	t.Run("should fail server generation before writing files", func(t *testing.T) {
		t.Parallel()

		target := t.TempDir()
		g := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/1858/fixture-1858-same-method.yaml"), WithTarget(target))
		require.ErrorIs(t, GenerateServer("", nil, nil, g), errSameRoute)
	})

	t.Run("should not check a client", func(t *testing.T) {
		t.Parallel()

		target := t.TempDir()
		g := NewGenOpts(ForClient(), WithSpec("../testdata/bugs/1858/fixture-1858-same-method.yaml"), WithTarget(target))
		generator, err := newAppGenerator("", nil, nil, g)
		require.NoError(t, err)
		require.NoError(t, generator.checkServerRoutes(nil))
	})
}
