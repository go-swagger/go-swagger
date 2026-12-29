// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package pkgnames

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestEnsureDedupedImports(t *testing.T) {
	const strfmtPath = "github.com/go-openapi/strfmt"
	defaults := map[string]string{"strfmt": strfmtPath, "models": "example.com/app/models"}

	t.Run("should remove an import with the same name and package", func(t *testing.T) {
		extra := map[string]string{"strfmt": strfmtPath, "custom": "example.com/custom"}
		require.NoError(t, EnsureDedupedImports(defaults, extra))
		assert.Equal(t, map[string]string{"custom": "example.com/custom"}, extra)
	})

	t.Run("should keep a package under another name", func(t *testing.T) {
		extra := map[string]string{"formats": strfmtPath}
		require.NoError(t, EnsureDedupedImports(defaults, extra))
		assert.Equal(t, map[string]string{"formats": strfmtPath}, extra)
	})

	t.Run("should reject a name bound to 2 packages", func(t *testing.T) {
		err := EnsureDedupedImports(defaults, map[string]string{"strfmt": "example.com/custom"})
		require.ErrorContains(t, err, `import name "strfmt" refers to 2 packages`)
		assert.ErrorContains(t, err, strfmtPath)
		assert.ErrorContains(t, err, "example.com/custom")
	})
}
