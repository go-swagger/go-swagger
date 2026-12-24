// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"encoding/json"
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestWantsMap(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		schema    string
		wantsAll  bool
		wantsNone bool
	}{
		{name: "object", schema: `{"type":"object"}`, wantsAll: true},
		{name: "object with additionalProperties: true", schema: `{"type":"object","additionalProperties":true}`, wantsAll: true},
		{name: "object with x-go-map: true", schema: `{"type":"object","x-go-map":true}`, wantsAll: true, wantsNone: true},
		{name: "object with x-go-map: false", schema: `{"type":"object","x-go-map":false}`},
		{name: "object with minProperties", schema: `{"type":"object","minProperties":1}`, wantsAll: true, wantsNone: true},
		{name: "object with maxProperties", schema: `{"type":"object","maxProperties":1}`, wantsAll: true, wantsNone: true},
		{name: "empty schema", schema: `{}`},
		{name: "empty schema with x-go-map: true", schema: `{"x-go-map":true}`, wantsAll: true, wantsNone: true},
		{name: "object with properties", schema: `{"type":"object","properties":{"a":{"type":"string"}}}`},
		{name: "object with additionalProperties: false", schema: `{"type":"object","additionalProperties":false}`},
		{name: "object with an additionalProperties schema", schema: `{"type":"object","additionalProperties":{"type":"string"}}`},
		{name: "allOf", schema: `{"type":"object","allOf":[{"type":"object"}]}`},
		{name: "$ref", schema: `{"$ref":"#/definitions/a"}`},
		{name: "string", schema: `{"type":"string"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var s spec.Schema
			require.NoError(t, json.Unmarshal([]byte(tc.schema), &s))

			assert.EqualT(t, tc.wantsAll, wantsMap(&s, true), "with --with-object-as-map")
			assert.EqualT(t, tc.wantsNone, wantsMap(&s, false), "without --with-object-as-map")

			before := s.AdditionalProperties
			implied := impliedAdditionalProperties(&s, true)
			assert.Equal(t, before, s.AdditionalProperties, "the schema is not changed")
			if tc.wantsAll {
				require.NotNil(t, implied)
				assert.TrueT(t, implied.Allows)
				assert.NotNil(t, implied.Schema)
			} else {
				assert.Equal(t, s.AdditionalProperties, implied)
			}
		})
	}
}
