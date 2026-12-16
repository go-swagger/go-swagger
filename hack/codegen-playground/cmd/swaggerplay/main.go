// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command swaggerplay runs one playground action and writes the result as JSON on stdout.
//
// Usage:
//
//	swaggerplay -action server -spec /work/spec.yaml -out /work/out [-- extra swagger generate flags]
//
// It builds for wasip1/wasm, where the browser worker runs it. It exits 0 whenever it could write a result: read
// the "ok" field to know whether the action succeeded.
package main

import (
	"flag"
	"os"
	"strings"

	"github.com/go-openapi/playground/envelope"

	"github.com/go-swagger/go-swagger/hack/codegen-playground/internal/exportdata"
	"github.com/go-swagger/go-swagger/hack/codegen-playground/internal/play"
)

func main() {
	var cfg play.Config
	flag.StringVar(&cfg.Action, "action", play.ActionValidate, "one of: "+strings.Join(play.Actions, ", "))
	flag.StringVar(&cfg.Spec, "spec", "/work/spec.yaml", "the spec file")
	flag.StringVar(&cfg.Work, "work", "", "the directory local $ref resolution is confined to (default: the spec directory)")
	flag.StringVar(&cfg.Out, "out", "/work/out", "the output directory, emptied first")
	flag.StringVar(&cfg.Module, "module", play.DefaultModule, "the module path of the generated code, passed as --module-path")
	flag.Parse()

	cfg.Args = flag.Args()
	cfg.Exports = exportdata.Zip

	env := play.Run(cfg)
	env.Runtime = envelope.Measure()
	if err := envelope.Write(os.Stdout, env); err != nil {
		os.Exit(envelope.Fail(os.Stderr, err))
	}
}
