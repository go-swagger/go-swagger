// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-openapi/runtime"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"
)

// raw holds octets that are not valid UTF-8, and a NUL.
var raw = []byte("\xff\x00a")

// TestGoFile runs a client whose upload is a formData string with "format": "binary" and "x-go-file": true, against
// a test server: the client sends a file part, not a form value.
func TestGoFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("content")
		if err != nil {
			http.Error(w, "no file part: "+err.Error(), http.StatusBadRequest)
			return
		}
		data, _ := io.ReadAll(file)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"filename": header.Filename,
			"content":  hex.EncodeToString(data),
			"note":     hex.EncodeToString([]byte(r.FormValue("note"))),
		})
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := New(httptransport.New(u.Host, "/api", []string{"http"}), strfmt.Default)

	t.Run("should send a file part and a binary form value", func(t *testing.T) {
		note := strfmt.Binary("\xff\x00&")
		params := NewUploadParams().
			WithContent(runtime.NamedReader("a.bin", bytes.NewReader(raw))).
			WithNote(&note)

		resp, err := client.Upload(params)
		if err != nil {
			t.Fatal(err)
		}

		got := resp.GetPayload()
		if got.Filename != "a.bin" || got.Content != hex.EncodeToString(raw) || got.Note != hex.EncodeToString(note) {
			t.Fatalf("server got filename %q, content %s, note %s; want %q, %s, %s",
				got.Filename, got.Content, got.Note, "a.bin", hex.EncodeToString(raw), hex.EncodeToString(note))
		}
	})
}
