// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const hierarchyMatrixFixtures = "../testdata/bugs/hierarchy-matrix"

// Kinds of intermediate types in the hierarchy matrix.
const (
	hmImplicit = "implicit" // no discriminator: it inherits the discriminator of its parent
	hmExplicit = "explicit" // repeats the discriminator of its parent
	hmSwitched = "switched" // declares a discriminator of its own, on another property
)

// Styles of the own allOf member of an intermediate type in the hierarchy matrix.
const (
	hmInline = "inline" // an inline object
	hmRef    = "ref"    // a $ref to a plain definition
	hmBare   = "bare"   // no member of its own
)

// hmShape is a hierarchy of the matrix: a root, one intermediate type per entry of kinds, a leaf under the deepest
// intermediate, and a sibling leaf under the first one.
type hmShape struct {
	kinds      []string
	members    string
	undeclared bool // no discriminator is a declared property: an invalid spec, as testdata/bugs/3133
}

// hmType is a definition of a hierarchy of the matrix.
type hmType struct {
	name, goType, value string
	fields              []string // discriminators, root first
	ancestors           []*hmType
	props               map[string]string // JSON name: sample value, own and inherited
	polymorphic         bool
}

// impl returns the Go type that a factory decodes a value of t into.
func (t *hmType) impl() string {
	if !t.polymorphic {
		return t.goType
	}
	r, size := utf8.DecodeRuneInString(t.goType)

	return string(unicode.ToLower(r)) + t.goType[size:]
}

// payload returns a JSON value of t: every discriminator holds its value, unless override sets another.
func (t *hmType) payload(override map[string]string) string {
	parts := make([]string, 0, len(t.fields)+len(t.props))
	for _, field := range t.fields {
		value := t.value
		if v, ok := override[field]; ok {
			value = v
		}
		parts = append(parts, strconv.Quote(field)+":"+strconv.Quote(value))
	}
	for _, k := range slices.Sorted(maps.Keys(t.props)) {
		parts = append(parts, strconv.Quote(k)+":"+t.props[k])
	}

	return "{" + strings.Join(parts, ",") + "}"
}

// child returns a type of name below t, which inherits its discriminators and properties.
func (t *hmType) child(name string) *hmType {
	return &hmType{
		name:      name,
		goType:    name,
		fields:    slices.Clone(t.fields),
		ancestors: append(slices.Clone(t.ancestors), t),
		props:     maps.Clone(t.props),
	}
}

func hierarchyMatrixShapes() []hmShape {
	kinds := []string{hmImplicit, hmExplicit, hmSwitched}
	members := []string{hmInline, hmRef, hmBare}

	shapes := make([]hmShape, 0, len(members)*len(kinds)*(1+len(kinds))+len(kinds))
	for _, m := range members {
		for _, k := range kinds {
			shapes = append(shapes, hmShape{kinds: []string{k}, members: m})
		}
	}
	for _, m := range members {
		for _, k1 := range kinds {
			for _, k2 := range kinds {
				shapes = append(shapes, hmShape{kinds: []string{k1, k2}, members: m})
			}
		}
	}
	for _, k := range kinds {
		shapes = append(shapes, hmShape{kinds: []string{k}, members: hmInline, undeclared: true})
	}

	return shapes
}

// hmBuilder writes the spec and the cases of the hierarchy matrix.
type hmBuilder struct {
	spec    strings.Builder
	parts   strings.Builder // the plain definitions that the members of intermediate types refer to
	decodes strings.Builder
	rejects strings.Builder
	holders strings.Builder

	// the hierarchy being written
	n      int
	prefix string
	shape  hmShape
}

// hierarchyMatrix returns a spec with a hierarchy for each shape of [hierarchyMatrixShapes], and the Go source of the
// cases that the test program testdata/bugs/hierarchy-matrix/matrix_test.go runs.
func hierarchyMatrix() (string, string) {
	var b hmBuilder
	for n, shape := range hierarchyMatrixShapes() {
		b.n, b.prefix, b.shape = n, fmt.Sprintf("H%02d", n), shape
		b.hierarchy()
	}

	spec := `swagger: "2.0"
info: {title: matrix of polymorphic hierarchies, version: "1"}
paths:
  /root:
    get:
      operationId: getRoot
      responses: {200: {description: ok, schema: {$ref: "#/definitions/H00Hold"}}}
definitions:
` + b.spec.String() + b.parts.String()

	cases := `package models

import (
	"bytes"
	"io"

	"github.com/go-openapi/runtime"
)

func factoryOf[T any](unmarshal func(io.Reader, runtime.Consumer) (T, error)) factory {
	return func(data []byte) (any, error) { return unmarshal(bytes.NewReader(data), runtime.JSONConsumer()) }
}

var decodeCases = []decodeCase{
` + b.decodes.String() + `}

var rejectCases = []rejectCase{
` + b.rejects.String() + `}

var holderCases = []holderCase{
` + b.holders.String() + "}\n"

	return spec, cases
}

