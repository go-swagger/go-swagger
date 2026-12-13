// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package impl

import (
	"context"
	"crypto/x509"

	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/models"
)

func (*Impl) KeyAuthCtx(ctx context.Context, key string) (context.Context, *models.Principal, error) {
	p, err := checkKey(key)

	return ctx, p, err
}

func (*Impl) PartnerAuthCtx(ctx context.Context, cert *x509.Certificate) (context.Context, *models.Principal, error) {
	return ctx, &models.Principal{Name: security.CertSubject(cert)}, nil
}
