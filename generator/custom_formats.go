// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
	"fmt"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/go-openapi/strfmt"

	"github.com/go-swagger/go-swagger/generator/internal/pkgnames"
)

// FormatOpts declares a format, with the Go type that generated code uses for it.
//
// In a configuration file:
//
//	formats:
//	  - format: decimal
//	    aliases: [money]
//	    type: number
//	    go_type: Decimal
//	    package: example.com/custom
//	    ordered: cmp
//	    validator: IsDecimal
//	  - format: duration
//	    aliases: [timeout]
//
// It holds the fields of [strfmt.GoFormat], the aliases and the validator. The Go type must exist and implement
// [strfmt.Format], or [strfmt.NumberFormat] for a number or an integer.
//
// Without GoType, the entry only adds aliases to a format that go-swagger knows.
type FormatOpts struct {
	// Format is the name of the format in the spec.
	Format string `mapstructure:"format"`

	// Aliases holds other names of the format in the spec.
	Aliases []string `mapstructure:"aliases"`

	// Type is the swagger type the format applies to: "string", "number" or "integer".
	Type string `mapstructure:"type"`

	// GoType is the name of the Go type, without its package.
	GoType string `mapstructure:"go_type"`

	// Package is the import path of the package that declares the Go type.
	Package string `mapstructure:"package"`

	// Alias is the name generated code gives to the package. It defaults to the last element of the path, with a suffix
	// if generated code uses this name already.
	Alias string `mapstructure:"alias"`

	// Underlying is the kind of the Go type: "string", "integer", "float", "bool" or "other", the default.
	Underlying string `mapstructure:"underlying"`

	// Zero is the Go expression of the initial value, without the package. The default follows from GoType and Underlying,
	// e.g. "Decimal{}".
	Zero string `mapstructure:"zero"`

	// Ordered selects how to check minimum and maximum: "none", "native", "cmp" or "cmp_pointer".
	// It defaults to "native" for a number with an integer or float Underlying, and to "none" otherwise.
	Ordered string `mapstructure:"ordered"`

	// MultipleOf selects how to check multipleOf: "none", "native", "method" or "method_pointer".
	// It has the same default as Ordered.
	MultipleOf string `mapstructure:"multiple_of"`

	// Validator is the name of a func(string) bool of the same package. By default, any value is valid.
	Validator string `mapstructure:"validator"`
}

const (
	configNone   = "none"
	configNative = "native"
)

var (
	underlyingKinds = map[string]strfmt.Underlying{
		"":        strfmt.UnderlyingOther,
		"other":   strfmt.UnderlyingOther,
		"string":  strfmt.UnderlyingString,
		"integer": strfmt.UnderlyingInteger,
		"float":   strfmt.UnderlyingFloat,
		"bool":    strfmt.UnderlyingBool,
	}

	orderings = map[string]strfmt.Ordering{
		configNone:    strfmt.OrderedNone,
		configNative:  strfmt.OrderedNative,
		"cmp":         strfmt.OrderedCmp,
		"cmp_pointer": strfmt.OrderedCmpPointer,
	}

	divisibilities = map[string]strfmt.Divisibility{
		configNone:       strfmt.MultipleOfNone,
		configNative:     strfmt.MultipleOfNative,
		"method":         strfmt.MultipleOfMethod,
		"method_pointer": strfmt.MultipleOfMethodPointer,
	}

	formatTypes = []string{str, number, integer}

	// majorVersion matches the end of the import path of a module, as in "example.com/decimal/v3".
	majorVersion = regexp.MustCompile(`/v[0-9]+$`)

	// errFormatConfig is the cause of any error in the formats section of the configuration file.
	errFormatConfig = errors.New("invalid formats section in the configuration file")
)

// GenFormat describes a format that generated code adds to the format registry.
type GenFormat struct {
	Name        string
	SwaggerType string
	GoType      string // with its package, e.g. "custom.Decimal"
	Validator   string // with its package. Empty when any value is valid.
	Package     string // import path, set for a format that only the plugin registers
	PackageName string // name generated code gives to Package
}

