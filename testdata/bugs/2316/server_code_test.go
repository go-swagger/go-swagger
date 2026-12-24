// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"
)

type coder interface{ Code() int }

// observe wraps a handler and records the status code of its responses, without writing them.
func observe[P any](handle func(P) middleware.Responder, codes *[]int) func(P) middleware.Responder {
	return func(params P) middleware.Responder {
		resp := handle(params)
		if c, ok := resp.(coder); ok {
			*codes = append(*codes, c.Code())
		}

		return resp
	}
}

// TestCode checks that Code returns the status that WriteResponse writes, for fixed and default responses.
func TestCode(t *testing.T) {
	responses := []middleware.Responder{
		NewGetPetOK(),
		NewGetPetNotFound(),
		NewGetPetDefault(503).WithCodeHeader("busy"),
		NewGetPetDefault(0), // a default response without a valid code writes 500
	}
	want := []int{200, 404, 503, 500}

	var codes []int
	for i, resp := range responses {
		handler := GetPetHandlerFunc(observe(func(GetPetParams) middleware.Responder { return resp }, &codes))
		got := handler.Handle(GetPetParams{})

		rec := httptest.NewRecorder()
		got.WriteResponse(rec, runtime.JSONProducer())
		if rec.Code != want[i] || codes[i] != want[i] {
			t.Fatalf("response %d: Code() = %d, WriteResponse wrote %d, want %d", i, codes[i], rec.Code, want[i])
		}
	}

	rec := httptest.NewRecorder()
	responses[2].WriteResponse(rec, runtime.JSONProducer())
	if got := rec.Header().Get("code"); got != "busy" {
		t.Fatalf("expected the renamed header to be sent, got %q", got)
	}
}
