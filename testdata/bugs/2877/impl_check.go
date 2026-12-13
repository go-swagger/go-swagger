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

func (*Impl) KeyCheck(_ context.Context, key string) (*models.Principal, error) { return checkKey(key) }

func (*Impl) PartnerCheck(_ context.Context, cert *x509.Certificate) (*models.Principal, error) {
	return &models.Principal{Name: security.CertSubject(cert)}, nil
}
