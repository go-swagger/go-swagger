// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package linked

import (
	"errors"
	"testing"
	"text/template"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

//nolint:paralleltest // Set changes a package variable
func TestPackages(t *testing.T) {
	t.Cleanup(func() { Set() })

	assert.Empty(t, Packages())
	assert.Empty(t, Formats())
	assert.Empty(t, Funcs())

	failure := errors.New("no database")
	Set(
		Package{Path: "example.com/formats", RegisterFormats: func(strfmt.ExtendedRegistry) error { return failure }},
		Package{Path: "example.com/funcs", AddFuncs: func(funcs template.FuncMap) { funcs["one"] = func() int { return 1 } }},
	)

	assert.Len(t, Packages(), 2)
	require.Len(t, Formats(), 1)
	err := Formats()[0](nil)
	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "example.com/formats")

	require.Len(t, Funcs(), 1)
	funcs := make(template.FuncMap)
	Funcs()[0](funcs)
	assert.MapContainsT(t, funcs, "one")
}
