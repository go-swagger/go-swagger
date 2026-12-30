// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/loads"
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
		diagnostics []string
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
			name: "a $ref to a subtype without a discriminator composes it",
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
  Animal: root value="Animal" descendants=Fish,Mammal
  Fish: leaf value="Fish" ancestors=Animal
  Mammal: leaf value="Mammal" ancestors=Animal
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
			diagnostics: []string{`/definitions/C/allOf: warning: "C" has 2 polymorphic parents (A, B)`},
		},
		{
			name: "an intermediate type with a discriminator of its own (#3656)",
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
  A: root value="A" descendants=B,C
  B: intermediate value="B" fields=kind,sort ancestors=A descendants=C
  C: leaf value="C" fields=kind,sort ancestors=A,B
`,
			diagnostics: []string{`/definitions/B/discriminator: info: "B" declares the discriminator "sort" for its subtree, below "kind" of "A": its descendants carry kind, sort`},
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
    discriminator: kind
    allOf:
      - $ref: '#/definitions/A'
`,
			diagnostics: []string{`/definitions/A/allOf: warning: "A" is its own ancestor (A -> B -> A): A, B left out`},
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
			assert.EqualT(t, len(tc.diagnostics), strings.Count(diags, "\n"), diags)
			for _, w := range tc.diagnostics {
				assert.Contains(t, diags, w)
			}
		})
	}
}

