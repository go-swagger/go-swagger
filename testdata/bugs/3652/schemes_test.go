// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/client/credentials"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/3652/client"
	clientops "github.com/go-swagger/go-swagger/testdata/bugs/3652/client/operations"
	"github.com/go-swagger/go-swagger/testdata/bugs/3652/restapi/operations"
)

// TestSchemes checks that each scheme has its own credential in the client, and its own function in the server.
func TestSchemes(t *testing.T) {
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	api := operations.NewSchemeNamesAPI(doc)
	configureAuth(api, Authentication{
		MyKey:  func(_ context.Context, key string) (any, error) { return "my-key " + key, nil },
		MyKey2: func(_ context.Context, user, _ string) (any, error) { return "myKey2 " + user, nil },
		MyKey3: func(_ context.Context, token string) (any, []string, error) { return "my.key " + token, []string{"read"}, nil },
		MyKey4: func(_ context.Context, key string) (any, error) { return "my_key " + key, nil },
	})
	api.GetAHandler = operations.GetAHandlerFunc(func(_ operations.GetAParams, principal any) middleware.Responder {
		return operations.NewGetAOK().WithPayload(principal.(string))
	})
	api.GetBHandler = operations.GetBHandlerFunc(func(_ operations.GetBParams, principal any) middleware.Responder {
		return operations.NewGetBOK().WithPayload(principal.(string))
	})
	api.GetCHandler = operations.GetCHandlerFunc(func(_ operations.GetCParams, principal any) middleware.Responder {
		return operations.NewGetCOK().WithPayload(principal.(string))
	})
	api.GetDHandler = operations.GetDHandlerFunc(func(_ operations.GetDParams, principal any) middleware.Responder {
		return operations.NewGetDOK().WithPayload(principal.(string))
	})

	server := httptest.NewServer(api.Serve(nil))
	defer server.Close()

	cfg := client.DefaultTransportConfig().WithHost(strings.TrimPrefix(server.URL, "http://")).WithSchemes([]string{"http"})
	cli := client.NewHTTPClientWithAuth(nil, cfg, client.Authentication{
		MyKey:  credentials.Static("a"),
		MyKey2: credentials.Static(credentials.UserPassword{Username: "c", Password: "secret"}),
		MyKey3: credentials.Static(credentials.Token{AccessToken: "d"}),
		MyKey4: credentials.Static("b"),
	})

	a, err := cli.Operations.GetA(clientops.NewGetAParams(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Payload != "my-key a" {
		t.Errorf("getA: got %q", a.Payload)
	}
	b, err := cli.Operations.GetB(clientops.NewGetBParams(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if b.Payload != "my_key b" {
		t.Errorf("getB: got %q", b.Payload)
	}
	c, err := cli.Operations.GetC(clientops.NewGetCParams(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Payload != "myKey2 c" {
		t.Errorf("getC: got %q", c.Payload)
	}
	d, err := cli.Operations.GetD(clientops.NewGetDParams(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if d.Payload != "my.key d" {
		t.Errorf("getD: got %q", d.Payload)
	}
}
