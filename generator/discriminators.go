// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"maps"
	"slices"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/spec"
	"github.com/go-swagger/go-swagger/generator/internal/extensions"
	"github.com/go-swagger/go-swagger/generator/internal/goident"
)

type discInfo struct {
	Discriminators map[string]discor
	Discriminated  map[string]discee
}

type discor struct {
	FieldName string   `json:"fieldName"`
	GoType    string   `json:"goType"`
	JSONName  string   `json:"jsonName"`
	Children  []discee `json:"children"`
}

type discee struct {
	FieldName  string   `json:"fieldName"`
	FieldValue string   `json:"fieldValue"`
	GoType     string   `json:"goType"`
	JSONName   string   `json:"jsonName"`
	Ref        spec.Ref `json:"ref"`
	ParentRef  spec.Ref `json:"parentRef"`
}

func discriminatorInfo(doc *analysis.Spec, opts *GenOpts) *discInfo {
	baseTypes := make(map[string]discor)
	mangle := opts.LanguageOpts.Mangler.GoName

	for _, sch := range doc.AllDefinitions() {
		if sch.Schema.Discriminator != "" {
			tpe, _ := sch.Schema.Extensions.GetString(extensions.GoName)
			tpe, _ = goident.SanitizeNameOverride(tpe) // x-go-name must be a valid identifier or be mangled: the type resolver reports it
			if tpe == "" {
				tpe = mangle(sch.Name)
			}
			baseTypes[sch.Ref.String()] = discor{
				FieldName: sch.Schema.Discriminator,
				GoType:    tpe,
				JSONName:  sch.Name,
			}
		}
	}

	subTypes := make(map[string]discee)
	for _, sch := range doc.SchemasWithAllOf() {
		for _, ao := range sch.Schema.AllOf {
			if ao.Ref.String() != "" {
				if bt, ok := baseTypes[ao.Ref.String()]; ok {
					name, _ := sch.Schema.Extensions.GetString(extensions.DiscriminatorValue)
					if name == "" {
						name, _ = sch.Schema.Extensions.GetString(extensions.Class)
					}
					if name == "" {
						name = sch.Name
					}
					tpe, _ := sch.Schema.Extensions.GetString(extensions.GoName)
					tpe, _ = goident.SanitizeNameOverride(tpe) // x-go-name must be a valid identifier or be mangled: the type resolver reports it
					if tpe == "" {
						tpe = mangle(sch.Name)
					}
					dce := discee{
						FieldName:  bt.FieldName,
						FieldValue: name,
						Ref:        sch.Ref,
						ParentRef:  ao.Ref,
						JSONName:   sch.Name,
						GoType:     tpe,
					}
					subTypes[sch.Ref.String()] = dce
					bt.Children = append(bt.Children, dce)
					baseTypes[ao.Ref.String()] = bt
				}
			}
		}
	}

	return &discInfo{Discriminators: baseTypes, Discriminated: subTypes}
}

// flattenDiscriminatorAllOf rewrites a discriminator composed with allOf into an object schema.
//
// The generator renders a discriminator as a Go interface. A named allOf member becomes an embedded
// struct, which is not valid inside an interface. Merging the object properties onto the
// discriminator lets the base-type templates emit the same accessors as a discriminator declared
// with properties of its own.
//
// The original schema is returned unchanged when an allOf member is not a plain object, for example
// another discriminator, an array, or a primitive.
func flattenDiscriminatorAllOf(schema spec.Schema, swagger *spec.Swagger) (spec.Schema, error) {
	if schema.Discriminator == "" || len(schema.AllOf) == 0 {
		return schema, nil
	}

	merged, ok, err := mergeObjectAllOf(schema, swagger, make(map[string]struct{}))
	if err != nil {
		return spec.Schema{}, err
	}
	if !ok {
		return schema, nil
	}

	return merged, nil
}

func mergeObjectAllOf(schema spec.Schema, swagger *spec.Swagger, visiting map[string]struct{}) (spec.Schema, bool, error) {
	resolved, ref, err := resolveSchemaRef(schema, swagger)
	if err != nil {
		return spec.Schema{}, false, err
	}
	if ref != "" {
		if _, dup := visiting[ref]; dup {
			return spec.Schema{}, false, fmt.Errorf("circular $ref %q while composing a discriminator", ref)
		}
		visiting[ref] = struct{}{}
		defer delete(visiting, ref)
	}

	if len(resolved.AllOf) == 0 {
		if !isPlainObjectSchema(resolved) {
			return spec.Schema{}, false, nil
		}

		return resolved, true, nil
	}
	if !isComposableObjectSchema(resolved) {
		return spec.Schema{}, false, nil
	}

	merged := resolved
	merged.Properties = maps.Clone(resolved.Properties)
	if merged.Properties == nil {
		merged.Properties = make(map[string]spec.Schema)
	}
	merged.Required = slices.Clone(resolved.Required)

	for _, member := range resolved.AllOf {
		part, ok, mergeErr := mergeObjectAllOf(member, swagger, visiting)
		if mergeErr != nil {
			return spec.Schema{}, false, mergeErr
		}
		if !ok || part.Discriminator != "" {
			return spec.Schema{}, false, nil
		}

		for name, prop := range part.Properties {
			if _, exists := merged.Properties[name]; !exists {
				merged.Properties[name] = prop
			}
		}
		for _, req := range part.Required {
			if !slices.Contains(merged.Required, req) {
				merged.Required = append(merged.Required, req)
			}
		}
		if merged.AdditionalProperties == nil && part.AdditionalProperties != nil {
			merged.AdditionalProperties = part.AdditionalProperties
		}
	}

	merged.AllOf = nil
	if len(merged.Type) == 0 {
		merged.Type = spec.StringOrArray{"object"}
	}

	return merged, true, nil
}

func resolveSchemaRef(schema spec.Schema, swagger *spec.Swagger) (spec.Schema, string, error) {
	var lastRef string
	seen := make(map[string]struct{})
	for schema.Ref.String() != "" {
		ref := schema.Ref.String()
		if _, dup := seen[ref]; dup {
			return spec.Schema{}, "", fmt.Errorf("circular $ref %q while composing a discriminator", ref)
		}
		seen[ref] = struct{}{}
		lastRef = ref

		resolved, err := spec.ResolveRef(swagger, &schema.Ref)
		if err != nil {
			return spec.Schema{}, "", err
		}
		if resolved == nil {
			return spec.Schema{}, "", fmt.Errorf("could not resolve %q while composing a discriminator", ref)
		}
		schema = *resolved
	}

	return schema, lastRef, nil
}

func isPlainObjectSchema(schema spec.Schema) bool {
	if schema.Discriminator != "" {
		return false
	}

	return isComposableObjectSchema(schema)
}

func isComposableObjectSchema(schema spec.Schema) bool {
	if schema.Type.Contains("array") || schema.Items != nil {
		return false
	}
	if len(schema.OneOf) > 0 || len(schema.AnyOf) > 0 {
		return false
	}
	if len(schema.Type) == 0 {
		return true
	}

	return schema.Type.Contains("object")
}
