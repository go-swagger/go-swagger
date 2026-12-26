// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
)

const polySpecHeader = `swagger: "2.0"
info: {title: t, version: "1"}
paths: {}
definitions:
`

func loadPolySpec(t *testing.T, definitions string) *loads.Document {
	t.Helper()

	path := filepath.Join(t.TempDir(), "spec.yaml")
	require.NoError(t, os.WriteFile(path, []byte(polySpecHeader+definitions), 0o600))
	doc, err := loads.Spec(path)
	require.NoError(t, err)

	return doc
}

func TestPolymorphismOf(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		definitions string
		want        string // hierarchies, sorted by root
		warnings    []string
	}{
		{
			name: "three levels, the intermediate repeats the discriminator",
			definitions: `
  Animal:
    type: object
    discriminator: kind
    required: [kind]
    properties:
      kind: {type: string}
  Mammal:
    discriminator: kind
    allOf:
      - $ref: '#/definitions/Animal'
      - properties: {legs: {type: integer}}
  Dog:
    allOf:
      - $ref: '#/definitions/Mammal'
      - properties: {bark: {type: string}}
  Zoo:
    type: object
    properties:
      star: {$ref: '#/definitions/Animal'}
`,
			want: `Animal [kind]
  Animal: root value="Animal" descendants=Dog,Mammal
  Dog: leaf value="Dog" ancestors=Animal,Mammal
  Mammal: intermediate value="Mammal" ancestors=Animal descendants=Dog
`,
		},
		{
			name: "the intermediate need not repeat the discriminator",
			definitions: `
  Animal:
    type: object
    discriminator: kind
    required: [kind]
    properties:
      kind: {type: string}
  Mammal:
    allOf:
      - $ref: '#/definitions/Animal'
  Cat:
    allOf:
      - $ref: '#/definitions/Mammal'
  Fish:
    allOf:
      - $ref: '#/definitions/Animal'
`,
			want: `Animal [kind]
  Animal: root value="Animal" descendants=Cat,Fish,Mammal
  Cat: leaf value="Cat" ancestors=Animal,Mammal implicit
  Fish: leaf value="Fish" ancestors=Animal
  Mammal: intermediate value="Mammal" ancestors=Animal descendants=Cat
`,
		},
		{
			name: "discriminator value and Go name from extensions",
			definitions: `
  Shape:
    type: object
    discriminator: type
    required: [type]
    properties:
      type: {type: string}
  circle_shape:
    x-discriminator-value: circle
    x-go-name: Round
    allOf:
      - $ref: '#/definitions/Shape'
  square:
    x-class: sq
    allOf:
      - $ref: '#/definitions/Shape'
`,
			want: `Shape [type]
  Shape: root value="Shape" descendants=circle_shape,square
  circle_shape: leaf value="circle" ancestors=Shape
  square: leaf value="sq" ancestors=Shape
`,
		},
		{
			name: "two polymorphic parents",
			definitions: `
  A:
    type: object
    discriminator: kind
    required: [kind]
    properties:
      kind: {type: string}
  B:
    type: object
    discriminator: kind
    required: [kind]
    properties:
      kind: {type: string}
  C:
    allOf:
      - $ref: '#/definitions/A'
      - $ref: '#/definitions/B'
`,
			want: `A [kind]
  A: root value="A"
B [kind]
  B: root value="B"
`,
			warnings: []string{`/definitions/C/allOf: warning: "C" has 2 polymorphic parents (A, B)`},
		},
		{
			name: "another discriminator than the root",
			definitions: `
  A:
    type: object
    discriminator: kind
    required: [kind, sort]
    properties:
      kind: {type: string}
      sort: {type: string}
  B:
    discriminator: sort
    allOf:
      - $ref: '#/definitions/A'
  C:
    allOf:
      - $ref: '#/definitions/B'
`,
			want: `A [kind]
  A: root value="A"
`,
			warnings: []string{`/definitions/B/discriminator: warning: "B" declares the discriminator "sort", but its root "A" declares "kind"`},
		},
		{
			name: "a cycle",
			definitions: `
  A:
    discriminator: kind
    required: [kind]
    allOf:
      - $ref: '#/definitions/B'
      - properties: {kind: {type: string}}
  B:
    allOf:
      - $ref: '#/definitions/A'
`,
			warnings: []string{`/definitions/A/allOf: warning: "A" is its own ancestor (A -> B -> A): A, B left out`},
		},
		{
			name: "plain allOf",
			definitions: `
  A:
    type: object
    properties:
      a: {type: string}
  B:
    allOf:
      - $ref: '#/definitions/A'
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			doc := loadPolySpec(t, tc.definitions)
			o := opts(t)
			c := collectDiagnostics(o)

			poly := polymorphismOf(doc.Spec(), o)

			var got strings.Builder
			for _, root := range slices.Sorted(maps.Keys(poly.Hierarchies)) {
				got.WriteString(poly.Hierarchies[root].String())
			}
			assert.EqualT(t, tc.want, got.String())

			diags := c.String()
			assert.EqualT(t, len(tc.warnings), strings.Count(diags, "\n"), diags)
			for _, w := range tc.warnings {
				assert.Contains(t, diags, w)
			}
		})
	}
}

// TestPolymorphismOf_AgreesWithDiscriminatorInfo checks the new analysis against discriminatorInfo, on the specs where
// discriminatorInfo is right: two levels, one parent.
func TestPolymorphismOf_AgreesWithDiscriminatorInfo(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		"../testdata/codegen/todolist.discriminators.yml",
		"../testdata/bugs/3133/fixture-3133.yaml",
	} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()

			doc, err := loads.Spec(path)
			require.NoError(t, err)
			o := opts(t)
			c := collectDiagnostics(o)

			di := discriminatorInfo(analysis.New(doc.Spec()), o)
			poly := polymorphismOf(doc.Spec(), o)
			assert.EqualT(t, 0, c.Len(), c.String())

			for ref, dsi := range di.Discriminators {
				name, ok := localDefinitionName(spec.MustCreateRef(ref))
				require.TrueT(t, ok, ref)
				m := poly.Members[name]
				require.NotNil(t, m, name)
				assert.TrueT(t, m.Role.IsPolymorphic(), name)
				assert.EqualT(t, dsi.GoType, m.GoType)
				assert.EqualT(t, dsi.FieldName, m.Hierarchy.DiscriminatorField)
				assert.Len(t, m.Children, len(dsi.Children))
			}
			for ref, dse := range di.Discriminated {
				name, ok := localDefinitionName(spec.MustCreateRef(ref))
				require.TrueT(t, ok, ref)
				m := poly.Members[name]
				require.NotNil(t, m, name)
				assert.NotEqualT(t, roleRoot, m.Role, name)
				assert.EqualT(t, dse.FieldValue, m.DiscriminatorValue)
				assert.EqualT(t, dse.GoType, m.GoType)
			}
		})
	}
}
