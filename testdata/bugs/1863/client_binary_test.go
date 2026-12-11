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

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/strfmt"
)

// raw holds octets that are not valid UTF-8, and a NUL.
var raw = []byte("\xff\x00a")

// TestBinaryFormat runs a client with "format": "binary" in every position against a test server: the body and the
// response are streams, path, query, header and form values are strfmt.Binary, encoded for their transport.
func TestBinaryFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/stream" || r.URL.Path == "/api/stream-ref":
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write(body)

		default: // /api/simple/{pathBin}: echo the decoded values, hex-encoded
			pathBin, err := url.PathUnescape(r.URL.EscapedPath()[len("/api/simple/"):])
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			echo := map[string]any{
				"pathBin":   hex.EncodeToString([]byte(pathBin)),
				"queryBin":  hex.EncodeToString([]byte(r.URL.Query().Get("queryBin"))),
				"queryBins": []string{hex.EncodeToString([]byte(r.URL.Query().Get("queryBins")))},
				"header":    hex.EncodeToString([]byte(r.Header.Get("X-Bin"))),
				"formBin":   hex.EncodeToString([]byte(r.PostForm.Get("formBin"))),
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Bin", r.Header.Get("X-Bin"))
			_ = json.NewEncoder(w).Encode(echo)
		}
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := New(httptransport.New(u.Host, "/api", []string{"http"}), strfmt.Default)

	t.Run("should stream an inline binary body and response", func(t *testing.T) {
		var out bytes.Buffer
		params := NewPostStreamParams().WithData(io.NopCloser(bytes.NewReader(raw)))
		if _, err := client.PostStream(params, &out); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), raw) {
			t.Fatalf("got %q, want %q", out.Bytes(), raw)
		}
	})

	t.Run("should stream a $ref binary body and response", func(t *testing.T) {
		var out bytes.Buffer
		params := NewPostStreamRefParams().WithData(io.NopCloser(bytes.NewReader(raw)))
		if _, err := client.PostStreamRef(params, &out); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out.Bytes(), raw) {
			t.Fatalf("got %q, want %q", out.Bytes(), raw)
		}
	})

	t.Run("should encode binary path, query, header and form values", func(t *testing.T) {
		header := strfmt.Binary("a b+é")
		params := NewPostSimpleParams().
			WithPathBin(strfmt.Binary("\xff\x00a/b+c")).
			WithQueryBin(strfmt.Binary("\xff\x00+ x")).
			WithQueryBins([]strfmt.Binary{strfmt.Binary("\xff\x00")}).
			WithXBin(&header).
			WithFormBin(strfmt.Binary("\xff\x00&="))

		resp, err := client.PostSimple(params)
		if err != nil {
			t.Fatal(err)
		}

		echo := resp.GetPayload()
		checks := map[string][2]string{
			"pathBin":  {echo.PathBin, hex.EncodeToString([]byte("\xff\x00a/b+c"))},
			"queryBin": {echo.QueryBin, hex.EncodeToString([]byte("\xff\x00+ x"))},
			"header":   {echo.Header, hex.EncodeToString([]byte("a b+é"))},
			"formBin":  {echo.FormBin, hex.EncodeToString([]byte("\xff\x00&="))},
		}
		if len(echo.QueryBins) != 1 || echo.QueryBins[0] != hex.EncodeToString([]byte("\xff\x00")) {
			t.Errorf("queryBins: server got %v, want [%s]", echo.QueryBins, hex.EncodeToString([]byte("\xff\x00")))
		}
		for name, c := range checks {
			if c[0] != c[1] {
				t.Errorf("%s: server got %s, want %s", name, c[0], c[1])
			}
		}
		if got := string(resp.XBin); got != "a b+é" {
			t.Errorf("response header X-Bin: got %q, want %q", got, "a b+é")
		}
	})
}
