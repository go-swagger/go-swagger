// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Command genexports writes the export data zip the playground type-checks generated code against.
//
// It generates every preset with each Go action, collects the imports of the output, adds [baseline], and writes the
// types-only export data of each package with [gcexportdata.Write]. Each entry is self-contained: reading it does
// not need the entries of its dependencies.
//
// Run it from the module root, natively:
//
//	go run ./cmd/genexports -presets presets -o internal/exportdata/exports.zip
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/gcexportdata"
	"golang.org/x/tools/go/packages"

	"github.com/go-swagger/go-swagger/hack/codegen-playground/internal/play"
)

// baseline lists packages that generated code may import under options the presets do not exercise.
var baseline = []string{
	"github.com/go-openapi/analysis",
	"github.com/go-openapi/errors",
	"github.com/go-openapi/loads/fmts",
	"github.com/go-openapi/runtime",
	"github.com/go-openapi/runtime/client",
	"github.com/go-openapi/runtime/client/credentials",
	"github.com/go-openapi/runtime/flagext",
	"github.com/go-openapi/runtime/logger",
	"github.com/go-openapi/runtime/middleware",
	"github.com/go-openapi/runtime/middleware/untyped",
	"github.com/go-openapi/runtime/security",
	"github.com/go-openapi/runtime/yamlpc",
	"github.com/go-openapi/spec",
	"github.com/go-openapi/strfmt",
	"github.com/go-openapi/swag",
	"github.com/go-openapi/validate",
	"github.com/jessevdk/go-flags",
	"github.com/spf13/cobra",
	"github.com/spf13/viper",
	"golang.org/x/net/netutil",
}

// actions are the Go-producing actions run on each preset.
var actions = []string{"model", "server", "client", "cli"}

func main() {
	presets := flag.String("presets", "presets", "directory of preset specs")
	out := flag.String("o", "internal/exportdata/exports.zip", "the zip to write")
	flag.Parse()

	imports, err := collect(*presets)
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range baseline {
		imports[p] = true
	}

	paths := make([]string, 0, len(imports))
	for p := range imports {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	if err := write(*out, paths); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote export data of %d packages to %s", len(paths), *out)
}

// collect generates every preset and every doc spec (dir/doc) with each action, and returns the imports outside the
// generated module.
//
// A preset must generate with every action. A doc spec may not: one with no paths has no server. Its failed runs are
// skipped, and TestDocLinks checks the runs the doc site links to.
func collect(dir string) (map[string]bool, error) {
	specs, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	if len(specs) == 0 {
		return nil, fmt.Errorf("no preset in %s", dir)
	}
	docSpecs, err := filepath.Glob(filepath.Join(dir, "doc", "*.yaml"))
	if err != nil {
		return nil, err
	}

	tmp, err := os.MkdirTemp("", "genexports")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	imports := make(map[string]bool)
	for i, spec := range append(specs, docSpecs...) {
		isDoc := i >= len(specs)
		for _, action := range actions {
			target := filepath.Join(tmp, action)
			env := play.Run(play.Config{Action: action, Spec: spec, Out: target})
			if !env.OK && isDoc {
				continue
			}
			if !env.OK {
				return nil, fmt.Errorf("%s %s: %v", action, spec, env.Diagnostics)
			}
			if err := scan(target, imports); err != nil {
				return nil, err
			}
		}
	}

	return imports, nil
}

// scan adds the non-local imports of the Go files below dir to imports.
func scan(dir string, imports map[string]bool) error {
	fset := token.NewFileSet()

	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		f, err := parser.ParseFile(fset, p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			ip, _ := strconv.Unquote(imp.Path.Value)
			if ip != play.DefaultModule && !strings.HasPrefix(ip, play.DefaultModule+"/") {
				imports[ip] = true
			}
		}

		return nil
	})
}

// write loads paths and writes the export data of each into a zip at out.
func write(out string, paths []string) error {
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes}, paths...)
	if err != nil {
		return err
	}

	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			return fmt.Errorf("%s: %w", pkg.PkgPath, pkg.Errors[0])
		}
		w, err := zw.Create(pkg.PkgPath)
		if err != nil {
			return err
		}
		if err := gcexportdata.Write(w, nil, pkg.Types); err != nil {
			return fmt.Errorf("%s: %w", pkg.PkgPath, err)
		}
	}

	return zw.Close()
}
