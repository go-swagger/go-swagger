// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/swag/conv"

	"github.com/go-swagger/go-swagger/testdata/bugs/1858/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/1858/restapi/operations"
)

// TestTrailingSlash checks that a server for GET /fruit/banana and POST /fruit/banana/ starts, and routes each
// method to its operation with or without the trailing slash.
func TestTrailingSlash(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewBananaAPI(doc)
	api.GetBananaHandler = operations.GetBananaHandlerFunc(func(operations.GetBananaParams) middleware.Responder {
		return operations.NewGetBananaOK().WithPayload(&models.BananaResponse{Status: "get"})
	})
	api.PostBananaHandler = operations.PostBananaHandlerFunc(func(params operations.PostBananaParams) middleware.Responder {
		return operations.NewPostBananaOK().WithPayload(&models.BananaResponse{Status: fmt.Sprint("post ripe=", conv.Value(params.Ripe))})
	})
	handler := api.Serve(nil) // configureAPI would replace the handlers with stubs; a panic here fails the test

	for _, c := range []struct {
		method, target string
		code           int
		status         string
	}{
		{http.MethodGet, "/fruit/banana", http.StatusOK, "get"},
		{http.MethodGet, "/fruit/banana/", http.StatusOK, "get"},
		{http.MethodPost, "/fruit/banana", http.StatusOK, "post ripe=0"},
		{http.MethodPost, "/fruit/banana/?ripe=3", http.StatusOK, "post ripe=3"},
		{http.MethodPost, "/fruit/banana/?ripe=11", http.StatusUnprocessableEntity, ""},
	} {
		t.Run(fmt.Sprintf("should serve %s %s", c.method, c.target), func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(c.method, c.target, nil))
			if rec.Code != c.code {
				t.Fatalf("got status %d, want %d: %s", rec.Code, c.code, rec.Body.String())
			}
			if c.status == "" {
				return
			}

			var got models.BananaResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("%v: %s", err, rec.Body.String())
			}
			if got.Status != c.status {
				t.Fatalf("got %q, want %q", got.Status, c.status)
			}
		})
	}
}
