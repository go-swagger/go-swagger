// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestGatherSecuritySchemes_SortedScopes(t *testing.T) {
	scheme := spec.OAuth2AccessToken("https://example.com/authorize", "https://example.com/token")
	for _, scope := range []string{"e", "b", "d", "a", "c"} {
		scheme.AddScope(scope, "scope "+scope)
	}

	for range 20 { // scopes come from a map
		schemes, err := gatherSecuritySchemes(map[string]spec.SecurityScheme{"oauth": *scheme}, nil, "app", "any", "o", false)
		require.NoError(t, err)
		require.Len(t, schemes, 1)
		assert.Equal(t, []GenSecurityScope{
			{Name: "a", Description: "scope a"},
			{Name: "b", Description: "scope b"},
			{Name: "c", Description: "scope c"},
			{Name: "d", Description: "scope d"},
			{Name: "e", Description: "scope e"},
		}, schemes[0].ScopesDesc)
	}
}