func TestInheritDiscriminators(t *testing.T) {
	t.Parallel()

	const root = `
  Animal:
    type: object
    discriminator: kind
    required: [kind]
    properties:
      kind: {type: string}
`
	for _, tc := range []struct {
		name        string
		definitions string
		inherited   string // the definitions the pass changed, with their discriminator
		hierarchies string // as polymorphismOf builds them after the pass
		infos       int
	}{
		{
			name: "subtypes of subtypes, at any depth",
			definitions: root + `
  Mammal:
    allOf:
      - $ref: '#/definitions/Animal'
  Dog:
    allOf:
      - $ref: '#/definitions/Mammal'
  Puppy:
    allOf:
      - $ref: '#/definitions/Dog'
  Zoo:
    type: object
    properties:
      star: {$ref: '#/definitions/Puppy'}
`,
			inherited: "Dog=kind Mammal=kind",
			hierarchies: `Animal [kind]
  Animal: root value="Animal" descendants=Dog,Mammal,Puppy
  Dog: intermediate value="Dog" ancestors=Animal,Mammal descendants=Puppy
  Mammal: intermediate value="Mammal" ancestors=Animal descendants=Dog,Puppy
  Puppy: leaf value="Puppy" ancestors=Animal,Mammal,Dog
`,
			infos: 2,
		},
		{
			name: "a subtype that nothing extends stays a subtype",
			definitions: root + `
  Cat:
    allOf:
      - $ref: '#/definitions/Animal'
`,
			hierarchies: `Animal [kind]
  Animal: root value="Animal" descendants=Cat
  Cat: leaf value="Cat" ancestors=Animal
`,
		},
		{
			name: "the nearest discriminator, under a type that switches field",
			definitions: root + `
  Sub:
    discriminator: sort
    allOf:
      - $ref: '#/definitions/Animal'
  Mid:
    allOf:
      - $ref: '#/definitions/Sub'
  Leaf:
    allOf:
      - $ref: '#/definitions/Mid'
`,
			inherited: "Mid=sort",
			hierarchies: `Animal [kind]
  Animal: root value="Animal" descendants=Leaf,Mid,Sub
  Leaf: leaf value="Leaf" fields=kind,sort ancestors=Animal,Sub,Mid
  Mid: intermediate value="Mid" fields=kind,sort ancestors=Animal,Sub descendants=Leaf
  Sub: intermediate value="Sub" fields=kind,sort ancestors=Animal descendants=Leaf,Mid
`,
			infos: 1,
		},
		{
			name: "two polymorphic parents",
			definitions: root + `
  Other:
    type: object
    discriminator: kind
    properties:
      kind: {type: string}
  Both:
    allOf:
      - $ref: '#/definitions/Animal'
      - $ref: '#/definitions/Other'
  Leaf:
    allOf:
      - $ref: '#/definitions/Both'
`,
			hierarchies: `Animal [kind]
  Animal: root value="Animal"
Other [kind]
  Other: root value="Other"
`,
		},
		{
			name: "plain allOf, with a cycle",
			definitions: `
  A:
    allOf:
      - $ref: '#/definitions/B'
  B:
    allOf:
      - $ref: '#/definitions/A'
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			doc := loadPolySpec(t, tc.definitions)
			before := maps.Clone(doc.Spec().Definitions)
			o := opts(t)
			c := collectDiagnostics(o)

			changed := inheritDiscriminators(doc.Spec(), o)

			var inherited []string
			for _, name := range slices.Sorted(maps.Keys(doc.Spec().Definitions)) {
				if field := doc.Spec().Definitions[name].Discriminator; field != before[name].Discriminator {
					inherited = append(inherited, name+"="+field)
				}
			}
			assert.EqualT(t, tc.inherited, strings.Join(inherited, " "))
			assert.EqualT(t, tc.inherited != "", changed)

			diags := c.String()
			assert.EqualT(t, tc.infos, strings.Count(diags, ": info: "), diags)
			if tc.infos > 0 {
				assert.Contains(t, diags, "it is an intermediate type, with the discriminator")
			}

			poly := polymorphismOf(doc.Spec(), o)
			var got strings.Builder
			for _, name := range slices.Sorted(maps.Keys(poly.Hierarchies)) {
				got.WriteString(poly.Hierarchies[name].String())
			}
			assert.EqualT(t, tc.hierarchies, got.String())
		})
	}
}

// TestPolymorphismOf_AgreesWithTheSpec checks the invariant that lets the readers of a schema trust its discriminator:
// once the hierarchies are prepared, a definition declares a discriminator if and only if [polymorphismOf] makes it a
// root or an intermediate type. A cycle breaks it, but only in an invalid spec.
func TestPolymorphismOf_AgreesWithTheSpec(t *testing.T) {
	t.Parallel()

	for _, path := range []string{
		"../testdata/codegen/todolist.discriminators.yml",
		"../testdata/codegen/billforward.discriminators.yml",
		"../testdata/codegen/bitbucket.json",
		"../testdata/bugs/541/swagger.json",
		"../testdata/bugs/743/swagger.yml",
		"../testdata/bugs/1487/fixture-polymorphism.yaml",
		"../testdata/bugs/3133/fixture-3133.yaml",
		"../testdata/bugs/3656/fixture-3656.yaml",
		"../testdata/bugs/3656/fixture-3656-maps.yaml",
		"../testdata/bugs/hierarchy-maps/fixture-hierarchy-maps.yaml",
		"../testdata/bugs/implicit-intermediate/fixture-implicit-intermediate.yaml",
		"../testdata/bugs/intermediate-go-name/fixture-intermediate-go-name.yaml",
		"../testdata/bugs/strict-polymorphic/fixture-strict-polymorphic.yaml",
		"../testdata/bugs/undeclared-discriminator/fixture-undeclared-discriminator.yaml",
	} {
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()

			doc, err := loads.Spec(path)
			require.NoError(t, err)
			poly := newModelAnalysis(doc, opts(t)).polymorphism

			for name, definition := range doc.Spec().Definitions {
				declares := definition.Discriminator != ""
				assert.EqualT(t, declares, poly.Role(name).IsPolymorphic(),
					"%s: discriminator %q, role %s", name, definition.Discriminator, poly.Role(name))
			}
		})
	}
}

// polyTree prints the owner and the kind of each schema of gs, one per line, indented by depth.
func polyTree(b *strings.Builder, label string, gs *GenSchema, depth int) {
	owner := gs.Owner.GoType
	if gs.Owner.IsAnonymous {
		owner = "(inline)"
	}
	if gs.Owner.Role != rolePlain {
		owner += "/" + gs.Owner.Role.String()
	}
	b.WriteString(strings.Repeat("  ", depth) + label + ": " + gs.PolyKind.String() + "/" + gs.PolyOrigin.String() + " owner=" + owner + "\n")
	for i := range gs.AllOf {
		polyTree(b, "allOf["+strconv.Itoa(i)+"]", &gs.AllOf[i], depth+1)
	}
	for i := range gs.Properties {
		polyTree(b, gs.Properties[i].Name, &gs.Properties[i], depth+1)
	}
	if gs.Items != nil {
		polyTree(b, "items", gs.Items, depth+1)
	}
	if gs.AdditionalProperties != nil {
		polyTree(b, "additionalProperties", gs.AdditionalProperties, depth+1)
	}
}

func TestOwnerKindAndOrigin(t *testing.T) {
	t.Parallel()

	threeLevels := `
  Animal:
    type: object
    discriminator: kind
    required: [kind]
    properties:
      kind: {type: string}
      name: {type: string}
      friend: {$ref: '#/definitions/Animal'}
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
      dog: {$ref: '#/definitions/Dog'}
      pens:
        type: object
        additionalProperties:
          type: array
          items: {$ref: '#/definitions/Mammal'}
      keeper:
        type: object
        properties:
          pet: {$ref: '#/definitions/Animal'}
`

	for _, tc := range []struct {
		name string
		doc  func(*testing.T) *loads.Document
		defs []string
		want string
	}{
		{
			name: "todolist.discriminators",
			doc: func(t *testing.T) *loads.Document {
				t.Helper()
				doc, err := loads.Spec("../testdata/codegen/todolist.discriminators.yml")
				require.NoError(t, err)

				return doc
			},
			defs: []string{"Pet", "Dog", "Kennel", "WithPet"},
			want: `Pet: plain/own owner=Pet/root
  name: plain/own owner=Pet/root
  petType: plain/discriminator owner=Pet/root
Dog: plain/own owner=Dog/leaf
  allOf[0]: plain/inherited-member owner=Dog/leaf
    name: plain/inherited owner=Pet/root
    petType: plain/discriminator owner=Pet/root
  allOf[1]: plain/own owner=Dog/leaf
    packSize: plain/own owner=Dog/leaf
Kennel: plain/own owner=Kennel
  id: plain/own owner=Kennel
  pets: container/own owner=Kennel
    items: polymorphic-value/own owner=Kennel
WithPet: plain/own owner=WithPet
  id: plain/own owner=WithPet
  pet: polymorphic-value/own owner=WithPet
`,
		},
		{
			name: "three levels",
			doc:  func(t *testing.T) *loads.Document { t.Helper(); return loadPolySpec(t, threeLevels) },
			defs: []string{"Mammal", "Dog", "Zoo"},
			want: `Mammal: plain/own owner=Mammal/intermediate
  allOf[0]: plain/inherited-member owner=Mammal/intermediate
    friend: polymorphic-value/inherited owner=Animal/root
    kind: plain/discriminator owner=Animal/root
    name: plain/inherited owner=Animal/root
  allOf[1]: plain/own owner=Mammal/intermediate
    legs: plain/own owner=Mammal/intermediate
Dog: plain/own owner=Dog/leaf
  allOf[0]: plain/inherited-member owner=Dog/leaf
    friend: polymorphic-value/inherited owner=Animal/root
    kind: plain/discriminator owner=Animal/root
    name: plain/inherited owner=Animal/root
    legs: plain/inherited owner=Mammal/intermediate
  allOf[1]: plain/own owner=Dog/leaf
    bark: plain/own owner=Dog/leaf
Zoo: plain/own owner=Zoo
  dog: plain/own owner=Zoo
  keeper: plain/own owner=Zoo
  pens: container/own owner=Zoo
    additionalProperties: container/own owner=Zoo
      items: polymorphic-value/own owner=Zoo
  star: polymorphic-value/own owner=Zoo
extra ZooKeeper: plain/own owner=ZooKeeper
  pet: polymorphic-value/own owner=ZooKeeper
`,
		},
		{
			name: "a subtype of a subtype (#541)",
			doc: func(t *testing.T) *loads.Document {
				t.Helper()
				doc, err := loads.Spec("../testdata/bugs/541/swagger.json")
				require.NoError(t, err)

				return doc
			},
			defs: []string{"Cat", "Lion"},
			want: `Cat: plain/own owner=Cat/intermediate
  allOf[0]: plain/inherited-member owner=Cat/intermediate
    name: plain/inherited owner=Pet/root
    petType: plain/discriminator owner=Pet/root
  allOf[1]: plain/own owner=Cat/intermediate
    huntingSkill: plain/own owner=Cat/intermediate
Lion: plain/own owner=Lion/leaf
  allOf[0]: plain/inherited-member owner=Lion/leaf
    name: plain/inherited owner=Pet/root
    petType: plain/discriminator owner=Pet/root
    huntingSkill: plain/inherited owner=Cat/intermediate
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			doc := tc.doc(t)
			o := opts(t)
			var b strings.Builder
			for _, name := range tc.defs {
				gd, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, o)
				require.NoError(t, err)
				polyTree(&b, name, &gd.GenSchema, 0)
				for i := range gd.ExtraSchemas {
					polyTree(&b, "extra "+gd.ExtraSchemas[i].Name, &gd.ExtraSchemas[i], 0)
				}
			}
			assert.EqualT(t, tc.want, b.String())
		})
	}
}

