// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/go-openapi/spec"

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
	"github.com/go-swagger/go-swagger/generator/internal/goident"
	"github.com/go-swagger/go-swagger/generator/internal/naming"
)

// ErrNameConflict is returned with [GenOpts.StopOnNameConflict] when a name from the spec takes the name of a method
// or a field that the templates generate on the same type.
var ErrNameConflict = errors.New("name conflict")

// Suffixes added to the Go name of a member that takes a reserved name, e.g. ValidateField.
const (
	propertySuffix  = "Field"
	parameterSuffix = "Param"
	headerSuffix    = "Header"
)

// reservedNames maps a Go name to the method or field that the templates generate with this name,
// e.g. "Validate" to "method Validate".
//
// IMPORTANT: the functions that fill these lists must change with the templates. When you add an exported method or
// field to a template, on a type that also holds fields generated from the spec (model, parameters, responses, URL
// builder), add its name to the matching function:
//
//   - [schemaGenContext.reservedPropertyNames] for models and inline structs;
//   - [parameterReservedNames] for client parameters, server parameters and URL builders;
//   - [headerReservedNames] for client and server responses.
//
// Otherwise a spec with a property, a parameter or a header of the same name generates code that does not compile.
type reservedNames map[string]string

func (r reservedNames) methods(names ...string) {
	for _, name := range names {
		r[name] = "method " + name
	}
}

func (r reservedNames) fields(names ...string) {
	for _, name := range names {
		r[name] = "field " + name
	}
}

// derivedName is a method name built from the Go name of a member, e.g. GetName for the property name.
type derivedName struct {
	prefix string
	suffix string
}

func (d derivedName) of(goName string) string {
	return d.prefix + goName + d.suffix
}

// memberNames deconflicts the Go names of the members of one generated type: the properties of a model, the parameters
// of an operation, the headers of a response.
type memberNames struct {
	suffix  string                   // added to a Go name that conflicts
	fixed   reservedNames            // names the templates generate for this kind of type
	derived []derivedName            // methods generated for each member, e.g. Get<Name>
	scoped  map[string]reservedNames // names reserved for some members only, by member

	// explicit holds the members named with x-go-name: they keep their name, and a conflict is only reported
	explicit map[string]bool
}

// resolve returns the Go name of each member, keyed by its name in the spec, given their names before deconfliction.
//
// A member conflicts when its Go name is in the fixed list or is a method derived from another member, or when a method
// derived from it is in the fixed list (parameter defaults gives WithDefaults). It gets the suffix, then a number when
// the name with the suffix is taken too: ValidateField, ValidateField2, ...
// The members are visited in the order of their spec names, so the result does not depend on map order.
//
// A member named with x-go-name keeps its name: the author chose it. If it conflicts, report receives it with
// to == from, and the code does not compile.
//
// report receives each rename, with the name that caused it. It returns an error to stop.
func (m memberNames) resolve(goNames map[string]string, report func(member, from, to, reason string) error) (map[string]string, error) {
	members := make([]string, 0, len(goNames))
	for member := range goNames {
		members = append(members, member)
	}
	slices.Sort(members)

	resolved := maps.Clone(goNames)

	// a rename changes the derived names: loop until no member changes. Each pass renames at least one member, and a
	// renamed member never conflicts again with the same name, so this ends.
	for range len(members) + 1 {
		reserved := m.reserved(resolved)
		changed := false

		for _, member := range members {
			if m.explicit[member] {
				continue
			}

			goName := resolved[member]
			reason, conflicts := m.conflict(member, goName, reserved)
			if !conflicts {
				continue
			}

			renamed := m.rename(goName, member, resolved, reserved)
			if err := report(member, goName, renamed, reason); err != nil {
				return nil, err
			}
			resolved[member] = renamed
			changed = true

			break // recompute the derived names
		}

		if !changed {
			break
		}
	}

	reserved := m.reserved(resolved)
	for _, member := range members {
		if !m.explicit[member] {
			continue
		}

		goName := resolved[member]
		if reason, conflicts := m.conflict(member, goName, reserved); conflicts {
			if err := report(member, goName, goName, reason); err != nil {
				return nil, err
			}
		}
	}

	return resolved, nil
}

type reservedFor struct {
	text   string
	member string // the member the name is derived from, if any
}

// conflict returns the name that goName, the Go name of member, conflicts with.
func (m memberNames) conflict(member, goName string, reserved map[string]reservedFor) (string, bool) {
	if r, ok := reserved[goName]; ok && r.member != member {
		return r.text, true
	}

	if text, ok := m.scoped[member][goName]; ok {
		return text, true
	}

	for _, d := range m.derived {
		if r, ok := reserved[d.of(goName)]; ok && r.member == "" {
			return r.text, true
		}
	}

	return "", false
}

