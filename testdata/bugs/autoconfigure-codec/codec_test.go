// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"

	"github.com/go-swagger/go-swagger/testdata/bugs/autoconfigure-codec/restapi/operations"
)

func TestCodecs(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	handler := configureAPI(operations.NewTestCaseAPI(doc))

	for mediaType, body := range map[string]string{
		"application/x-foo": "foo:hello",
		"application/json":  `{"text":"hello"}`,
	} {
		r := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(body))
		r.Header.Set("Content-Type", mediaType)
		r.Header.Set("Accept", "application/x-bar")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusOK || w.Body.String() != "bar:hello" {
			t.Errorf("%s: got %d %q", mediaType, w.Code, w.Body)
		}
	}
}

// TestStubs checks that a media type without a registered codec fails with a clear message.
func TestStubs(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	configured := Impl
	Impl = unregistered{configured}
	defer func() { Impl = configured }()

	r := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader("foo:hello"))
	r.Header.Set("Content-Type", "application/x-foo")
	w := httptest.NewRecorder()
	configureAPI(operations.NewTestCaseAPI(doc)).ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "has not yet been implemented") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}

type unregistered struct{ Handler }

func (unregistered) CustomConfigure(*operations.TestCaseAPI) {}
