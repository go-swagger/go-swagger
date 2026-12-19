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

// These methods are required by --with-auth.

func (*Impl) CustomConfigure(*operations.TestCaseAPI) {}

func (*Impl) KeyCheck(_ context.Context, key string) (*models.Principal, error) {
	return &models.Principal{Name: "key:" + key}, nil
}

func (*Impl) QueryKeyCheck(_ context.Context, key string) (*models.Principal, error) {
	return &models.Principal{Name: "query:" + key}, nil
}

func (*Impl) BasicCheck(_ context.Context, _, _ string) (*models.Principal, error) {
	return nil, errors.NotImplemented("basic")
}

func (*Impl) BearerCheck(_ context.Context, _ string) (*models.Principal, []string, error) {
	return nil, nil, errors.NotImplemented("bearer")
}
