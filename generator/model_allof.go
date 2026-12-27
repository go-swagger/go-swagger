// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"maps"
	"reflect"
	"slices"

	"github.com/go-openapi/spec"

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
)

// allOfMemberKind classifies a member of an allOf by what it adds to the composed schema.
type allOfMemberKind uint8

const (
	// allOfMemberRef is a $ref to a definition.
	allOfMemberRef allOfMemberKind = iota + 1
	// allOfMemberExternal is a type set by x-go-type.
	allOfMemberExternal
	// allOfMemberNested is a nested allOf.
	allOfMemberNested
	// allOfMemberObject is an inline object: properties, additionalProperties, a discriminator or x-go-map.
	allOfMemberObject
	// allOfMemberTyped is any other inline type: a primitive, an array, a format, anyOf, oneOf or not.
	allOfMemberTyped
	// allOfMemberAnnotation has only annotations and extensions. It is inlined into the composed schema.
	allOfMemberAnnotation
	// allOfMemberValidation has validations, and no type. It is inlined into the composed schema.
	allOfMemberValidation
)

// IsInlined tells if the member is merged into the composed schema, instead of being a part of the composed type.
func (k allOfMemberKind) IsInlined() bool {
	return k == allOfMemberAnnotation || k == allOfMemberValidation
}

// classifyAllOfMember returns the kind of an allOf member.
//
// "type: object" alone does not make a member an object: in a composition, every member describes the same object.
// The member is an object when it renders as a map, as the type resolver decides with objectAsMap
// (--with-object-as-map): see [wantsMap].
func classifyAllOfMember(member *spec.Schema, objectAsMap bool) allOfMemberKind {
	switch {
	case member.Ref.String() != "":
		return allOfMemberRef
	case hasExtension(member, extensions.GoType):
		return allOfMemberExternal
	case len(member.AllOf) > 0:
		return allOfMemberNested
	case len(member.Properties) > 0 || member.AdditionalProperties != nil || len(member.PatternProperties) > 0 ||
		member.Discriminator != "" || wantsMap(member, objectAsMap):
		return allOfMemberObject
	case (len(member.Type) > 0 && !isObjectType(member.Type)) || member.Format != "" || member.Items != nil ||
		member.AdditionalItems != nil || len(member.AnyOf) > 0 || len(member.OneOf) > 0 || member.Not != nil:
		return allOfMemberTyped
	case hasAllOfValidations(member):
		return allOfMemberValidation
	default:
		return allOfMemberAnnotation
	}
}

// builtAllOfMembers returns the index in schema.AllOf of each member that buildAllOf builds, in order. The GenSchema
// of the composed type has one allOf member for each.
func builtAllOfMembers(schema *spec.Schema, objectAsMap bool) []int {
	indices := make([]int, 0, len(schema.AllOf))
	for i := range schema.AllOf {
		if !classifyAllOfMember(&schema.AllOf[i], objectAsMap).IsInlined() {
			indices = append(indices, i)
		}
	}

	return indices
}

func hasExtension(schema *spec.Schema, name string) bool {
	_, ok := schema.Extensions[name]

	return ok
}

func isObjectType(types spec.StringOrArray) bool {
	return len(types) == 1 && types[0] == object
}

func hasAllOfValidations(schema *spec.Schema) bool {
	v := schema.Validations()

	return len(schema.Required) > 0 || v.HasNumberValidations() || v.HasStringValidations() ||
		v.HasArrayValidations() || v.HasEnum() || v.HasObjectValidations()
}

// hasOwnShape tells if a composed schema declares a structure next to its allOf. Such a schema keeps its allOf:
// lifting a member would drop the structure.
func hasOwnShape(schema *spec.Schema) bool {
	return len(schema.Properties) > 0 || len(schema.PatternProperties) > 0 || schema.Items != nil ||
		(schema.AdditionalProperties != nil && (schema.AdditionalProperties.Allows || schema.AdditionalProperties.Schema != nil))
}

