// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const customFormatsFixture = "../testdata/enhancements/custom-formats"

// optsWithFormats returns options with the configuration file content.
func optsWithFormats(t *testing.T, content string) *GenOpts {
	t.Helper()

	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
	cfg, err := ReadConfig(file)
	require.NoError(t, err)

	return NewGenOpts(ForServer(), WithViper(cfg))
}

func TestCustomFormats_Resolve(t *testing.T) {
	t.Parallel()

	cfg, err := ReadConfig(filepath.Join(customFormatsFixture, "config.yaml"))
	require.NoError(t, err)
	o := NewGenOpts(ForServer(), WithViper(cfg))
	require.NoError(t, o.Seed())
	formats := goFormats{registry: o.formatRegistry()}

	for _, tc := range []struct {
		swaggerType, format  string
		goType, registryName string // no registryName for a builtin type
	}{
		{number, "decimal", "custom.Decimal", "decimal"},
		{number, "bigDecimal", "custom.Decimal", "decimal"},
		{number, "money", "custom.Decimal", "decimal"},
		{str, "sku", "custom.SKU", "sku"},
		{str, "date-time", "custom.Timestamp", "date-time"},
		{str, "datetime", "custom.Timestamp", "date-time"},
		{str, "timeout", "strfmt.Duration", "duration"},
		{str, "duration", "strfmt.Duration", "duration"},
		{str, "date", "strfmt.Date", "date"},
		{integer, "short", "int32", ""},
		{number, "short", "int32", ""},
	} {
		goType, goFormat, ok := formats.resolve(tc.swaggerType, tc.format)
		require.TrueTf(t, ok, "%s", tc.format)
		assert.EqualT(t, tc.goType, goType)
		if tc.registryName == "" {
			assert.Nil(t, goFormat)

			continue
		}
		require.NotNil(t, goFormat)
		assert.EqualT(t, tc.registryName, goFormat.Format)
	}

	for _, unknown := range [][2]string{{str, "decimal"}, {str, "money"}, {integer, "timeout"}, {str, "short"}} {
		_, _, ok := formats.resolve(unknown[0], unknown[1])
		assert.FalseTf(t, ok, "%v", unknown)
	}

	t.Run("should default the facts about the Go type", func(t *testing.T) {
		cents, ok := o.formatRegistry().GoFormat(integer, "cents")
		require.TrueT(t, ok)
		assert.Equal(t, strfmt.GoFormat{
			Format: "cents", SwaggerType: integer, GoType: "Cents", PkgPath: "example.com/custom-formats/custom", PkgName: "custom",
			Underlying: strfmt.UnderlyingInteger, Zero: "Cents(0)", Ordered: strfmt.OrderedNative, MultipleOf: strfmt.MultipleOfNative,
			Registered: true,
		}, cents)
	})
}

func TestCustomFormats_PackageName(t *testing.T) {
	t.Parallel()

	for pkg, want := range map[string]string{
		"example.com/decimal":    "decimal",
		"example.com/decimal/v3": "decimal",
		"example.com/errors":     "errorsext",
		"example.com/formats":    "formatsext", // the generated functions have a parameter formats
		"example.com/models":     "modelsext",
		"example.com/value":      "valueext",
	} {
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()

			o := optsWithFormats(t, "formats: [{format: a, type: string, go_type: A, package: "+pkg+"}]")
			require.NoError(t, o.Seed())
			goFormat, ok := o.formatRegistry().GoFormat(str, "a")
			require.TrueT(t, ok)
			assert.EqualT(t, want, goFormat.PkgName)
		})
	}
}

