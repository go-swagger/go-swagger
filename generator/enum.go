// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/go-openapi/spec"

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
	"github.com/go-swagger/go-swagger/generator/internal/funcmaps"
	"github.com/go-swagger/go-swagger/generator/internal/naming"
)

// checkEnum returns an error if a value of the enum of schema cannot be decoded into the Go type of schema.
//
// Generated models decode their enum with json.Unmarshal in an init function, and panic on failure:
// a package with such an enum crashes every program that imports it.
//
// The check covers the JSON type of each value, integral values for integers, and the range of the
// Go type picked by the format, such as int8 or float. A null value is accepted: it decodes to the
// zero value. Schemas with several types, no type, or an x-go-type are not checked.
func checkEnum(schema *spec.Schema) error {
	if len(schema.Enum) == 0 || len(schema.Type) != 1 {
		return nil
	}

	if _, isExternal := schema.Extensions[extensions.GoType]; isExternal {
		return nil
	}

	tpe := schema.Type[0]
	for i, value := range schema.Enum {
		if value == nil {
			continue
		}

		if err := checkEnumValue(tpe, schema.Format, value); err != nil {
			return fmt.Errorf("enum value %s at index %d: %w", enumValueString(value), i, err)
		}
	}

	return nil
}

func checkEnumValue(tpe, format string, value any) error {
	mismatch := fmt.Errorf("does not match type %q", tpe)

	switch tpe {
	case str:
		if _, ok := value.(string); !ok {
			return mismatch
		}
	case boolean:
		if _, ok := value.(bool); !ok {
			return mismatch
		}
	case array:
		if _, ok := value.([]any); !ok {
			return mismatch
		}
	case object:
		if _, ok := value.(map[string]any); !ok {
			return mismatch
		}
	case integer:
		f, ok := enumNumber(value)
		if !ok {
			return mismatch
		}
		if f != math.Trunc(f) {
			return errors.New("is not an integer")
		}
		if lo, hi, bounded := integerRange(format); bounded && (f < lo || f > hi) {
			return fmt.Errorf("overflows format %q", format)
		}
	case number:
		f, ok := enumNumber(value)
		if !ok {
			return mismatch
		}
		if format == "float" && math.Abs(f) > math.MaxFloat32 {
			return fmt.Errorf("overflows format %q", format)
		}
	}

	return nil
}

func enumNumber(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint64:
		return float64(v), true
	case json.Number:
		f, err := v.Float64()

		return f, err == nil
	default:
		return 0, false
	}
}

// integerRange returns the bounds of the Go integer type picked by format.
//
// Without a format, or with int64 or uint64, an integer is not bounded here: values beyond 64 bits
// arrive as float64 and cannot be told apart.
func integerRange(format string) (lo, hi float64, bounded bool) {
	switch format {
	case "int8":
		return math.MinInt8, math.MaxInt8, true
	case "int16":
		return math.MinInt16, math.MaxInt16, true
	case "int32":
		return math.MinInt32, math.MaxInt32, true
	case "uint8":
		return 0, math.MaxUint8, true
	case "uint16":
		return 0, math.MaxUint16, true
	case "uint32":
		return 0, math.MaxUint32, true
	case "uint", "uint64":
		return 0, math.MaxFloat64, true
	default:
		return 0, 0, false
	}
}

func enumValueString(value any) string {
	if s, ok := value.(string); ok {
		return strconv.Quote(s)
	}

	b, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf("%v", value)
	}

	return string(b)
}

// planEnums sets the generated names of every enum declared for the rendered type top.
//
// It follows the declarations in schemavalidator.gotmpl, site by site: the enum of the type itself, of its items, of
// its additionalProperties and additionalItems, and those of its properties, including the properties of allOf
// members. Names are built from the type (top) and the schema that holds the enum, as the templates did inline.
func planEnums(mangler naming.Mangler, top *GenSchema) {
	p := enumPlanner{mangler: mangler, top: top}
	p.planTop()

	for i := range top.Properties {
		prop := &top.Properties[i]
		if prop.Required || prop.HasValidations {
			p.planProperty(prop, true)
		}
	}

	for i := range top.AllOf {
		member := &top.AllOf[i]
		for j := range member.Properties {
			prop := &member.Properties[j]
			if prop.Name != top.DiscriminatorField && (prop.Required || prop.HasValidations) {
				p.planProperty(prop, false)
			}
		}
	}
}