// reserved returns the fixed names and the names derived from the members.
func (m memberNames) reserved(goNames map[string]string) map[string]reservedFor {
	reserved := make(map[string]reservedFor, len(m.fixed)+len(m.derived)*len(goNames))
	for name, text := range m.fixed {
		reserved[name] = reservedFor{text: text}
	}

	for member, goName := range goNames {
		for _, d := range m.derived {
			name := d.of(goName)
			if _, isFixed := reserved[name]; isFixed {
				continue
			}
			reserved[name] = reservedFor{text: "method " + name, member: member}
		}
	}

	return reserved
}

// rename returns goName with the suffix, then with a number, until the name is neither reserved nor the Go name of
// another member.
func (m memberNames) rename(goName, member string, goNames map[string]string, reserved map[string]reservedFor) string {
	taken := func(name string) bool {
		if _, conflicts := m.conflict(member, name, reserved); conflicts {
			return true
		}
		for other, otherName := range goNames {
			if other != member && otherName == name {
				return true
			}
		}

		return false
	}

	candidate := goName + m.suffix
	for i := 2; taken(candidate); i++ {
		candidate = goName + m.suffix + strconv.Itoa(i)
	}

	return candidate
}

// nameConflictReporter returns the report function for [memberNames.resolve]: it reports a warning at the location of
// the member, or returns an error when stop is set ([GenOpts.StopOnNameConflict]).
//
// describe returns the member as the message shows it, e.g. `property "validate"`.
func nameConflictReporter(stop bool, d *diagnostics, describe, locate func(member string) string) func(member, from, to, reason string) error {
	return func(member, from, to, reason string) error {
		location := locate(member)
		message := fmt.Sprintf("%s is named %s instead of %s: the generated type has a %s. Set x-go-name to choose the name",
			describe(member), to, from, reason)
		if to == from {
			message = fmt.Sprintf("%s keeps the name %s from x-go-name, but the generated type has a %s: the code does not compile",
				describe(member), from, reason)
		}
		if stop {
			return fmt.Errorf("%s: %s: %w", location, message, ErrNameConflict)
		}

		d.reportf(SeverityWarning, CodeNameConflict, location, "%s", message)

		return nil
	}
}

// propertyNames returns the deconflicter of the properties of sg, an object rendered as a struct or, for a base type,
// as an interface.
//
// Keep in sync with the templates: schema.gotmpl, schemapolymorphic.gotmpl, schemavalidator.gotmpl,
// schemaembedded.gotmpl and serializers/*.gotmpl.
func (sg *schemaGenContext) propertyNames() memberNames {
	m := memberNames{suffix: propertySuffix}

	if sg.ownerReserved != nil {
		// the properties of an inline member of allOf are fields of the enclosing type
		m.fixed = sg.ownerReserved
	} else {
		m.fixed = sg.typeMethods(false)
	}

	switch {
	case sg.isBaseType():
		// the base type is an interface with a getter and a setter for each property
		m.derived = append(m.derived, derivedName{prefix: "Set"})
	case sg.WantsGetters:
		m.derived = append(m.derived, derivedName{prefix: "Get"})
	}

	return m
}

// typeMethods returns the methods the templates generate on the type of sg, a named object or an object composed
// with allOf.
func (sg *schemaGenContext) typeMethods(composed bool) reservedNames {
	reserved := reservedNames{}

	if sg.isBaseType() {
		reserved.methods("Validate", "ContextValidate") // the interface embeds runtime.Validatable

		return reserved
	}

	if sg.IncludeValidator {
		reserved.methods("Validate", "ContextValidate")
	}
	// GenSchema.WantsMarshalBinary (model.go) is true for every struct with properties, except a base type
	reserved.methods("MarshalBinary", "UnmarshalBinary")
	if sg.WantsStringer {
		reserved.methods("String")
	}
	if sg.WantsDeepCopy {
		reserved.methods("DeepCopy", "DeepCopyInto")
	}

	parent, isSubType := sg.parentRef()
	if composed || isSubType || sg.Schema.AdditionalProperties != nil {
		reserved.methods("MarshalJSON", "UnmarshalJSON")
	}

	if isSubType {
		// a subtype implements the interface of its base type: a getter and a setter for each property of the base
		for _, goName := range sg.ancestorProperties(parent) {
			reserved[goName] = "method " + goName + " of the base type"
			reserved["Set"+goName] = "method Set" + goName + " of the base type"
		}
	}

	return reserved
}

