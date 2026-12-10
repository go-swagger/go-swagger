// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"net/url"
	"testing"
	"time"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// recorder captures the query and form values a client writes. The embedded interface is nil:
// any method not overridden here panics if called.
type recorder struct {
	runtime.ClientRequest

	query url.Values
	form  url.Values
}

func newRecorder() *recorder { return &recorder{query: url.Values{}, form: url.Values{}} }

func (r *recorder) SetTimeout(time.Duration) error { return nil }

func (r *recorder) SetQueryParam(name string, values ...string) error {
	r.query[name] = values

	return nil
}

func (r *recorder) SetFormParam(name string, values ...string) error {
	r.form[name] = values

	return nil
}

func ptr(s string) *string { return &s }

func TestWriteEmptyQueryValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params *GetQueryParams
		want   string
	}{
		{
			name:   "nil pointers are left out",
			params: NewGetQueryParams().WithAllowEmptyDefault(nil),
			want:   "allowEmptyRequired=",
		},
		{
			name:   "an empty value is sent with allowEmptyValue",
			params: NewGetQueryParams().WithAllowEmpty(ptr("")).WithAllowEmptyDefault(nil),
			want:   "allowEmpty=&allowEmptyRequired=",
		},
		{
			name:   "an empty value is left out without allowEmptyValue",
			params: NewGetQueryParams().WithPlain(ptr("")).WithAllowEmptyDefault(nil),
			want:   "allowEmptyRequired=",
		},
		{
			name:   "values are sent",
			params: NewGetQueryParams().WithAllowEmpty(ptr("x")).WithAllowEmptyRequired("r").WithPlain(ptr("p")).WithAllowEmptyDefault(nil),
			want:   "allowEmpty=x&allowEmptyRequired=r&plain=p",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRecorder()
			if err := tc.params.WriteToRequest(r, strfmt.Default); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := r.query.Encode(); got != tc.want {
				t.Errorf("got query %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteEmptyFormValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		params *PostFormParams
		want   string
	}{
		{name: "nil pointers are left out", params: NewPostFormParams(), want: ""},
		{name: "an empty value is sent with allowEmptyValue", params: NewPostFormParams().WithAllowEmpty(ptr("")), want: "allowEmpty="},
		{name: "an empty value is left out without allowEmptyValue", params: NewPostFormParams().WithPlain(ptr("")), want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRecorder()
			if err := tc.params.WriteToRequest(r, strfmt.Default); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := r.form.Encode(); got != tc.want {
				t.Errorf("got form %q, want %q", got, tc.want)
			}
		})
	}
}