func (b *hmBuilder) hierarchy() {
	root := b.root()
	types := make([]*hmType, 0, len(b.shape.kinds)+3) // the root, the intermediate types, two leaves
	types = append(types, root)
	parent := root
	for i, kind := range b.shape.kinds {
		parent = b.intermediate(parent, i+1, kind)
		types = append(types, parent)
	}
	endGo := ""
	if b.n%3 == 0 {
		endGo = b.prefix + "End"
	}
	end := b.leaf(parent, b.prefix+"Leaf", len(types), "l", "string", endGo)
	side := b.leaf(types[1], b.prefix+"Side", len(types), "s", "integer", "")
	types = append(types, end, side)

	b.cases(types, end, side)
	b.holder(types, end)
}

// valueOf returns the discriminator value of the definition name at level, from its name, x-discriminator-value or
// x-class in turn, and the extension to declare, if any.
func (b *hmBuilder) valueOf(level int, name, goType string) (value, extension string) {
	switch (b.n + level) % 3 {
	case 1:
		v := strings.ToLower(b.prefix) + "-" + strings.ToLower(strings.TrimPrefix(name, b.prefix))
		return v, "x-discriminator-value: " + strconv.Quote(v)
	case 2:
		v := strings.ToLower(b.prefix) + "." + goType + "Class"
		return v, "x-class: " + strconv.Quote(v)
	default:
		return name, ""
	}
}

// header writes the first lines of the definition of t.
func (b *hmBuilder) header(t *hmType, level int, discriminator, goName string) {
	var extension string
	t.value, extension = b.valueOf(level, t.name, t.goType)
	fmt.Fprintf(&b.spec, "  %s:\n", t.name)
	if discriminator != "" {
		fmt.Fprintf(&b.spec, "    discriminator: %s\n", discriminator)
	}
	if extension != "" {
		fmt.Fprintf(&b.spec, "    %s\n", extension)
	}
	if goName != "" {
		fmt.Fprintf(&b.spec, "    x-go-name: %s\n", goName)
	}
}

func (b *hmBuilder) root() *hmType {
	root := &hmType{
		name: b.prefix + "Root", goType: b.prefix + "Root", fields: []string{"kind"}, polymorphic: true,
		props: map[string]string{"r": `"r"`},
	}
	b.header(root, 0, "kind", "")
	b.spec.WriteString("    type: object\n")
	if b.shape.undeclared {
		b.spec.WriteString("    properties: {r: {type: string}}\n")
	} else {
		b.spec.WriteString("    required: [kind]\n    properties: {kind: {type: string}, r: {type: string}}\n")
	}

	return root
}

func (b *hmBuilder) intermediate(parent *hmType, level int, kind string) *hmType {
	t := parent.child(fmt.Sprintf("%sI%d", b.prefix, level))
	t.polymorphic = true
	goName := ""
	if level == 1 && b.n%2 == 0 {
		goName = b.prefix + "Mid"
		t.goType = goName
	}

	field := ""
	switch kind {
	case hmExplicit:
		field = parent.fields[len(parent.fields)-1]
	case hmSwitched:
		field = fmt.Sprintf("f%d", level)
		t.fields = append(t.fields, field)
	}
	b.header(t, level, field, goName)
	fmt.Fprintf(&b.spec, "    allOf:\n      - $ref: '#/definitions/%s'\n", parent.name)

	own := make(map[string]string)
	if b.shape.members != hmBare {
		prop := fmt.Sprintf("i%d", level)
		own[prop] = "{type: string}"
		t.props[prop] = strconv.Quote(prop)
	}
	body := ""
	if kind == hmSwitched && !b.shape.undeclared {
		own[field] = "{type: string}"
		body = ", required: [" + field + "]"
	}
	if len(own) == 0 {
		return t
	}
	body = "type: object, properties: {" + propsYAML(own) + "}" + body
	if b.shape.members == hmRef {
		part := t.name + "Part"
		fmt.Fprintf(&b.spec, "      - $ref: '#/definitions/%s'\n", part)
		fmt.Fprintf(&b.parts, "  %s: {%s}\n", part, body)
	} else {
		fmt.Fprintf(&b.spec, "      - {%s}\n", body)
	}

	return t
}

