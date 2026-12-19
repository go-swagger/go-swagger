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

// CustomConfigure sets the function of the key scheme that uses the request context. The other schemes do not use it.
func (*Impl) CustomConfigure(api *operations.TestCaseAPI) {
	api.KeyAuthCtx = func(ctx context.Context, token string) (context.Context, *models.Principal, error) {
		return ctx, &models.Principal{Name: "key:" + token}, nil
	}
}

func (*Impl) KeyAuth(string) (*models.Principal, error) {
	return nil, errors.NotImplemented("KeyAuthCtx takes precedence")
}

func (*Impl) QueryKeyAuth(token string) (*models.Principal, error) {
	return &models.Principal{Name: "query:" + token}, nil
}

func (*Impl) BasicAuth(string, string) (*models.Principal, error) {
	return nil, errors.NotImplemented("basic")
}

func (*Impl) BearerAuth(string, []string) (*models.Principal, error) {
	return nil, errors.NotImplemented("bearer")
}
