// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/go-openapi/runtime/server-middleware/docui"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func minimalSpec(title string) string {
	return fmt.Sprintf("swagger: \"2.0\"\ninfo: {title: %s, version: \"1\"}\npaths: {}\n", title)
}

func servedSpecs(sources ...string) []servedSpec {
	specs := make([]servedSpec, 0, len(sources))
	for _, source := range sources {
		specs = append(specs, servedSpec{source: source, doc: []byte(`{"info":{"title":"API","version":"1"}}`)})
	}

	return specs
}

func TestSpecPaths(t *testing.T) {
	for _, tc := range []struct {
		name     string
		basePath string
		sources  []string
		want     []string
	}{
		{
			name:     "single spec",
			basePath: "/",
			sources:  []string{"pets.yaml"},
			want:     []string{"/swagger.json"},
		},
		{
			name:     "files and URL, under a base path",
			basePath: "/v1",
			sources:  []string{"pets.yaml", filepath.Join("api", "orders.v2.yml"), "https://example.com/api/users.json?raw=true"},
			want:     []string{"/v1/swagger.json", "/v1/specs/orders.v2.json", "/v1/specs/users.json"},
		},
		{
			name:     "same file name",
			basePath: "/",
			sources:  []string{"a/swagger.yaml", "b/swagger.yaml", "c/swagger.yaml", "swagger-2.yaml", "d/swagger.json"},
			want: []string{
				"/swagger.json", "/specs/swagger.json", "/specs/swagger-3.json", "/specs/swagger-2.json", "/specs/swagger-4.json",
			},
		},
		{
			name:     "no file name",
			basePath: "/",
			sources:  []string{"pets.yaml", "https://example.com/", ".yaml"},
			want:     []string{"/swagger.json", "/specs/spec.json", "/specs/spec-2.json"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, specPaths(tc.basePath, servedSpecs(tc.sources...)))
		})
	}
}

func TestSpecURLs(t *testing.T) {
	specs := []servedSpec{
		{source: "a.yaml", doc: []byte(`{"info":{"title":"Pets","version":"1"}}`)},
		{source: "b.yaml", doc: []byte(`{"info":{"title":"Pets","version":"2"}}`)},
		{source: "dir/c.yaml", doc: []byte(`{"info":{"title":"Pets","version":"1"}}`)},
		{source: "my orders.yaml", doc: []byte(`{}`)},
	}

	assert.Equal(t, []docui.NamedSpecURL{
		{Name: "Pets 1 (a.yaml)", URL: "/swagger.json"},
		{Name: "Pets 2", URL: "/specs/b.json"},
		{Name: "Pets 1 (c.yaml)", URL: "/specs/c.json"},
		{Name: "my orders.yaml", URL: "/specs/my%20orders.json"},
	}, specURLs(specs, specPaths("/", specs)))
}

func TestServeSeveralSpecs(t *testing.T) {
	dir := t.TempDir()
	sources := []string{
		writeSpecFile(t, dir, "pets.yaml", minimalSpec("Pets")),
		writeSpecFile(t, dir, "my orders.yaml", minimalSpec("Orders")),
	}
	get := func(t *testing.T, handler http.Handler, pth string) string {
		t.Helper()

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, pth, nil))
		require.Equal(t, http.StatusOK, rec.Code)

		return rec.Body.String()
	}

	for _, flavor := range []string{"redoc", "swagger"} {
		t.Run(flavor, func(t *testing.T) {
			cmd := ServeCmd{Flavor: flavor, Path: "docs", BasePath: "v1"}
			handler, visit, err := cmd.serveHandler(t.Context(), sources, "localhost:8080", nil)
			require.NoError(t, err)
			require.Equal(t, []string{"http://localhost:8080/v1/docs"}, visit)

			page := get(t, handler, visit[0])
			assert.Contains(t, page, "<title>Pets</title>")
			assert.Contains(t, page, "Pets 1")
			assert.Contains(t, page, "Orders 1")
			assert.Contains(t, page, "/v1/specs/my%20orders.json")
			assert.Contains(t, get(t, handler, "/v1/swagger.json"), `"title": "Pets"`)
			assert.Contains(t, get(t, handler, "/v1/specs/my%20orders.json"), `"title": "Orders"`)
		})
	}

	t.Run("no UI", func(t *testing.T) {
		cmd := ServeCmd{Flavor: "redoc", Path: "docs", NoUI: true}
		handler, visit, err := cmd.serveHandler(t.Context(), sources, "localhost:8080", nil)
		require.NoError(t, err)
		require.Equal(t, []string{"http://localhost:8080/swagger.json", "http://localhost:8080/specs/my%20orders.json"}, visit)

		for _, specURL := range visit {
			u, err := url.Parse(specURL)
			require.NoError(t, err)
			assert.Contains(t, get(t, handler, u.EscapedPath()), `"swagger": "2.0"`)
		}
	})

	t.Run("missing spec", func(t *testing.T) {
		missing := filepath.Join(dir, "missing.yaml")
		_, _, err := (&ServeCmd{}).serveHandler(t.Context(), []string{sources[0], missing}, "localhost:8080", nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), missing)
	})
}
