// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build deps

package main

// These imports keep the [baseline] packages in go.mod, so that genexports can load them.
import (
	_ "github.com/jessevdk/go-flags"
	_ "github.com/spf13/cobra"
	_ "github.com/spf13/cobra/doc"
	_ "github.com/spf13/viper"
	_ "golang.org/x/net/netutil"

	_ "github.com/go-openapi/analysis"
	_ "github.com/go-openapi/errors"
	_ "github.com/go-openapi/loads/fmts"
	_ "github.com/go-openapi/runtime"
	_ "github.com/go-openapi/runtime/client"
	_ "github.com/go-openapi/runtime/client/credentials"
	_ "github.com/go-openapi/runtime/flagext"
	_ "github.com/go-openapi/runtime/logger"
	_ "github.com/go-openapi/runtime/middleware"
	_ "github.com/go-openapi/runtime/middleware/untyped"
	_ "github.com/go-openapi/runtime/security"
	_ "github.com/go-openapi/runtime/yamlpc"
	_ "github.com/go-openapi/spec"
	_ "github.com/go-openapi/strfmt"
	_ "github.com/go-openapi/swag"
	_ "github.com/go-openapi/validate"
)
