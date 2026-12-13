// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/loads"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

func TestAutoConfiguredContextFunc(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	handler := configureAPI(operations.NewTestCaseAPI(doc))

	for path, want := range map[string]string{
		"/key":             "\"key:good\"\n",
		"/query-key?key=k": "\"query:k\"\n",
	} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("X-API-Key", "good")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusOK || w.Body.String() != want {
			t.Errorf("%s: got %d %q, want %q", path, w.Code, w.Body.String(), want)
		}
	}
}
