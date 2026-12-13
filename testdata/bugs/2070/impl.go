// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

// Package impl implements an auto-configured server. impl_auth.go or impl_auth_context.go adds the authentication methods.
package impl

import (
	"crypto/tls"
	"net/http"

	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

type Impl struct{}

func New() *Impl { return &Impl{} }

func (*Impl) ConfigureFlags(*operations.TestCaseAPI)                  {}
func (*Impl) ConfigureTLS(*tls.Config)                                {}
func (*Impl) ConfigureServer(*http.Server, string, string)            {}
func (*Impl) SetupMiddlewares(handler http.Handler) http.Handler      { return handler }
func (*Impl) SetupGlobalMiddleware(handler http.Handler) http.Handler { return handler }

func (*Impl) WithBasic(operations.WithBasicParams, *models.Principal) middleware.Responder {
	return middleware.NotImplemented("basic")
}

func (*Impl) WithBearer(operations.WithBearerParams, *models.Principal) middleware.Responder {
	return middleware.NotImplemented("bearer")
}

func (*Impl) WithKey(_ operations.WithKeyParams, p *models.Principal) middleware.Responder {
	return operations.NewWithKeyOK().WithPayload(p.Name)
}

func (*Impl) WithQueryKey(_ operations.WithQueryKeyParams, p *models.Principal) middleware.Responder {
	return operations.NewWithQueryKeyOK().WithPayload(p.Name)
}
