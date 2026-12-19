// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/handler-for/restapi/operations"
)

// TestHandlerFor checks that a handler from HandlerFor serves requests without api.Serve: the context builds its
// router on first use, once, even under concurrent first requests.
func TestHandlerFor(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewHandlerForAPI(doc)
	api.GetItemHandler = operations.GetItemHandlerFunc(func(params operations.GetItemParams) middleware.Responder {
		return operations.NewGetItemOK().WithPayload(params.ID)
	})
	api.Init()

	handler, ok := api.HandlerFor(http.MethodGet, "/items/{id}")
	if !ok {
		t.Fatal("expected a handler for GET /items/{id}")
	}

	serve := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))

		return rec
	}

	t.Run("should serve concurrent first requests", func(t *testing.T) {
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				if rec := serve("/v1/items/7"); rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "7" {
					t.Errorf("got status %d: %s", rec.Code, rec.Body.String())
				}
			})
		}
		wg.Wait()
	})

	t.Run("should validate the path parameter", func(t *testing.T) {
		if rec := serve("/v1/items/0"); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("got status %d, want 422: %s", rec.Code, rec.Body.String())
		}
	})
}
