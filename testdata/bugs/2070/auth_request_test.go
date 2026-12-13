// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

// principal is rewritten to any for the server generated without a principal type.
type principal = *models.Principal

type tenantKey struct{}

// newAPI returns an API whose handlers answer with the principal, the tenant found in the context, the name of the OAuth2
// scheme and the body of the request.
func newAPI(t *testing.T) *operations.TestCaseAPI {
	t.Helper()

	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewTestCaseAPI(doc)
	reply := func(r *http.Request, p principal) middleware.Responder {
		return middleware.ResponderFunc(func(w http.ResponseWriter, _ runtime.Producer) {
			tenant, _ := r.Context().Value(tenantKey{}).(string)
			body, _ := io.ReadAll(r.Body)
			_, _ = w.Write([]byte(strings.Join([]string{
				any(p).(*models.Principal).Name, tenant, security.OAuth2SchemeName(r), string(body),
			}, "|")))
		})
	}
	api.WithBasicHandler = operations.WithBasicHandlerFunc(func(params operations.WithBasicParams, p principal) middleware.Responder {
		return reply(params.HTTPRequest, p)
	})
	api.WithKeyHandler = operations.WithKeyHandlerFunc(func(params operations.WithKeyParams, p principal) middleware.Responder {
		return reply(params.HTTPRequest, p)
	})
	api.WithQueryKeyHandler = operations.WithQueryKeyHandlerFunc(func(params operations.WithQueryKeyParams, p principal) middleware.Responder {
		return reply(params.HTTPRequest, p)
	})
	api.WithBearerHandler = operations.WithBearerHandlerFunc(func(params operations.WithBearerParams, p principal) middleware.Responder {
		return reply(params.HTTPRequest, p)
	})

	return api
}

// check reads the remote address and the body of the request, and adds a tenant to the context.
func check(r *http.Request, credential string) (context.Context, principal, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, nil, err
	}
	r.Body = io.NopCloser(strings.NewReader(string(body)))

	if credential != "good" || string(body) != "hello" {
		return nil, nil, errors.Unauthenticated("test") // a nil context keeps the context of the request
	}

	return context.WithValue(r.Context(), tenantKey{}, "acme"), &models.Principal{Name: r.RemoteAddr}, nil
}

func TestRequestFuncs(t *testing.T) {
	api := newAPI(t)
	api.BasicAuthRequest = func(r *http.Request, _, password string) (context.Context, principal, error) {
		return check(r, password)
	}
	api.KeyAuthRequest = check
	api.QueryKeyAuthRequest = check
	api.BearerAuthRequest = func(r *http.Request, token string, scopes []string) (context.Context, principal, error) {
		if len(scopes) != 1 || scopes[0] != "admin" {
			t.Errorf("unexpected scopes %v", scopes)
		}

		return check(r, token)
	}
	// the request variant takes precedence
	api.KeyAuthCtx = func(ctx context.Context, _ string) (context.Context, principal, error) {
		t.Error("KeyAuthCtx should not be called")

		return ctx, nil, nil
	}
	handler := api.Serve(nil)

	call := func(path, credential string) (int, string, string) {
		r := httptest.NewRequest(http.MethodGet, strings.ReplaceAll(path, "CRED", credential), strings.NewReader("hello"))
		r.RemoteAddr = "10.0.0.1:80"
		r.Header.Set("Content-Type", "application/json")
		switch path {
		case "/basic":
			r.SetBasicAuth("fred", credential)
		case "/key":
			r.Header.Set("X-API-Key", credential)
		case "/bearer":
			r.Header.Set("Authorization", "Bearer "+credential)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)

		return w.Code, w.Body.String(), w.Header().Get("WWW-Authenticate")
	}

	for _, tc := range []struct{ path, scheme, challenge string }{
		{"/basic", "", `Basic realm="API"`},
		{"/key", "", ""},
		{"/query-key?key=CRED", "", ""},
		{"/bearer", "bearer", `Bearer realm="API", error="invalid_token"`},
	} {
		if code, body, _ := call(tc.path, "good"); code != http.StatusOK || body != "10.0.0.1:80|acme|"+tc.scheme+"|hello" {
			t.Errorf("%s: got %d %q", tc.path, code, body)
		}
		if code, body, challenge := call(tc.path, "bad"); code != http.StatusUnauthorized || challenge != tc.challenge {
			t.Errorf("%s: got %d %q, challenge %q", tc.path, code, body, challenge)
		}
	}
}

func TestValidate(t *testing.T) {
	api := newAPI(t)
	api.KeyAuth = nil
	if err := api.Validate(); err == nil || !strings.Contains(err.Error(), "KeyAuth") {
		t.Errorf("expected KeyAuth to be missing, got: %v", err)
	}

	api.KeyAuthRequest = check
	if err := api.Validate(); err != nil {
		t.Errorf("KeyAuthRequest should be enough: %v", err)
	}
}