// inlineAllOfMembers merges the annotation and validation members of an allOf into the composed schema.
//
// The merged members stay in the allOf, so the other members keep their index and their name. The steps that build
// the members skip them.
//
// The composed schema keeps its own values: a member value that differs is ignored, with a warning for a validation
// or an extension. A required name
// goes to the schema that declares the property: the composed schema itself, or an inline object member. The
// generated code cannot enforce a name declared elsewhere, such as in a $ref member: this emits a warning.
//
// The schema is shared with the spec: inlineAllOfMembers copies the maps and slices it changes.
func (sg *schemaGenContext) inlineAllOfMembers() {
	if len(sg.Schema.AllOf) == 0 {
		return
	}

	name := sg.Container
	if name == "" {
		name = sg.Name
	}

	var cloned bool
	for i := range sg.Schema.AllOf {
		member := sg.Schema.AllOf[i]
		if !classifyAllOfMember(&member, sg.TypeResolver.objectAsMap).IsInlined() {
			continue
		}

		for _, key := range fillAnnotations(&sg.Schema, &member) {
			sg.diagnostics.reportf(SeverityWarning, CodeAllOfConflict, "",
				"allOf[%d] in %q sets %s, which the composed schema sets to another value: the composed value is kept",
				i, name, key)
		}

		for _, required := range member.Required {
			if !cloned {
				sg.Schema.AllOf = slices.Clone(sg.Schema.AllOf)
				cloned = true
			}
			if !routeRequired(&sg.Schema, required) {
				sg.diagnostics.reportf(SeverityWarning, CodeAllOfRequired, "",
					"allOf[%d] in %q requires %q, which neither the composed schema nor an inline member declares: "+
						"the generated code does not enforce it", i, name, required)
			}
		}
	}
}

// routeRequired adds name to the required list of the schema that declares it: the composed schema, or an inline
// object member. It returns false when none declares it.
//
// The caller has cloned composed.AllOf.
func routeRequired(composed *spec.Schema, name string) bool {
	if _, ok := composed.Properties[name]; ok {
		composed.Required = appendRequired(composed.Required, name)

		return true
	}

	for j := range composed.AllOf {
		member := &composed.AllOf[j]
		if member.Ref.String() != "" {
			continue
		}
		if _, ok := member.Properties[name]; ok {
			member.Required = appendRequired(member.Required, name)

			return true
		}
	}

	return false
}

// appendRequired returns a new slice with name added, unless required already has it.
func appendRequired(required []string, name string) []string {
	if slices.Contains(required, name) {
		return required
	}

	return append(slices.Clip(required), name)
}

// fillAnnotations copies into composed the annotations, validations and extensions of member that composed does not
// set. It returns the keys that both set to different values. It does not copy required.
func fillAnnotations(composed, member *spec.Schema) []string {
	var conflicts []string
	fill := func(key string, isSet, differs bool, set func()) {
		switch {
		case !isSet:
			set()
		case differs:
			conflicts = append(conflicts, key)
		}
	}

	// the composed schema keeps its own documentation without a warning: no generated code depends on it
	if composed.Description == "" {
		composed.Description = member.Description
	}
	if composed.Title == "" {
		composed.Title = member.Title
	}
	fill("default", composed.Default != nil, member.Default != nil && !reflect.DeepEqual(composed.Default, member.Default),
		func() { composed.Default = member.Default })
	fill("example", composed.Example != nil, member.Example != nil && !reflect.DeepEqual(composed.Example, member.Example),
		func() { composed.Example = member.Example })
	if member.ExternalDocs != nil && composed.ExternalDocs == nil {
		composed.ExternalDocs = member.ExternalDocs
	}
	if member.XML != nil && composed.XML == nil {
		composed.XML = member.XML
	}
	composed.ReadOnly = composed.ReadOnly || member.ReadOnly

	conflicts = append(conflicts, fillValidations(composed, member)...)

	for _, key := range slices.Sorted(maps.Keys(member.Extensions)) {
		value := member.Extensions[key]
		existing, isSet := composed.Extensions[key]
		fill(key, isSet, !reflect.DeepEqual(existing, value), func() {
			composed.Extensions = maps.Clone(composed.Extensions)
			if composed.Extensions == nil {
				composed.Extensions = make(spec.Extensions, len(member.Extensions))
			}
			composed.Extensions[key] = value
		})
	}

	return conflicts
}

