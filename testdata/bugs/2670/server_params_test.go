// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/strfmt"
)

func newRoute() *middleware.MatchedRoute {
	route := &middleware.MatchedRoute{}
	route.Formats = strfmt.Default

	return route
}

// show renders a bound *string as <nil> or a quoted value.
func show(p *string) string {
	if p == nil {
		return "<nil>"
	}

	return `"` + *p + `"`
}

func TestBindEmptyQueryValues(t *testing.T) {
	for _, tc := range []struct {
		query                                string
		allowEmpty, allowEmptyDefault, plain string
		allowEmptyRequired                   string
		allowEmptyNumberNil                  bool
		wantErr                              bool
	}{
		// allowEmptyValue: an empty value binds "", a missing parameter stays nil (or its default)
		{query: "allowEmptyRequired=r", allowEmpty: "<nil>", allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		{query: "allowEmptyRequired=r&allowEmpty=", allowEmpty: `""`, allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		{query: "allowEmptyRequired=r&allowEmpty=x", allowEmpty: `"x"`, allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		{query: "allowEmptyRequired=r&allowEmptyDefault=", allowEmpty: "<nil>", allowEmptyDefault: `""`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		{query: "allowEmptyRequired=", allowEmpty: "<nil>", allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "", allowEmptyNumberNil: true},
		// an empty number has no value to bind
		{query: "allowEmptyRequired=r&allowEmptyNumber=", allowEmpty: "<nil>", allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		// without allowEmptyValue, an empty value still counts as missing
		{query: "allowEmptyRequired=r&plain=", allowEmpty: "<nil>", allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		{query: "allowEmptyRequired=r&plainMinLength=", allowEmpty: "<nil>", allowEmptyDefault: `"preset"`, plain: "<nil>", allowEmptyRequired: "r", allowEmptyNumberNil: true},
		// a required parameter must be sent, even with allowEmptyValue
		{query: "", wantErr: true},
	} {
		t.Run("?"+tc.query, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/query?"+tc.query, nil)
			params := NewGetQueryParams()
			err := params.BindRequest(r, newRoute())
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected a binding error")
				}

				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := show(params.AllowEmpty); got != tc.allowEmpty {
				t.Errorf("allowEmpty: got %s, want %s", got, tc.allowEmpty)
			}
			if got := show(params.AllowEmptyDefault); got != tc.allowEmptyDefault {
				t.Errorf("allowEmptyDefault: got %s, want %s", got, tc.allowEmptyDefault)
			}
			if got := show(params.Plain); got != tc.plain {
				t.Errorf("plain: got %s, want %s", got, tc.plain)
			}
			if params.AllowEmptyRequired != tc.allowEmptyRequired {
				t.Errorf("allowEmptyRequired: got %q, want %q", params.AllowEmptyRequired, tc.allowEmptyRequired)
			}
			if (params.AllowEmptyNumber == nil) != tc.allowEmptyNumberNil {
				t.Errorf("allowEmptyNumber: got %v, want nil=%t", params.AllowEmptyNumber, tc.allowEmptyNumberNil)
			}
		})
	}
}

func TestBindEmptyFormValues(t *testing.T) {
	for _, tc := range []struct {
		form              url.Values
		allowEmpty, plain string
	}{
		{form: url.Values{}, allowEmpty: "<nil>", plain: "<nil>"},
		{form: url.Values{"allowEmpty": {""}}, allowEmpty: `""`, plain: "<nil>"},
		{form: url.Values{"allowEmpty": {"x"}}, allowEmpty: `"x"`, plain: "<nil>"},
		{form: url.Values{"plain": {""}}, allowEmpty: "<nil>", plain: "<nil>"},
	} {
		t.Run(tc.form.Encode(), func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/form", strings.NewReader(tc.form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			params := NewPostFormParams()
			if err := params.BindRequest(r, newRoute()); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := show(params.AllowEmpty); got != tc.allowEmpty {
				t.Errorf("allowEmpty: got %s, want %s", got, tc.allowEmpty)
			}
			if got := show(params.Plain); got != tc.plain {
				t.Errorf("plain: got %s, want %s", got, tc.plain)
			}
		})
	}
}
