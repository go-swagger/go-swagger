// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"path"
	"strings"
)

// FormatMapping names the Go type of one swagger format.
//
// In a configuration file:
//
//	formats:
//	  decimal:
//	    type: number
//	    go_type: Decimal
//	    import: github.com/shopspring/decimal
type FormatMapping struct {
	Type   string `mapstructure:"type"`
	GoType string `mapstructure:"go_type"`
	Import string `mapstructure:"import"`
	Alias  string `mapstructure:"alias"`
	// Strfmt marks a type the string-format registry can parse and check.
	// The default is true when go_type starts with "strfmt.".
	Strfmt *bool `mapstructure:"strfmt"`
}

// FormatMappings maps a swagger format to the Go type generated for it.
type FormatMappings map[string]FormatMapping

func normalizeFormats(in FormatMappings) (FormatMappings, error) {
	if len(in) == 0 {
		return FormatMappings{}, nil
	}

	out := make(FormatMappings, len(in))
	for name, mapping := range in {
		if err := mapping.validate(name); err != nil {
			return nil, err
		}
		out[formatKey(name)] = mapping
	}

	return out, nil
}

func (m FormatMapping) validate(name string) error {
	switch m.Type {
	case str, number, integer:
	default:
		return fmt.Errorf("format %q: type must be string, number or integer", name)
	}
	if strings.TrimSpace(m.GoType) == "" {
		return fmt.Errorf("format %q: go_type is required", name)
	}
	if m.Import == "" && strings.Contains(m.GoType, ".") && !strings.HasPrefix(m.GoType, "strfmt.") {
		return fmt.Errorf("format %q: import is required for go_type %q", name, m.GoType)
	}

	return nil
}

func (m FormatMapping) usesStrfmt() bool {
	if m.Strfmt != nil {
		return *m.Strfmt
	}

	return strings.HasPrefix(m.GoType, "strfmt.")
}

func (m FormatMapping) alias() string {
	if m.Alias != "" {
		return m.Alias
	}
	if m.Import == "" {
		return ""
	}

	return path.Base(m.Import)
}

const strfmtImport = "github.com/go-openapi/strfmt"

func (m FormatMapping) qualifiedType() string {
	if m.Import == "" || m.Import == strfmtImport || strings.Contains(m.GoType, ".") {
		return m.GoType
	}

	return m.alias() + "." + m.GoType
}

func addFormatImport(imports map[string]string, pkg, alias string) {
	if imports == nil || pkg == "" || alias == "" {
		return
	}
	imports[alias] = pkg
}

func formatKey(format string) string {
	return strings.ReplaceAll(format, "-", "")
}

func lookupCustomFormat(formats FormatMappings, swaggerType, format string) (FormatMapping, bool) {
	if len(formats) == 0 || format == "" {
		return FormatMapping{}, false
	}

	mapping, ok := formats[formatKey(format)]
	if !ok || mapping.Type != swaggerType {
		return FormatMapping{}, false
	}

	return mapping, true
}

func applyCustomFormat(result *resolvedType, swaggerType, format string, formats FormatMappings) bool {
	mapping, ok := lookupCustomFormat(formats, swaggerType, format)
	if !ok {
		return false
	}

	result.GoType = mapping.qualifiedType()
	result.IsPrimitive = true
	result.IsScalar = isScalarGoType(result.GoType)
	result.IsCustomFormatter = mapping.usesStrfmt()
	result.CustomText = !result.IsCustomFormatter
	if mapping.Import != "" && mapping.Import != strfmtImport {
		result.Pkg = mapping.Import
		result.PkgAlias = mapping.alias()
		result.FormatPkg = mapping.Import
		result.FormatAlias = mapping.alias()
	}

	return true
}
