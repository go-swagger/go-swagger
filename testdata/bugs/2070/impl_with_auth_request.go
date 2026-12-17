// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package impl

import (
	"net/http"

	"github.com/go-openapi/errors"

	"github.com/go-swagger/go-swagger/testdata/bugs/2070/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2070/restapi/operations"
)

// These methods are required by --with-auth with --with-auth-request.

func (*Impl) CustomConfigure(*operations.TestCaseAPI) {}

func (*Impl) KeyCheck(_ *http.Request, key string) (*models.Principal, error) {
	return &models.Principal{Name: "key:" + key}, nil
}

func (*Impl) QueryKeyCheck(_ *http.Request, key string) (*models.Principal, error) {
	return &models.Principal{Name: "query:" + key}, nil
}

func (*Impl) BasicCheck(_ *http.Request, _, _ string) (*models.Principal, error) {
	return nil, errors.NotImplemented("basic")
}

func (*Impl) BearerCheck(_ *http.Request, _ string) (*models.Principal, []string, error) {
	return nil, nil, errors.NotImplemented("bearer")
}
