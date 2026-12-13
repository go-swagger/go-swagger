// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/2877/restapi/operations"
)

func checkKey(key string) (*models.Principal, error) {
	if key != "good" {
		return nil, errors.Unauthenticated("key")
	}

	return &models.Principal{Name: "key"}, nil
}

func setHandlers(api *operations.PartnersAPI) {
	api.HealthHandler = operations.HealthHandlerFunc(func(operations.HealthParams) middleware.Responder {
		return operations.NewHealthOK()
	})
	api.GetPartnerHandler = operations.GetPartnerHandlerFunc(func(_ operations.GetPartnerParams, p *models.Principal) middleware.Responder {
		return operations.NewGetPartnerOK().WithPayload(p.Name)
	})
	api.GetEitherHandler = operations.GetEitherHandlerFunc(func(_ operations.GetEitherParams, p *models.Principal) middleware.Responder {
		return operations.NewGetEitherOK().WithPayload(p.Name)
	})
	api.GetBothHandler = operations.GetBothHandlerFunc(func(operations.GetBothParams, *models.Principal) middleware.Responder {
		return operations.NewGetBothOK()
	})
}