func TestGenerateModel_PolymorphicContainers(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/codegen/polymorphism/map-of-base-type.yaml")
	require.NoError(t, err)

	render := func(t *testing.T, name string) string {
		t.Helper()

		o := opts(t)
		gm, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, o)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("model").Execute(buf, gm))
		code, err := o.LanguageOpts.FormatContent(name+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code)
	}

	t.Run("a named container is a slice or a map, with an UnmarshalJSON", func(t *testing.T) {
		for name, goType := range map[string]string{
			"Pets":       "type Pets []Pet",
			"PetsByName": "type PetsByName map[string]Pet",
			"Packs":      "type Packs map[string][]Pet",
		} {
			code := render(t, name)
			assertInCode(t, goType, code)
			assertNotInCode(t, "type "+name+" interface", code)
			assertInCode(t, "func (m *"+name+") UnmarshalJSON(raw []byte) error", code)
			assertInCode(t, "return UnmarshalPet(bytes.NewReader(raw), runtime.JSONConsumer())", code)
		}
	})

	t.Run("an array of arrays is a public field, decoded by its owner", func(t *testing.T) {
		code := render(t, "Rows")
		assertInCode(t, "Rows [][]Pet `json:\"rows\"`", code)
		assertInCode(t, "result.Rows = propRows", code)
		assertInCode(t, "return UnmarshalPet(bytes.NewReader(raw), runtime.JSONConsumer())", code)
		assertNotInCode(t, "Slice(", code)
	})

	t.Run("additional properties and additional items are decoded with the factory", func(t *testing.T) {
		tuples, err := loads.Spec("../testdata/codegen/polymorphism/tuple-of-base-type.yaml")
		require.NoError(t, err)
		o := opts(t)
		gm, err := makeGenDefinition("Queue", "models", tuples.Spec().Definitions["Queue"], tuples, o)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("model").Execute(buf, gm))
		queue, err := o.LanguageOpts.FormatContent("queue.go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		for _, code := range []string{render(t, "Kennel"), string(queue)} {
			assertInCode(t, "toadd, err := decode(", code)
			assertInCode(t, "return UnmarshalPet(bytes.NewReader(raw), runtime.JSONConsumer())", code)
			assertNotInCode(t, "var toadd Pet", code)
		}
	})

	t.Run("an owner decodes its map property with the factory", func(t *testing.T) {
		code := render(t, "Shelter")
		assertInCode(t, "Pets map[string]Pet `json:\"pets,omitempty\"`", code)
		assertInCode(t, "Pets json.RawMessage `json:\"pets,omitempty\"`", code)
		assertInCode(t, "return UnmarshalPet(bytes.NewReader(raw), runtime.JSONConsumer())", code)
		assertInCode(t, "result.Pets = propPets", code)
		assertInCode(t, "result.lineField = propLine", code)
	})

	t.Run("a property $ref to a named container is a public field", func(t *testing.T) {
		code := render(t, "Household")
		assertInCode(t, "List Pets `json:\"list,omitempty\"`", code)
		assertInCode(t, "ByName PetsByName `json:\"byName,omitempty\"`", code)
		assertInCode(t, "m.List.Validate(formats)", code)
		assertNotInCode(t, "m.List()", code)
	})
}

