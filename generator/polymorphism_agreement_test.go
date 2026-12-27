// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/loads"
)

// knownFlagDivergences lists where IsBaseType, IsSubType and HasBaseType disagree with the roles, kinds and origins,
// with the cause. Fixing a cause removes its entry.
var knownFlagDivergences = map[string]string{
	"definition plain: IsBaseType=true": "a named array or map of a base type copies IsBaseType from its element " +
		"(model.go buildArray, makeGenSchema): A1, D35",
	"schema container/own: IsBaseType=true": "an array or a map copies IsBaseType from its element: A1, A3",
	"definition plain/own: HasBaseType=false": "a tuple of base types (A2) gets no HasBaseType; a composed type " +
		"with a container of base types gets none either, on purpose: its allOf serializer decodes the container",
	"definition polymorphic-value/own: HasBaseType=false": "a definition that aliases a root ($ref only)",
	"definition plain/own: HasBaseType=true": "an inline tuple with a base-type element is built as an object " +
		"whose property holds a base type: the tuple, then its owner, get HasBaseType (#3641 fixture)",
	"schema plain/own: HasBaseType=true": "an inline tuple with a base-type element gets HasBaseType from its " +
		"element (#3641 fixture)",
	"schema plain/own: IsSubType=true": "a property that refers to a subtype gets IsSubType (model.go buildProperties)",
	"schema plain/inherited-member: IsSubType=true": "an intermediate, rebuilt as the inherited member of its child, " +
		"keeps its IsSubType: three-level hierarchies",
	"schema polymorphic-value/own: HasBaseType=false": "HasBaseType marks a property that refers to a root, " +
		"not an element, a map value or a tuple item",
}

// TestPolymorphism_AgreesWithFlags builds every definition of the testdata specs that declare a discriminator, and
// checks the old flags against the roles (definitions), kinds and origins (other schemas):
//
//   - IsBaseType: a root or an intermediate definition; a polymorphic value, an inherited member or an inherited
//     property;
//   - IsSubType: a leaf or an intermediate definition only;
//   - HasBaseType: a polymorphic value, or an owner with a property that holds one (allOf members included).
func TestPolymorphism_AgreesWithFlags(t *testing.T) {
	if testing.Short() {
		t.Skip("builds every definition of the specs with a discriminator")
	}

	var files []string
	require.NoError(t, filepath.WalkDir("../testdata", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch filepath.Ext(path) {
		case ".yaml", ".yml", ".json":
			files = append(files, path)
		}

		return nil
	}))

	c := &flagAgreement{counts: make(map[string]int), examples: make(map[string][]string)}
	specs := 0
	for _, path := range files {
		doc, err := loads.Spec(path)
		if err != nil || doc.Spec() == nil || doc.Spec().Swagger != "2.0" || !declaresDiscriminator(doc) {
			continue
		}
		specs++
		c.checkSpec(t, path)
	}
	require.Positive(t, specs)

	for _, label := range slices.Sorted(maps.Keys(c.counts)) {
		_, known := knownFlagDivergences[label]
		assert.Truef(t, known, "new divergence %q (%d), e.g.:\n%s", label, c.counts[label], strings.Join(c.examples[label], "\n"))
	}
	for label := range knownFlagDivergences {
		_, seen := c.counts[label]
		assert.Truef(t, seen, "known divergence %q no longer seen: remove it", label)
	}
}

func declaresDiscriminator(doc *loads.Document) bool {
	for _, sch := range doc.Spec().Definitions {
		if sch.Discriminator != "" {
			return true
		}
	}

	return false
}

type flagAgreement struct {
	counts   map[string]int
	examples map[string][]string
}

func (c *flagAgreement) checkSpec(t *testing.T, path string) {
	t.Helper()

	o := testGenOpts(t)
	o.Spec = path
	o.ValidateSpec = false
	collectDiagnostics(o)
	require.NoError(t, o.Prepare())
	specDoc, analyzed, err := analyzeSpec(o)
	require.NoError(t, err, path)
	shared := newModelAnalysis(specDoc, analyzed, o)

	for _, name := range slices.Sorted(maps.Keys(specDoc.Spec().Definitions)) {
		gd, err := makeGenDefinitionWithAnalysis(name, "models", specDoc.Spec().Definitions[name], specDoc, o, shared)
		require.NoError(t, err, path+"#"+name)

		where := strings.TrimPrefix(filepath.ToSlash(path), "../testdata/") + "#" + name
		c.check(where, &gd.GenSchema, true, false)
		for i := range gd.ExtraSchemas {
			c.check(where+" "+gd.ExtraSchemas[i].Name, &gd.ExtraSchemas[i], true, false)
		}
	}
}

func (c *flagAgreement) add(label, where string) {
	c.counts[label]++
	if len(c.examples[label]) < 5 {
		c.examples[label] = append(c.examples[label], where)
	}
}

// check compares the flags of gs with its role, kind and origin, then walks its children. top marks a definition,
// member an allOf member.
func (c *flagAgreement) check(where string, gs *GenSchema, top, member bool) {
	label := gs.PolyKind.String() + "/" + gs.PolyOrigin.String()

	if top {
		role := gs.Owner.Role
		if gs.IsBaseType != role.IsPolymorphic() {
			c.add(fmt.Sprintf("definition %s: IsBaseType=%v", role, gs.IsBaseType), where)
		}
		if sub := role == roleLeaf || role == roleIntermediate; gs.IsSubType != sub {
			c.add(fmt.Sprintf("definition %s: IsSubType=%v", role, gs.IsSubType), where)
		}
	} else {
		want := gs.PolyKind == kindPolymorphicValue || gs.PolyOrigin == originInheritedMember || gs.PolyOrigin == originInherited
		if gs.PolyOrigin == originDiscriminator {
			want = gs.IsBaseType // inherited or not
		}
		if gs.IsBaseType != want {
			c.add(fmt.Sprintf("schema %s: IsBaseType=%v", label, gs.IsBaseType), where)
		}
		if gs.IsSubType {
			c.add("schema "+label+": IsSubType=true", where)
		}
	}

	if !member { // the properties of a member go to its owner
		if holds := gs.PolyKind == kindPolymorphicValue || holdsPolymorphicProperty(gs); gs.HasBaseType != holds {
			scope := "schema"
			if top {
				scope = "definition"
			}
			c.add(fmt.Sprintf("%s %s: HasBaseType=%v", scope, label, gs.HasBaseType), where)
		}
	}

	for i := range gs.AllOf {
		c.check(where+"/allOf/"+strconv.Itoa(i), &gs.AllOf[i], false, true)
	}
	for i := range gs.Properties {
		c.check(where+"/"+gs.Properties[i].Name, &gs.Properties[i], false, false)
	}
	if gs.Items != nil {
		c.check(where+"/items", gs.Items, false, false)
	}
	if gs.AdditionalProperties != nil {
		c.check(where+"/additionalProperties", gs.AdditionalProperties, false, false)
	}
}

// holdsPolymorphicProperty tells if a property of gs or of its allOf members holds a polymorphic value.
func holdsPolymorphicProperty(gs *GenSchema) bool {
	for i := range gs.Properties {
		if gs.Properties[i].PolyKind.HoldsPolymorphic() {
			return true
		}
	}
	for i := range gs.AllOf {
		if holdsPolymorphicProperty(&gs.AllOf[i]) {
			return true
		}
	}

	return false
}
