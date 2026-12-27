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

	"github.com/go-swagger/go-swagger/testdata/bugs/3671/restapi/operations"
)

// TestArrayEnum checks that the server accepts the arrays listed in the enum of an array parameter, and rejects others.
//
// No handler is implemented: a request that passes validation gets a 501.
func TestArrayEnum(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	api := operations.NewArrayEnumAPI(doc)
	api.Logger = t.Logf
	handler := api.Serve(nil)

	check := func(t *testing.T, req *http.Request, valid bool) {
		t.Helper()

		want := http.StatusUnprocessableEntity
		if valid {
			want = http.StatusNotImplemented
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("got status %d, want %d: %s", rec.Code, want, rec.Body.String())
		}
	}

	for _, c := range []struct {
		target string
		valid  bool
	}{
		{"/pets/cat,dog", true},
		{"/pets/cat", false},
		{"/pets/cat,dog?sort=name,age", true},
		{"/pets/cat,dog?sort=age", true},
		{"/pets/cat,dog?sort=age,name", false},
		{"/pets/cat,dog?multi=a&multi=b", true},
		{"/pets/cat,dog?multi=a", false},
		{"/pets/cat,dog?ids=1,2", true},
		{"/pets/cat,dog?ids=2,1", false},
		{"/pets/cat,dog?days=2020-01-02", true},
		{"/pets/cat,dog?days=2020-01-03", false},
		{"/pets/cat,dog?waits=60s,2s", true}, // 60s and 1m are the same duration
		{"/pets/cat,dog?waits=60s,3s", false},
		{"/pets/cat,dog?nested=3,1|2", true},
		{"/pets/cat,dog?nested=3,1", false},
		{"/pets/cat,dog?nested=3,|", false},
		{"/pets/cat,dog?outer=1|2,3", true},
		{"/pets/cat,dog?outer=3,1|2", false},
	} {
		t.Run(c.target, func(t *testing.T) {
			check(t, httptest.NewRequest(http.MethodGet, c.target, nil), c.valid)
		})
	}

	for value, valid := range map[string]bool{"a,b": true, "b": false} {
		t.Run("header "+value, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/pets/cat,dog", nil)
			req.Header.Set("X-Sort", value)
			check(t, req, valid)
		})
		t.Run("form "+value, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/form", strings.NewReader("sort="+value))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			check(t, req, valid)
		})
	}

	for _, c := range []struct {
		path, body string
		valid      bool
	}{
		{"strings", `["name","age"]`, true},
		{"strings", `["name"]`, false},
		{"strings", `[]`, false},
		{"dates", `["2020-01-02T03:04:05Z"]`, true},
		{"dates", `["2020-01-02T03:04:06Z"]`, false},
		{"nested", `[["c"],["a","b"]]`, true},
		{"nested", `[["c"],["a"]]`, false},
		{"map", `{"x":["a","b"]}`, true},
		{"map", `{"x":["a"]}`, false},
		{"pets", `[{"name":"rex"}]`, true},
		{"pets", `[{"name":"max"}]`, false},
		{"anything", `[1,"x"]`, true},
		{"anything", `[{"a":[2]}]`, true},
		{"anything", `[2,"x"]`, false},
		{"animals", `[{"kind":"Cat","lives":9}]`, true},
		{"animals", `[{"kind":"Cat","lives":8}]`, false},
	} {
		t.Run("body "+c.path+" "+c.body, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/body/"+c.path, strings.NewReader(c.body))
			req.Header.Set("Content-Type", "application/json")
			check(t, req, c.valid)
		})
	}
}