func TestGenerateModel_ComposedRoot(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/codegen/polymorphism/composed-root.yaml")
	require.NoError(t, err)

	render := func(t *testing.T, name string) string {
		t.Helper()

		o := opts(t)
		gm, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, o)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("model").Execute(buf, gm))
		code, err := o.LanguageOpts.FormatContent(name+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code)
	}

	t.Run("the root exposes the properties of its members", func(t *testing.T) {
		code := render(t, "ParentType")
		assertInCode(t, "ID() string", code)
		assertInCode(t, "ParentProp() string", code)
		assertNotInCode(t, "\tBase\n", code)
	})

	t.Run("a required discriminator in a member is not a pointer", func(t *testing.T) {
		for _, name := range []string{"ParentType", "ChildType"} {
			code := render(t, name)
			assertInCode(t, "Type() string", code)
			assertNotInCode(t, "Type() *string", code)
		}
	})
}

func TestGenerateModel_IntermediateType(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/codegen/polymorphism/three-level-hierarchy.yaml")
	require.NoError(t, err)

	render := func(t *testing.T, name string) string {
		t.Helper()

		o := opts(t)
		gm, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, o)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("model").Execute(buf, gm))
		code, err := o.LanguageOpts.FormatContent(name+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code)
	}

	t.Run("the root factory decodes the subtree of an intermediate with its factory", func(t *testing.T) {
		code := render(t, "Animal")
		assertInCode(t, `case "Mammal", "Dog":`, code)
		assertInCode(t, "return unmarshalMammal(data, consumer)", code)
		assertNotInCode(t, "var result Mammal", code)
	})

	t.Run("an intermediate implements its whole chain", func(t *testing.T) {
		code := render(t, "Mammal")
		assertInCode(t, "type Mammal interface", code)
		assertInCode(t, "legsField int64", code)
		for _, accessor := range []string{"Friend() Animal", "Kind() string", "Name() string", "Legs() int64"} {
			assertInCode(t, "func (m *mammal) "+accessor, code)
		}
		assertInCode(t, `case "Dog":`, code)
		assertInCode(t, "var result Dog", code)
	})

	t.Run("a leaf of an intermediate inherits the whole chain", func(t *testing.T) {
		code := render(t, "Dog")
		assertInCode(t, "legsField int64", code)
		for _, accessor := range []string{"Friend() Animal", "Kind() string", "Name() string", "Legs() int64"} {
			assertInCode(t, "func (m *Dog) "+accessor, code)
		}
		assertInCode(t, `return "Dog"`, code)
		assertInCode(t, "Legs int64 `json:\"legs,omitempty\"`", code)
	})

	t.Run("a leaf decodes an inherited polymorphic property with the factory", func(t *testing.T) {
		code := render(t, "Dog")
		assertInCode(t, "Friend json.RawMessage `json:\"friend,omitempty\"`", code)
		assertInCode(t, "return UnmarshalAnimal(bytes.NewReader(raw), runtime.JSONConsumer())", code)
		assertInCode(t, "result.friendField = decoded", code)
	})
}