func (b *hmBuilder) leaf(parent *hmType, name string, level int, prop, typ, goName string) *hmType {
	t := parent.child(name)
	if goName != "" {
		t.goType = goName
	}
	t.props[prop] = `"` + prop + `"`
	if typ == "integer" {
		t.props[prop] = "1"
	}
	b.header(t, level, "", goName)
	fmt.Fprintf(&b.spec, "    allOf:\n      - $ref: '#/definitions/%s'\n      - {type: object, properties: {%s: {type: %s}}}\n",
		parent.name, prop, typ)

	return t
}

// cases writes a decode case per type, through every factory above it, and the reject cases of the leaf end.
func (b *hmBuilder) cases(types []*hmType, end, side *hmType) {
	for _, t := range types {
		factories := make([]string, 0, len(t.ancestors)+1)
		for _, a := range t.ancestors {
			factories = append(factories, "factoryOf(Unmarshal"+a.goType+")")
		}
		if t.polymorphic {
			factories = append(factories, "factoryOf(Unmarshal"+t.goType+")")
		}
		fmt.Fprintf(&b.decodes, "\t{%q, %q, []factory{%s}},\n", t.payload(nil), "*models."+t.impl(), strings.Join(factories, ", "))
	}

	if len(end.fields) < 2 || b.shape.undeclared { // a decoder checks only the discriminators it declares
		return
	}
	// the discriminators of the leaf disagree: kind names the leaf, the deepest one its sibling. Every factory above
	// the leaf rejects the value.
	mismatch := end.payload(map[string]string{end.fields[len(end.fields)-1]: side.value})
	for _, a := range end.ancestors {
		fmt.Fprintf(&b.rejects, "\t{%q, factoryOf(Unmarshal%s)},\n", mismatch, a.goType)
	}
}

// holder writes a definition with a property of each polymorphic type, holding the leaf end, and an array of the root
// type, holding a value of each type.
func (b *hmBuilder) holder(types []*hmType, end *hmType) {
	hold := b.prefix + "Hold"
	fmt.Fprintf(&b.spec, "  %s:\n    type: object\n    properties:\n", hold)
	values := make([]string, 0, len(types)+1)
	all := make([]string, 0, len(types))
	for i, t := range types {
		all = append(all, t.payload(nil))
		if !t.polymorphic {
			continue
		}
		fmt.Fprintf(&b.spec, "      p%d: {$ref: '#/definitions/%s'}\n", i, t.name)
		values = append(values, fmt.Sprintf(`"p%d":%s`, i, end.payload(nil)))
	}
	fmt.Fprintf(&b.spec, "      all: {type: array, items: {$ref: '#/definitions/%s'}}\n", types[0].name)
	values = append(values, `"all":[`+strings.Join(all, ",")+`]`)
	fmt.Fprintf(&b.holders, "\t{%q, func() any { return new(%s) }},\n", "{"+strings.Join(values, ",")+"}", hold)
}

func propsYAML(props map[string]string) string {
	keys := slices.Sorted(maps.Keys(props))
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+props[k])
	}

	return strings.Join(parts, ", ")
}

// fixtureServerHierarchyMatrix generates the hierarchies of [hierarchyMatrix] with the options tweak sets, then decodes
// each type through every factory above it, validates it and checks its round trip.
func fixtureServerHierarchyMatrix(tweak func(*GenOpts)) generateFixture {
	document, cases := hierarchyMatrix()

	return generateFixture{
		spec: "hierarchies.yaml",
		prepare: func(t *testing.T, _, target string) *GenOpts {
			t.Helper()

			spec := filepath.Join(target, "hierarchies.yaml")
			require.NoError(t, os.WriteFile(spec, []byte(document), 0o600))
			g := defaultServerOpts(t, spec, target)
			if tweak != nil {
				tweak(g)
			}

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				input, err := os.ReadFile(filepath.Join(hierarchyMatrixFixtures, "matrix_test.go"))
				require.NoError(t, err)
				for name, content := range map[string][]byte{"matrix_test.go": removeBuildTags(input), "cases_test.go": []byte(cases)} {
					require.NoError(t, os.WriteFile(filepath.Join(modelsTarget, name), content, 0o600))
				}

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should decode every type through every factory", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}
