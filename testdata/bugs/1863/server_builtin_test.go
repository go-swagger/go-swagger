// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/1863/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/1863/restapi/operations"
)

// raw holds octets that are not valid UTF-8, and a NUL.
var raw = []byte("\xff\x00a")

// TestBuiltinBodies runs a server whose binary bodies and responses use x-go-type with a builtin type: the handlers
// get and return the octets as a string or a []byte, not as a stream.
func TestBuiltinBodies(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewXGoTypeBuiltinAPI(doc)
	api.PostStringHandler = operations.PostStringHandlerFunc(func(params operations.PostStringParams) middleware.Responder {
		var s string = params.Data // a string, not a stream

		return operations.NewPostStringOK().WithPayload(s)
	})
	api.PostBytesHandler = operations.PostBytesHandlerFunc(func(params operations.PostBytesParams) middleware.Responder {
		var b []byte = params.Data // a []byte, not a stream

		return operations.NewPostBytesOK().WithPayload(b)
	})
	api.PostModelHandler = operations.PostModelHandlerFunc(func(params operations.PostModelParams) middleware.Responder {
		var m *models.WithBuiltin = params.Data
		var label string = m.Label
		var count int32 = *m.Count
		_, _ = label, count

		return operations.NewPostModelOK().WithPayload(m)
	})
	handler := api.Serve(nil) // configureAPI would replace the handlers with stubs

	for _, path := range []string{"/string", "/bytes"} {
		t.Run("should echo the octets at "+path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/octet-stream")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			body, _ := io.ReadAll(rec.Body)
			if rec.Code != http.StatusOK || !bytes.Equal(body, raw) {
				t.Fatalf("POST %s: got status %d and %q, want 200 and %q", path, rec.Code, body, raw)
			}
		})
	}

	t.Run("should echo a model with builtin properties", func(t *testing.T) {
		const model = `{"count":3,"label":"x"}`
		req := httptest.NewRequest(http.MethodPost, "/model", bytes.NewReader([]byte(model)))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		body, _ := io.ReadAll(rec.Body)
		if rec.Code != http.StatusOK || string(bytes.TrimSpace(body)) != model {
			t.Fatalf("POST /model: got status %d and %s, want 200 and %s", rec.Code, body, model)
		}
	})
}
