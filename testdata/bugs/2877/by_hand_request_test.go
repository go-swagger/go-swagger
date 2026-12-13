// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"context"
	"crypto/x509"
	"net/http"

	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2877/restapi/operations"
)

func newHandler(api *operations.PartnersAPI, opts []security.ClientCertOption) http.Handler {
	setHandlers(api)
	api.ClientCertOptions = opts
	api.KeyAuth = checkKey
	api.PartnerAuthRequest = func(r *http.Request, cert *x509.Certificate) (context.Context, *models.Principal, error) {
		return r.Context(), &models.Principal{Name: security.CertSubject(cert)}, nil
	}

	return api.Serve(nil)
}
