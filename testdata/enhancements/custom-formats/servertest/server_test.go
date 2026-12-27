// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package servertest runs the generated server.
package servertest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/strfmt"

	"example.com/custom-formats/custom"
	"example.com/custom-formats/models"
	"example.com/custom-formats/restapi"
	"example.com/custom-formats/restapi/operations"
	"example.com/custom-formats/restapi/operations/prices"
)

func newAPI(t *testing.T) *operations.FormatsAPI {
	t.Helper()

	doc, err := loads.Embedded(restapi.SwaggerJSON, restapi.SwaggerJSON)
	if err != nil {
		t.Fatal(err)
	}

	return operations.NewFormatsAPI(doc)
}

func TestServer(t *testing.T) {
	api := newAPI(t)
	api.PricesPostPriceHandler = prices.PostPriceHandlerFunc(func(params prices.PostPriceParams) middleware.Responder {
		return prices.NewPostPriceOK().WithXPrice(*params.Price).WithXPrices(params.List).WithPayload(params.Body)
	})
	api.PutAmountHandler = operations.PutAmountHandlerFunc(func(params operations.PutAmountParams) middleware.Responder {
		return operations.NewPutAmountOK().WithPayload(params.Body)
	})
	server := httptest.NewServer(api.Serve(nil))
	defer server.Close()

	const at = "27 Dec 26 10:00 UTC"
	const item = `{"amount":4.5,"at":"` + at + `","byName":{"a":1.25},"choice":1.5,"count":3,"host":"10.0.0.1",` +
		`"list":[1,2.5],"price":1.5,"sku":"K1","tip":7,"total":3.25,"wait":"3s"}`

	for _, tc := range []struct {
		name, method, path, query, body, header string
		status                                  int
		want                                    string // in the body of the response
	}{
		{name: "default", query: "", status: 200},
		{name: "decimal", query: "price=1.10&total=0.5&list=1,2.5", status: 200},
		{name: "decimal below the minimum", query: "price=0.5", status: 422, want: "price in query"},
		{name: "decimal with a text", query: "price=x", status: 422, want: "price in query"},
		{name: "decimal rejected by the validator", query: "price=1.123", status: 422, want: "price in query"},
		{name: "alias rejected by the validator", query: "total=1.123", status: 422, want: "total in query"},
		{name: "item rejected by the validator", query: "list=1,1.123", status: 422, want: "list.1 in query"},
		{name: "alias of a strfmt format", query: "wait=3s", status: 200},
		{name: "alias of a strfmt format with a bad value", query: "wait=nope", status: 422, want: "wait in query"},
		{name: "alias of a native format", query: "count=12", status: 200},
		{name: "alias of a native format, out of range", query: "count=3000000000", status: 422, want: "count in query"},
		{name: "sku", query: "sku=K1", status: 200},
		{name: "sku rejected by its type", query: "sku=Z1", status: 422, want: "sku in query"},
		{name: "cents", query: "tip=5", status: 200},
		{name: "cents below the minimum", query: "tip=4", status: 422, want: "tip in query"},
		{name: "netip.Addr", query: "host=10.0.0.1", status: 200},
		{name: "netip.Addr with a bad value", query: "host=10.0.0", status: 422, want: "host in query"},
		{name: "replaced date-time", header: at, status: 200},
		{name: "replaced date-time with a strfmt value", header: "2026-12-27T10:00:00Z", status: 422, want: "X-At in header"},

		{name: "item", body: item, status: 200, want: item},
		{name: "price below the minimum", body: `{"price":0.5}`, status: 422, want: "price in body"},
		{name: "price not a multiple", body: `{"price":1.25}`, status: 422, want: "price in body"},
		{name: "total rejected by the validator", body: `{"price":1,"total":1.123}`, status: 422, want: "total in body"},
		{name: "amount rejected by the validator", body: `{"price":1,"amount":1.123}`, status: 422, want: "amount in body"},
		{name: "duplicate decimals", body: `{"price":1,"list":[1,1.0]}`, status: 422, want: "list in body"},
		{name: "choice", body: `{"price":1,"choice":3}`, status: 422, want: "choice in body"},
		{name: "tip above the maximum", body: `{"price":1,"tip":101}`, status: 422, want: "tip in body"},

		{name: "whole body", method: http.MethodPut, path: "/amount", body: "2.5", status: 200, want: "2.5"},
		{name: "whole body below the minimum", method: http.MethodPut, path: "/amount", body: "0.5", status: 422, want: "body in body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			method, path := http.MethodPost, "/prices"
			if tc.method != "" {
				method, path = tc.method, tc.path
			}
			if tc.body == "" {
				tc.body = `{"price":1}`
			}
			query, err := url.ParseQuery(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			request, err := http.NewRequest(method, server.URL+path+"?"+query.Encode(), strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("Content-Type", "application/json")
			if tc.header != "" {
				request.Header.Set("X-At", tc.header)
			}

			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != tc.status || !strings.Contains(string(body), tc.want) {
				t.Errorf("got %d %s", response.StatusCode, body)
			}
			if tc.name == "default" && response.Header.Get("X-Price") != "2.5" {
				t.Errorf("got X-Price %q", response.Header.Get("X-Price"))
			}
		})
	}
}

func TestReplaceValidator(t *testing.T) {
	api := newAPI(t)
	total := new(custom.Decimal)
	if err := total.UnmarshalJSON([]byte("1.123")); err != nil {
		t.Fatal(err)
	}
	item := models.Item{Price: total, Total: *total}
	validate := func() bool { return !strings.Contains(errorText(item.Validate(api.Formats())), "total in body") }

	if validate() {
		t.Error("custom.IsDecimal should reject the value")
	}
	api.RegisterNumberFormat("number", "decimal", new(custom.Decimal), func(string) bool { return true })
	if !validate() {
		t.Error("the new validator should accept the value")
	}
	newAPI(t)
	if !validate() {
		t.Error("another API should keep the new validator")
	}
	if !strfmt.Default.ContainsName("decimal") {
		t.Error("the format should be in strfmt.Default")
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}

	return err.Error()
}