func TestGenerateModel_PolymorphicInInlineAllOf(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/bugs/3679/fixture-3679.yaml")
	require.NoError(t, err)
	o := opts(t)
	gm, err := makeGenDefinition("Shop", "models", doc.Spec().Definitions["Shop"], doc, o)
	require.NoError(t, err)

	extra := make(map[string]bool, len(gm.ExtraSchemas))
	for _, sch := range gm.ExtraSchemas {
		extra[sch.Name] = true
	}

	t.Run("a property with an inline member holding polymorphic values becomes a new type", func(t *testing.T) {
		for _, name := range []string{
			"stock", "inlineOne", "inlineMany", "inlineMap", "inlineGrid", "inlineRequired", "inlineNested", "inlineMixed",
		} {
			typeName := "Shop" + strings.ToUpper(name[:1]) + name[1:]
			property := findProperty(t, gm.Properties, name)
			assert.EqualT(t, typeName, property.GoType, name)
			assert.TrueT(t, extra[typeName], name)
			assert.FalseT(t, property.IsAnonymous, name)
		}
	})

	t.Run("a single $ref member renders as the $ref", func(t *testing.T) {
		property := findProperty(t, gm.Properties, "namedMember")
		assert.EqualT(t, "StockNamed", property.GoType)
		assert.FalseT(t, property.IsAnonymous)
		assert.FalseT(t, extra["ShopNamedMember"])
	})

	t.Run("an inline member keeps its anonymous struct", func(t *testing.T) {
		property := findProperty(t, gm.Properties, "plainInline")
		assert.TrueT(t, property.IsAnonymous)
		assert.FalseT(t, extra["ShopPlainInline"])
	})
}

