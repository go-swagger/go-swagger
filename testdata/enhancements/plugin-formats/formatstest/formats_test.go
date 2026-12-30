// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package formatstest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"

	"example.com/plugin-formats/restapi"
	"example.com/plugin-formats/restapi/operations"
)

func TestFormats(t *testing.T) {
	doc, err := loads.Embedded(restapi.SwaggerJSON, restapi.SwaggerJSON)
	if err != nil {
		t.Fatal(err)
	}
	api := operations.NewFormatsAPI(doc)
	api.AddItemHandler = operations.AddItemHandlerFunc(func(params operations.AddItemParams) middleware.Responder {
		return operations.NewAddItemCreated().WithPayload(params.Body)
	})
	handler := api.Serve(nil)

	for name, tc := range map[string]struct {
		query, body string
		status      int
	}{
		"valid values":        {"?price=2.25&code=E1", `{"code":"E1","part":"P1","price":1.25,"reason":"E2"}`, http.StatusCreated},
		"valid address":       {"?from=10.0.0.1", `{"host":"10.0.0.2","price":1}`, http.StatusCreated},
		"validator, query":    {"?from=8.8.8.8", `{"price":1}`, http.StatusUnprocessableEntity},
		"validator, body":     {"", `{"host":"8.8.8.8","price":1}`, http.StatusUnprocessableEntity},
		"validator, config":   {"", `{"part":"P0","price":1}`, http.StatusUnprocessableEntity},
		"default":             {"", `{"price":1}`, http.StatusCreated},
		"minimum in body":     {"", `{"price":0.5}`, http.StatusUnprocessableEntity},
		"minimum in query":    {"?price=0.5", `{"price":1}`, http.StatusUnprocessableEntity},
		"invalid code":        {"?code=X", `{"price":1}`, http.StatusUnprocessableEntity},
		"invalid code, alias": {"", `{"price":1,"reason":"X"}`, http.StatusBadRequest},
		"invalid part":        {"", `{"price":1,"part":"X"}`, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/items"+tc.query, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			body, _ := io.ReadAll(rec.Body)
			if rec.Code != tc.status {
				t.Fatalf("want status %d, but got %d: %s", tc.status, rec.Code, body)
			}
			if rec.Code == http.StatusCreated && strings.TrimSpace(string(body)) != tc.body {
				t.Fatalf("want body %s, but got %s", tc.body, body)
			}
		})
	}
}
