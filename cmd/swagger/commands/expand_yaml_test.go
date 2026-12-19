// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestMarshalAsYAML checks the YAML reads back as the spec, on documents that are hard to write.
func TestMarshalAsYAML(t *testing.T) {
	for name, fixture := range map[string]string{
		"text that starts with blanks": filepath.Join("codegen", "bitbucket.json"),
		"large number with decimals":   filepath.Join("bugs", "733", "swagger.json"),
	} {
		t.Run(name, func(t *testing.T) {
			doc, err := loads.Spec(filepath.Join(fixtureBase(), fixture))
			require.NoError(t, err)
			want, err := json.Marshal(doc.Spec())
			require.NoError(t, err)

			text, err := marshalAsYAML(doc.Spec())
			require.NoError(t, err)
			got, err := yamlutils.BytesToJSON(text)
			require.NoError(t, err)

			assert.JSONEqBytes(t, want, got)
		})
	}
}