type enumPlanner struct {
	mangler naming.Mangler
	top     *GenSchema
}

// variant returns the part of a constant name that comes from an enum value.
func (p enumPlanner) variant(value string) string {
	return p.mangler.ExportedName(funcmaps.CleanupEnumVariant(value))
}

// stringConsts returns a constant for each string value, named prefix + variant.
func (p enumPlanner) stringConsts(prefix string, values []any) []GenEnumConst {
	consts := make([]GenEnumConst, 0, len(values))
	for _, value := range values {
		str, ok := value.(string)
		if !ok {
			continue
		}
		consts = append(consts, GenEnumConst{
			Name:    prefix + p.variant(str),
			Value:   value,
			Literal: fmt.Sprintf("%q", str),
		})
	}

	return consts
}

// memberReceiver returns the receiver of the validators declared for the properties of the type.
func (p enumPlanner) memberReceiver(receiverName string) string {
	top := p.top
	if len(top.Discriminates) > 0 {
		return receiverName + " *" + p.mangler.CamelName(top.Name)
	}

	return receiverName + " *" + exportedOrName(top)
}

func exportedOrName(schema *GenSchema) string {
	if schema.IsExported {
		return schema.GoName
	}

	return schema.Name
}

// takesPointer tells if a validator takes a pointer to a value of schema.
func takesPointer(schema *GenSchema) bool {
	return schema.IsTuple || schema.IsComplexObject || schema.IsAdditionalProperties
}

// newEnum returns the enum of values, whose type is that of valueSchema.
func newEnum(values []any, valueSchema *GenSchema, isCI bool) *GenEnum {
	return &GenEnum{
		ConstType:   valueSchema.GoType,
		Values:      values,
		ValueSchema: valueSchema,
		IsScalar:    valueSchema.IsScalar,
		IsCI:        isCI,
	}
}

func (p enumPlanner) planTop() {
	top := p.top
	camel := p.mangler.CamelName(top.Name)

	if len(top.Enum) > 0 {
		enum := newEnum(top.Enum, top, top.IsEnumCI)
		enum.SliceVar = camel + "Enum"
		enum.ValidateFunc = "validate" + top.GoName + "Enum"
		enum.ValuesFunc = top.GoName + "EnumValues"
		enum.ValuePointer = takesPointer(top)
		enum.Receiver = top.ReceiverName + " " + exportedOrName(top)
		if !top.IsPrimitive {
			enum.Receiver = top.ReceiverName + " *" + exportedOrName(top)
		}
		if top.SwaggerType == str && (!top.IsCustomFormatter || strings.Contains(top.Zero(), `("`)) {
			enum.Consts = p.stringConsts(top.GoType, top.Enum)
		}
		top.GenEnum = enum
	}

	if len(top.ItemsEnum) > 0 && top.ItemsEnumSchema != nil {
		enum := newEnum(top.ItemsEnum, top.ItemsEnumSchema, top.IsEnumCI)
		enum.SliceVar = camel + "ItemsEnum"
		enum.ValidateFunc = "validate" + top.GoName + "ItemsEnum"
		enum.ValuesFunc = top.GoName + "ItemsEnumValues"
		enum.ValuePointer = takesPointer(top)
		enum.Receiver = top.ReceiverName + " *" + exportedOrName(top)
		if top.ItemsEnumSchema.SwaggerType == str {
			enum.Consts = p.stringConsts(top.GoName+"Items", top.ItemsEnum)
		}
		p.setItemsEnum(top, enum)
	}

	if ap := top.AdditionalProperties; ap != nil && len(ap.Enum) > 0 {
		enum := newEnum(ap.Enum, ap, ap.IsEnumCI)
		enum.SliceVar = p.mangler.CamelName(ap.Name) + "ValueEnum"
		enum.ValidateFunc = "validate" + ap.GoName + "ValueEnum"
		enum.ValuesFunc = top.GoName + "ValueEnumValues"
		enum.ValuePointer = takesPointer(ap)
		enum.Receiver = ap.ReceiverName + " *" + exportedOrName(ap)
		ap.GenEnum = enum
	}

	if ai := top.AdditionalItems; top.HasAdditionalItems && ai != nil && len(ai.Enum) > 0 {
		enum := newEnum(ai.Enum, ai, top.IsEnumCI)
		enum.SliceVar = camel + "ItemsEnum"
		enum.ValidateFunc = "validate" + top.GoName + "ItemsEnum"
		enum.ValuesFunc = top.GoName + "AdditionalItemsEnumValues"
		enum.ValuePointer = takesPointer(ai)
		enum.Receiver = p.memberReceiver(top.ReceiverName)
		ai.GenEnum = enum
	}
}

