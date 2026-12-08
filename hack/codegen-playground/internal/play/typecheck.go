// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package play

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/gcexportdata"
)

// typecheck type-checks the Go packages below out, whose module path is module.
//
// Generated packages are checked from source. Every other import resolves from the export data zip only. An import
// the zip does not cover is listed in [Build.NotChecked], and the errors it causes are not counted: they are errors
// in files that import it, or that import a generated package which does.
func typecheck(out, module string, exports []byte) (Build, []Diagnostic) {
	zr, err := zip.NewReader(bytes.NewReader(exports), int64(len(exports)))
	if err != nil {
		return Build{Reason: "unreadable export data: " + err.Error()}, nil
	}

	c := &checker{
		fset:    token.NewFileSet(),
		out:     out,
		module:  module,
		exports: make(map[string]*zip.File, len(zr.File)),
		shared:  make(map[string]*types.Package),
		local:   make(map[string]*localPackage),
		missing: make(map[string]bool),
	}
	for _, f := range zr.File {
		c.exports[f.Name] = f
	}

	for _, p := range c.packagePaths() {
		c.checkLocal(p)
	}

	build := Build{Checked: true, Packages: len(c.local)}
	for p := range c.missing {
		build.NotChecked = append(build.NotChecked, p)
	}
	sort.Strings(build.NotChecked)

	var diags []Diagnostic
	for _, lp := range c.local {
		for _, e := range lp.errs {
			d := c.diagnostic(e)
			if c.fileTainted(lp, d.File) {
				continue
			}
			diags = append(diags, d)
		}
	}
	sort.Slice(diags, func(i, j int) bool {
		if diags[i].File != diags[j].File {
			return diags[i].File < diags[j].File
		}

		return diags[i].Line < diags[j].Line
	})
	build.OK = len(diags) == 0

	return build, diags
}

type localPackage struct {
	pkg     *types.Package
	files   map[string]*ast.File // by path relative to out
	errs    []error
	done    bool
	tainted bool // imports, directly or not, a package with no export data
}

type checker struct {
	fset    *token.FileSet
	out     string
	module  string
	exports map[string]*zip.File
	shared  map[string]*types.Package // read from export data, shared across reads
	local   map[string]*localPackage  // checked from source
	missing map[string]bool           // imports with no export data
}

// Import implements [types.Importer].
func (c *checker) Import(p string) (*types.Package, error) {
	if c.isLocal(p) {
		lp := c.checkLocal(p)
		if lp.pkg == nil {
			return nil, fmt.Errorf("could not check %q", p)
		}

		return lp.pkg, nil
	}

	if pkg, ok := c.shared[p]; ok && pkg.Complete() {
		return pkg, nil
	}

	f, ok := c.exports[p]
	if !ok {
		c.missing[p] = true
		return nil, fmt.Errorf("no export data for %q", p)
	}

	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}

	return gcexportdata.Read(bytes.NewReader(data), c.fset, c.shared, p)
}

func (c *checker) isLocal(p string) bool {
	return p == c.module || strings.HasPrefix(p, c.module+"/")
}

// checkLocal type-checks a generated package from its source files.
func (c *checker) checkLocal(p string) *localPackage {
	if lp, ok := c.local[p]; ok {
		return lp // done, or being checked: an import cycle, which the type checker reports
	}

	lp := &localPackage{files: make(map[string]*ast.File)}
	c.local[p] = lp

	dir := filepath.Join(c.out, filepath.FromSlash(strings.TrimPrefix(strings.TrimPrefix(p, c.module), "/")))
	entries, err := os.ReadDir(dir)
	if err != nil {
		lp.errs = append(lp.errs, err)
		lp.done = true

		return lp
	}

	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(c.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			lp.errs = append(lp.errs, err)
			continue
		}
		rel, _ := filepath.Rel(c.out, filepath.Join(dir, name))
		lp.files[filepath.ToSlash(rel)] = f
		files = append(files, f)
	}

	conf := types.Config{
		Importer: c,
		Error:    func(err error) { lp.errs = append(lp.errs, err) },
	}
	lp.pkg, _ = conf.Check(p, c.fset, files, nil)
	lp.done = true

	for _, f := range files {
		for _, imp := range f.Imports {
			ip, _ := strconv.Unquote(imp.Path.Value)
			if c.missing[ip] || (c.isLocal(ip) && c.local[ip] != nil && c.local[ip].tainted) {
				lp.tainted = true
			}
		}
	}

	return lp
}

// fileTainted reports whether the errors of file are caused by an import with no export data.
func (c *checker) fileTainted(lp *localPackage, file string) bool {
	f, ok := lp.files[file]
	if !ok {
		return false
	}
	for _, imp := range f.Imports {
		ip, _ := strconv.Unquote(imp.Path.Value)
		if c.missing[ip] {
			return true
		}
		if c.isLocal(ip) {
			if dep := c.local[ip]; dep != nil && dep.tainted {
				return true
			}
		}
	}

	return false
}

// packagePaths returns the import paths of the directories below out that hold Go files.
func (c *checker) packagePaths() []string {
	seen := make(map[string]bool)
	_ = filepath.WalkDir(c.out, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil //nolint:nilerr // an unreadable entry is left out of the check
		}
		rel, _ := filepath.Rel(c.out, filepath.Dir(p))
		ip := c.module
		if rel != "." {
			ip = path.Join(c.module, filepath.ToSlash(rel))
		}
		seen[ip] = true

		return nil
	})

	paths := make([]string, 0, len(seen))
	for p := range seen {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	return paths
}

// diagnostic turns a type checker or parser error into a diagnostic with a path relative to out.
func (c *checker) diagnostic(err error) Diagnostic {
	d := Diagnostic{Severity: SeverityError, Source: SourceTypecheck, Message: err.Error()}

	var pos token.Position
	if terr, ok := errors.AsType[types.Error](err); ok {
		pos = terr.Fset.Position(terr.Pos)
		d.Message = terr.Msg
	}
	if serr, ok := errors.AsType[scanner.ErrorList](err); ok && len(serr) > 0 {
		pos = serr[0].Pos
		d.Message = serr[0].Msg
	}
	if pos.Filename == "" {
		return d
	}

	rel, rerr := filepath.Rel(c.out, pos.Filename)
	if rerr != nil {
		rel = pos.Filename
	}
	d.File = filepath.ToSlash(rel)
	d.Line = pos.Line
	d.Col = pos.Column

	return d
}
