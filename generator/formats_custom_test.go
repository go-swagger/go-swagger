// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestNormalizeFormats(t *testing.T) {
	t.Parallel()

	got, err := normalizeFormats(FormatMappings{
		"decimal": {Type: "number", GoType: "Decimal", Import: "example.com/decimal"},
	})
	require.NoError(t, err)
	assert.Equal(t, "Decimal", got["decimal"].GoType)

	_, err = normalizeFormats(FormatMappings{
		"decimal": {Type: "object", GoType: "Decimal"},
	})
	require.Error(t, err)
}

func TestGenerateModels_CustomFormat_Issue732(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	gentest.GoModInit(target)(t)

	opts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/732/fixture-732.yaml"), WithTarget(target))
	opts.ExcludeSpec = true
	opts.Formats = FormatMappings{
		"decimal":  {Type: "number", GoType: "Decimal", Import: "example.com/decimal"},
		"currency": {Type: "string", GoType: "strfmt.Currency"},
	}
	require.NoError(t, GenerateModels(nil, opts))

	src, err := os.ReadFile(filepath.Join(target, defaultModelPackage, "money.go"))
	require.NoError(t, err)
	code := string(src)
	assertInCode(t, "decimal.Decimal", code)
	assertInCode(t, "strfmt.Currency", code)
	assertInCode(t, "example.com/decimal", code)
	assertNotInCode(t, "Amount float64", code)
}