func TestCustomFormats_InvalidConfig(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct{ entries, want string }{
		"no name":               {`{type: string, go_type: A, package: x/y}`, "format is required"},
		"unknown key":           {`{format: a, type: string, gotype: A, package: x/y}`, "gotype"},
		"no type":               {`{format: a, go_type: A, package: x/y}`, "type must be string, number or integer"},
		"unknown type":          {`{format: a, type: object, go_type: A, package: x/y}`, "type must be string, number or integer"},
		"builtin Go type":       {`{format: a, type: integer, go_type: int}`, "package is required"},
		"unexported Go type":    {`{format: a, type: string, go_type: a, package: x/y}`, "go_type must be an exported Go name"},
		"qualified Go type":     {`{format: a, type: string, go_type: y.A, package: x/y}`, "go_type must be an exported Go name"},
		"unexported validator":  {`{format: a, type: string, go_type: A, package: x/y, validator: isA}`, "validator must be an exported Go name"},
		"unknown underlying":    {`{format: a, type: string, go_type: A, package: x/y, underlying: int}`, "underlying must be one of"},
		"unknown ordered":       {`{format: a, type: number, go_type: A, package: x/y, ordered: less}`, "ordered must be one of cmp, cmp_pointer, native, none"},
		"unknown multiple_of":   {`{format: a, type: number, go_type: A, package: x/y, multiple_of: mod}`, "multiple_of must be one of"},
		"native struct":         {`{format: a, type: number, go_type: A, package: x/y, ordered: native}`, `"native" needs`},
		"ordered string":        {`{format: a, type: string, go_type: A, package: x/y, ordered: cmp}`, "ordered and multiple_of apply to"},
		"reserved alias":        {`{format: a, type: string, go_type: A, package: x/y, alias: errors}`, "uses already"},
		"invalid alias":         {`{format: a, type: string, go_type: A, package: x/y, alias: my-y}`, "not a valid package name"},
		"renamed strfmt":        {`{format: a, type: string, go_type: Date, package: github.com/go-openapi/strfmt, alias: x}`, "as strfmt"},
		"same package name":     {`{format: a, type: string, go_type: A, package: x/name}, {format: b, type: string, go_type: B, package: z/name}`, `the same name "name"`},
		"same format":           {`{format: a, type: string, go_type: A, package: x/y}, {format: a, type: string, go_type: B, package: x/y}`, "declared twice"},
		"same normalized name":  {`{format: date-time, type: string, go_type: A, package: x/y, aliases: [datetime]}`, "declared twice"},
		"alias of another":      {`{format: a, type: string, go_type: A, package: x/y}, {format: b, type: string, go_type: B, package: x/y, aliases: [a]}`, "declared twice"},
		"same Go type":          {`{format: a, type: string, go_type: A, package: x/y}, {format: b, type: string, go_type: A, package: x/y}`, "add an alias"},
		"empty alias":           {`{format: a, type: string, go_type: A, package: x/y, aliases: [""]}`, "an alias is empty"},
		"binary":                {`{format: binary, type: string, go_type: A, package: x/y}`, "stream"},
		"alias named binary":    {`{format: a, type: string, go_type: A, package: x/y, aliases: [Binary, binary]}`, "stream"},
		"alias to binary":       {`{format: duration, aliases: [binary]}`, "stream"},
		"alias of binary":       {`{format: binary, aliases: [blob]}`, "stream"},
		"other swagger type":    {`{format: bigint, type: number, go_type: A, package: x/y}`, `for type "integer"`},
		"only a name":           {`{format: duration}`, "go_type or aliases is required"},
		"aliases of an unknown": {`{format: a, aliases: [b]}`, "does not know this format"},
		"no Go type":            {`{format: duration, aliases: [b], validator: IsB}`, "go_type is required"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := optsWithFormats(t, "formats: ["+tc.entries+"]").Seed()
			require.ErrorIs(t, err, errFormatConfig)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestCustomFormats_Unused(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	gentest.GoModInit(target)(t)
	o := optsWithFormats(t, `formats:
  - {format: datetme, type: string, go_type: A, package: x/y}
  - {format: a, aliases: [made-up], type: string, go_type: B, package: x/y}
  - {format: b, type: string, go_type: C, package: x/y}`)
	o.Spec, o.Target = "../testdata/enhancements/unknown-formats/swagger.yaml", target
	var unused []string
	o.OnDiagnostic = func(d Diagnostic) {
		if d.Code == CodeUnusedFormat {
			assert.EqualT(t, SeverityInfo, d.Severity)
			unused = append(unused, d.Message)
		}
	}
	require.NoError(t, GenerateModels(nil, o))
	assert.Equal(t, []string{`format "b" of the configuration file is not used in the spec`}, unused)
}

// TestCustomFormats_Run generates a server and a client with a cli, then sends them values of each format.
func TestCustomFormats_Run(t *testing.T) {
	t.Parallel()

	runCustomFormats(t, "swagger.yaml", []string{"servertest", "clienttest"}, func(o *GenOpts) {
		o.ValidateSpec = true
		o.WithAuth = o.IsClient
	})
}

// TestCustomFormats_EnumsAndDefaults checks the enums and the default values of each format, in every position.
func TestCustomFormats_EnumsAndDefaults(t *testing.T) {
	t.Parallel()

	for name, withTypes := range map[string]bool{"inline enums": false, "with enum types": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// the spec is not validated: the default values of the replaced format "date-time" are not valid for strfmt
			runCustomFormats(t, "enums-and-defaults.yaml", []string{"enumtest"}, func(o *GenOpts) { o.WantsEnumTypes = withTypes })
		})
	}
}

func runCustomFormats(t *testing.T, specFile string, testPackages []string, configure func(*GenOpts)) {
	t.Helper()

	target := t.TempDir()
	gentest.GoModInit(target, gentest.WithGoModuleName("example.com/custom-formats"))(t)
	for _, dir := range append([]string{"custom"}, testPackages...) {
		require.NoError(t, os.CopyFS(filepath.Join(target, dir), os.DirFS(filepath.Join(customFormatsFixture, dir))))
	}

	cfg, err := ReadConfig(filepath.Join(customFormatsFixture, "config.yaml"))
	require.NoError(t, err)
	for _, preset := range []Option{ForServer(), ForCli()} {
		o := NewGenOpts(preset, WithSpec(filepath.Join(customFormatsFixture, specFile)), WithTarget(target), WithViper(cfg))
		configure(o)
		generate := GenerateServer
		if o.IsClient {
			generate = GenerateClient
		}
		require.NoError(t, generate("formats", nil, nil, o))
	}

	gentest.GoModTidy(target)(t)
	gentest.GoExecInDir(target, "vet", "./...")(t)
	gentest.GoExecInDir(target, "test", "./...")(t)
}
