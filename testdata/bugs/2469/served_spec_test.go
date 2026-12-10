// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/go-openapi/loads"

	"github.com/go-swagger/go-swagger/testdata/bugs/2469/restapi/operations"
)

// TestServedSpec runs the server generated for a spec split in several files: it must route the operation held in
// paths/test.yaml, and serve a spec with local $ref's only.
func TestServedSpec(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	handler := configureAPI(operations.NewTestCaseAPI(doc))

	t.Run("should route the operation from paths/test.yaml", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test/1", nil))

		// no handler is implemented: a known route answers 501, an unknown one 404
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("GET /test/1: got status %d, want %d", rec.Code, http.StatusNotImplemented)
		}
	})

	t.Run("should serve the flattened spec", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger.json", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /swagger.json: got status %d", rec.Code)
		}

		body, err := io.ReadAll(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		if !json.Valid(body) {
			t.Fatalf("GET /swagger.json: invalid JSON")
		}

		refs := regexp.MustCompile(`"\$ref":\s*"([^"]*)"`).FindAllSubmatch(body, -1)
		if len(refs) == 0 {
			t.Fatalf("the served spec should hold $ref's to its definitions")
		}
		for _, ref := range refs {
			if !strings.HasPrefix(string(ref[1]), "#/") {
				t.Errorf("the served spec should hold local $ref's only, got %q", ref[1])
			}
		}
	})
}
