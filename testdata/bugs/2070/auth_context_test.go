// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"context"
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

type (
	requestIDKey struct{}
	tenantKey    struct{}
)

// newAPI returns an API where no legacy authentication function accepts a credential. The handlers answer with the
// principal, and the tenant found in the context of the request.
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
			_, _ = w.Write([]byte(any(p).(*models.Principal).Name + " " + tenant))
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

// accept checks a credential, reads the request ID from the context, and adds a tenant to it.
func accept(ctx context.Context, credential string) (context.Context, principal, error) {
	if credential != "good" {
		return ctx, nil, errors.New(http.StatusUnauthorized, "bad credential")
	}
	id, _ := ctx.Value(requestIDKey{}).(string)

	return context.WithValue(ctx, tenantKey{}, "acme"), &models.Principal{Name: "ctx:" + id}, nil
}

func call(api *operations.TestCaseAPI, path, header, value string) (int, string) {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, "42"))
	if header != "" {
		r.Header.Set(header, value)
	}
	w := httptest.NewRecorder()
	api.Serve(nil).ServeHTTP(w, r)

	return w.Code, w.Body.String()
}

type request struct{ path, header, value string }

func requests(credential string) map[string]request {
	basic := httptest.NewRequest(http.MethodGet, "/", nil)
	basic.SetBasicAuth("fred", credential)

	return map[string]request{
		"basic":     {"/basic", "Authorization", basic.Header.Get("Authorization")},
		"key":       {"/key", "X-API-Key", credential},
		"query key": {"/query-key?key=" + credential, "", ""},
		"bearer":    {"/bearer", "Authorization", "Bearer " + credential},
	}
}

func setContextFuncs(api *operations.TestCaseAPI) {
	api.BasicAuthCtx = func(ctx context.Context, _, password string) (context.Context, principal, error) {
		return accept(ctx, password)
	}
	api.KeyAuthCtx = accept
	api.QueryKeyAuthCtx = accept
	api.BearerAuthCtx = func(ctx context.Context, token string, scopes []string) (context.Context, principal, error) {
		if len(scopes) != 1 || scopes[0] != "admin" {
			return ctx, nil, errors.New(http.StatusForbidden, "unexpected scopes %v", scopes)
		}

		return accept(ctx, token)
	}
}

func TestContextFuncs(t *testing.T) {
	api := newAPI(t)
	setContextFuncs(api)
	// the context variants do not go through these
	api.APIKeyAuthenticator = func(string, string, security.TokenAuthentication) runtime.Authenticator {
		t.Error("APIKeyAuthenticator should not be called")
		return nil
	}

	for name, r := range requests("good") {
		if code, body := call(api, r.path, r.header, r.value); code != http.StatusOK || body != "ctx:42 acme" {
			t.Errorf("%s: got %d %q", name, code, body)
		}
	}
	for name, r := range requests("bad") {
		if code, body := call(api, r.path, r.header, r.value); code != http.StatusUnauthorized || !strings.Contains(body, "bad credential") {
			t.Errorf("%s: got %d %q", name, code, body)
		}
	}
}

// TestLegacyFuncs checks that the functions without a context still apply, for the schemes without a context variant.
func TestLegacyFuncs(t *testing.T) {
	api := newAPI(t)
	setContextFuncs(api)
	api.KeyAuthCtx = nil
	api.KeyAuth = func(string) (principal, error) { return &models.Principal{Name: "legacy"}, nil }

	if code, body := call(api, "/key", "X-API-Key", "good"); code != http.StatusOK || body != "legacy " {
		t.Errorf("key: got %d %q", code, body)
	}
	if code, body := call(api, "/query-key?key=good", "", ""); code != http.StatusOK || body != "ctx:42 acme" {
		t.Errorf("query key: got %d %q", code, body)
	}
}

func TestValidate(t *testing.T) {
	api := newAPI(t)
	api.KeyAuth = nil
	if err := api.Validate(); err == nil || !strings.Contains(err.Error(), "KeyAuth") {
		t.Errorf("expected KeyAuth to be missing, got: %v", err)
	}

	api.KeyAuthCtx = accept
	if err := api.Validate(); err != nil {
		t.Errorf("KeyAuthCtx should be enough: %v", err)
	}
}
