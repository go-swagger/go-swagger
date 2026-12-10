// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/loads"

	"github.com/go-swagger/go-swagger/testdata/bugs/2469/restapi/operations"
)

// mySpec replaces the served spec, as in the commented example of setupGlobalMiddleware.
var mySpec = []byte(`{"swagger":"2.0","info":{"title":"my spec","version":"1"},"paths":{}}`)

// TestCustomServedSpec runs a server with the example of setupGlobalMiddleware uncommented: it serves mySpec at
// /swagger.json and still routes on the embedded spec.
func TestCustomServedSpec(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	handler := configureAPI(operations.NewTestCaseAPI(doc))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/swagger.json", nil))
	body, err := io.ReadAll(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || string(body) != string(mySpec) {
		t.Fatalf("GET /swagger.json: got status %d and %s, want mySpec", rec.Code, body)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test/1", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("GET /test/1: got status %d, want %d", rec.Code, http.StatusNotImplemented)
	}
}
