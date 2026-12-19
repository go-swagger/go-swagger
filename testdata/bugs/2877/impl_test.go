// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"net/http"

	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/impl"
	"github.com/go-swagger/go-swagger/testdata/bugs/2877/restapi/operations"
)

func newHandler(api *operations.PartnersAPI, opts []security.ClientCertOption) http.Handler {
	impl.ClientCertOptions = opts

	return configureAPI(api)
}
