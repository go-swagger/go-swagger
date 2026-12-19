// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/nested-array-enum/restapi/operations"
)

// TestNestedParams checks that the server binds nested array parameters and validates the enum of their innermost
// items at every depth, in every location.
func TestNestedParams(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewNestedParamsAPI(doc)
	var two operations.PostTwoParams
	api.PostTwoHandler = operations.PostTwoHandlerFunc(func(params operations.PostTwoParams) middleware.Responder {
		two = params
		return operations.NewPostTwoNoContent()
	})
	var three operations.GetThreeParams
	api.GetThreeHandler = operations.GetThreeHandlerFunc(func(params operations.GetThreeParams) middleware.Responder {
		three = params
		return operations.NewGetThreeNoContent()
	})
	handler := api.Serve(nil) // configureAPI would replace the handlers with stubs

	postTwo := func(path, query, header, form string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost,
			"/two/"+url.PathEscape(path)+"?q="+url.QueryEscape(query), strings.NewReader("f="+url.QueryEscape(form)))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-H", header)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		return rec
	}

	t.Run("should bind valid nested arrays in every location", func(t *testing.T) {
		rec := postTwo("red,green|green", "red|green,red", "1,2|2", "green|red")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("got status %d: %s", rec.Code, rec.Body.String())
		}

		got := fmt.Sprint(two.P, two.Q, two.XH, two.F)
		const want = "[[red green] [green]] [[red] [green red]] [[1 2] [2]] [[green] [red]]"
		if got != want {
			t.Fatalf("bound %s, want %s", got, want)
		}
	})

	for _, c := range []struct {
		name, path, query, header, form, errPath string
	}{
		{"path", "red,blue|green", "red", "1", "red", "p.0.1 in path"},
		{"query", "red", "red|green,blue", "1", "red", "q.1.1 in query"},
		{"header", "red", "red", "1|2,3", "red", "X-H.1.1 in header"},
		{"formData", "red", "red", "1", "red|blue", "f.1.0 in formData"},
	} {
		t.Run("should reject an enum value nested in "+c.name, func(t *testing.T) {
			rec := postTwo(c.path, c.query, c.header, c.form)
			if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), c.errPath) {
				t.Fatalf("got status %d and %s, want 422 at %s", rec.Code, rec.Body.String(), c.errPath)
			}
		})
	}

	t.Run("should validate three levels of nesting", func(t *testing.T) {
		get := func(query string) *httptest.ResponseRecorder {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/three?q="+url.QueryEscape(query), nil))

			return rec
		}

		rec := get("1 2,2|1")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("got status %d: %s", rec.Code, rec.Body.String())
		}
		if got := fmt.Sprint(three.Q); got != "[[[1 2] [2]] [[1]]]" {
			t.Fatalf("bound %s, want [[[1 2] [2]] [[1]]]", got)
		}

		rec = get("1 2,2|1 3")
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "q.1.0.1 in query") {
			t.Fatalf("got status %d and %s, want 422 at q.1.0.1", rec.Code, rec.Body.String())
		}
	})
}
