// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"net/url"
	"strings"
	"testing"

	"github.com/go-openapi/codegen/gentesting"
)

// URLBuilder checks a generated URL builder, such as GetPetURL: the URL it builds from the fields a test sets.
//
// Every assertion starts from a new value with the fields set by [URLBuilder.With], reports a failure with t.Errorf,
// and returns false; it returns true when the check holds.
type URLBuilder struct {
	entry    gentesting.Entry
	fields   []urlField
	basePath *string
}

type urlField struct {
	name  string
	value any
}

// URL returns the checks of the URL builder name in the operations package pkg, such as restapi/operations/pets.
func URL(t *testing.T, pkg *gentesting.Package, name string) *URLBuilder {
	t.Helper()

	entry, ok := pkg.Type(name)
	if !ok {
		t.Fatalf("gentest: no URL builder %s in %s", name, pkg.Path)
	}

	return &URLBuilder{entry: entry}
}

// With returns a copy of the builder with the field name set to v, converted to the type of the field:
// With("SiInt", []int64{1, 2}), With("Verbose", true) for a *bool.
func (u *URLBuilder) With(name string, v any) *URLBuilder {
	c := *u
	c.fields = append(append([]urlField(nil), u.fields...), urlField{name: name, value: v})

	return &c
}

// WithBasePath returns a copy of the builder that calls the generated WithBasePath(bp).
func (u *URLBuilder) WithBasePath(bp string) *URLBuilder {
	c := *u
	c.basePath = &bp

	return &c
}

// Builds checks that the builder builds want, such as "/api/pets/5?verbose=true".
//
// The paths compare as written; the queries compare as parsed values, as for [gentesting.Request].
// Write want unescaped where url.Parse accepts it: "?siInt=1|2&siString=a,b".
func (u *URLBuilder) Builds(t *testing.T, want string) bool {
	t.Helper()

	wantURL, err := url.Parse(want)
	if err != nil {
		t.Fatalf("gentest: %q: %v", want, err)
	}

	got, err := u.build(t)
	if err != nil {
		t.Errorf("gentest: %s%s: %v", u.entry.Symbol().Name, u.describe(), err)

		return false
	}

	wantQuery := wantURL.Query()
	if wantURL.RawQuery == "" {
		wantQuery = url.Values{}
	}

	return gentesting.Request{Path: wantURL.Path, Query: wantQuery}.
		Assert(prefixT{T: t, prefix: u.entry.Symbol().Name + u.describe() + ": "}, gentesting.Recorded{Path: got.Path, RawQuery: got.RawQuery})
}

// Fails checks that Build returns an error that contains substr, such as "siString is required".
func (u *URLBuilder) Fails(t *testing.T, substr string) bool {
	t.Helper()

	got, err := u.build(t)
	switch {
	case err == nil:
		t.Errorf("gentest: %s%s built %s, want an error containing %q", u.entry.Symbol().Name, u.describe(), got, substr)

		return false
	case !strings.Contains(err.Error(), substr):
		t.Errorf("gentest: %s%s: %v, want an error containing %q", u.entry.Symbol().Name, u.describe(), err, substr)

		return false
	default:
		return true
	}
}

// build sets the fields on a new value, and calls Build. It fails t when a field cannot be set.
func (u *URLBuilder) build(t *testing.T) (*url.URL, error) {
	t.Helper()

	value := u.entry.New()
	for _, f := range u.fields {
		if err := value.SetField(f.name, f.value); err != nil {
			t.Fatalf("gentest: %v", err)
		}
	}

	if u.basePath != nil {
		call(t, value, "WithBasePath", *u.basePath)
	}

	results := call(t, value, "Build")
	got, _ := gentesting.As[*url.URL](results[0])
	errResult, _ := gentesting.As[error](results[1])

	return got, errResult
}

func (u *URLBuilder) describe() string {
	if len(u.fields) == 0 && u.basePath == nil {
		return ""
	}

	parts := make([]string, 0, len(u.fields)+1)
	for _, f := range u.fields {
		parts = append(parts, f.name)
	}

	if u.basePath != nil {
		parts = append(parts, "base path "+*u.basePath)
	}

	return " with " + strings.Join(parts, ", ")
}

// call calls the method name of the entry with args, and fails t when it cannot.
func call(t *testing.T, e gentesting.Entry, name string, args ...any) []gentesting.Entry {
	t.Helper()

	m, ok := e.Method(name)
	if !ok {
		t.Fatalf("gentest: %s has no method %s", e.Symbol(), name)
	}

	results, err := m.Call(args...)
	if err != nil {
		t.Fatalf("gentest: %v", err)
	}

	return results
}

// prefixT puts prefix ahead of each failure message of t.
type prefixT struct {
	*testing.T

	prefix string
}

func (p prefixT) Errorf(format string, args ...any) {
	p.Helper()
	p.T.Errorf(p.prefix+format, args...)
}