// IsNumber tells if the format applies to a number or to an integer.
func (f GenFormat) IsNumber() bool {
	return f.SwaggerType != str
}

// CustomFormats returns the formats that generated code adds to the format registry.
//
// A format of the configuration file wins over the same format from the plugin.
func (g *GenOpts) CustomFormats() []GenFormat {
	var formats []GenFormat
	configured := map[string]struct{}{}
	if registry, ok := g.formats.(*configRegistry); ok {
		formats = append(formats, registry.registered...)
		for _, format := range registry.registered {
			configured[strfmt.DefaultNameNormalizer(format.Name)] = struct{}{}
		}
		for alias := range registry.aliases {
			configured[alias] = struct{}{}
		}
	}

	for _, format := range g.pluginFormats {
		if _, taken := configured[strfmt.DefaultNameNormalizer(format.Name)]; taken {
			continue
		}
		formats = append(formats, format)
	}

	return formats
}

// importCustomFormats adds the packages of [GenOpts.CustomFormats] to imports.
func (g *GenOpts) importCustomFormats(imports map[string]string) {
	if configured, ok := g.formats.(*configRegistry); ok {
		for _, goFormat := range configured.formats {
			importFormat(imports, &goFormat)
		}
	}

	for _, format := range g.CustomFormats() {
		if format.Package == "" || format.Package == strfmtPkgPath {
			continue
		}
		imports[format.PackageName] = format.Package
	}
}

// resolveFormats registers the formats of the plugin, then puts the formats of the configuration file on top.
func (g *GenOpts) resolveFormats() error {
	if err := g.resolvePluginFormats(); err != nil {
		return err
	}

	if len(g.config.Formats) == 0 {
		return nil
	}

	registry, err := newConfigRegistry(g.formatRegistry(), g.config.Formats, g.formatPackageName)
	if err != nil {
		return fmt.Errorf("%w: %w", errFormatConfig, err)
	}
	g.formats = registry

	return nil
}

// formatPackageName returns the name that generated code gives to the package of a format.
//
// Like the name of a package in x-go-type, it gets the suffix "ext" when it is taken. It is an error if the alias from the
// configuration file is taken.
func (g *GenOpts) formatPackageName(entry FormatOpts) (string, error) {
	if entry.Package == strfmtPkgPath {
		if entry.Alias != "" && entry.Alias != "strfmt" {
			return "", fmt.Errorf("alias %q: generated code imports %s as strfmt", entry.Alias, strfmtPkgPath)
		}

		return "strfmt", nil
	}

	isTaken := func(name string) bool {
		return isReservedImport(name) || slices.ContainsFunc(
			[]string{g.ModelPackage, g.APIPackage, g.ServerPackage, g.ClientPackage, g.CliPackage},
			func(pkg string) bool { return pkg != "" && name == g.LanguageOpts.ManglePackageName(pkg, "") },
		)
	}

	if entry.Alias == "" {
		name := g.LanguageOpts.ManglePackageName(majorVersion.ReplaceAllString(entry.Package, ""), "")
		if isTaken(name) {
			name += "ext"
		}

		return name, nil
	}

	// the imports of generated code go through the mangler
	if !token.IsIdentifier(entry.Alias) || entry.Alias != g.LanguageOpts.ManglePackageName(entry.Alias, "") {
		return "", fmt.Errorf("alias %q is not a valid package name: use lower case letters and digits", entry.Alias)
	}
	if isTaken(entry.Alias) {
		return "", fmt.Errorf("alias %q is a name that generated code uses already", entry.Alias)
	}

	return entry.Alias, nil
}

