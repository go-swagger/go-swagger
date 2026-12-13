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
	"github.com/go-openapi/runtime/client/credentials"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/3111/client"
	"github.com/go-swagger/go-swagger/testdata/bugs/3111/restapi/operations"
)

func check(scheme, token string) (any, error) {
	if token != "good" {
		return nil, errors.Unauthenticated(scheme)
	}

	return scheme, nil
}

func newServer(t *testing.T, configure func(*operations.SessionsAPI)) *httptest.Server {
	t.Helper()

	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewSessionsAPI(doc)
	api.BearerAuth = func(token string) (any, error) { return check("bearer", strings.TrimPrefix(token, "Bearer ")) }
	api.CsrfAuth = func(token string) (any, error) { return check("csrf", token) }
	configure(api)
	api.GetMeHandler = operations.GetMeHandlerFunc(func(_ operations.GetMeParams, p any) middleware.Responder {
		return operations.NewGetMeOK().WithPayload(p.(string))
	})
	api.GetBothHandler = operations.GetBothHandlerFunc(func(operations.GetBothParams, any) middleware.Responder {
		return operations.NewGetBothOK()
	})

	srv := httptest.NewServer(api.Serve(nil))
	t.Cleanup(srv.Close)

	return srv
}

func TestCookie(t *testing.T) {
	for variant, configure := range map[string]func(*operations.SessionsAPI){
		"Auth": func(api *operations.SessionsAPI) {
			api.SessionAuth = func(token string) (any, error) { return check("session", token) }
		},
		"AuthCtx": func(api *operations.SessionsAPI) {
			api.SessionAuthCtx = func(ctx context.Context, token string) (context.Context, any, error) {
				p, err := check("session", token)

				return ctx, p, err
			}
		},
		"AuthRequest": func(api *operations.SessionsAPI) {
			api.SessionAuthRequest = func(r *http.Request, token string) (context.Context, any, error) {
				p, err := check("session", token)

				return r.Context(), p, err
			}
		},
	} {
		t.Run(variant, func(t *testing.T) {
			srv := newServer(t, configure)

			for _, tc := range []struct {
				name, path, authorization, cookie string
				status                            int
				body                              string
			}{
				{"cookie", "/me", "", "theme=dark; sid=good", http.StatusOK, "session"},
				{"bearer", "/me", "Bearer good", "", http.StatusOK, "bearer"},
				{"both", "/me", "Bearer good", "sid=good", http.StatusOK, "bearer"},
				{"expired cookie, good bearer", "/me", "Bearer good", "sid=expired", http.StatusOK, "bearer"},
				{"good cookie, expired bearer", "/me", "Bearer expired", "sid=good", http.StatusOK, "session"},
				{"expired cookie", "/me", "", "sid=expired", http.StatusUnauthorized, ""},
				{"other cookie", "/me", "", "Cookie=good", http.StatusUnauthorized, ""},
				{"nothing", "/me", "", "", http.StatusUnauthorized, ""},
				{"two cookies", "/both", "", "sid=good; csrf=good", http.StatusOK, ""},
				{"one cookie of two", "/both", "", "sid=good", http.StatusUnauthorized, ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					req, _ := http.NewRequest(http.MethodGet, srv.URL+tc.path, nil)
					if tc.authorization != "" {
						req.Header.Set("Authorization", tc.authorization)
					}
					if tc.cookie != "" {
						req.Header.Set("Cookie", tc.cookie)
					}
					rec := httptest.NewRecorder()
					srv.Config.Handler.ServeHTTP(rec, req)
					if rec.Code != tc.status {
						t.Fatalf("got status %d, want %d: %s", rec.Code, tc.status, rec.Body)
					}
					if tc.body != "" && !strings.Contains(rec.Body.String(), tc.body) {
						t.Errorf("got %s, want %s", rec.Body, tc.body)
					}
				})
			}
		})
	}
}

func TestClientCookie(t *testing.T) {
	srv := newServer(t, func(api *operations.SessionsAPI) {
		api.SessionAuth = func(token string) (any, error) { return check("session", token) }
	})
	cfg := client.DefaultTransportConfig().WithSchemes([]string{"http"}).WithHost(strings.TrimPrefix(srv.URL, "http://"))
	cli := client.NewHTTPClientWithAuth(nil, cfg, client.Authentication{
		Session: credentials.Static("good"),
		Csrf:    credentials.Static("good"),
	})

	me, err := cli.Operations.GetMe(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if me.Payload != "session" {
		t.Errorf("got %q, want session", me.Payload)
	}
	if _, err := cli.Operations.GetBoth(nil, nil); err != nil {
		t.Error(err)
	}
}

func TestClientLogin(t *testing.T) {
	srv := newServer(t, func(api *operations.SessionsAPI) {
		api.SessionAuth = func(token string) (any, error) { return check("session", token) }
	})

	logins := 0
	login := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		logins++
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: "good", MaxAge: 3600})
	}))
	t.Cleanup(login.Close)

	cfg := client.DefaultTransportConfig().WithSchemes([]string{"http"}).WithHost(strings.TrimPrefix(srv.URL, "http://"))
	cli := client.NewHTTPClientWithAuth(nil, cfg, client.Authentication{
		Session: credentials.New(credentials.SessionCookie("sid", credentials.SessionConfig{
			NewRequest: func(ctx context.Context) (*http.Request, error) {
				return http.NewRequestWithContext(ctx, http.MethodPost, login.URL, nil)
			},
		})),
	})

	for range 3 {
		if _, err := cli.Operations.GetMe(nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if logins != 1 {
		t.Errorf("got %d logins, want 1", logins)
	}
}
