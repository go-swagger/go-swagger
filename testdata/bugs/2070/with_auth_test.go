// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

// principal is rewritten to any for the server generated without a principal type.
type principal = *models.Principal

type requestIDKey struct{}

func newAPI(t *testing.T) *operations.TestCaseAPI {
	t.Helper()

	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewTestCaseAPI(doc)
	reply := func(p principal) middleware.Responder {
		return middleware.ResponderFunc(func(w http.ResponseWriter, _ runtime.Producer) {
			_, _ = w.Write([]byte(any(p).(*models.Principal).Name))
		})
	}
	api.WithBasicHandler = operations.WithBasicHandlerFunc(func(_ operations.WithBasicParams, p principal) middleware.Responder {
		return reply(p)
	})
	api.WithKeyHandler = operations.WithKeyHandlerFunc(func(_ operations.WithKeyParams, p principal) middleware.Responder {
		return reply(p)
	})
	api.WithQueryKeyHandler = operations.WithQueryKeyHandlerFunc(func(_ operations.WithQueryKeyParams, p principal) middleware.Responder {
		return reply(p)
	})
	api.WithBearerHandler = operations.WithBearerHandlerFunc(func(_ operations.WithBearerParams, p principal) middleware.Responder {
		return reply(p)
	})

	return api
}

// check accepts the credential "good", and adds the request ID found in the context to the name of the principal.
func check(ctx context.Context, scheme, credential string) (principal, error) {
	if credential == "bad" {
		return nil, errors.Unauthenticated(scheme)
	}
	id, _ := ctx.Value(requestIDKey{}).(string)

	return &models.Principal{Name: scheme + " " + id}, nil
}

func authentication() Authentication {
	return Authentication{
		Basic:    func(ctx context.Context, _, password string) (principal, error) { return check(ctx, "basic", password) },
		Key:      func(ctx context.Context, key string) (principal, error) { return check(ctx, "key", key) },
		QueryKey: func(ctx context.Context, key string) (principal, error) { return check(ctx, "query", key) },
		Bearer: func(ctx context.Context, token string) (principal, []string, error) {
			p, err := check(ctx, "bearer", token)
			if token == "noscope" {
				return p, []string{"read"}, err
			}

			return p, []string{"read", "admin"}, err
		},
	}
}

func TestConfigureAuth(t *testing.T) {
	api := newAPI(t)
	configureAuth(api, authentication())
	handler := api.Serve(nil)

	for _, tc := range []struct {
		path      string
		setAuth   func(*http.Request)
		code      int
		body      string
		challenge string
	}{
		{"/basic", func(r *http.Request) { r.SetBasicAuth("fred", "good") }, http.StatusOK, "basic 42", ""},
		{"/basic", func(r *http.Request) { r.SetBasicAuth("fred", "bad") }, http.StatusUnauthorized, "basic", `Basic realm="API"`},
		{"/key", func(r *http.Request) { r.Header.Set("X-API-Key", "good") }, http.StatusOK, "key 42", ""},
		{"/key", func(r *http.Request) { r.Header.Set("X-API-Key", "bad") }, http.StatusUnauthorized, "key", ""},
		{"/query-key?key=good", func(*http.Request) {}, http.StatusOK, "query 42", ""},
		{"/bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer good") }, http.StatusOK, "bearer 42", ""},
		{
			"/bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer bad") },
			http.StatusUnauthorized, "bearer", `Bearer realm="API", error="invalid_token"`,
		},
		{
			"/bearer", func(r *http.Request) { r.Header.Set("Authorization", "Bearer noscope") },
			http.StatusForbidden, "missing scope: admin", `Bearer realm="API", error="insufficient_scope", scope="admin"`,
		},
	} {
		r := httptest.NewRequest(http.MethodGet, tc.path, nil)
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, "42"))
		tc.setAuth(r)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)

		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("%s: got %d %q, want %d %q", tc.path, w.Code, w.Body, tc.code, tc.body)
		}
		if got := w.Header().Get("WWW-Authenticate"); got != tc.challenge {
			t.Errorf("%s: got challenge %q, want %q", tc.path, got, tc.challenge)
		}
	}
}

// TestStubs checks that a new configure file starts, and answers 501.
func TestStubs(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/key", nil)
	r.Header.Set("X-API-Key", "good")
	w := httptest.NewRecorder()
	configureAPI(operations.NewTestCaseAPI(doc)).ServeHTTP(w, r)

	if w.Code != http.StatusNotImplemented {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
}

func TestMissingFunctions(t *testing.T) {
	defer func() {
		if got := fmt.Sprint(recover()); !strings.HasSuffix(got, ": Bearer, Key") {
			t.Errorf("expected a panic about Bearer and Key, got %q", got)
		}
	}()

	auth := authentication()
	auth.Key, auth.Bearer = nil, nil
	configureAuth(newAPI(t), auth)
}
