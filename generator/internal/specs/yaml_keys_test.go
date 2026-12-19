// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package specs

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestOrderedDocKeys checks how the loader of --keep-spec-order reads merged and repeated mapping keys.
func TestOrderedDocKeys(t *testing.T) {
	bugs := filepath.Join("..", "..", "..", "testdata", "bugs")

	t.Run("should merge YAML anchors", func(t *testing.T) {
		// issue #1193
		doc, err := orderedDoc()(filepath.Join(bugs, "1193", "fixture-1193.yaml"))
		require.NoError(t, err)

		var swagger spec.Swagger
		require.NoError(t, json.Unmarshal(doc, &swagger))

		parameters := swagger.Paths.Paths["/objects"].Parameters
		require.Len(t, parameters, 1)
		assert.EqualT(t, "#/parameters/RequestIdParam", parameters[0].Ref.String())
		assert.MapContainsT(t, swagger.Definitions["Object"].Properties, "name")
		assert.MapContainsT(t, swagger.Definitions["Object"].Properties, "createdAt")
	})

	t.Run("should reject a repeated key", func(t *testing.T) {
		// issue #1464
		_, err := orderedDoc()(filepath.Join(bugs, "1464", "fixture-1464.yaml"))
		require.ErrorContains(t, err, `[22:7] mapping key "label" already defined at [20:7]`)
	})

	t.Run("should number the property kept from a repeated key", func(t *testing.T) {
		doc, err := orderedDoc(yamlutils.WithAllowDuplicateKeys())(filepath.Join(bugs, "1464", "fixture-1464.yaml"))
		require.NoError(t, err)
		assert.StringContainsT(t, string(doc), `"label":{"x-order":1,"type":"string"}`)
	})
}
