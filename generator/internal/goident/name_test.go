// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package goident

import (
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-swagger/go-swagger/generator/internal/extensions"
	"github.com/go-swagger/go-swagger/generator/internal/naming"
)

func testNameMangler() naming.Mangler {
	return naming.NewLegacy()
}

func TestExportName_Explicit(t *testing.T) {
	t.Parallel()

	mangler := testNameMangler()

	cases := []struct {
		name     string
		raw      string
		explicit bool
		want     string
	}{
		{
			name:     "preserves intentional casing from x-go-name",
			raw:      "NoTls",
			explicit: true,
			want:     "NoTls",
		},
		{
			name:     "exports lowercase explicit name without initialism rewrite",
			raw:      "noTls",
			explicit: true,
			want:     "NoTls",
		},
		{
			name:     "preserves VmId",
			raw:      "VmId",
			explicit: true,
			want:     "VmId",
		},
		{
			name:     "preserves all-caps explicit acronym",
			raw:      "ID",
			explicit: true,
			want:     "ID",
		},
		{
			name:     "empty raw name becomes Empty",
			raw:      "",
			explicit: true,
			want:     "Empty",
		},
		{
			name:     "special prefix uses PrefixForName",
			raw:      "-myField",
			explicit: true,
			want:     naming.PrefixForName("-myField"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := ExportName(tc.raw, tc.explicit, mangler)
			assert.EqualT(t, tc.want, got)
		})
	}
}

func TestExportName_Implicit(t *testing.T) {
	t.Parallel()

	mangler := testNameMangler()

	cases := []struct {
		name string
		raw  string
	}{
		{name: "swagger property key", raw: "backend_tls_skip_verify"},
		{name: "camelCase property key", raw: "vmId"},
		{name: "snake_case property key", raw: "record_id"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			want := mangler.GoName(mangler.GoName(tc.raw))
			got := ExportName(tc.raw, false, mangler)
			assert.EqualT(t, want, got)
		})
	}
}

func TestSchemaName(t *testing.T) {
	t.Parallel()

	mangler := testNameMangler()

	cases := []struct {
		name     string
		fallback string
		schema   func() *spec.Schema
		want     string
	}{
		{
			name:     "x-go-name overrides fallback and skips initialisms",
			fallback: "backendTlsSkipVerify",
			schema: func() *spec.Schema {
				sch := spec.Schema{}
				sch.AddExtension(extensions.GoName, "NoTls")
				return &sch
			},
			want: "NoTls",
		},
		{
			name:     "x-go-name exports lowercase value",
			fallback: "vmId",
			schema: func() *spec.Schema {
				sch := spec.Schema{}
				sch.AddExtension(extensions.GoName, "VmId")
				return &sch
			},
			want: "VmId",
		},
		{
			name:     "x-go-name preserves acronym casing",
			fallback: "recordId",
			schema: func() *spec.Schema {
				sch := spec.Schema{}
				sch.AddExtension(extensions.GoName, "ID")
				return &sch
			},
			want: "ID",
		},
		{
			name:     "without x-go-name uses normal mangling",
			fallback: "backend_tls_skip_verify",
			schema: func() *spec.Schema {
				return &spec.Schema{}
			},
			want: mangler.GoName(mangler.GoName("backend_tls_skip_verify")),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sch := tc.schema()
			require.NotNil(t, sch)

			got := SchemaName(sch, tc.fallback, mangler)
			assert.EqualT(t, tc.want, got)
		})
	}
}

func TestExtensionNameOrError_InvalidType(t *testing.T) {
	t.Parallel()

	param := spec.Parameter{}
	param.Extensions = spec.Extensions{extensions.GoName: []any{"not", "a", "string"}}

	_, err := ExtensionNameOrError(param.Extensions, "fallback", testNameMangler())
	require.Error(t, err)
	assert.StringContainsT(t, err.Error(), `must be a string`)
}

func TestExtensionName_InvalidTypeFallsBack(t *testing.T) {
	t.Parallel()

	mangler := testNameMangler()
	ext := spec.Extensions{extensions.GoName: []any{"not", "a", "string"}}
	want := mangler.GoName(mangler.GoName("backend_tls_skip_verify"))

	got := ExtensionName(ext, "backend_tls_skip_verify", mangler)
	assert.EqualT(t, want, got)
}

func TestSchemaName_InvalidTypeFallsBack(t *testing.T) {
	t.Parallel()

	mangler := testNameMangler()
	sch := spec.Schema{}
	sch.AddExtension(extensions.GoName, 42)
	want := mangler.GoName(mangler.GoName("plain_tls_flag"))

	got := SchemaName(&sch, "plain_tls_flag", mangler)
	assert.EqualT(t, want, got)
}
