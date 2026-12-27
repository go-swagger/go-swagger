// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package clienttest runs the generated client. It does not import the server, which registers the formats too.
package clienttest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"

	"example.com/custom-formats/client"
	"example.com/custom-formats/client/prices"
	"example.com/custom-formats/custom"
	"example.com/custom-formats/models"
)

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query(); got.Get("price") != "1.5" || got.Get("total") != "2.25" || got.Get("list") != "1.5,2.25" {
			t.Errorf("got query %v", got)
		}
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Price", "2.25")
		w.Header().Set("X-Prices", "1.5,2.25")
		_, _ = w.Write(body)
	}))
	defer server.Close()
	address, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	price, total := decimal(t, "1.5"), decimal(t, "2.25")
	for name, registry := range map[string]strfmt.Registry{
		"strfmt.Default": strfmt.Default,
		"nil":            nil,
		"own registry":   strfmt.NewFormats(),
	} {
		t.Run(name, func(t *testing.T) {
			api := client.New(httptransport.New(address.Host, "/", []string{"http"}), registry)
			response, err := api.Prices.PostPrice(prices.NewPostPriceParams().WithPrice(&price).WithTotal(&total).
				WithList([]custom.Decimal{price, total}).WithBody(&models.Item{Price: &price}))
			if err != nil {
				t.Fatal(err)
			}
			if response.XPrice.Cmp(total) != 0 || len(response.XPrices) != 2 || response.Payload.Price.Cmp(price) != 0 {
				t.Errorf("got %v", response)
			}
		})
	}
}

// TestRegistration checks that each constructor registers the formats, with their validators.
func TestRegistration(t *testing.T) {
	transport := httptransport.New("localhost", "/", []string{"http"})

	for name, build := range map[string]func(strfmt.Registry){
		"client.New":                   func(r strfmt.Registry) { client.New(transport, r) },
		"client.NewHTTPClient":         func(r strfmt.Registry) { client.NewHTTPClient(r) },
		"client.NewHTTPClientWithAuth": func(r strfmt.Registry) { client.NewHTTPClientWithAuth(r, nil, client.Authentication{}) },
		"prices.New":                   func(r strfmt.Registry) { prices.New(transport, r) },
	} {
		t.Run(name, func(t *testing.T) {
			registry := withoutFormats(strfmt.NewFormats()) // a copy of strfmt.Default
			build(registry)
			checkFormats(t, registry)
		})
	}

	for name, build := range map[string]func(){
		"prices.NewClientWithBasicAuth":   func() { prices.NewClientWithBasicAuth("localhost", "/", "http", "user", "password") },
		"prices.NewClientWithBearerToken": func() { prices.NewClientWithBearerToken("localhost", "/", "http", "token") },
	} {
		t.Run(name, func(t *testing.T) {
			withoutFormats(strfmt.Default)
			build()
			checkFormats(t, strfmt.Default)
		})
	}
}

// withoutFormats removes the formats that another client has registered.
func withoutFormats(registry strfmt.Registry) strfmt.Registry {
	for _, format := range []string{"decimal", "sku", "cents", "ip-addr"} {
		registry.DelByName(format)
	}

	return registry
}

func checkFormats(t *testing.T, registry strfmt.Registry) {
	t.Helper()

	for format, values := range map[string][2]string{ // a valid value, then a value that the format rejects
		"decimal": {"1.12", "1.123"}, // rejected by the validator
		"sku":     {"K1", ""},
		"cents":   {"5", ""},
		"ip-addr": {"::1", ""},
	} {
		if !registry.Validates(format, values[0]) {
			t.Errorf("%s should accept %q", format, values[0])
		}
		if values[1] != "" && registry.Validates(format, values[1]) {
			t.Errorf("%s should reject %q", format, values[1])
		}
	}

	price := decimal(t, "1.123")
	item := models.Item{Price: &price}
	if err := item.Validate(registry); err == nil {
		t.Error("the model should use the validator of the format")
	}
}

// TestReplaceValidator replaces a validator before, then after the client is built.
func TestReplaceValidator(t *testing.T) {
	anyValue := func(string) bool { return true }
	transport := httptransport.New("localhost", "/", []string{"http"})

	for name, before := range map[string]bool{"before": true, "after": false} {
		t.Run(name, func(t *testing.T) {
			registry := withoutFormats(strfmt.NewFormats())
			replace := func() {
				if err := registry.(strfmt.ExtendedRegistry).AddNumber("number", "decimal", new(custom.Decimal), anyValue); err != nil {
					t.Fatal(err)
				}
			}
			if before {
				replace()
			}
			client.New(transport, registry)
			if !before {
				replace()
				client.New(transport, registry)
			}
			if !registry.Validates("decimal", "1.123") {
				t.Error("the client should keep the validator of the user")
			}
		})
	}
}

func decimal(t *testing.T, text string) (value custom.Decimal) {
	t.Helper()
	if err := value.UnmarshalJSON([]byte(text)); err != nil {
		t.Fatal(err)
	}

	return value
}
