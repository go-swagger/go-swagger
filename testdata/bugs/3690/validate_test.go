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

func TestValidateAliases(t *testing.T) {
	const (
		valid   = `{"name":"abc","tags":["a","b"],"any":1}`
		invalid = `{"name":"a","tags":["a"],"any":1,"optional":"b","labels":{"a":"1","b":"2"},"list":["c"],"byName":{"k":["a"]}}`
	)
	invalidPaths := []string{"name", "tags", "optional", "labels", "list.0", "byName.k"}

	for _, tc := range []struct {
		name  string
		model runtime.Validatable
		input string
		want  []string // parts of the errors
	}{
		{"alias sorted first, valid", new(Config), valid, nil},
		{"alias sorted first, invalid", new(Config), invalid, invalidPaths},
		{"alias sorted first, required", new(Config), `{}`, []string{"name", "tags", "any"}},
		{"alias sorted last, valid", new(Late), valid, nil},
		{"alias sorted last, invalid", new(Late), invalid, invalidPaths},
		{"alias sorted last, required", new(Late), `{}`, []string{"name", "tags", "any"}},
		{"additional arrays, valid", new(MoreTags), `{"k":["a","b"]}`, nil},
		{"additional arrays, invalid", new(MoreTags), `{"k":["a"]}`, []string{"k"}},
		{"additional aliased arrays, invalid", new(MoreTagsAlias), `{"k":["a"]}`, []string{"k"}},
		{"additional maps, valid", new(MoreLabels), `{"k":{"a":"1"}}`, nil},
		{"additional maps, invalid", new(MoreLabels), `{"k":{"a":"1","b":"2"}}`, []string{"at most 1 properties"}},
		{"additional aliased maps, invalid", new(MoreLabelsAlias), `{"k":{"a":"1","b":"2"}}`, []string{"at most 1 properties"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, json.Unmarshal([]byte(tc.input), tc.model))
			err := tc.model.Validate(strfmt.Default)
			if len(tc.want) == 0 {
				require.NoError(t, err)

				return
			}
			require.Error(t, err)
			for _, path := range tc.want {
				assert.ErrorContains(t, err, path)
			}
		})
	}
}