// isReservedImport tells if generated code uses name for a package or for a variable, or if it is a predeclared Go name.
func isReservedImport(name string) bool {
	if len(name) == 1 || types.Universe.Lookup(name) != nil { // the receivers of generated methods have one letter
		return true
	}

	switch name {
	case "analysis", "bytes", "client", "cmdutils", "cobra", "codec", "context", "cr", "credentials", "filepath", "flag", "flagext",
		"fmts", "io", "maps", "mime", "multipart", "netutil", "os", "path", "reflect", "slices", "stderrors", "strconv", "swag", "url",
		"viper", "x509":
		return true // packages
	case "body", "consumer", "ctx", "err", "params", "raw", "reg", "registry", "res", "response", "result", "route", "transport",
		"val", "value", "values":
		return true // variables
	}

	return pkgnames.Deconflict(name, func(string) string { return "" }) == ""
}

// configRegistry describes the formats of the configuration file, on top of the ones of another registry.
//
// The configuration file only names Go types. Validation checks a format when the registry underneath holds its Go type,
// which a plugin can register.
type configRegistry struct {
	strfmt.ExtendedRegistry

	formats    map[string]strfmt.GoFormat // by normalized name
	aliases    map[string]string          // normalized alias to the name of the format
	registered []GenFormat                // in the order of the configuration file
}

// ContainsName reports whether the registry underneath knows the format, or the format an alias stands for.
func (r *configRegistry) ContainsName(name string) bool {
	return r.ExtendedRegistry.ContainsName(r.validationName(name))
}

// Validates checks a value against the format, or against the format an alias stands for.
func (r *configRegistry) Validates(name, data string) bool {
	return r.ExtendedRegistry.Validates(r.validationName(name), data)
}

// FormatType returns the Go type of the format, or of the format an alias stands for.
func (r *configRegistry) FormatType(swaggerType, format string) (reflect.Type, bool) {
	return r.ExtendedRegistry.FormatType(swaggerType, r.validationName(format))
}

// Parse reads a value of the format, or of the format an alias stands for.
func (r *configRegistry) Parse(name, data string) (any, error) {
	return r.ExtendedRegistry.Parse(r.validationName(name), data)
}

// GoFormat describes the Go type of a format. For an alias, the description holds the name of the format, since
// generated code only registers this one.
func (r *configRegistry) GoFormat(swaggerType, format string) (strfmt.GoFormat, bool) {
	name, isAlias := r.aliases[strfmt.DefaultNameNormalizer(format)]
	if !isAlias {
		name = format
	}

	if goFormat, ok := r.formats[strfmt.DefaultNameNormalizer(name)]; ok && goFormat.SwaggerType == swaggerType {
		return goFormat, true
	}

	if goFormat, ok := r.ExtendedRegistry.GoFormat(swaggerType, name); ok || !isAlias {
		return goFormat, ok
	}

	// an alias of a native format, such as "double"
	goType, ok := nativeFormats[swaggerType][strings.ReplaceAll(name, "-", "")]
	if !ok {
		return strfmt.GoFormat{}, false
	}

	return strfmt.GoFormat{Format: name, SwaggerType: swaggerType, GoType: goType}, true
}

// formatName returns the name a plugin registers, for an alias of the configuration file.
func (r *configRegistry) formatName(format string) string {
	if name, ok := r.aliases[strfmt.DefaultNameNormalizer(format)]; ok {
		return name
	}

	return format
}

// validationName returns the format to check.
//
// An alias is checked with the format it stands for, once the registry knows that format. Otherwise the alias keeps
// its own name, so an alias such as "date" is still validated when nothing has registered the target.
func (r *configRegistry) validationName(format string) string {
	name := r.formatName(format)
	if name != format && !r.ExtendedRegistry.ContainsName(name) {
		return format
	}

	return name
}

