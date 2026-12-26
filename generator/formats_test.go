// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestStrfmtFormats covers the formats of the strfmt Default registry that come with their own Go type: schemas and
// simple types resolve them the same way, with or without dashes in the format name.
func TestStrfmtFormats(t *testing.T) {
	t.Parallel()

	const jazon = `{"swagger":"2.0","info":{"title":"x","version":"1"},"paths":{}}`
	doc, err := loads.Embedded([]byte(jazon), []byte(jazon))
	require.NoError(t, err)
	r := newTypeResolver("models", doc, opts(t))

	for _, tc := range []struct {
		format   string
		goType   string
		isScalar bool
	}{
		{format: "uuid7", goType: "strfmt.UUID7", isScalar: true},
		{format: "cidr", goType: "strfmt.CIDR", isScalar: true},
		{format: "currency", goType: "strfmt.Currency"},
		{format: "country", goType: "strfmt.Country"},
		{format: "ulid", goType: "strfmt.ULID"},
		{format: "duration-human", goType: "strfmt.Duration", isScalar: true},
		{format: "durationhuman", goType: "strfmt.Duration", isScalar: true},
		{format: "duration-iso8601", goType: "strfmt.DurationISO8601", isScalar: true},
		{format: "durationiso8601", goType: "strfmt.DurationISO8601", isScalar: true},
		{format: "date-time", goType: "strfmt.DateTime"},
	} {
		t.Run(tc.format, func(t *testing.T) {
			t.Parallel()

			check := func(t *testing.T, resolved resolvedType) {
				t.Helper()
				assert.EqualT(t, tc.goType, resolved.GoType)
				assert.TrueT(t, resolved.IsCustomFormatter)
				assert.EqualT(t, tc.isScalar, resolved.IsScalar)
				assert.NotEmpty(t, zeroes[tc.goType])
			}

			schema := new(spec.Schema).Typed("string", tc.format)
			resolved, err := r.ResolveSchema(schema, true, true)
			require.NoError(t, err)
			check(t, resolved)

			check(t, simpleResolvedType(newDiagnostics(func(Diagnostic) {}), "string", tc.format, nil, &spec.CommonValidations{}))
		})
	}
}
