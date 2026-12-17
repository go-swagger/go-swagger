// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package tenants

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/runtime/client/credentials"

	"github.com/go-swagger/go-swagger/testdata/client-auth/client"
	"github.com/go-swagger/go-swagger/testdata/client-auth/client/operations"
)

// server records the credentials of the last request, and grants OAuth2 tokens on /token.
type server struct {
	*httptest.Server

	mu     sync.Mutex
	sent   string
	scope  string
	tokens int
}

func newServer(t *testing.T) *server {
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			s.mu.Lock()
			s.tokens++
			s.scope = r.FormValue("scope")
			s.mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "token_type": "bearer", "expires_in": 3600})

			return
		}
		var sent []string
		if v := r.Header.Get("Authorization"); v != "" {
			sent = append(sent, strings.Fields(v)[0])
		}
		if r.Header.Get("X-API-Key") != "" {
			sent = append(sent, "key")
		}
		if r.URL.Query().Get("key") != "" {
			sent = append(sent, "query_key")
		}
		s.mu.Lock()
		s.sent = strings.Join(sent, "+")
		s.mu.Unlock()
	}))
	t.Cleanup(s.Close)

	return s
}

func (s *server) config() *client.TransportConfig {
	return client.DefaultTransportConfig().WithSchemes([]string{"http"}).WithHost(strings.TrimPrefix(s.URL, "http://"))
}

func (s *server) take() (sent, scope string, tokens int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sent, s.scope, s.tokens
}

func (s *server) reset() {
	s.mu.Lock()
	s.sent = "not sent"
	s.mu.Unlock()
}

// calls returns what each operation sends, or its error.
func (s *server) calls(t *testing.T, c *client.Tenants) map[string]string {
	t.Helper()
	got := map[string]string{}
	call := func(name string, do func() error) {
		s.reset()
		err := do()
		sent, _, _ := s.take()
		got[name] = sent
		if err != nil {
			got[name] += ": " + err.Error()
		}
	}
	ops := c.Operations
	call("health", func() error { _, err := ops.Health(operations.NewHealthParams()); return err })
	call("users", func() error { _, err := ops.ListUsers(operations.NewListUsersParams(), nil); return err })
	call("admin", func() error { _, err := ops.Admin(operations.NewAdminParams(), nil); return err })
	call("audit", func() error { _, err := ops.Audit(operations.NewAuditParams(), nil); return err })
	call("news", func() error { _, err := ops.News(operations.NewNewsParams(), nil); return err })

	return got
}

func compare(t *testing.T, got, want map[string]string) {
	t.Helper()
	for op, w := range want {
		t.Logf("%-7s %s", op, got[op])
		if got[op] != w {
			t.Errorf("%s: got %q, want %q", op, got[op], w)
		}
	}
}

func TestWithAuth(t *testing.T) {
	s := newServer(t)
	service := client.ServiceClientCredentials("id", "secret", client.WithOAuth2Scopes("read", "admin"))
	service.TokenURL = s.URL + "/token"

	c := client.NewHTTPClientWithAuth(nil, s.config(), client.Authentication{
		Key:      credentials.Static("k1"),
		QueryKey: credentials.Static("k2"),
		Service:  credentials.New(credentials.ClientCredentials(service)),
	})
	compare(t, s.calls(t, c),
		map[string]string{"health": "", "users": "key", "admin": "Bearer", "audit": "Bearer+query_key", "news": "key"})
	_, scope, tokens := s.take()
	if tokens != 1 || scope != "read admin" {
		t.Errorf("%d token requests, scope %q", tokens, scope)
	}

	// an explicit authInfo wins
	if _, err := c.Operations.ListUsers(operations.NewListUsersParams(), httptransport.BasicAuth("u", "p")); err != nil {
		t.Fatal(err)
	}
	sent, _, _ := s.take()
	if sent != "Basic" {
		t.Errorf("explicit: %q", sent)
	}
}

func TestMissingCredentials(t *testing.T) {
	s := newServer(t)
	c := client.NewHTTPClientWithAuth(nil, s.config(), client.Authentication{
		Basic: credentials.Static(credentials.UserPassword{Username: "u", Password: "p"}),
		Key:   credentials.Static(""),
	})
	got := s.calls(t, c)
	for op, v := range got {
		t.Logf("%-7s %s", op, v)
	}
	if got["admin"] != "Basic" || !strings.HasPrefix(got["audit"], "not sent: GET /audit") || !strings.HasPrefix(got["users"], "not sent") {
		t.Errorf("unexpected %v", got)
	}

	// nothing set: only the operations that accept anonymous requests are sent
	got = s.calls(t, client.NewHTTPClientWithAuth(nil, s.config(), client.Authentication{}))
	if got["news"] != "" || got["health"] != "" || !strings.HasPrefix(got["users"], "not sent") {
		t.Errorf("unexpected %v", got)
	}
}

// TestNewAuthTransport checks a transport built by the user, and an authInfo passed to a client that has no credential.
func TestNewAuthTransport(t *testing.T) {
	s := newServer(t)
	transport := httptransport.New(strings.TrimPrefix(s.URL, "http://"), "/", []string{"http"})
	c := client.New(client.NewAuthTransport(transport, client.Authentication{Key: credentials.Static("k1")}), nil)

	if _, err := c.Operations.ListUsers(operations.NewListUsersParams(), nil); err != nil {
		t.Fatal(err)
	}
	sent, _, _ := s.take()
	if sent != "key" {
		t.Errorf("got %q", sent)
	}
	if _, err := c.Operations.Admin(operations.NewAdminParams(), httptransport.BearerToken("t")); err != nil {
		t.Fatal(err)
	}
	sent, _, _ = s.take()
	if sent != "Bearer" {
		t.Errorf("got %q", sent)
	}
}