func newConfigRegistry(
	base strfmt.ExtendedRegistry,
	entries []FormatOpts,
	packageName func(FormatOpts) (string, error),
) (*configRegistry, error) {
	registry := &configRegistry{
		ExtendedRegistry: base,
		formats:          make(map[string]strfmt.GoFormat, len(entries)),
		aliases:          make(map[string]string),
	}
	builder := formatConfigBuilder{
		configRegistry: registry,
		packageName:    packageName,
		names:          make(map[string]string),
		goTypes:        make(map[string]string),
		packages:       make(map[string]string),
	}

	for i, entry := range entries {
		if err := builder.add(entry); err != nil {
			return nil, fmt.Errorf("entry %d (format %q): %w", i+1, entry.Format, err)
		}
	}

	return registry, nil
}

// formatConfigBuilder checks the entries of the configuration file one by one.
type formatConfigBuilder struct {
	*configRegistry

	packageName func(FormatOpts) (string, error)
	names       map[string]string // normalized format or alias, to the name in the file
	goTypes     map[string]string // Go type with its import path, to the format
	packages    map[string]string // package name to import path
}

func (b *formatConfigBuilder) add(entry FormatOpts) error {
	if entry.Format == "" {
		return errors.New("format is required")
	}

	for _, name := range append([]string{entry.Format}, entry.Aliases...) {
		if err := b.addName(name); err != nil {
			return err
		}
	}

	if entry.GoType == "" {
		if err := b.checkAliasesOnly(entry); err != nil {
			return err
		}
	} else if err := b.addGoType(entry); err != nil {
		return err
	}

	for _, alias := range entry.Aliases {
		b.aliases[strfmt.DefaultNameNormalizer(alias)] = entry.Format
	}

	return nil
}

func (b *formatConfigBuilder) addName(name string) error {
	normalized := strfmt.DefaultNameNormalizer(name)
	switch normalized {
	case "":
		return errors.New("an alias is empty")
	case binary:
		return errors.New(`"binary" can't be replaced: it is a stream in a body or in a response`)
	}

	if seen, ok := b.names[normalized]; ok {
		return fmt.Errorf("%q is declared twice, as %q before", name, seen)
	}
	b.names[normalized] = name

	return nil
}

// checkAliasesOnly checks an entry that adds aliases to a known format.
func (b *formatConfigBuilder) checkAliasesOnly(entry FormatOpts) error {
	if len(entry.Aliases) == 0 {
		return errors.New("go_type or aliases is required")
	}

	rest := entry
	rest.Format, rest.Aliases = "", nil
	if !rest.isZero() {
		return errors.New("go_type is required: without it, an entry may only hold format and aliases")
	}

	known := goFormats{registry: b.ExtendedRegistry}
	if !slices.ContainsFunc(formatTypes, func(swaggerType string) bool {
		_, _, ok := known.resolve(swaggerType, entry.Format)

		return ok
	}) {
		return errors.New("go_type is required: go-swagger does not know this format")
	}

	return nil
}

func (f FormatOpts) isZero() bool {
	return f.Format == "" && len(f.Aliases) == 0 && f.Type == "" && f.GoType == "" && f.Package == "" && f.Alias == "" &&
		f.Underlying == "" && f.Zero == "" && f.Ordered == "" && f.MultipleOf == "" && f.Validator == ""
}

func (b *formatConfigBuilder) addGoType(entry FormatOpts) error {
	goFormat, err := entry.describe()
	if err != nil {
		return err
	}

	// the registry of the generated code rejects a format known for another swagger type
	for _, swaggerType := range formatTypes {
		if _, known := b.ExtendedRegistry.GoFormat(swaggerType, entry.Format); known && swaggerType != entry.Type {
			return fmt.Errorf("go-swagger knows this format for type %q: use another name for type %q", swaggerType, entry.Type)
		}
	}

	fullType := entry.Package + "." + entry.GoType
	if seen, ok := b.goTypes[fullType]; ok {
		return fmt.Errorf("format %q has the same Go type %s: add an alias to it instead", seen, fullType)
	}
	b.goTypes[fullType] = entry.Format

	goFormat.PkgName, err = b.packageName(entry)
	if err != nil {
		return err
	}
	if seen, ok := b.packages[goFormat.PkgName]; ok && seen != entry.Package {
		return fmt.Errorf("packages %q and %q have the same name %q: set alias on one of them", seen, entry.Package, goFormat.PkgName)
	}
	b.packages[goFormat.PkgName] = entry.Package

	b.formats[strfmt.DefaultNameNormalizer(entry.Format)] = goFormat

	registered := GenFormat{Name: entry.Format, SwaggerType: entry.Type, GoType: qualifiedGoType(goFormat)}
	if entry.Validator != "" {
		registered.Validator = goFormat.PkgName + "." + entry.Validator
	}
	b.registered = append(b.registered, registered)

	return nil
}

