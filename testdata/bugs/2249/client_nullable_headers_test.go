// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"
)

// TestNullableHeaders reads responses with nullable headers: a missing header is nil, an empty string header is not.
func TestNullableHeaders(t *testing.T) {
	var headers map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	c := New(httptransport.New(u.Host, "/", []string{"http"}), strfmt.Default)

	get := func(t *testing.T, h map[string]string) *GetFooOK {
		t.Helper()
		headers = h
		resp, err := c.GetFoo(NewGetFooParams())
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	t.Run("missing headers are nil", func(t *testing.T) {
		resp := get(t, nil)
		if resp.SNull != nil || resp.SIsNull != nil || resp.INull != nil || resp.BNull != nil || resp.DNull != nil {
			t.Errorf("expected nil headers, got %+v", resp)
		}
		if resp.SDefNull == nil || *resp.SDefNull != "abc" {
			t.Errorf("expected the default for sDefNull, got %v", resp.SDefNull)
		}
	})

	t.Run("empty string headers are set", func(t *testing.T) {
		resp := get(t, map[string]string{"SNull": "", "SIsNull": "", "SPlain": "", "SNotNull": "", "SDefNull": ""})
		if resp.SNull == nil || *resp.SNull != "" {
			t.Errorf("expected an empty sNull, got %v", resp.SNull)
		}
		if resp.SIsNull == nil || *resp.SIsNull != "" {
			t.Errorf("expected an empty sIsNull, got %v", resp.SIsNull)
		}
		if resp.SDefNull == nil || *resp.SDefNull != "" {
			t.Errorf("expected an empty sDefNull, got %v", resp.SDefNull)
		}
		if resp.SPlain != "" || resp.SNotNull != "" {
			t.Errorf("expected empty values, got %q and %q", resp.SPlain, resp.SNotNull)
		}
	})

	t.Run("values are set", func(t *testing.T) {
		now := strfmt.DateTime(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC))
		resp := get(t, map[string]string{"SNull": "x", "INull": "0", "BNull": "false", "DNull": now.String()})
		if resp.SNull == nil || *resp.SNull != "x" {
			t.Errorf("expected sNull x, got %v", resp.SNull)
		}
		if resp.INull == nil || *resp.INull != 0 {
			t.Errorf("expected iNull 0, got %v", resp.INull)
		}
		if resp.BNull == nil || *resp.BNull {
			t.Errorf("expected bNull false, got %v", resp.BNull)
		}
		if resp.DNull == nil || resp.DNull.String() != now.String() {
			t.Errorf("expected dNull %v, got %v", now, resp.DNull)
		}
	})
}
