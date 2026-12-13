// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package impl

import (
	"context"

	"github.com/go-openapi/errors"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

// These methods are required by --with-auth-context.

func (*Impl) CustomConfigure(*operations.TestCaseAPI) {}

func (*Impl) KeyAuthCtx(ctx context.Context, token string) (context.Context, *models.Principal, error) {
	return ctx, &models.Principal{Name: "key:" + token}, nil
}

func (*Impl) QueryKeyAuthCtx(ctx context.Context, token string) (context.Context, *models.Principal, error) {
	return ctx, &models.Principal{Name: "query:" + token}, nil
}

func (*Impl) BasicAuthCtx(ctx context.Context, _, _ string) (context.Context, *models.Principal, error) {
	return ctx, nil, errors.NotImplemented("basic")
}

func (*Impl) BearerAuthCtx(ctx context.Context, _ string, _ []string) (context.Context, *models.Principal, error) {
	return ctx, nil, errors.NotImplemented("bearer")
}
