// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"
)

// raw holds octets that are not valid UTF-8, and a NUL.
var raw = []byte("\xff\x00a")

// TestBuiltinBodies runs a client whose binary bodies and responses use x-go-type with a builtin type, against a
// server that echoes the body: the octets go out and come back as a string or a []byte, not as a stream.
func TestBuiltinBodies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", r.Header.Get("Content-Type"))
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := New(httptransport.New(u.Host, "/", []string{"http"}), strfmt.Default)

	t.Run("should send and read the octets as a string", func(t *testing.T) {
		res, err := client.PostString(NewPostStringParams().WithData(string(raw)))
		if err != nil {
			t.Fatal(err)
		}
		var s string = res.Payload
		if s != string(raw) {
			t.Fatalf("got %q, want %q", s, raw)
		}
	})

	t.Run("should send and read the octets as a []byte", func(t *testing.T) {
		res, err := client.PostBytes(NewPostBytesParams().WithData(raw))
		if err != nil {
			t.Fatal(err)
		}
		var b []byte = res.Payload
		if !bytes.Equal(b, raw) {
			t.Fatalf("got %q, want %q", b, raw)
		}
	})
}
