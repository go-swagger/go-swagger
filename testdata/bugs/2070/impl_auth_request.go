// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package impl

import (
	"context"
	"net/http"

	"github.com/go-openapi/errors"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

// These methods are required by --with-auth-request.

func (*Impl) CustomConfigure(*operations.TestCaseAPI) {}

func (*Impl) KeyAuthRequest(r *http.Request, token string) (context.Context, *models.Principal, error) {
	return r.Context(), &models.Principal{Name: "key:" + token}, nil
}

func (*Impl) QueryKeyAuthRequest(r *http.Request, token string) (context.Context, *models.Principal, error) {
	return r.Context(), &models.Principal{Name: "query:" + token}, nil
}

func (*Impl) BasicAuthRequest(*http.Request, string, string) (context.Context, *models.Principal, error) {
	return nil, nil, errors.NotImplemented("basic")
}

func (*Impl) BearerAuthRequest(*http.Request, string, []string) (context.Context, *models.Principal, error) {
	return nil, nil, errors.NotImplemented("bearer")
}