// isBaseType reports whether sg is a named definition with a discriminator, rendered as an interface.
func (sg *schemaGenContext) isBaseType() bool {
	if sg.Discrimination == nil || !sg.Named {
		return false
	}
	_, ok := sg.Discrimination.Discriminators["#/definitions/"+sg.Name]

	return ok
}

// parentRef returns the $ref of the base type when sg is a named subtype.
func (sg *schemaGenContext) parentRef() (string, bool) {
	if sg.Discrimination == nil || !sg.Named {
		return "", false
	}
	dse, ok := sg.Discrimination.Discriminated["#/definitions/"+sg.Name]
	if !ok {
		return "", false
	}

	return dse.ParentRef.String(), true
}

// ancestorProperties returns the Go names of the properties of the base type at ref, and of its own base types.
func (sg *schemaGenContext) ancestorProperties(ref string) []string {
	var names []string
	seen := make(map[string]bool)

	for ref != "" && !seen[ref] {
		seen[ref] = true
		name := path.Base(ref)
		definition, ok := sg.TypeResolver.Doc.Spec().Definitions[name]
		if !ok {
			break
		}

		for _, schema := range append([]spec.Schema{definition}, definition.AllOf...) {
			for property, propertySchema := range schema.Properties {
				names = append(names, goident.SchemaName(&propertySchema, property, sg.mangler))
			}
		}

		next := ""
		if dse, isSubType := sg.Discrimination.Discriminated[ref]; isSubType {
			next = dse.ParentRef.String()
		}
		ref = next
	}

	return names
}

// resolvePropertyNames sets the Go names of the properties of sg, in sg.propertyGoNames.
func (sg *schemaGenContext) resolvePropertyNames() error {
	if len(sg.Schema.Properties) == 0 {
		return nil
	}

	goNames := make(map[string]string, len(sg.Schema.Properties))
	explicit := make(map[string]bool)
	for name, schema := range sg.Schema.Properties {
		goNames[name] = goident.SchemaName(&schema, name, sg.mangler)
		explicit[name] = hasGoName(schema.Extensions, sg.mangler)
	}

	locate := func(member string) string {
		if sg.ownerReserved != nil { // the index of the allOf member is not known here
			return pointerTo("definitions", sg.TypeResolver.ModelName)
		}

		return pointerTo("definitions", sg.TypeResolver.ModelName, "properties", member)
	}
	describe := func(member string) string { return fmt.Sprintf("property %q", member) }
	report := nameConflictReporter(sg.stopOnNameConflict, sg.diagnostics, describe, locate)
	names := sg.propertyNames()
	names.explicit = explicit
	resolved, err := names.resolve(goNames, report)
	if err != nil {
		return err
	}

	sg.propertyGoNames = resolved

	return nil
}

// parameterNames returns the deconflicter of the parameters of an operation. One Go name serves the client parameters,
// or the server parameters and the URL builder, so the list depends on the target of the run.
//
// Members are keyed by [parameterKey]. The client fields for the timeout and the context have their own rule, see
// [codeGenOpBuilder.paramMappings].
//
// Keep in sync with the templates: client/parameter.gotmpl, server/parameter.gotmpl and server/urlbuilder.gotmpl.
func parameterNames(opts *GenOpts, members []string) memberNames {
	m := memberNames{suffix: parameterSuffix, fixed: reservedNames{}}

	if opts.IsClient {
		m.fixed.fields("HTTPClient")
		m.fixed.methods("WithDefaults", "SetDefaults", "WithHTTPClient", "SetHTTPClient", "WriteToRequest")
		m.derived = append(m.derived, derivedName{prefix: "With"}, derivedName{prefix: "Set"})

		return m
	}

	if opts.IncludeParameters {
		m.fixed.fields("HTTPRequest")
		m.fixed.methods("BindRequest")
		if opts.WantsGetters {
			m.derived = append(m.derived, derivedName{prefix: "Get"})
		}
	}

	if opts.IncludeURLBuilder {
		// only the path and query parameters are fields of the URL builder
		urlBuilder := reservedNames{}
		urlBuilder.methods("WithBasePath", "SetBasePath", "Build", "Must", "String", "BuildFull", "StringFull")
		m.scoped = make(map[string]reservedNames)
		for _, member := range members {
			if in, _ := splitParameterKey(member); in == "path" || in == "query" {
				m.scoped[member] = urlBuilder
			}
		}
	}

	return m
}

// parameterKey identifies a parameter among the members of [parameterNames]: two parameters may have the same name in
// different locations.
func parameterKey(in, name string) string {
	return in + "\x00" + name
}

