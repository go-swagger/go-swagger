// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package gentest

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/go-openapi/codegen/gentesting"
	oaerrors "github.com/go-openapi/errors"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/require"
)

// Model returns the contract of the generated model name in pkg, validated with its Validate(strfmt.Registry) method.
func Model(t *testing.T, pkg *gentesting.Package, name string) *gentesting.Model {
	t.Helper()

	entry, ok := pkg.Type(name)
	require.Truef(t, ok, "no model %s in %s", name, pkg.Path)

	return gentesting.NewModel(entry, gentesting.WithValidator(Validator(strfmt.Default)))
}

// validatable is the Validate method go-swagger generates on every model.
type validatable interface {
	Validate(formats strfmt.Registry) error
}

// Validator calls the generated Validate(strfmt.Registry) method of a model.
//
// It returns an error when the model has no such method: go-swagger generates one for every model.
func Validator(reg strfmt.Registry) gentesting.Validator {
	return func(e gentesting.Entry) error {
		v, ok := gentesting.As[validatable](e)
		if !ok {
			return fmt.Errorf("%s has no Validate(strfmt.Registry) method", e.Symbol())
		}

		return v.Validate(reg)
	}
}

// Validations returns every [oaerrors.Validation] in the error tree of err, composite errors included.
func Validations(err error) []*oaerrors.Validation {
	var found []*oaerrors.Validation

	var walk func(error)
	walk = func(e error) {
		if v, ok := e.(*oaerrors.Validation); ok { //nolint:errorlint // the walk visits each node of the tree itself
			found = append(found, v)
		}

		switch u := e.(type) { //nolint:errorlint // the walk visits each node of the tree itself
		case interface{ Unwrap() []error }:
			for _, inner := range u.Unwrap() {
				walk(inner)
			}
		case interface{ Unwrap() error }:
			if inner := u.Unwrap(); inner != nil {
				walk(inner)
			}
		}
	}
	walk(err)

	return found
}

// ValidationErrorMatcher matches a rejection that holds a validation error with a code, and optionally a path.
type ValidationErrorMatcher struct {
	code int32
	path *string
}

// ValidationError matches a rejection that holds a validation error with this code, such as [oaerrors.TooShortFailCode].
func ValidationError(code int32) ValidationErrorMatcher { return ValidationErrorMatcher{code: code} }

// At requires the validation error to be on this path, such as "tags.1". The root of a named type is "".
func (m ValidationErrorMatcher) At(path string) ValidationErrorMatcher {
	m.path = &path

	return m
}

// Match returns nil when err holds a matching validation error, otherwise the validation errors it holds.
func (m ValidationErrorMatcher) Match(err error) error {
	found := Validations(err)
	for _, v := range found {
		if v.Code() == m.code && (m.path == nil || v.Name == *m.path) {
			return nil
		}
	}

	if len(found) == 0 {
		return errors.New("no validation error")
	}

	got := make([]string, 0, len(found))
	for _, v := range found {
		got = append(got, fmt.Sprintf("%d at %q", v.Code(), v.Name))
	}

	return fmt.Errorf("got %s", strings.Join(got, ", "))
}

// String describes the expected validation error.
func (m ValidationErrorMatcher) String() string {
	if m.path == nil {
		return fmt.Sprintf("validation code %d", m.code)
	}

	return fmt.Sprintf("validation code %d at %q", m.code, *m.path)
}
