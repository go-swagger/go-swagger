// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/spec"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const formatRegistryFixture = "../testdata/enhancements/format-registry/swagger.yaml"

// addrRoundTrip is a test of the generated models.
const addrRoundTrip = `package models

import (
	"encoding/json"
	"net/netip"
	"testing"

	"github.com/go-openapi/strfmt"
)

func TestRoundTrip(t *testing.T) {
	strfmt.Default.Add("ip-addr", new(netip.Addr), func(text string) bool {
		_, err := netip.ParseAddr(text)

		return err == nil
	})

	const want = "{\"byName\":{\"a\":\"10.0.0.4\"},\"list\":[\"10.0.0.3\"],\"main\":\"10.0.0.1\",\"named\":\"10.0.0.2\",\"optional\":\"::1\"}"
	var host Host
	if err := json.Unmarshal([]byte(want), &host); err != nil {
		t.Fatal(err)
	}
	if err := host.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(host)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got["named"] != "10.0.0.2" || got["main"] != "10.0.0.1" || got["optional"] != "::1" {
		t.Errorf("got %s", data)
	}
}
`

// addrRegistry returns the default formats, plus "ip-addr" with the Go type [netip.Addr].
func addrRegistry(t *testing.T) strfmt.ExtendedRegistry { //nolint:ireturn // GenOpts takes this interface
	t.Helper()

	registry, ok := strfmt.NewFormats().(strfmt.ExtendedRegistry)
	require.TrueT(t, ok)
	registry.Add("ip-addr", new(netip.Addr), func(text string) bool {
		_, err := netip.ParseAddr(text)

		return err == nil
	})

	return registry
}

// stubRegistry describes one format, on top of the ones of strfmt.
type stubRegistry struct {
	strfmt.ExtendedRegistry

	described strfmt.GoFormat
}

func (r stubRegistry) GoFormat(swaggerType, format string) (strfmt.GoFormat, bool) {
	if swaggerType == r.described.SwaggerType && format == r.described.Format {
		return r.described, true
	}

	return r.ExtendedRegistry.GoFormat(swaggerType, format)
}

func TestGoFormats(t *testing.T) {
	t.Parallel()

	t.Run("aliases of strfmt should resolve", func(t *testing.T) {
		formats := goFormats{registry: new(GenOpts).formatRegistry()}
		for _, name := range []string{"bsonobjectid", "objectid", "ObjectId"} {
			goType, goFormat, ok := formats.resolve(str, name)
			require.TrueTf(t, ok, "%s", name)
			require.NotNil(t, goFormat)
			assert.EqualT(t, "strfmt.ObjectId", goType)
		}
	})

	t.Run("a format should apply to its swagger type only", func(t *testing.T) {
		formats := goFormats{registry: new(GenOpts).formatRegistry()}
		_, _, ok := formats.resolve(integer, "date")
		assert.FalseT(t, ok)
		_, _, ok = formats.resolve(str, "int32")
		assert.FalseT(t, ok)
	})

	t.Run("a registry may replace a native format", func(t *testing.T) {
		registry := stubRegistry{
			ExtendedRegistry: addrRegistry(t),
			described: strfmt.GoFormat{
				Format: "double", SwaggerType: number, GoType: "Decimal", PkgPath: "example.com/decimal/v3", PkgName: "decimal", Zero: "Decimal{}",
			},
		}
		goType, goFormat, ok := goFormats{registry: registry}.resolve(number, "double")
		require.TrueT(t, ok)
		assert.EqualT(t, "decimal.Decimal", goType)

		imports := make(map[string]string)
		importFormat(imports, goFormat)
		assert.Equal(t, map[string]string{"decimal": "example.com/decimal/v3"}, imports)
	})

	t.Run("a format with a builtin Go type should not be parsed by the registry", func(t *testing.T) {
		registry := stubRegistry{
			ExtendedRegistry: addrRegistry(t),
			described:        strfmt.GoFormat{Format: "count", SwaggerType: integer, GoType: "uint16", Underlying: strfmt.UnderlyingInteger},
		}
		resolved := simpleResolvedType(newDiagnostics(nil), goFormats{registry: registry}, integer, "count", nil, &spec.CommonValidations{})
		assert.EqualT(t, "uint16", resolved.GoType)
		assert.EqualT(t, "0", resolved.Zero())
		assert.FalseT(t, resolved.IsCustomFormatter)
		assert.TrueT(t, resolved.IsScalar)
	})
}

func TestFormatRegistry_Build(t *testing.T) {
	t.Parallel()

	for name, generate := range map[string]func(*GenOpts) error{
		"server": func(o *GenOpts) error { return GenerateServer("hosts", nil, nil, o) },
		"client": func(o *GenOpts) error { return GenerateClient("hosts", nil, nil, o) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			target := t.TempDir()
			gentest.GoModInit(target)(t)
			preset := ForServer()
			if name == "client" {
				preset = ForClient()
			}
			o := NewGenOpts(preset, WithSpec(formatRegistryFixture), WithTarget(target))
			o.formats = addrRegistry(t)
			o.ValidateSpec = true
			require.NoError(t, generate(o))

			model, err := os.ReadFile(filepath.Join(target, defaultModelsTarget, "host.go"))
			require.NoError(t, err)
			for _, want := range []string{
				`"net/netip"`,
				`Optional netip.Addr`,
				`Nullable *netip.Addr`,
				`List []netip.Addr`,
				`ByName map[string]netip.Addr`,
				`Created strfmt.DateTime`,
				`validate.FormatOf("optional", "body", "ip-addr", m.Optional.String(), formats)`,
			} {
				assert.StringContainsT(t, string(model), want)
			}

			require.NoError(t, os.WriteFile(filepath.Join(target, defaultModelsTarget, "host_test.go"), []byte(addrRoundTrip), 0o600))
			gentest.GoModTidy(target)(t)
			gentest.GoExecInDir(target, "vet", "./...")(t)
			gentest.GoExecInDir(target, "test", "./"+defaultModelsTarget)(t)
		})
	}
}

func TestFormatRegistry_ValidatesSpec(t *testing.T) {
	t.Parallel()

	o := NewGenOpts(ForServer(), WithSpec("../testdata/enhancements/format-registry/invalid-default.yaml"), WithTarget(t.TempDir()))
	o.formats = addrRegistry(t)
	o.ValidateSpec = true
	require.ErrorContains(t, GenerateServer("hosts", nil, nil, o), "ip-addr")
}
