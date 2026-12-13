// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package impl

import (
	"context"
	"crypto/x509"
	"net/http"

	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/models"
)

func (*Impl) KeyAuthRequest(r *http.Request, key string) (context.Context, *models.Principal, error) {
	p, err := checkKey(key)

	return r.Context(), p, err
}

func (*Impl) PartnerAuthRequest(r *http.Request, cert *x509.Certificate) (context.Context, *models.Principal, error) {
	return r.Context(), &models.Principal{Name: security.CertSubject(cert)}, nil
}