// fillValidations copies into composed the validations of member that composed does not set. It returns the
// validations that both set to different values.
func fillValidations(composed, member *spec.Schema) []string {
	have := composed.Validations()
	add := member.Validations()
	var conflicts []string

	fillPtr := func(key string, dst **float64, src *float64) {
		switch {
		case src == nil:
		case *dst == nil:
			*dst = src
		case **dst != *src:
			conflicts = append(conflicts, key)
		}
	}
	fillInt := func(key string, dst **int64, src *int64) {
		switch {
		case src == nil:
		case *dst == nil:
			*dst = src
		case **dst != *src:
			conflicts = append(conflicts, key)
		}
	}

	if add.Maximum != nil && have.Maximum == nil {
		have.ExclusiveMaximum = add.ExclusiveMaximum
	}
	fillPtr("maximum", &have.Maximum, add.Maximum)
	if add.Minimum != nil && have.Minimum == nil {
		have.ExclusiveMinimum = add.ExclusiveMinimum
	}
	fillPtr("minimum", &have.Minimum, add.Minimum)
	fillPtr("multipleOf", &have.MultipleOf, add.MultipleOf)
	fillInt("maxLength", &have.MaxLength, add.MaxLength)
	fillInt("minLength", &have.MinLength, add.MinLength)
	fillInt("maxItems", &have.MaxItems, add.MaxItems)
	fillInt("minItems", &have.MinItems, add.MinItems)
	fillInt("maxProperties", &have.MaxProperties, add.MaxProperties)
	fillInt("minProperties", &have.MinProperties, add.MinProperties)

	switch {
	case add.Pattern == "":
	case have.Pattern == "":
		have.Pattern = add.Pattern
	case have.Pattern != add.Pattern:
		conflicts = append(conflicts, "pattern")
	}
	switch {
	case len(add.Enum) == 0:
	case len(have.Enum) == 0:
		have.Enum = add.Enum
	case !reflect.DeepEqual(have.Enum, add.Enum):
		conflicts = append(conflicts, "enum")
	}
	have.UniqueItems = have.UniqueItems || add.UniqueItems

	composed.SetValidations(have)

	return conflicts
}

// withoutAllOf returns composed without its allOf, all of whose members are inlined. It takes "type: object" from
// the members when composed has no type.
func withoutAllOf(composed spec.Schema) spec.Schema {
	members := composed.AllOf
	composed.AllOf = nil
	if len(composed.Type) > 0 {
		return composed
	}
	for i := range members {
		if isObjectType(members[i].Type) {
			composed.Type = members[i].Type

			break
		}
	}

	return composed
}

// liftedAllOfMember returns the member that a composed schema reduces to, and true. This is the case when the
// composed schema has no structure of its own, and all members but one are inlined. The one left must be a named
// object or a primitive: lifting an inline object would render an inline struct.
//
// It returns false when a member is a discriminated base type: the composed schema is a subtype, and lifting the base
// would turn it into an interface.
func (sg *schemaGenContext) liftedAllOfMember() (spec.Schema, bool, error) {
	if hasOwnShape(&sg.Schema) {
		return spec.Schema{}, false, nil
	}

	var lifted *spec.Schema
	for i := range sg.Schema.AllOf {
		member := sg.Schema.AllOf[i]
		if classifyAllOfMember(&member, sg.TypeResolver.objectAsMap).IsInlined() {
			continue // merged into the composed schema: not resolved alone, and never a base type
		}
		tpe, err := sg.TypeResolver.ResolveSchema(&member, true, true)
		if err != nil {
			return spec.Schema{}, false, err
		}
		if tpe.IsBaseType {
			return spec.Schema{}, false, nil
		}
		if lifted != nil {
			return spec.Schema{}, false, nil // several members define the type: a real composition
		}
		if (tpe.IsAnonymous || !tpe.IsComplexObject) && !tpe.IsPrimitive {
			return spec.Schema{}, false, nil
		}
		lifted = &member
	}

	if lifted == nil {
		return spec.Schema{}, false, nil
	}

	return *lifted, true, nil
}

