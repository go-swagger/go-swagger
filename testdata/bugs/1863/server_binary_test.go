// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/testdata/bugs/1863/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/1863/restapi/operations"
)

// raw holds octets that are not valid UTF-8, and a NUL.
var raw = []byte("\xff\x00a")

func hexOf(b strfmt.Binary) string { return hex.EncodeToString(b) }

// TestBinaryFormat runs a server with "format": "binary" in every position: the body and the response are streams,
// path, query, header and form values are strfmt.Binary, decoded from their transport encoding.
func TestBinaryFormat(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewBin1863API(doc)
	api.PostStreamHandler = operations.PostStreamHandlerFunc(func(params operations.PostStreamParams) middleware.Responder {
		var stream io.ReadCloser = params.Data

		return operations.NewPostStreamOK().WithPayload(stream)
	})
	api.PostStreamRefHandler = operations.PostStreamRefHandlerFunc(func(params operations.PostStreamRefParams) middleware.Responder {
		var stream io.ReadCloser = params.Data // a $ref to a binary definition is a stream too

		return operations.NewPostStreamRefOK().WithPayload(stream)
	})
	api.PostSimpleHandler = operations.PostSimpleHandlerFunc(func(params operations.PostSimpleParams) middleware.Responder {
		echo := &models.Echo{
			PathBin:  hexOf(params.PathBin),
			QueryBin: hexOf(params.QueryBin),
			FormBin:  hexOf(params.FormBin),
		}
		for _, v := range params.QueryBins {
			echo.QueryBins = append(echo.QueryBins, hexOf(v))
		}
		var header strfmt.Binary
		if params.XBin != nil {
			header = *params.XBin
			echo.Header = hexOf(header)
		}

		return operations.NewPostSimpleOK().WithPayload(echo).WithXBin(header)
	})
	api.PostModelHandler = operations.PostModelHandlerFunc(func(params operations.PostModelParams) middleware.Responder {
		var m *models.WithBinary = params.Data

		return operations.NewPostModelOK().WithPayload(m)
	})
	handler := api.Serve(nil) // configureAPI would replace the handlers with stubs

	for _, path := range []string{"/api/stream", "/api/stream-ref"} {
		t.Run("should stream the body back at "+path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/octet-stream")
			req.Header.Set("Accept", "application/octet-stream")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			body, _ := io.ReadAll(rec.Body)
			if rec.Code != http.StatusOK || !bytes.Equal(body, raw) {
				t.Fatalf("POST %s: got status %d and %q, want 200 and %q", path, rec.Code, body, raw)
			}
		})
	}

	t.Run("should decode binary path, query, header and form values", func(t *testing.T) {
		const target = "/api/simple/%FF%00a%2Fb+c?queryBin=%FF%00%2B+x&queryBins=%FF,b"
		req := httptest.NewRequest(http.MethodPost, target, strings.NewReader("formBin=%FF%00%26"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-Bin", "a b+é")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("POST %s: got status %d: %s", target, rec.Code, rec.Body.String())
		}
		var echo models.Echo
		if err := json.Unmarshal(rec.Body.Bytes(), &echo); err != nil {
			t.Fatal(err)
		}

		want := models.Echo{
			PathBin:   hex.EncodeToString([]byte("\xff\x00a/b+c")), // a '+' stays a '+' in a path
			QueryBin:  hex.EncodeToString([]byte("\xff\x00+ x")),   // a '+' is a space in a query
			QueryBins: []string{hex.EncodeToString([]byte("\xff")), hex.EncodeToString([]byte("b"))},
			Header:    hex.EncodeToString([]byte("a b+é")),
			FormBin:   hex.EncodeToString([]byte("\xff\x00&")),
		}
		got, _ := json.Marshal(echo)
		expected, _ := json.Marshal(want)
		if !bytes.Equal(got, expected) {
			t.Fatalf("got %s, want %s", got, expected)
		}
		if h := rec.Header().Get("X-Bin"); h != "a b+é" {
			t.Fatalf("got response header X-Bin %q, want %q", h, "a b+é")
		}
	})

	t.Run("should echo a model with binary properties", func(t *testing.T) {
		const model = `{"blob":"b","raw":"héllo","raws":["x","y"]}`
		req := httptest.NewRequest(http.MethodPost, "/api/model", strings.NewReader(model))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		var got, want any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("POST /api/model: status %d: %v: %s", rec.Code, err, rec.Body.String())
		}
		_ = json.Unmarshal([]byte(model), &want)
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		if rec.Code != http.StatusOK || !bytes.Equal(gotJSON, wantJSON) {
			t.Fatalf("POST /api/model: got status %d and %s, want 200 and %s", rec.Code, gotJSON, wantJSON)
		}
	})

	t.Run("should require a binary model property", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/model", strings.NewReader(`{"blob":"b"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("POST /api/model without raw: got status %d, want 422: %s", rec.Code, rec.Body.String())
		}
	})
}
