// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

// Package impl implements an auto-configured server. Another file adds the authentication methods.
package impl

import (
	"crypto/tls"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2877/restapi/operations"
)

// ClientCertOptions is set by the test, which creates the certificates.
var ClientCertOptions []security.ClientCertOption

type Impl struct{}

func New() *Impl { return &Impl{} }

func (*Impl) ConfigureFlags(*operations.PartnersAPI)                  {}
func (*Impl) ConfigureTLS(*tls.Config)                                {}
func (*Impl) ConfigureServer(*http.Server, string, string)            {}
func (*Impl) SetupMiddlewares(handler http.Handler) http.Handler      { return handler }
func (*Impl) SetupGlobalMiddleware(handler http.Handler) http.Handler { return handler }

func (*Impl) CustomConfigure(api *operations.PartnersAPI) {
	api.ClientCertOptions = ClientCertOptions
}

func (*Impl) Health(operations.HealthParams) middleware.Responder {
	return operations.NewHealthOK()
}

func (*Impl) GetPartner(_ operations.GetPartnerParams, p *models.Principal) middleware.Responder {
	return operations.NewGetPartnerOK().WithPayload(p.Name)
}

func (*Impl) GetEither(_ operations.GetEitherParams, p *models.Principal) middleware.Responder {
	return operations.NewGetEitherOK().WithPayload(p.Name)
}

func (*Impl) GetBoth(operations.GetBothParams, *models.Principal) middleware.Responder {
	return operations.NewGetBothOK()
}

func checkKey(key string) (*models.Principal, error) {
	if key != "good" {
		return nil, errors.Unauthenticated("key")
	}

	return &models.Principal{Name: "key"}, nil
}
