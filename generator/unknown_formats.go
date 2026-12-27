// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/jsonpointer"
	"github.com/go-openapi/spec"

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
)

// reportUnknownFormats reports the formats of the spec that have no Go type, at the info level: the generator ignores them.
func reportUnknownFormats(opts *GenOpts, swagger *spec.Swagger, analyzed *analysis.Spec) {
	if opts.diagnostics == nil || opts.diagnostics.callback == nil {
		return
	}

	formats := goFormats{registry: opts.formatRegistry()}
	found := analyzed.AllFormats()
	for _, pointer := range slices.Sorted(maps.Keys(found)) {
		declared := found[pointer]
		swaggerType := str // as in resolveFormat
		if len(declared.Type) > 0 {
			swaggerType = declared.Type[0]
		}
		if _, _, known := formats.resolve(swaggerType, declared.Format); known {
			continue
		}

		location := strings.TrimPrefix(pointer, "#")
		if schema := schemaAt(swagger, location); schema != nil {
			if _, isExternal := schema.Extensions[extensions.GoType]; isExternal {
				continue
			}
			if _, isTypeName := typeMapping[strings.ReplaceAll(declared.Format, "-", "")]; isTypeName {
				continue // resolveFormat accepts the name of a type, such as "integer"
			}
		}

		opts.diagnostics.report(Diagnostic{
			Severity: SeverityInfo,
			Code:     CodeUnknownFormat,
			Location: location,
			Message:  unknownFormatMessage(declared),
		})
	}
}

func unknownFormatMessage(declared analysis.TypedFormat) string {
	if len(declared.Type) == 0 {
		return fmt.Sprintf("format %q is not known: ignored", declared.Format)
	}

	swaggerType := declared.Type[0]
	message := fmt.Sprintf("format %q is not known for type %q: ignored", declared.Format, swaggerType)
	switch swaggerType {
	case str, integer, number, boolean:
		message += ", the Go type is " + typeMapping[swaggerType]
	}

	return message
}

// schemaAt returns the schema at a JSON pointer, or nil for a parameter, a header or their items.
func schemaAt(swagger *spec.Swagger, location string) *spec.Schema {
	pointer, err := jsonpointer.New(location)
	if err != nil {
		return nil
	}
	value, _, err := pointer.Get(swagger)
	if err != nil {
		return nil
	}

	switch schema := value.(type) {
	case spec.Schema:
		return &schema
	case *spec.Schema:
		return schema
	default:
		return nil
	}
}
