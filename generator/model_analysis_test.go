// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestModelAnalysis_SharedIsEquivalentToPerModelAnalysis checks that the shared analysis yields the
// same definitions as analyzing the spec afresh for every model.
func TestModelAnalysis_SharedIsEquivalentToPerModelAnalysis(t *testing.T) {
	const specPath = "../testdata/codegen/todolist.discriminators.yml"

	opts := opts(t)

	sharedDoc, err := loads.Spec(specPath)
	require.NoError(t, err)
	sharedAnalysis := newModelAnalysis(sharedDoc, analysis.New(sharedDoc.Spec()), opts)

	names := make([]string, 0, len(sharedDoc.Spec().Definitions))
	for name := range sharedDoc.Spec().Definitions {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			perModelDoc, err := loads.Spec(specPath)
			require.NoError(t, err)

			perModel, err := makeGenDefinitionWithAnalysis(name, "models", perModelDoc.Spec().Definitions[name], perModelDoc, opts, nil)
			require.NoError(t, err)

			shared, err := makeGenDefinitionWithAnalysis(name, "models", sharedDoc.Spec().Definitions[name], sharedDoc, opts, sharedAnalysis)
			require.NoError(t, err)

			require.Equal(t, perModel, shared)
		})
	}
}

// TestModelAnalysis_IsSnapshotNotAnalysis checks that model generation is not affected by spec mutations:
// the shared discriminator info is a snapshot taken before any model is built.
func TestModelAnalysis_IsSnapshotNotAnalysis(t *testing.T) {
	raw, err := json.Marshal(nestedAllOfSpec())
	require.NoError(t, err)

	mutatedDoc, err := loads.Analyzed(raw, "2.0")
	require.NoError(t, err)
	pristineDoc, err := loads.Analyzed(raw, "2.0")
	require.NoError(t, err)

	opts := opts(t)
	shared := newModelAnalysis(mutatedDoc, analysis.New(mutatedDoc.Spec()), opts)
	pristine := newModelAnalysis(pristineDoc, analysis.New(pristineDoc.Spec()), opts)

	// generating Outer first adds definitions to the spec
	_, err = makeGenDefinitionWithAnalysis("Outer", "models", mutatedDoc.Spec().Definitions["Outer"], mutatedDoc, opts, shared)
	require.NoError(t, err)

	fromMutatedSpec := discriminatorInfo(analysis.New(mutatedDoc.Spec()), opts)
	require.NotEqual(t, pristine.discriminators, fromMutatedSpec,
		"expected a fresh analysis of the mutated spec to see synthetic discriminator children")

	want, err := makeGenDefinitionWithAnalysis("Base", "models", pristineDoc.Spec().Definitions["Base"], pristineDoc, opts, pristine)
	require.NoError(t, err)
	got, err := makeGenDefinitionWithAnalysis("Base", "models", mutatedDoc.Spec().Definitions["Base"], mutatedDoc, opts, shared)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// nestedAllOfSpec builds a spec where generating Outer registers a synthetic definition
// referencing the polymorphic Base.
func nestedAllOfSpec() *spec.Swagger {
	property := func(name string) map[string]spec.Schema {
		return map[string]spec.Schema{name: {SchemaProps: spec.SchemaProps{Type: []string{"string"}}}}
	}

	base := spec.Schema{SchemaProps: spec.SchemaProps{
		Type:       []string{"object"},
		Properties: property("kind"),
	}}
	base.Discriminator = "kind"

	outer := spec.Schema{SchemaProps: spec.SchemaProps{AllOf: []spec.Schema{{SchemaProps: spec.SchemaProps{
		AllOf: []spec.Schema{
			{SchemaProps: spec.SchemaProps{Ref: spec.MustCreateRef("#/definitions/Base")}},
			{SchemaProps: spec.SchemaProps{Type: []string{"object"}, Properties: property("x")}},
		},
	}}}}}

	return &spec.Swagger{SwaggerProps: spec.SwaggerProps{
		Swagger:     "2.0",
		Info:        &spec.Info{InfoProps: spec.InfoProps{Title: "disc", Version: "1.0.0"}},
		Paths:       &spec.Paths{Paths: map[string]spec.PathItem{}},
		Definitions: spec.Definitions{"Base": base, "Outer": outer},
	}}
}

// TestModelBuild_DoesNotHideAnonymousItems checks that building a definition leaves the anonymous schemas of the spec
// in place: a subtype built first used to replace the anonymous items of its base type by a $ref in the spec, and the
// base type, built next, no longer hoisted them as a type of its own.
func TestModelBuild_DoesNotHideAnonymousItems(t *testing.T) {
	doc, err := loads.Spec("../testdata/bugs/1487/fixture-polymorphism.yaml")
	require.NoError(t, err)
	opts := opts(t)
	opts.ValidateSpec = false
	shared := newModelAnalysis(doc, analysis.New(doc.Spec()), opts)

	// the subtype first: it builds the properties of its base type
	_, err = makeGenDefinitionWithAnalysis("mySubType1", "models", doc.Spec().Definitions["mySubType1"], doc, opts, shared)
	require.NoError(t, err)

	resellers := doc.Spec().Definitions["myBaseType"].Properties["myObjectResellers"]
	require.NotNil(t, resellers.Items)
	require.NotNil(t, resellers.Items.Schema)
	require.Empty(t, resellers.Items.Schema.Ref.String(), "the anonymous items of the spec were replaced by a $ref")

	base, err := makeGenDefinitionWithAnalysis("myBaseType", "models", doc.Spec().Definitions["myBaseType"], doc, opts, shared)
	require.NoError(t, err)
	names := make([]string, 0, len(base.ExtraSchemas))
	for _, extra := range base.ExtraSchemas {
		names = append(names, extra.Name)
	}
	require.SliceContainsT(t, names, "MyBaseTypeMyObjectResellersItems0")
}

func TestModelBuild_HoistedTypeNames(t *testing.T) {
	t.Parallel()

	build := func(t *testing.T, name string) (*GenDefinition, string) {
		t.Helper()

		doc, err := loads.Spec("../testdata/codegen/hoisted-name-collision.yaml")
		require.NoError(t, err)
		opts := opts(t)
		diagnostics := collectDiagnostics(opts)
		genModel, err := makeGenDefinition(name, "models", doc.Spec().Definitions[name], doc, opts)
		require.NoError(t, err)

		return genModel, diagnostics.String()
	}
	itemType := func(t *testing.T, model *GenDefinition, property string) string {
		t.Helper()

		for _, p := range model.Properties {
			if p.Name == property {
				require.NotNil(t, p.Items)

				return p.Items.GoType
			}
		}
		t.Fatalf("no property %s in %s", property, model.Name)

		return ""
	}

	t.Run("two anonymous schemas with the same name get two types", func(t *testing.T) {
		t.Parallel()

		cluster, diagnostics := build(t, "Cluster")
		assert.EqualT(t, "ClusterBlueprintInputsItems0Alt", itemType(t, cluster, "blueprintInputs"))
		assert.StringContainsT(t, diagnostics,
			"the type ClusterBlueprintInputsItems0 for an anonymous schema of Cluster has the name of another type: "+
				"it is renamed ClusterBlueprintInputsItems0Alt")
	})

	t.Run("an anonymous schema does not take the name of a definition", func(t *testing.T) {
		t.Parallel()

		holder, diagnostics := build(t, "Holder")
		assert.EqualT(t, "HolderBarsItems0Alt", itemType(t, holder, "bars"))
		assert.StringContainsT(t, diagnostics, "it is renamed HolderBarsItems0Alt")
	})
}

func TestModelBuild_MapOfArrays(t *testing.T) {
	t.Parallel()

	doc, err := loads.Spec("../testdata/codegen/map-of-arrays.yaml")
	require.NoError(t, err)

	t.Run("properties of a model", func(t *testing.T) {
		genModel, err := makeGenDefinition("Holder", "models", doc.Spec().Definitions["Holder"], doc, opts(t))
		require.NoError(t, err)

		for _, tc := range []struct {
			property string
			goType   string
		}{
			{"inlinePoly", "map[string][]HolderInlinePolyItems0"},
			{"refPoly", "map[string][]Pet"},
			{"inlinePlain", "map[string][]HolderInlinePlainItems0"},
			{"refPlain", "map[string][]Plain"},
			{"nestedInlinePoly", "map[string]map[string][]HolderNestedInlinePolyItems0"},
			{"nestedRefPoly", "map[string]map[string][]Pet"},
		} {
			t.Run(tc.property, func(t *testing.T) {
				prop := findProperty(t, genModel.Properties, tc.property)
				assert.EqualT(t, tc.goType, prop.GoType)
			})
		}
	})

	for _, tc := range []struct {
		name        string
		valueGoType string
	}{
		{"TopInlinePoly", "[]TopInlinePolyItems0"},
		{"TopRefPoly", "[]Pet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			genModel, err := makeGenDefinition(tc.name, "models", doc.Spec().Definitions[tc.name], doc, opts(t))
			require.NoError(t, err)
			require.NotNil(t, genModel.AdditionalProperties)
			assert.EqualT(t, tc.valueGoType, genModel.AdditionalProperties.GoType)
		})
	}
}