// describe converts an entry with a Go type. The caller sets the name of the package.
func (f FormatOpts) describe() (strfmt.GoFormat, error) {
	var none strfmt.GoFormat

	if !slices.Contains(formatTypes, f.Type) {
		return none, fmt.Errorf("type must be string, number or integer, but got %q", f.Type)
	}
	if f.Package == "" {
		return none, fmt.Errorf("package is required: a builtin type such as int can't be a format, declare a Go type with the methods of %s",
			requiredInterface(f.Type))
	}
	for key, name := range map[string]string{"go_type": f.GoType, "validator": f.Validator} {
		if name != "" && (!token.IsIdentifier(name) || !token.IsExported(name)) {
			return none, fmt.Errorf("%s must be an exported Go name without its package, but got %q", key, name)
		}
	}

	underlying, err := configValue("underlying", f.Underlying, underlyingKinds)
	if err != nil {
		return none, err
	}

	comparison := configNone
	if f.Type != str && (underlying == strfmt.UnderlyingInteger || underlying == strfmt.UnderlyingFloat) {
		comparison = configNative
	}
	ordered, err := configValue("ordered", withDefault(f.Ordered, comparison), orderings)
	if err != nil {
		return none, err
	}
	multipleOf, err := configValue("multiple_of", withDefault(f.MultipleOf, comparison), divisibilities)
	if err != nil {
		return none, err
	}
	if comparison == configNone && (ordered == strfmt.OrderedNative || multipleOf == strfmt.MultipleOfNative) {
		return none, errors.New(`"native" needs type number or integer, and underlying integer or float`)
	}
	if f.Type == str && (ordered != strfmt.OrderedNone || multipleOf != strfmt.MultipleOfNone) {
		return none, errors.New("ordered and multiple_of apply to type number or integer only")
	}

	return strfmt.GoFormat{
		Format:      f.Format,
		SwaggerType: f.Type,
		GoType:      f.GoType,
		PkgPath:     f.Package,
		Underlying:  underlying,
		Zero:        withDefault(f.Zero, f.GoType+zeroSuffix(underlying)),
		Ordered:     ordered,
		MultipleOf:  multipleOf,
		Registered:  true,
	}, nil
}

func requiredInterface(swaggerType string) string {
	if swaggerType == str {
		return "strfmt.Format"
	}

	return "strfmt.NumberFormat"
}

func zeroSuffix(underlying strfmt.Underlying) string {
	switch underlying {
	case strfmt.UnderlyingString:
		return `("")`
	case strfmt.UnderlyingInteger, strfmt.UnderlyingFloat:
		return "(0)"
	case strfmt.UnderlyingBool:
		return "(false)"
	default:
		return "{}"
	}
}

func withDefault(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}

	return value
}

// configValue converts the value of a key of the configuration file.
func configValue[T any](key, value string, values map[string]T) (T, error) {
	converted, ok := values[value]
	if !ok {
		allowed := make([]string, 0, len(values))
		for name := range values {
			if name != "" {
				allowed = append(allowed, name)
			}
		}
		slices.Sort(allowed)

		return converted, fmt.Errorf("%s must be one of %s, but got %q", key, strings.Join(allowed, ", "), value)
	}

	return converted, nil
}
