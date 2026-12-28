// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestNamedRefAliases(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{`{"name":"Ada","tags":["a","b"]}`, ""},
		{`{"name":"Ada","tags":["a","b"],"optionalName":"Eve","chained":"Bob","labels":{"key":"ok"}}`, ""},
		{`{"tags":["a","b"]}`, "name in body is required"},
		{`{"name":"Al","tags":["a","b"]}`, "name in body should be at least 3 chars long"},
		{`{"name":"Ada","tags":["a","b"],"optionalName":"Al"}`, "optionalName in body should be at least 3 chars long"},
		{`{"name":"Ada","tags":["a","b"],"chained":"Al"}`, "chained in body should be at least 3 chars long"},
		{`{"name":"Ada"}`, "tags in body is required"},
		{`{"name":"Ada","tags":["a"]}`, "tags in body should have at least 2 items"},
		{`{"name":"Ada","tags":["a","c"]}`, "tags.1 in body should be one of [a b]"},
		{`{"name":"Ada","tags":["a","b"],"labels":{}}`, "labels in body should have at least 1 properties"},
		{`{"name":"Ada","tags":["a","b"],"labels":{"key":"x"}}`, "labels.key in body should be at least 2 chars long"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			validate := func(model runtime.Validatable) error {
				t.Helper()
				require.NoError(t, json.Unmarshal([]byte(tc.input), model))

				return model.Validate(strfmt.Default)
			}

			late := validate(&LateConfig{})
			early := validate(&Config{})
			assert.Equal(t, late, early)
			if tc.want == "" {
				assert.NoError(t, early)
			} else {
				assert.ErrorContains(t, early, tc.want)
			}
		})
	}
}
