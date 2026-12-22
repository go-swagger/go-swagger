// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

// TestNullableHeaders writes responses with nullable headers: a nil header is not sent, an empty one is.
func TestNullableHeaders(t *testing.T) {
	write := func(resp *GetFooOK) map[string][]string {
		rec := httptest.NewRecorder()
		resp.WriteResponse(rec, runtime.JSONProducer())
		return rec.Header()
	}

	t.Run("nil headers are not sent", func(t *testing.T) {
		h := write(&GetFooOK{})
		for _, name := range []string{"Snull", "Sisnull", "Inull", "Bnull", "Dnull", "Sdefnull", "Splain", "Snotnull"} {
			if v, ok := h[name]; ok {
				t.Errorf("expected no %s header, got %q", name, v)
			}
		}
	})

	t.Run("empty nullable headers are sent", func(t *testing.T) {
		empty := ""
		h := write(NewGetFooOK().WithSNull(&empty).WithSIsNull(&empty).WithSPlain("").WithSNotNull(""))
		for _, name := range []string{"Snull", "Sisnull"} {
			if v, ok := h[name]; !ok || len(v) != 1 || v[0] != "" {
				t.Errorf("expected an empty %s header, got %q (present: %t)", name, v, ok)
			}
		}
		for _, name := range []string{"Splain", "Snotnull"} {
			if v, ok := h[name]; ok {
				t.Errorf("expected no %s header, got %q", name, v)
			}
		}
		if v := h["Sdefnull"]; len(v) != 1 || v[0] != "abc" {
			t.Errorf("expected the default for sDefNull, got %q", v)
		}
	})

	t.Run("zero values of nullable headers are sent", func(t *testing.T) {
		var (
			i int64
			b bool
			d strfmt.DateTime
		)
		h := write(&GetFooOK{INull: &i, BNull: &b, DNull: &d})
		if v := h["Inull"]; len(v) != 1 || v[0] != "0" {
			t.Errorf("expected iNull 0, got %q", v)
		}
		if v := h["Bnull"]; len(v) != 1 || v[0] != "false" {
			t.Errorf("expected bNull false, got %q", v)
		}
		if v := h["Dnull"]; len(v) != 1 || v[0] != strfmt.DateTime(time.Time{}).String() {
			t.Errorf("expected dNull zero time, got %q", v)
		}
	})
}