func TestGenerateModel_BaseNamePayload(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/bugs/3639/fixture-3639.yaml")
	require.NoError(t, err)

	render := func(t *testing.T, name string) string {
		t.Helper()

		o := opts(t)
		gm, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, o)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("model").Execute(buf, gm))
		code, err := o.LanguageOpts.FormatContent(name+".go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		return string(code)
	}

	t.Run("the unexported struct of a base or an intermediate type has JSON methods", func(t *testing.T) {
		for name, impl := range map[string]string{"Animal": "animal", "Mammal": "mammal"} {
			code := render(t, name)
			assertInCode(t, "func (m *"+impl+") UnmarshalJSON(raw []byte) error", code)
			assertInCode(t, "func (m "+impl+") MarshalJSON() ([]byte, error)", code)
			assertInCode(t, `return errors.New(422, "invalid kind value: %q", data.Kind)`, code)
			assertRegexpInCode(t, `Nickname\s+string\s+`+"`"+`json:"nick,omitempty"`, code)
			assertInCode(t, "result.friendField = decoded", code)
			assertRegexpInCode(t, `Kind:\s+m\.Kind\(\),`, code)
		}
	})

	t.Run("the unexported struct reads and writes additionalProperties", func(t *testing.T) {
		code := render(t, "Shape")
		assertInCode(t, `case "label", "shapeType":`, code)
		assertInCode(t, "result.Shape[k] = value", code)
		assertInCode(t, "return jsonutils.ConcatJSON(props, additional), nil", code)
	})

	t.Run("a base type without properties keeps its additional keys", func(t *testing.T) {
		// with --with-object-as-map, a base type that declares no property holds every key in its map, but its
		// discriminator: it is not a property, and MarshalJSON writes it
		bare, err := loads.Spec("../testdata/bugs/3133/fixture-3133.yaml")
		require.NoError(t, err)
		o := opts(t)
		o.WantsObjectAsMap = true
		const name = "PermissionExpression"
		gm, err := makeGenDefinition(name, "models", bare.Spec().Definitions[name], bare, o)
		require.NoError(t, err)
		buf := bytes.NewBuffer(nil)
		require.NoError(t, o.templates.MustGet("model").Execute(buf, gm))
		formatted, err := o.LanguageOpts.FormatContent("permission_expression.go", buf.Bytes())
		require.NoErrorf(t, err, buf.String())

		code := string(formatted)
		assertInCode(t, "result.PermissionExpression[k] = value", code)
		assertInCode(t, `case "__type":`, code)
		assertInCode(t, `json.Marshal(map[string]string{"__type": "PermissionExpression"})`, code)
	})
}