// TestModelBuild_HoistedTypesOfABaseType builds a base type and its subtype in both orders. The base type declares each
// type hoisted from its properties, whatever builds first, and the spec keeps its inline schemas.
func TestModelBuild_HoistedTypesOfABaseType(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Cat", "Pet"}, {"Pet", "Cat"}} {
		t.Run(strings.Join(order, " then "), func(t *testing.T) {
			t.Parallel()

			doc, err := loads.Spec("../testdata/bugs/3642/fixture-3642.yaml")
			require.NoError(t, err)
			opts := opts(t)
			shared := newModelAnalysis(doc, analysis.New(doc.Spec()), opts)

			built := make(map[string]*GenDefinition, len(order))
			for _, name := range order {
				built[name], err = makeGenDefinitionWithAnalysis(name, "models", doc.Spec().Definitions[name], doc, opts, shared)
				require.NoError(t, err)
			}

			names := make([]string, 0, len(built["Pet"].ExtraSchemas))
			for _, extra := range built["Pet"].ExtraSchemas {
				names = append(names, extra.Name)
			}
			for _, name := range []string{"PetToysItems0", "PetBowlsAnon", "PetShelvesItems0"} {
				assert.SliceContainsT(t, names, name)
			}

			pet := doc.Spec().Definitions["Pet"]
			assert.Empty(t, pet.Properties["toys"].Items.Schema.Ref.String())
			assert.Empty(t, pet.Properties["bowls"].AdditionalProperties.Schema.Ref.String())
			assert.Empty(t, pet.Properties["shelves"].Items.Schema.Items.Schema.Ref.String())
		})
	}
}
