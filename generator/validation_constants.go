// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/go-swagger/go-swagger/generator/internal/funcmaps"
)

// ValidationConstant is one exported constant generated for a validation parameter.
type ValidationConstant struct {
	Name  string // Name is the exported Go identifier.
	Value string // Value is the Go literal templates would otherwise inline.
}

func (s *sharedValidations) applyValidationConstants(prefix, goType string) {
	if !exportedGoIdent(prefix) {
		return
	}

	s.MinLengthConst = s.addIntConstant(prefix+"MinLength", s.MinLength)
	s.MaxLengthConst = s.addIntConstant(prefix+"MaxLength", s.MaxLength)
	s.MinItemsConst = s.addIntConstant(prefix+"MinItems", s.MinItems)
	s.MaxItemsConst = s.addIntConstant(prefix+"MaxItems", s.MaxItems)
	s.MinPropertiesConst = s.addIntConstant(prefix+"MinProperties", s.MinProperties)
	s.MaxPropertiesConst = s.addIntConstant(prefix+"MaxProperties", s.MaxProperties)
	s.MinimumConst = s.addFloatConstant(prefix+"Minimum", s.Minimum, goType, true)
	s.MaximumConst = s.addFloatConstant(prefix+"Maximum", s.Maximum, goType, true)
	s.MultipleOfConst = s.addFloatConstant(prefix+"MultipleOf", s.MultipleOf, goType, false)
}

func (s *sharedValidations) addIntConstant(name string, value *int64) string {
	if value == nil || !exportedGoIdent(name) {
		return ""
	}

	return s.addConstant(name, strconv.FormatInt(*value, 10))
}

func (s *sharedValidations) addFloatConstant(name string, value *float64, goType string, integerBoundPath bool) string {
	literal := funcmaps.NumericLiteral(value, goType, integerBoundPath)
	if literal == "" || !exportedGoIdent(name) {
		return ""
	}

	return s.addConstant(name, literal)
}

func (s *sharedValidations) addConstant(name, value string) string {
	s.ValidationConstants = append(s.ValidationConstants, ValidationConstant{Name: name, Value: value})

	return name
}

// stripValidationConstants drops generated constant names so a copy of these
// validations prints the original literals. The schema that owns the constants
// is left unchanged.
func (s *sharedValidations) stripValidationConstants() {
	s.MinLengthConst = ""
	s.MaxLengthConst = ""
	s.MinimumConst = ""
	s.MaximumConst = ""
	s.MultipleOfConst = ""
	s.MinItemsConst = ""
	s.MaxItemsConst = ""
	s.MinPropertiesConst = ""
	s.MaxPropertiesConst = ""
	s.ValidationConstants = nil
}

func (g *GenSchema) applyValidationConstants(prefix string) {
	g.sharedValidations.applyValidationConstants(prefix, g.UnderlyingType())
}

func (sg *schemaGenContext) validationConstantPrefix() string {
	name := sg.GenSchema.GoName
	if name == "" {
		name = sg.GenSchema.Name
	}
	if (sg.IsProperty || sg.IsElem) && sg.Container != "" {
		parent := sg.Container
		if sg.pascalize != nil {
			parent = sg.pascalize(parent)
		}
		name = parent + name
	}
	if sg.IsElem {
		name += "Item"
	}

	return name
}

func (sg *schemaGenContext) assignOwnValidationConstants() {
	if !sg.ValidationConstants || len(sg.GenSchema.ValidationConstants) > 0 {
		return
	}
	sg.GenSchema.applyValidationConstants(sg.validationConstantPrefix())
}

// ExportedValidationConstants returns the constants this schema's generated
// file must declare: its own bounds, plus bounds inlined from primitive
// properties and array items. Nested named types declare their own constants.
func (g GenSchema) ExportedValidationConstants() []ValidationConstant {
	seen := make(map[string]struct{})
	var out []ValidationConstant
	add := func(list []ValidationConstant) {
		for _, constant := range list {
			if constant.Name == "" {
				continue
			}
			if _, ok := seen[constant.Name]; ok {
				continue
			}
			seen[constant.Name] = struct{}{}
			out = append(out, constant)
		}
	}

	add(g.ValidationConstants)
	for _, property := range g.Properties {
		if property.IsComplexObject || property.IsTuple || property.IsAliased {
			continue
		}
		add(property.ValidationConstants)
		if property.Items != nil && !property.Items.IsComplexObject && !property.Items.IsAliased {
			add(property.Items.ValidationConstants)
		}
	}
	if g.Items != nil && !g.Items.IsComplexObject && !g.Items.IsAliased {
		add(g.Items.ValidationConstants)
	}
	if g.AdditionalProperties != nil && !g.AdditionalProperties.IsComplexObject && !g.AdditionalProperties.IsAliased {
		add(g.AdditionalProperties.ValidationConstants)
	}

	return out
}

// ExportedValidationConstants returns this parameter's constants and those of
// its nested array items. They are declared beside the parameters struct.
func (g GenParameter) ExportedValidationConstants() []ValidationConstant {
	out := append([]ValidationConstant{}, g.ValidationConstants...)
	for child := g.Child; child != nil; child = child.Child {
		out = append(out, child.ValidationConstants...)
	}

	return out
}

func exportedGoIdent(name string) bool {
	r, size := utf8.DecodeRuneInString(name)
	if size == 0 || r == utf8.RuneError {
		return false
	}

	return unicode.IsLetter(r) && unicode.IsUpper(r)
}
