// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"math/big"
	"net/netip"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// optsWithRegistered returns options with the entries of a configuration file, on top of formats that Go code registers.
func optsWithRegistered(t *testing.T, entries string) (*GenOpts, *[]Diagnostic) {
	t.Helper()

	o := optsWithFormats(t, "formats: ["+entries+"]")
	WithFormats(func(registry strfmt.ExtendedRegistry) error {
		registry.Add("host-name-ip", new(netip.Addr), strfmt.IsHostname)
		registry.Add("mail", new(strfmt.Email), strfmt.IsEmail)
		if err := registry.AddNumber(integer, "count", new(strfmt.BigInt), strfmt.IsBigInt); err != nil {
			return err
		}

		return registry.AddNumber(integer, "total", new(big.Int), strfmt.IsBigInt)
	})(o)

	var reported []Diagnostic
	o.OnDiagnostic = func(d Diagnostic) {
		if d.Code == CodeRegisteredFormat {
			reported = append(reported, d)
		}
	}

	return o, &reported
}

func TestRegisteredFormats_Complete(t *testing.T) {
	t.Parallel()

	const (
		strfmtPkg = "package: github.com/go-openapi/strfmt"
		count     = "format: count, type: integer, go_type: BigInt, " + strfmtPkg
		omits     = ": the configuration file omits keys, set from the registered Go type "
	)

	for name, tc := range map[string]struct {
		entry string
		want  strfmt.GoFormat
		info  string // empty for no diagnostic
	}{
		"methods": {
			entry: count,
			want: strfmt.GoFormat{
				Format: "count", GoType: "BigInt", Zero: "BigInt{}", Ordered: strfmt.OrderedCmp, MultipleOf: strfmt.MultipleOfMethod,
				Validator: "IsBigInt",
			},
			info: `format "count"` + omits + "github.com/go-openapi/strfmt.BigInt: ordered: cmp, multiple_of: method, validator: IsBigInt",
		},
		"some keys, and another zero and validator": {
			entry: count + ", underlying: other, ordered: cmp, zero: 'BigInt{ }', validator: IsCount",
			want: strfmt.GoFormat{
				Format: "count", GoType: "BigInt", Zero: "BigInt{ }", Ordered: strfmt.OrderedCmp, MultipleOf: strfmt.MultipleOfMethod,
				Validator: "IsCount",
			},
			info: `format "count"` + omits + "github.com/go-openapi/strfmt.BigInt: multiple_of: method",
		},
		"all the keys": {
			entry: count + ", ordered: cmp, multiple_of: method, validator: IsBigInt",
			want: strfmt.GoFormat{
				Format: "count", GoType: "BigInt", Zero: "BigInt{}", Ordered: strfmt.OrderedCmp, MultipleOf: strfmt.MultipleOfMethod,
				Validator: "IsBigInt",
			},
		},
		"pointer method": {
			entry: "format: total, type: integer, go_type: Int, package: math/big",
			want:  strfmt.GoFormat{Format: "total", GoType: "Int", Zero: "Int{}", Ordered: strfmt.OrderedCmpPointer, Validator: "IsBigInt"},
			info:  `format "total"` + omits + "math/big.Int: ordered: cmp_pointer, validator: IsBigInt",
		},
		"string": {
			entry: "format: mail, type: string, go_type: Email, " + strfmtPkg,
			want: strfmt.GoFormat{
				Format: "mail", GoType: "Email", Zero: `Email("")`, Underlying: strfmt.UnderlyingString, Validator: "IsEmail",
			},
			info: `format "mail"` + omits + "github.com/go-openapi/strfmt.Email: underlying: string, validator: IsEmail",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			o, reported := optsWithRegistered(t, "{"+tc.entry+"}")
			require.NoError(t, o.Seed())
			swaggerType := integer
			if tc.want.Format == "mail" {
				swaggerType = str
			}
			got, ok := o.formatRegistry().GoFormat(swaggerType, tc.want.Format)
			require.TrueT(t, ok)
			got = strfmt.GoFormat{
				Format: got.Format, GoType: got.GoType, Zero: got.Zero, Underlying: got.Underlying, Ordered: got.Ordered,
				MultipleOf: got.MultipleOf, Validator: got.Validator,
			}
			assert.Equal(t, tc.want, got)

			if tc.info == "" {
				assert.Empty(t, *reported)

				return
			}
			assert.Equal(t, []Diagnostic{{Severity: SeverityInfo, Code: CodeRegisteredFormat, Message: tc.info}}, *reported)
		})
	}
}

func TestRegisteredFormats_Mismatch(t *testing.T) {
	t.Parallel()

	const count = "format: count, go_type: BigInt, package: github.com/go-openapi/strfmt"
	for name, tc := range map[string]struct {
		entry string
		want  []string
	}{
		"type":       {count + ", type: number", []string{`type is "number", but the Go type github.com/go-openapi/strfmt.BigInt is registered for "integer"`}},
		"ordered":    {count + ", type: integer, ordered: none", []string{`ordered is "none", but should be "cmp"`}},
		"underlying": {count + ", type: integer, underlying: integer", []string{`underlying is "integer", but should be "other"`}},
		"unknown":    {count + ", type: integer, multiple_of: mod", []string{`multiple_of is "mod", but should be "method"`}},
		"several": {count + ", type: integer, ordered: cmp_pointer, multiple_of: none", []string{
			"the registered Go type github.com/go-openapi/strfmt.BigInt",
			`ordered is "cmp_pointer", but should be "cmp"; multiple_of is "none", but should be "method"`,
		}},
		"no method": {
			"format: total, type: integer, go_type: Int, package: math/big, multiple_of: method",
			[]string{`multiple_of is "method", but should be "none"`},
		},
		"format of strfmt": {
			"format: date, type: string, go_type: Date, package: github.com/go-openapi/strfmt, underlying: string",
			[]string{`underlying is "string", but should be "other"`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			o, _ := optsWithRegistered(t, "{"+tc.entry+"}")
			err := o.Seed()
			require.ErrorIs(t, err, errFormatConfig)
			for _, want := range tc.want {
				require.ErrorContains(t, err, want)
			}
		})
	}
}

func TestRegisteredFormats_OtherGoType(t *testing.T) {
	t.Parallel()

	o, reported := optsWithRegistered(t, `{format: hostnameip, type: string, go_type: Host, package: example.com/custom},
		{format: date, type: string, go_type: Day, package: example.com/custom}`)
	require.NoError(t, o.Seed())
	got, ok := o.formatRegistry().GoFormat(str, "hostnameip")
	require.TrueT(t, ok)
	assert.EqualT(t, "Host", got.GoType)
	assert.Empty(t, got.Validator, "the registered validator is for the other Go type")

	assert.Equal(t, []Diagnostic{{
		Severity: SeverityWarning, Code: CodeRegisteredFormat,
		Message: `format "hostnameip": generated code uses example.com/custom.Host from the configuration file, ` +
			`but the spec is validated with the registered Go type net/netip.Addr`,
	}}, *reported, "date is a format of strfmt, which nothing registers here")
}
