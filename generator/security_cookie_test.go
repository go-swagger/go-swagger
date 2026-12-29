// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestGatherSecuritySchemes_GoCookie(t *testing.T) {
	gather := func(scheme *spec.SecurityScheme, cookie any) (GenSecuritySchemes, error) {
		scheme.AddExtension("x-go-cookie", cookie)

		return gatherSecuritySchemes(map[string]spec.SecurityScheme{"session": *scheme}, nil, "app", "any", "o", false)
	}

	t.Run("should read the API key from the cookie", func(t *testing.T) {
		for _, header := range []string{"Cookie", "cookie"} {
			scheme := spec.APIKeyAuth(header, "header")
			schemes, err := gather(scheme, "sid")
			require.NoError(t, err)
			require.Len(t, schemes, 1)
			assert.TrueT(t, schemes[0].IsAPIKeyAuth)
			assert.EqualT(t, "sid", schemes[0].Name)
			assert.EqualT(t, "cookie", schemes[0].In)
			assert.EqualT(t, "cookie", schemes[0].Source)
			assert.EqualT(t, "header", scheme.In, "the spec does not change")
		}
	})

	for name, scheme := range map[string]*spec.SecurityScheme{
		"another header": spec.APIKeyAuth("X-Session", "header"),
		"query":          spec.APIKeyAuth("Cookie", "query"),
		"basic":          spec.BasicAuth(),
		"oauth2":         spec.OAuth2AccessToken("https://example.com/authorize", "https://example.com/token"),
	} {
		t.Run("should reject x-go-cookie on "+name, func(t *testing.T) {
			_, err := gather(scheme, "sid")
			require.ErrorContains(t, err, `security scheme "session": "x-go-cookie" requires`)
		})
	}

	for name, cookie := range map[string]any{
		"a boolean": true, "an empty name": "", "a space": "s id", "a separator": "sid;", "a line break": "sid\n",
	} {
		t.Run("should reject "+name, func(t *testing.T) {
			_, err := gather(spec.APIKeyAuth("Cookie", "header"), cookie)
			require.ErrorContains(t, err, `security scheme "session": "x-go-cookie"`)
		})
	}
}
