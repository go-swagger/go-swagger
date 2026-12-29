// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestGatherSecuritySchemes_GoClientCert(t *testing.T) {
	gather := func(scheme *spec.SecurityScheme, value any) (GenSecuritySchemes, error) {
		scheme.AddExtension("x-go-client-cert", value)

		return gatherSecuritySchemes(map[string]spec.SecurityScheme{"partner": *scheme}, nil, "app", "any", "o", false)
	}

	for _, enabled := range []bool{true, false} {
		schemes, err := gather(spec.APIKeyAuth("Client-Cert", "header"), enabled)
		require.NoError(t, err)
		require.Len(t, schemes, 1)
		assert.EqualT(t, enabled, schemes[0].IsClientCert)
		assert.EqualT(t, !enabled, schemes[0].IsAPIKeyAuth)
	}

	for name, scheme := range map[string]*spec.SecurityScheme{
		"another header": spec.APIKeyAuth("X-Client-Cert", "header"),
		"query":          spec.APIKeyAuth("Client-Cert", "query"),
		"basic":          spec.BasicAuth(),
		"oauth2":         spec.OAuth2AccessToken("https://example.com/authorize", "https://example.com/token"),
	} {
		t.Run("should reject x-go-client-cert on "+name, func(t *testing.T) {
			_, err := gather(scheme, true)
			require.ErrorContains(t, err, `security scheme "partner": "x-go-client-cert" requires`)
		})
	}

	t.Run("should reject a string", func(t *testing.T) {
		_, err := gather(spec.APIKeyAuth("Client-Cert", "header"), "true")
		require.ErrorContains(t, err, `security scheme "partner": "x-go-client-cert" must be a boolean`)
	})
}
