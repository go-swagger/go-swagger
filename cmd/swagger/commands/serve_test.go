// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"bytes"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
			handler, visit := tc.cmd.handler([]servedSpec{{source: "spec.json", doc: specJSON}}, host)
			require.Equal(t, []string{tc.visit}, visit)

			// the URL to visit is served
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, visit[0], nil))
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

func TestServeTitle(t *testing.T) {
	for _, tc := range []struct {
		name     string
		spec     string
		expected string
	}{
		{
			name:     "title of the spec",
			spec:     `{"swagger":"2.0","info":{"title":"Pet store","version":"1"},"paths":{}}`,
			expected: "<title>Pet store</title>",
		},
		{
			name:     "title with HTML",
			spec:     `{"swagger":"2.0","info":{"title":"</title><script>alert(1)</script>","version":"1"},"paths":{}}`,
			expected: "<title>&lt;/title&gt;&lt;script&gt;alert(1)&lt;/script&gt;</title>",
		},
		{
			name:     "blank title",
			spec:     `{"swagger":"2.0","info":{"title":" ","version":"1"},"paths":{}}`,
			expected: "<title>API Documentation</title>",
		},
		{
			name:     "no info",
			spec:     `{"swagger":"2.0","paths":{}}`,
			expected: "<title>API Documentation</title>",
		},
	} {
		for _, flavor := range []string{"redoc", "swagger"} {
			t.Run(tc.name+", "+flavor, func(t *testing.T) {
				cmd := ServeCmd{Flavor: flavor, Path: "docs"}
				handler, visit := cmd.handler([]servedSpec{{source: "spec.json", doc: []byte(tc.spec)}}, "localhost:8080")

				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, visit[0], nil))
				assert.Contains(t, rec.Body.String(), tc.expected)
			})
		}
	}
}

func TestServeOpenBrowser(t *testing.T) {
	const visit = "http://localhost:8080/docs"
	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(previous) })

	var opened string
	cmd := ServeCmd{browse: func(u string) error {
		opened = u

		return nil
	}}
	cmd.openBrowser(visit)
	assert.Equal(t, visit, opened)
	assert.Empty(t, buf.String())

	cmd.browse = func(string) error { return errors.New("no screen found") }
	cmd.openBrowser(visit)
	assert.Contains(t, buf.String(), "warning: cannot open a browser, use --no-open to skip this: no screen found")
}

func TestServeDeprecatedDocURL(t *testing.T) {
	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(previous) })

	cmd := ServeCmd{DocURL: "http://petstore.swagger.io/"}
	require.Error(t, cmd.Execute([]string{filepath.Join(t.TempDir(), "missing.yaml")}))
	assert.Contains(t, buf.String(), "warning: deprecated option --doc-url is ignored")
}

func TestServeLoadSpec(t *testing.T) {
	dir := t.TempDir()
	const main = `swagger: "2.0"
info: {title: t, version: "1"}
paths:
  /pets:
    get:
      responses:
        200:
          description: ok
          schema:
            $ref: "#/definitions/Pets"
definitions:
  Pets:
    type: array
    items:
      $ref: "other.yaml#/definitions/Pet"
`
	const other = `definitions:
  Pet:
    type: object
    properties:
      name: {type: string}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.yaml"), []byte(main), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "other.yaml"), []byte(other), 0o600))

	t.Run("serves the spec as written", func(t *testing.T) {
		b, err := (&ServeCmd{}).loadSpec(filepath.Join(dir, "main.yaml"), nil, nil)
		require.NoError(t, err)
		assert.Contains(t, string(b), `"$ref": "other.yaml#/definitions/Pet"`)
	})

	t.Run("with --flatten, imports remote $ref's and keeps local ones", func(t *testing.T) {
		b, err := (&ServeCmd{Flatten: true}).loadSpec(filepath.Join(dir, "main.yaml"), nil, nil)
		require.NoError(t, err)

		spec := string(b)
		assert.NotContains(t, spec, "other.yaml")
		assert.Contains(t, spec, `"$ref": "#/definitions/pet"`) // named as swagger flatten names it
		assert.Contains(t, spec, `"$ref": "#/definitions/Pets"`)
	})
}