func splitParameterKey(key string) (in, name string) {
	in, name, _ = strings.Cut(key, "\x00")

	return in, name
}

// headerNames returns the deconflicter of the headers of a response. One Go name serves the client or the server
// response, so the list depends on the target of the run.
//
// Keep in sync with the templates: client/response.gotmpl and server/responses.gotmpl.
func headerNames(opts *GenOpts, operationName string, hasPayload, isDefault bool) memberNames {
	m := memberNames{suffix: headerSuffix, fixed: reservedNames{}}

	if opts.IsClient {
		m.fixed.methods("Code", "IsCode", "IsSuccess", "IsRedirect", "IsClientError", "IsServerError", "Error", "String")
		if hasPayload {
			m.fixed.fields("Payload")
			m.fixed.methods("GetPayload")
		}

		return m
	}

	m.fixed.methods("WriteResponse", "Code")
	m.derived = append(m.derived, derivedName{prefix: "With"}, derivedName{prefix: "Set"})
	if hasPayload {
		m.fixed.fields("Payload")
		m.fixed.methods("WithPayload", "SetPayload", "WithPayloadValue", "SetPayloadValue")
	}
	if isDefault {
		m.fixed.methods("WithStatusCode", "SetStatusCode")
	}
	if opts.StrictResponders {
		m.fixed.methods(operationName + "Responder")
	}

	return m
}

// resolveParameterNames renames in idMapping the parameters that take the name of a generated method or field, see
// [parameterNames].
func (b *codeGenOpBuilder) resolveParameterNames(params map[string]spec.Parameter, idMapping map[string]map[string]string) error {
	goNames := make(map[string]string)
	for in, names := range idMapping {
		for name, goName := range names {
			goNames[parameterKey(in, name)] = goName
		}
	}

	explicit := make(map[string]bool)
	for _, p := range params {
		explicit[parameterKey(p.In, p.Name)] = hasGoName(p.Extensions, b.GenOpts.LanguageOpts.Mangler)
	}
	if len(goNames) == 0 {
		return nil
	}

	members := make([]string, 0, len(goNames))
	for member := range goNames {
		members = append(members, member)
	}

	describe := func(member string) string {
		in, name := splitParameterKey(member)

		return fmt.Sprintf("parameter %q in %s", name, in)
	}
	locate := func(string) string { return pointerTo("paths", b.Path, strings.ToLower(b.Method)) }
	report := nameConflictReporter(b.GenOpts.StopOnNameConflict, b.GenOpts.diagnostics, describe, locate)

	names := parameterNames(b.GenOpts, members)
	names.explicit = explicit
	resolved, err := names.resolve(goNames, report)
	if err != nil {
		return err
	}

	for member, goName := range resolved {
		in, name := splitParameterKey(member)
		idMapping[in][name] = goName
	}

	return nil
}

// resolveHeaderNames returns the Go names of the headers of resp, with the headers that take the name of a generated
// method or field renamed, see [headerNames].
func (b *codeGenOpBuilder) resolveHeaderNames(resp spec.Response, code int) (map[string]string, error) {
	goNames := make(map[string]string, len(resp.Headers))
	explicit := make(map[string]bool)
	for name, header := range resp.Headers {
		goNames[name] = goident.ExtensionName(header.Extensions, name, b.GenOpts.LanguageOpts.Mangler)
		explicit[name] = hasGoName(header.Extensions, b.GenOpts.LanguageOpts.Mangler)
	}
	if len(goNames) == 0 {
		return goNames, nil
	}

	describe := func(member string) string { return fmt.Sprintf("header %q", member) }
	status := "default"
	if code > 0 {
		status = strconv.Itoa(code)
	}
	locate := func(member string) string {
		return pointerTo("paths", b.Path, strings.ToLower(b.Method), "responses", status, "headers", member)
	}
	report := nameConflictReporter(b.GenOpts.StopOnNameConflict, b.GenOpts.diagnostics, describe, locate)
	operationName := b.Name
	if pascalize, ok := b.GenOpts.funcMap["pascalize"].(func(string) string); ok {
		operationName = pascalize(b.Name) // as the template names the Responder method
	}

	names := headerNames(b.GenOpts, operationName, resp.Schema != nil, code == -1)
	names.explicit = explicit

	return names.resolve(goNames, report)
}

// hasGoName reports whether ext holds a valid x-go-name: the author chose the Go name.
func hasGoName(ext spec.Extensions, mangler naming.Mangler) bool {
	if _, ok := ext[extensions.GoName]; !ok {
		return false
	}
	_, err := goident.ExtensionNameOrError(ext, "", mangler)

	return err == nil
}
