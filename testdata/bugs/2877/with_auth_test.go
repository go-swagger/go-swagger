// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"context"
	"net/http"

	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2877/restapi/operations"
)

func newHandler(api *operations.PartnersAPI, opts []security.ClientCertOption) http.Handler {
	setHandlers(api)
	api.ClientCertOptions = opts
	configureAuth(api, Authentication{
		Partner: security.StaticSubjects(map[string]*models.Principal{"CN=acme": {Name: "CN=acme"}}),
		Key:     func(_ context.Context, key string) (*models.Principal, error) { return checkKey(key) },
	})

	return api.Serve(nil)
}
