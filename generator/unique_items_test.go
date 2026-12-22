// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const uniqueItemsFixtures = "../testdata/enhancements/unique-items"

// TestIsScalarGoType checks the strfmt types against the kind of the type strfmt registers for each format.
func TestIsScalarGoType(t *testing.T) {
	t.Parallel()

	for format, goType := range formatMapping["string"] {
		if !strings.HasPrefix(goType, strfmtPackagePrefix) {
			continue
		}

		typ, ok := strfmt.Default.GetType(format)
		if !ok || strfmtPackagePrefix+typ.Name() != goType {
			continue
		}

		var want bool
		switch typ.Kind() {
		case reflect.String, reflect.Bool,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64:
			want = true
		default:
		}

		assert.Equalf(t, want, isScalarGoType(goType), "%s (format %q) has kind %v", goType, format, typ.Kind())
	}

	for _, goType := range []string{"string", "bool", "int64", "uint8", "float32", "rune"} {
		assert.Truef(t, isScalarGoType(goType), "%s", goType)
	}

	for _, goType := range []string{"[]byte", "complex128", "any", "runtime.File", "io.ReadCloser", "Color"} {
		assert.Falsef(t, isScalarGoType(goType), "%s", goType)
	}
}

// fixtureServerUniqueItems generates arrays with uniqueItems of many element types. The build checks each choice of
// validate function: the scalar helpers do not compile for a slice of other elements.
func fixtureServerUniqueItems() generateFixture {
	return generateFixture{
		spec: uniqueItemsFixtures + "/fixture-unique-items.yaml",
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				model, err := os.ReadFile(filepath.Join(target, defaultModelsTarget, "obj.go"))
				require.NoError(t, err)
				for _, want := range []string{
					`validate.UniqueScalarItems("s", "body", m.S)`,
					`validate.UniqueScalarPointerItems("sn", "body", m.Sn)`,
					`validate.UniqueScalarItems("col", "body", m.Col)`,
					`validate.UniqueScalarItems("ids", "body", m.IDs)`,
					`validate.UniqueScalarItems("duration", "body", m.Duration)`,
					`validate.UniqueScalarPointerItems("uuidn", "body", m.Uuidn)`,
					`validate.UniqueItems("date", "body", m.Date)`,
					`validate.UniqueItems("b64", "body", m.B64)`,
					`validate.UniqueItems("ext", "body", m.Ext)`,
					`validate.UniqueItems("objs", "body", m.Objs)`,
				} {
					assert.Contains(t, string(model), want)
				}

				params, err := os.ReadFile(filepath.Join(target, "restapi", "operations", "get_things_parameters.go"))
				require.NoError(t, err)
				assert.Contains(t, string(params), `validate.UniqueScalarItems("qstr", "query", o.Qstr)`)
				assert.Contains(t, string(params), `validate.UniqueScalarItems("quuid", "query", o.Quuid)`)
				assert.Contains(t, string(params), `validate.UniqueItems("qdate", "query", o.Qdate)`)

				others, err := os.ReadFile(filepath.Join(target, "restapi", "operations", "post_others_parameters.go"))
				require.NoError(t, err)
				assert.Contains(t, string(others), `validate.UniqueScalarItems("body", "body", o.Body)`)

				nulls, err := os.ReadFile(filepath.Join(target, "restapi", "operations", "post_nulls_parameters.go"))
				require.NoError(t, err)
				assert.Contains(t, string(nulls), `validate.UniqueScalarPointerItems("body", "body", o.Body)`)

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}
