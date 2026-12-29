// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"strings"
	"testing"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// operationsSpec returns a spec with GET operations, given as "path operationId" or "path".
func operationsSpec(t *testing.T, operations ...string) *analysis.Spec {
	t.Helper()

	var paths strings.Builder
	for i, operation := range operations {
		if i > 0 {
			paths.WriteString(",")
		}
		pth, id, _ := strings.Cut(operation, " ")
		paths.WriteString(`"` + pth + `": {"get": {"operationId": "` + id + `", "responses": {"200": {"description": "ok"}}}}`)
	}

	doc, err := loads.Analyzed([]byte(`{"swagger": "2.0", "info": {"title": "t", "version": "1"}, "paths": {`+paths.String()+`}}`), "")
	require.NoError(t, err)

	return analysis.New(doc.Spec())
}

func TestGatherOperationsNames(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		operations []string
		selected   []string
		want       map[string]string // path by name
		warnings   int
	}{
		{
			name:       "generated name taken by an earlier operationId",
			operations: []string{"/a GetItems", "/items"},
			want:       map[string]string{"GetItems": "/a", "GetItems2": "/items"},
			warnings:   1,
		},
		{
			name:       "generated name taken by a later operationId",
			operations: []string{"/zoo GetItems", "/items"},
			want:       map[string]string{"GetItems": "/items", "GetZoo": "/zoo"},
		},
		{
			name:       "paths with the same generated name",
			operations: []string{"/a_b", "/a-b", "/a/{b}"},
			want:       map[string]string{"GetAB": "/a-b", "GetAB2": "/a/{b}", "GetAB3": "/a_b"},
			warnings:   2,
		},
		{
			name:       "fallback of a duplicate operationId taken",
			operations: []string{"/a GetC", "/b dup", "/c dup"},
			want:       map[string]string{"GetC": "/a", "dup": "/b", "GetC2": "/c"},
			warnings:   1,
		},
		{
			name:       "number taken by operationIds that differ in case or punctuation",
			operations: []string{"/a GetItems", "/items", "/x getItems2", "/z get-items-3"},
			want:       map[string]string{"GetItems": "/a", "GetItems4": "/items", "getItems2": "/x", "get-items-3": "/z"},
			warnings:   1,
		},
		{
			name:       "selected operationId",
			operations: []string{"/a GetItems", "/items"},
			selected:   []string{"GetItems"},
			want:       map[string]string{"GetItems": "/a"},
		},
		{
			name:       "selected numbered name",
			operations: []string{"/a GetItems", "/items"},
			selected:   []string{"GetItems2"},
			want:       map[string]string{"GetItems2": "/items"},
			warnings:   1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			specDoc := operationsSpec(t, tc.operations...)
			for range 10 { // the spec is a map: the names must not depend on its order
				opts := NewGenOpts(ForServer())
				ensureMachinery(t, opts)
				diagnostics := collectDiagnostics(opts)

				got := make(map[string]string)
				for name, opr := range gatherOperations(opts, specDoc, tc.selected) {
					assert.EqualT(t, name, opr.Op.ID)
					got[name] = opr.Path
				}
				assert.Equal(t, tc.want, got)
				assert.EqualT(t, tc.warnings, strings.Count(diagnostics.String(), ": warning: "), diagnostics.String())
			}
		})
	}
}

func TestSecuritySchemeNames(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/bugs/3652/fixture-3652.yaml")
	require.NoError(t, err)
	specDoc := analysis.New(doc.Spec())

	t.Run("should number the schemes with the same Go name", func(t *testing.T) {
		t.Parallel()

		opts := NewGenOpts(ForServer())
		ensureMachinery(t, opts)
		diagnostics := collectDiagnostics(opts)

		names, err := securitySchemeNames(opts, specDoc, doc.Spec().SecurityDefinitions)
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"my-key": "MyKey", "myKey2": "MyKey2", "my.key": "MyKey3", "my_key": "MyKey4"}, names)
		assert.EqualT(t, 2, strings.Count(diagnostics.String(), "[codegen.name-conflict]"))
		assert.StringContainsT(t, diagnostics.String(),
			`/securityDefinitions/my_key: warning: security scheme "my_key" is named MyKey4 instead of MyKey: security scheme "my-key" has the same Go name.`)
	})

	t.Run("should fail with StopOnNameConflict", func(t *testing.T) {
		t.Parallel()

		opts := NewGenOpts(ForServer())
		ensureMachinery(t, opts)
		opts.StopOnNameConflict = true

		_, err := securitySchemeNames(opts, specDoc, doc.Spec().SecurityDefinitions)
		require.ErrorIs(t, err, ErrNameConflict)
	})
}
