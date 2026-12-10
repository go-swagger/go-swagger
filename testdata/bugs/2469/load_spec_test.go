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

	"github.com/go-swagger/go-swagger/testdata/bugs/2469/restapi/operations"
)

// specPath is replaced by the path of testdata/bugs/2469/valid/swagger.yaml when the test program is copied.
const specPath = "SPEC_PATH"

// TestLoadFlatSpec runs a server generated with --exclude-spec on a spec split in several files, loaded at run time:
// it must route the operation held in paths/test.yaml, and serve a spec with local $ref's only.
func TestLoadFlatSpec(t *testing.T) {
	doc, err := LoadFlatSpec(specPath)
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

	t.Run("should report the spec file it cannot load", func(t *testing.T) {
		_, err := LoadFlatSpec("no-such-spec.yaml")
		if err == nil || !strings.Contains(err.Error(), "no-such-spec.yaml") {
			t.Fatalf("got error %v, want one naming no-such-spec.yaml", err)
		}
	})
}
