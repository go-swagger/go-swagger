// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestUnknownFormats(t *testing.T) {
	t.Parallel()

	unknown := func(t *testing.T, specFile string, generate func(*GenOpts) error, preset Option) (found []string) {
		t.Helper()
		target := filepath.Join(t.TempDir(), "things")
		require.NoError(t, os.Mkdir(target, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(target, "go.mod"), []byte("module example.com/things\n"), 0o600))
		o := NewGenOpts(preset, WithSpec(specFile), WithTarget(target))
		o.ValidateSpec = true
		o.OnDiagnostic = func(d Diagnostic) {
			if d.Code == CodeUnknownFormat {
				assert.EqualT(t, SeverityInfo, d.Severity)
				found = append(found, d.Location+": "+d.Message)
			}
		}
		require.NoError(t, generate(o))

		return found
	}

	t.Run("each target should report a format once", func(t *testing.T) {
		t.Parallel()

		const fixture = "../testdata/enhancements/unknown-formats/swagger.yaml"
		want := []string{
			`/definitions/Thing/properties/typo: format "datetme" is not known for type "string": ignored, the Go type is string`,
			`/paths/~1things/get/parameters/1: format "made-up" is not known for type "string": ignored, the Go type is string`,
			`/paths/~1things/get/parameters/2/items: format "date" is not known for type "integer": ignored, the Go type is int64`,
		}
		assert.Equal(t, want, unknown(t, fixture, func(o *GenOpts) error { return GenerateServer("things", nil, nil, o) }, ForServer()))
		assert.Equal(t, want, unknown(t, fixture, func(o *GenOpts) error { return GenerateClient("things", nil, nil, o) }, ForClient()))
		assert.Equal(t, want, unknown(t, fixture, func(o *GenOpts) error { return GenerateModels(nil, o) }, ForServer()))
	})

	t.Run("should report only the formats that the generator ignores", func(t *testing.T) {
		t.Parallel()

		specFile := filepath.Join(t.TempDir(), "swagger.yaml")
		require.NoError(t, os.WriteFile(specFile, []byte(`swagger: '2.0'
info: {title: formats, version: 1.0.0}
paths: {}
definitions:
  External: {type: string, format: made-up, x-go-type: {type: Name, import: {package: example.com/names}}}
  Integer: {type: number, format: integer}
  Object: {type: object, format: made-up, properties: {a: {type: string}}}
  Untyped: {format: made-up}
  Flag: {type: boolean, format: made-up}
`), 0o600))
		assert.Equal(t, []string{
			`/definitions/Flag: format "made-up" is not known for type "boolean": ignored, the Go type is bool`,
			`/definitions/Object: format "made-up" is not known for type "object": ignored`,
			`/definitions/Untyped: format "made-up" is not known: ignored`,
		}, unknown(t, specFile, func(o *GenOpts) error { return GenerateModels(nil, o) }, ForServer()))
	})
}