// markKeyCapturingMembers marks the members of the composed type that keep the keys they do not declare. Without it,
// such a member receives the properties of the other members: a map of integers fails to decode a string property, and
// a map of any writes the property twice.
//
// The first such member keeps the keys that no member declares (SiblingKeys). The next ones receive only the keys
// they declare (OwnKeysOnly), so that each key is held by one member.
//
// members are the allOf members as written in the spec, before buildAllOf replaces some of them by a $ref to a new
// type. The GenSchema of the composed type has one allOf member for each built member, in order.
func (sg *schemaGenContext) markKeyCapturingMembers(members []spec.Schema) {
	objectAsMap := sg.TypeResolver.objectAsMap
	built := builtAllOfMembers(&spec.Schema{SchemaProps: spec.SchemaProps{AllOf: members}}, objectAsMap)
	if len(built) != len(sg.GenSchema.AllOf) {
		return
	}

	root := sg.TypeResolver.Doc.Spec()
	declared := make([]map[string]struct{}, len(built))
	captures := make([]bool, len(built))
	var anyCaptures bool
	for position, i := range built {
		declared[position] = make(map[string]struct{})
		collectDeclaredKeys(root, &members[i], declared[position], make(map[string]struct{}))
		captures[position] = capturesKeys(root, &members[i], objectAsMap, make(map[string]struct{}))
		anyCaptures = anyCaptures || captures[position]
	}
	if !anyCaptures {
		return
	}

	var keeper bool // a member already keeps the keys that no member declares
	for position := range built {
		if !captures[position] {
			continue
		}

		member := &sg.GenSchema.AllOf[position]
		if keeper {
			if member.IsAnonymous && len(member.Properties) > 0 {
				continue // its struct ignores the keys it does not declare, and its map stays empty
			}
			member.CapturesKeys = true
			member.OwnKeysOnly = true
			member.OwnKeys = slices.Sorted(maps.Keys(declared[position]))

			continue
		}
		keeper = true

		siblings := make(map[string]struct{}, len(sg.Schema.Properties))
		for name := range sg.Schema.Properties {
			siblings[name] = struct{}{}
		}
		for other := range built {
			if other != position {
				maps.Copy(siblings, declared[other])
			}
		}
		for name := range declared[position] {
			delete(siblings, name) // a property declared twice goes to both members
		}

		if len(siblings) == 0 {
			continue // no other member declares a key: the member decodes the whole object
		}
		member.CapturesKeys = true
		member.SiblingKeys = slices.Sorted(maps.Keys(siblings))
	}
}

// collectDeclaredKeys adds to keys the JSON names of the properties that schema declares, following $ref and allOf.
// visited holds the $ref already followed.
func collectDeclaredKeys(root *spec.Swagger, schema *spec.Schema, keys, visited map[string]struct{}) {
	if target, ok := followRef(root, schema, visited); ok {
		collectDeclaredKeys(root, target, keys, visited)

		return
	}

	for name := range schema.Properties {
		keys[name] = struct{}{}
	}
	for i := range schema.AllOf {
		collectDeclaredKeys(root, &schema.AllOf[i], keys, visited)
	}
}

// capturesKeys tells if schema keeps the JSON keys it does not declare: a map, or an allOf with a map member. An
// external type (x-go-type) is not known: it does not capture keys.
func capturesKeys(root *spec.Swagger, schema *spec.Schema, objectAsMap bool, visited map[string]struct{}) bool {
	if target, ok := followRef(root, schema, visited); ok {
		return capturesKeys(root, target, objectAsMap, visited)
	}
	if schema.Ref.String() != "" || hasExtension(schema, extensions.GoType) {
		return false
	}

	if additional := schema.AdditionalProperties; additional != nil && (additional.Allows || additional.Schema != nil) {
		return true
	}
	if wantsMap(schema, objectAsMap) {
		return true
	}
	for i := range schema.AllOf {
		member := &schema.AllOf[i]
		if !classifyAllOfMember(member, objectAsMap).IsInlined() && capturesKeys(root, member, objectAsMap, visited) {
			return true
		}
	}

	return false
}

// followRef returns the schema that the $ref of schema points to. It returns false when schema has no $ref, when the
// $ref does not resolve, or when it was already followed.
func followRef(root *spec.Swagger, schema *spec.Schema, visited map[string]struct{}) (*spec.Schema, bool) {
	ref := schema.Ref.String()
	if ref == "" {
		return nil, false
	}
	if _, seen := visited[ref]; seen {
		return nil, false
	}
	visited[ref] = struct{}{}

	target, err := spec.ResolveRef(root, &schema.Ref)
	if err != nil || target == nil {
		return nil, false
	}

	return target, true
}
