// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestServeHandler(t *testing.T) {
	const host = "localhost:8080"
	specJSON := []byte(`{"swagger":"2.0","info":{"title":"t","version":"1"},"paths":{}}`)

	for _, tc := range []struct {
		name     string
		cmd      ServeCmd
		visit    string
		notFound string
	}{
		{
			name:  "redoc at the default path",
			cmd:   ServeCmd{Flavor: "redoc", Path: "docs"},
			visit: "http://localhost:8080/docs",
		},
		{
			name:     "redoc at another path",
			cmd:      ServeCmd{Flavor: "redoc", Path: "api-docs"},
			visit:    "http://localhost:8080/api-docs",
			notFound: "/docs",
		},
		{
			name:     "swagger UI at another path, under a base path",
			cmd:      ServeCmd{Flavor: "swagger", Path: "api-docs", BasePath: "/v1"},
			visit:    "http://localhost:8080/v1/api-docs",
			notFound: "/v1/docs",
		},
		{
			name:     "no UI",
			cmd:      ServeCmd{Flavor: "redoc", Path: "docs", NoUI: true},
			visit:    "http://localhost:8080/swagger.json",
			notFound: "/docs",
		},
		{
			name:  "no UI, under a base path",
			cmd:   ServeCmd{Flavor: "redoc", Path: "docs", NoUI: true, BasePath: "/v1"},
			visit: "http://localhost:8080/v1/swagger.json",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler, visit := tc.cmd.handler(specJSON, host)
			require.Equal(t, tc.visit, visit)

			// the URL to visit is served
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, visit, nil))
			assert.Equal(t, http.StatusOK, rec.Code)

			if tc.notFound == "" {
				return
			}

			rec = httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.notFound, nil))
			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
	}
}
