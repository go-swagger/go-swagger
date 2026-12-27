// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

// The generated client calls the generated server with strfmt.BigInt and strfmt.BigFloat in every position.
func TestNumberFormats_Build(t *testing.T) {
	t.Parallel()

	const fixtures = "../testdata/enhancements/number-formats"
	e2e, err := os.ReadFile(filepath.Join(fixtures, "e2e.go.txt"))
	require.NoError(t, err)

	for name, withEnumTypes := range map[string]bool{"default": false, "with enum types": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			target := filepath.Join(t.TempDir(), "numbers")
			require.NoError(t, os.Mkdir(target, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(target, "go.mod"), []byte("module example.com/numbers\n\ngo 1.26\n"), 0o600))

			for _, preset := range []Option{ForServer(), ForClient()} {
				o := NewGenOpts(preset, WithSpec(filepath.Join(fixtures, "swagger.yaml")), WithTarget(target))
				o.ValidateSpec = true
				o.ValidationConstants = !withEnumTypes
				o.WantsEnumTypes = withEnumTypes
				if o.IsClient {
					require.NoError(t, GenerateClient("numbers", nil, nil, o))
				} else {
					require.NoError(t, GenerateServer("numbers", nil, nil, o))
				}
			}

			if !withEnumTypes { // the test sets parameters without the enum types
				require.NoError(t, os.WriteFile(filepath.Join(target, "e2e_test.go"), e2e, 0o600)) //nolint:gosec // both paths belong to the test
			}
			gentest.GoModTidy(target)(t)
			gentest.GoExecInDir(target, "vet", "./...")(t)
			gentest.GoExecInDir(target, "test", "./...")(t)
		})
	}
}

// A type of another package, whose methods take a pointer.
func TestNumberFormats_BuildPointerMethods(t *testing.T) {
	t.Parallel()

	registry := stubRegistry{
		ExtendedRegistry: new(GenOpts).formatRegistry(),
		described: strfmt.GoFormat{
			Format: "bigint", SwaggerType: integer, GoType: "Int", PkgPath: "math/big", PkgName: "big",
			Underlying: strfmt.UnderlyingOther, Zero: "Int{}", Ordered: strfmt.OrderedCmpPointer, Registered: true,
		},
	}
	target := filepath.Join(t.TempDir(), "numbers")
	require.NoError(t, os.Mkdir(target, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(target, "go.mod"), []byte("module example.com/numbers\n\ngo 1.26\n"), 0o600))
	for _, preset := range []Option{ForServer(), ForClient()} {
		o := NewGenOpts(preset, WithSpec("../testdata/enhancements/number-formats/swagger.yaml"), WithTarget(target))
		o.formats = registry
		if o.IsClient {
			require.NoError(t, GenerateClient("numbers", nil, nil, o))
		} else {
			require.NoError(t, GenerateServer("numbers", nil, nil, o))
		}
	}
	gentest.GoModTidy(target)(t)
	gentest.GoExecInDir(target, "vet", "./...")(t)
}

func TestNumberBounds(t *testing.T) {
	t.Parallel()

	integers := describe(integer, "bigint")
	numbers := describe(number, "bigfloat")
	assert.Equal(t, numberBound{Text: "1"}, integers.MaximumBound(1.5, true))
	assert.Equal(t, numberBound{Text: "2"}, integers.MinimumBound(1.5, true))
	assert.Equal(t, numberBound{Text: "0"}, integers.MinimumBound(-0.5, false))
	assert.Equal(t, numberBound{Text: "2", Exclusive: true}, integers.MaximumBound(2, true))
	assert.Equal(t, numberBound{Text: "1000000000000000000000000000000"}, integers.MaximumBound(1e30, false))
	assert.Equal(t, numberBound{Text: "1.5", Exclusive: true}, numbers.MaximumBound(1.5, true))
	assert.Equal(t, numberBound{Text: "1e-07"}, numbers.MinimumBound(1e-7, false))

	for factor, want := range map[float64]string{5: "5", 2.5: "5", 0.4: "2", 0.5: "", 1: "", 1e30: "1000000000000000000000000000000"} {
		assert.EqualT(t, want, integers.MultipleOfFactor(factor))
	}

	bound, half := 1.5, 0.5
	assert.EqualT(t, `"1.5"`, numbers.maximumLiteral(&bound, true, "strfmt.BigFloat"))
	assert.EqualT(t, `"1"`, integers.maximumLiteral(&bound, true, "strfmt.BigInt"))
	assert.EqualT(t, `"2"`, integers.minimumLiteral(&bound, true, "strfmt.BigInt"))
	assert.EqualT(t, `"3"`, integers.multipleOfLiteral(&bound, "strfmt.BigInt"))
	assert.Empty(t, integers.multipleOfLiteral(&half, "strfmt.BigInt")) // nothing to check
	assert.Empty(t, integers.minimumLiteral(nil, false, "strfmt.BigInt"))
	assert.EqualT(t, "1.5", resolvedType{}.maximumLiteral(&bound, false, "float64"))

	assert.EqualT(t, "0.01", numbers.MultipleOfFactor(0.01))
	assert.EqualT(t, "1", numbers.MultipleOfFactor(1))
}

func TestGuardNumberFormat(t *testing.T) {
	t.Parallel()

	bounds := func() *spec.Schema {
		return new(spec.Schema).WithMinimum(1, false).WithMaximum(3, false).WithMultipleOf(2)
	}

	for _, tc := range []struct {
		ordered    strfmt.Ordering
		multipleOf strfmt.Divisibility
		skipped    int
	}{
		{strfmt.OrderedNative, strfmt.MultipleOfNative, 0},
		{strfmt.OrderedCmp, strfmt.MultipleOfMethod, 0},
		{strfmt.OrderedCmpPointer, strfmt.MultipleOfNone, 1},
		{strfmt.OrderedNone, strfmt.MultipleOfMethodPointer, 2},
		{strfmt.OrderedNone, strfmt.MultipleOfNone, 3},
	} {
		var reported []Diagnostic
		resolved := resolvedType{goFormat: &strfmt.GoFormat{Format: "x", SwaggerType: number, Ordered: tc.ordered, MultipleOf: tc.multipleOf}}
		schema := bounds()
		guardNumberFormat(newDiagnostics(func(d Diagnostic) { reported = append(reported, d) }), resolved, schema)
		assert.Lenf(t, reported, tc.skipped, "%v", tc.ordered)
		assert.EqualT(t, tc.multipleOf != strfmt.MultipleOfNone, schema.MultipleOf != nil)
		assert.EqualT(t, tc.ordered != strfmt.OrderedNone, schema.Minimum != nil)
	}
}

func describe(swaggerType, format string) resolvedType {
	return simpleResolvedType(newDiagnostics(nil), goFormats{registry: new(GenOpts).formatRegistry()}, swaggerType, format, nil, &spec.CommonValidations{})
}
