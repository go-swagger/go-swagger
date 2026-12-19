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
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/1863/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/1863/restapi/operations"
)

// raw holds octets that are not valid UTF-8, and a NUL.
var raw = []byte("\xff\x00a")

// TestGoFile runs a server whose upload is a formData string with "format": "binary" and "x-go-file": true: the
// handler gets the uploaded file, not a string.
func TestGoFile(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewXgofile1863API(doc)
	api.UploadHandler = operations.UploadHandlerFunc(func(params operations.UploadParams) middleware.Responder {
		var content io.ReadCloser = params.Content // a file, not a string
		defer content.Close()

		data, err := io.ReadAll(content)
		if err != nil {
			return middleware.Error(http.StatusInternalServerError, err.Error())
		}
		received := &models.Received{Content: hex.EncodeToString(data)}
		if f, ok := content.(*runtime.File); ok {
			received.Filename = f.Header.Filename
		}
		if params.Note != nil {
			received.Note = hex.EncodeToString(*params.Note)
		}

		return operations.NewUploadOK().WithPayload(received)
	})
	handler := api.Serve(nil) // configureAPI would replace the handlers with stubs

	t.Run("should bind the uploaded file and a binary form value", func(t *testing.T) {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, err := mw.CreateFormFile("content", "a.bin")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(raw)
		_ = mw.WriteField("note", "\xff\x00&")
		_ = mw.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/upload", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/upload: got status %d: %s", rec.Code, rec.Body.String())
		}
		var got models.Received
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		want := models.Received{
			Filename: "a.bin",
			Content:  hex.EncodeToString(raw),
			Note:     hex.EncodeToString([]byte("\xff\x00&")),
		}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("should require the file", func(t *testing.T) {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		_ = mw.WriteField("note", "x")
		_ = mw.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/upload", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		// runtime.BindFormFile rejects a missing required file with 400, as for any "type": "file" parameter
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST /api/upload without content: got status %d, want 400: %s", rec.Code, rec.Body.String())
		}
	})
}
