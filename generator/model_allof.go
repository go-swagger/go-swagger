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

// allOfKeys holds the JSON names that the members of a composed type declare, and which members keep the keys they do
// not declare.
type allOfKeys struct {
	built    []int                 // index in the spec allOf of each built member
	declared []map[string]struct{} // JSON names declared by each built member
	captures []bool                // the built member keeps unknown keys: a map
	external []bool                // the built member is an external type: its JSON names are not known
}

// markMemberKeys tells each member of the composed type which keys it receives, and sets the strict check of the
// composed type under --strict-additional-properties.
//
// members are the allOf members as written in the spec, before buildAllOf replaces some of them by a $ref to a new
// type. The GenSchema of the composed type has one allOf member for each built member, in order.
func (sg *schemaGenContext) markMemberKeys(members []spec.Schema) {
	objectAsMap := sg.TypeResolver.objectAsMap
	built := builtAllOfMembers(&spec.Schema{SchemaProps: spec.SchemaProps{AllOf: members}}, objectAsMap)
	if len(built) != len(sg.GenSchema.AllOf) {
		return
	}

	root := sg.TypeResolver.Doc.Spec()
	keys := allOfKeys{
		built:    built,
		declared: make([]map[string]struct{}, len(built)),
		captures: make([]bool, len(built)),
		external: make([]bool, len(built)),
	}
	for position, i := range built {
		keys.declared[position] = make(map[string]struct{})
		collectDeclaredKeys(root, &members[i], keys.declared[position], make(map[string]struct{}))
		keys.captures[position] = capturesKeys(root, &members[i], objectAsMap, make(map[string]struct{}))
		keys.external[position] = classifyAllOfMember(&members[i], objectAsMap) == allOfMemberExternal
	}

	sg.markCapturingMembers(keys)
	if sg.StrictAdditionalProperties {
		sg.markStrictMembers(keys, members)
	}
}

// markCapturingMembers marks the members that keep the keys they do not declare. Without it, such a member receives
// the properties of the other members: a map of integers fails to decode a string property, and a map of any writes
// the property twice.
//
// The first such member keeps the keys that no member declares (SiblingKeys). The next ones receive only the keys
// they declare (OwnKeysOnly), so that each key is held by one member.
func (sg *schemaGenContext) markCapturingMembers(keys allOfKeys) {
	var keeper bool // a member already keeps the keys that no member declares
	for position := range keys.built {
		if !keys.captures[position] {
			continue
		}

		member := &sg.GenSchema.AllOf[position]
		if keeper {
			if member.IsAnonymous && len(member.Properties) > 0 {
				continue // its struct ignores the keys it does not declare, and its map stays empty
			}
			member.CapturesKeys = true
			member.OwnKeysOnly = true
			member.OwnKeys = slices.Sorted(maps.Keys(keys.declared[position]))

			continue
		}
		keeper = true

		siblings := sg.declaredKeys(keys, position)
		for name := range keys.declared[position] {
			delete(siblings, name) // a property declared twice goes to both members
		}
		if len(siblings) == 0 {
			continue // no other member declares a key: the member decodes the whole object
		}
		member.CapturesKeys = true
		member.SiblingKeys = slices.Sorted(maps.Keys(siblings))
	}
}

// markStrictMembers sets the strict check of the composed type, under --strict-additional-properties.
//
// The composed type rejects the keys that neither it nor a member declares: the union of the members' properties, as
// unevaluatedProperties does in later JSON Schema drafts. A member decodes strictly too, so it receives only the keys
// it declares.
//
// The composed type does not check keys when a member keeps unknown keys in a map, or when a member is an external
// type, whose JSON names are not known.
func (sg *schemaGenContext) markStrictMembers(keys allOfKeys, members []spec.Schema) {
	strict := !slices.Contains(keys.captures, true) && !slices.Contains(keys.external, true)
	if strict {
		sg.GenSchema.StrictAllOf = true
		sg.GenSchema.DeclaredKeys = slices.Sorted(maps.Keys(sg.declaredKeys(keys, -1)))
		sg.warnStrictAllOf(members)
	}

	for position, i := range keys.built {
		member := &sg.GenSchema.AllOf[position]
		if member.CapturesKeys || keys.captures[position] {
			continue // the map takes the keys it receives
		}
		switch classifyAllOfMember(&members[i], sg.TypeResolver.objectAsMap) {
		case allOfMemberRef, allOfMemberNested:
			// a generated type, which decodes strictly
			member.OwnKeysOnly = true
			member.OwnKeys = slices.Sorted(maps.Keys(keys.declared[position]))
		default:
			// an inline object decodes into a struct that ignores unknown keys; other members are not objects
		}
	}
}

// declaredKeys returns the JSON names that the composed schema and its members declare, except the member at
// position. Use -1 for all members.
func (sg *schemaGenContext) declaredKeys(keys allOfKeys, position int) map[string]struct{} {
	union := make(map[string]struct{}, len(sg.Schema.Properties))
	for name := range sg.Schema.Properties {
		union[name] = struct{}{}
	}
	for other := range keys.built {
		if other != position {
			maps.Copy(union, keys.declared[other])
		}
	}

	return union
}

// warnStrictAllOf warns about additionalProperties: false on the composed schema or on a member. In JSON Schema
// draft 4, it rejects the properties that the other members declare: such a composition accepts no object with
// properties from two members. The generated code checks the union of the members' properties instead.
func (sg *schemaGenContext) warnStrictAllOf(members []spec.Schema) {
	name := sg.Container
	if name == "" {
		name = sg.Name
	}

	if forbidsAdditionalProperties(&sg.Schema) {
		sg.diagnostics.reportf(SeverityWarning, CodeAllOfAdditionalProperties, "",
			"%q has additionalProperties: false next to its allOf: in JSON Schema, it rejects the properties of the "+
				"allOf members; the generated code rejects only the keys that no member declares", name)
	}

	root := sg.TypeResolver.Doc.Spec()
	for i := range members {
		member := &members[i]
		if target, ok := followRef(root, member, make(map[string]struct{})); ok {
			member = target
		}
		if forbidsAdditionalProperties(member) {
			sg.diagnostics.reportf(SeverityWarning, CodeAllOfAdditionalProperties, "",
				"allOf[%d] in %q has additionalProperties: false: in JSON Schema, it rejects the properties of the "+
					"other members; the generated code rejects only the keys that no member declares", i, name)
		}
	}
}

// forbidsAdditionalProperties tells if schema says additionalProperties: false.
func forbidsAdditionalProperties(schema *spec.Schema) bool {
	additional := schema.AdditionalProperties

	return additional != nil && !additional.Allows && additional.Schema == nil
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
