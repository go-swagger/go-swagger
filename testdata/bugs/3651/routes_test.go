// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/3651/restapi/operations"
)

// TestRoutes checks that each route has its own handler.
func TestRoutes(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewOperationNamesAPI(doc)
	api.GetItemsHandler = operations.GetItemsHandlerFunc(func(operations.GetItemsParams) middleware.Responder {
		return operations.NewGetItemsOK().WithPayload("a")
	})
	api.GetItems2Handler = operations.GetItems2HandlerFunc(func(operations.GetItems2Params) middleware.Responder {
		return operations.NewGetItems2OK().WithPayload("items")
	})
	api.GetUsersIDHandler = operations.GetUsersIDHandlerFunc(func(operations.GetUsersIDParams) middleware.Responder {
		return operations.NewGetUsersIDOK().WithPayload("fixed")
	})
	api.GetUsersID2Handler = operations.GetUsersID2HandlerFunc(func(params operations.GetUsersID2Params) middleware.Responder {
		return operations.NewGetUsersID2OK().WithPayload("user " + params.ID)
	})
	handler := api.Serve(nil)

	for path, want := range map[string]string{
		"/a":         `"a"`,
		"/items":     `"items"`,
		"/users/id":  `"fixed"`,
		"/users/bob": `"user bob"`,
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != want {
			t.Errorf("GET %s: got %d %s, want %s", path, rec.Code, got, want)
		}
	}
}
