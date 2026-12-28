// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestGenerateModelsItemsOnNonArray(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		definitions string
		wantError   bool
	}{
		{
			name: "object definition",
			definitions: `
  Tags:
    type: object
    items: {type: string}
`,
			wantError: true,
		},
		{
			name: "object property",
			definitions: `
  Tags:
    type: object
    properties:
      nested:
        type: object
        items: {type: string}
`,
			wantError: true,
		},
		{
			name: "missing type",
			definitions: `
  Tags:
    items: {type: string}
`,
			wantError: true,
		},
		{
			name: "string definition",
			definitions: `
  Tags:
    type: string
    items: {type: string}
`,
			wantError: true,
		},
		{
			name: "array definition",
			definitions: `
  Tags:
    type: array
    items: {type: string}
`,
		},
		{
			name: "tuple definition",
			definitions: `
  Tags:
    type: array
    items:
      - type: string
      - type: integer
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			path := filepath.Join(dir, "spec.yaml")
			doc := polySpecHeader + tc.definitions
			require.NoError(t, os.WriteFile(path, []byte(doc), 0o600))

			require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/test"), 0o600))
			opts := NewGenOpts(ForModel(), WithSpec(path), WithTarget(dir))
			var err error
			require.NotPanics(t, func() {
				err = GenerateModels(nil, opts)
			})
			if tc.wantError {
				require.Error(t, err)
				assert.StringContainsT(t, err.Error(), "Tags")
				assert.StringContainsT(t, err.Error(), "items requires type: array")
				return
			}
			require.NoError(t, err)
		})
	}
}
