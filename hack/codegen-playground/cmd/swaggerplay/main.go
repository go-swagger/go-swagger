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
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

	// The generator looks for $GOPATH/src before it looks for go.mod, and skips only a GOPATH that does not exist.
	// Outside the preopened directories a WASI runtime returns EBADF instead, so point GOPATH at a missing directory
	// inside the work tree. This also spares the default, which needs $HOME.
	if os.Getenv("GOPATH") == "" {
		_ = os.Setenv("GOPATH", filepath.Join(filepath.Dir(cfg.Out), ".gopath"))
	}
	cfg.Exports = exportdata.Zip

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(play.Run(cfg)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
