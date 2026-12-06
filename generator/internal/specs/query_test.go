// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package specs

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestSecurityRequirements(t *testing.T) {
	t.Run("with no requirement", func(t *testing.T) {
		require.Empty(t, SecurityRequirements(nil))
	})

	t.Run("keeps every requirement, sorted by name within each one", func(t *testing.T) {
		orig := []map[string][]string{
			{"petstore_auth": {"write:pets", "read:pets"}, "api_key": nil},
			{"basic": {}},
		}

		require.Equal(t,
			[]analysis.SecurityRequirement{
				{Name: "api_key"},
				{Name: "petstore_auth", Scopes: []string{"write:pets", "read:pets"}},
				{Name: "basic", Scopes: []string{}},
			},
			SecurityRequirements(orig),
		)
	})
}

func TestGatherModels(t *testing.T) {
	specPath := filepath.Join("..", "..", "..", "testdata", "codegen", "shipyard.yml")

	specDoc, err := loads.Spec(specPath)
	require.NoError(t, err)

	_, err = GatherModels(specDoc, []string{"unknown"})
	require.Error(t, err)

	res, err := GatherModels(specDoc, []string{"Image", "Application"})
	require.NoError(t, err)
	assert.Len(t, res, 2)

	res, err = GatherModels(specDoc, []string{"Image", "Application"})
	require.NoError(t, err)
	assert.Len(t, res, 2)

	res, err = GatherModels(specDoc, []string{})
	require.NoError(t, err)
	assert.Len(t, res, 4)
}
