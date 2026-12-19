// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

// Package impl implements an auto-configured server for the media types application/x-foo and application/x-bar.
package impl

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/go-swagger/testdata/bugs/autoconfigure-codec/models"
	"github.com/go-swagger/go-swagger/testdata/bugs/autoconfigure-codec/restapi/operations"
)

type Impl struct{}

func New() *Impl { return &Impl{} }

func (*Impl) ConfigureFlags(*operations.TestCaseAPI)                  {}
func (*Impl) ConfigureTLS(*tls.Config)                                {}
func (*Impl) ConfigureServer(*http.Server, string, string)            {}
func (*Impl) SetupMiddlewares(handler http.Handler) http.Handler      { return handler }
func (*Impl) SetupGlobalMiddleware(handler http.Handler) http.Handler { return handler }

func (*Impl) CustomConfigure(api *operations.TestCaseAPI) {
	api.RegisterConsumer("application/x-foo", runtime.ConsumerFunc(readFoo))
	api.RegisterProducer("application/x-bar", runtime.ProducerFunc(writeBar))
}

func (*Impl) Echo(params operations.EchoParams) middleware.Responder {
	return operations.NewEchoOK().WithPayload(params.Body)
}

func readFoo(r io.Reader, target any) error {
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	message, ok := target.(*models.Message)
	if !ok {
		return fmt.Errorf("unexpected target %T", target)
	}
	message.Text = strings.TrimPrefix(string(body), "foo:")

	return nil
}

func writeBar(w io.Writer, data any) error {
	message, ok := data.(*models.Message)
	if !ok {
		return fmt.Errorf("unexpected data %T", data)
	}
	_, err := io.WriteString(w, "bar:"+message.Text)

	return err
}