// planProperty sets the enum names of a property of the type. Properties of allOf members get no constants
// for their own enum (withConsts false), as before.
func (p enumPlanner) planProperty(prop *GenSchema, withConsts bool) {
	top := p.top
	camel := p.mangler.CamelName(top.Name)

	if len(prop.Enum) > 0 {
		enum := newEnum(prop.Enum, prop, prop.IsEnumCI)
		enum.SliceVar = camel + "Type" + prop.GoName + "PropEnum"
		enum.ValidateFunc = "validate" + prop.GoName + "Enum"
		enum.ValuesFunc = top.GoName + prop.GoName + "EnumValues"
		enum.ValuePointer = takesPointer(prop)
		enum.Receiver = p.memberReceiver(prop.ReceiverName)
		if withConsts && prop.SwaggerType == str {
			enum.Consts = p.stringConsts(top.GoName+p.mangler.ExportedName(prop.Name), prop.Enum)
		}
		prop.GenEnum = enum
	}

	if len(prop.ItemsEnum) > 0 && prop.ItemsEnumSchema != nil {
		enum := newEnum(prop.ItemsEnum, prop.ItemsEnumSchema, prop.IsEnumCI)
		enum.SliceVar = camel + prop.GoName + "ItemsEnum"
		enum.ValidateFunc = "validate" + prop.GoName + "ItemsEnum"
		enum.ValuesFunc = top.GoName + prop.GoName + "ItemsEnumValues"
		enum.ValuePointer = takesPointer(prop.ItemsEnumSchema)
		enum.Receiver = p.memberReceiver(prop.ReceiverName)
		if prop.ItemsEnumSchema.SwaggerType == str {
			enum.Consts = p.stringConsts(top.GoName+prop.GoName+"Items", prop.ItemsEnum)
		}
		p.setItemsEnum(prop, enum)
	}

	if ai := prop.AdditionalItems; ai != nil && len(ai.Enum) > 0 {
		enum := newEnum(ai.Enum, ai, prop.IsEnumCI)
		enum.SliceVar = camel + "Type" + prop.GoName + "PropEnum"
		enum.ValidateFunc = "validate" + prop.GoName + "Enum"
		enum.ValuesFunc = top.GoName + prop.GoName + "AdditionalItemsEnumValues"
		enum.ValuePointer = takesPointer(ai)
		enum.Receiver = p.memberReceiver(prop.ReceiverName)
		ai.GenEnum = enum
	}

	if ap := prop.AdditionalProperties; ap != nil && len(ap.Enum) > 0 {
		enum := newEnum(ap.Enum, ap, ap.IsEnumCI)
		enum.SliceVar = camel + ap.GoName + "ValueEnum"
		enum.ValidateFunc = "validate" + ap.GoName + "ValueEnum"
		enum.ValuesFunc = top.GoName + ap.GoName + "ValueEnumValues"
		enum.ValuePointer = takesPointer(ap)
		enum.Receiver = p.memberReceiver(ap.ReceiverName)
		ap.GenEnum = enum
	}
}

// setItemsEnum sets the items enum on holder, and on the innermost items that carry it: the validators of every
// depth call the same method.
func (p enumPlanner) setItemsEnum(holder *GenSchema, enum *GenEnum) {
	holder.ItemsGenEnum = enum
	for items := holder.Items; items != nil; items = items.Items {
		if len(items.Enum) > 0 {
			items.GenEnum = enum
		}
	}
}
