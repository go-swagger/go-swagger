// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestURLBuilder_Issue2167(t *testing.T) {
	t.Parallel()

	t.Run("with happy path", func(t *testing.T) {
		t.Run("should construct an operation builder", func(t *testing.T) {
			gen, err := opBuilder(t, "xGoNameInParams", "../testdata/enhancements/2167/swagger.yml")
			require.NoError(t, err)

			t.Run("should make an operation", func(t *testing.T) {
				op, err := gen.MakeOperation()
				require.NoError(t, err)

				t.Run("should generate go code", func(t *testing.T) {
					buf := bytes.NewBuffer(nil)
					opts := opts(t)
					require.NoError(t, opts.templates.MustGet("serverUrlbuilder").Execute(buf, op))

					t.Run("should format go code", func(t *testing.T) {
						ff, err := opts.LanguageOpts.FormatContent("get_test_test_name_urlbuilder.go", buf.Bytes())
						require.NoErrorf(t, err, "generated operation is badly formatted:\n%s", buf.String())

						t.Run("generated code should verify a few patterns", func(t *testing.T) {
							res := string(ff)
							assertRegexpInCode(t, `(?m)^\tMyPathName\s+string$`, res)
							assertRegexpInCode(t, `(?m)^\tTestRegion\s+string$`, res)
							assertRegexpInCode(t, `(?m)^\tMyQueryCount\s+\*int64$`, res)
							assertRegexpInCode(t, `(?m)^\tTestLimit\s+\*int64$`, res)
						})
					})
				})
			})
		})

		t.Run("with error path", func(t *testing.T) {
			t.Run("should construct an operation builder", func(t *testing.T) {
				gen, err := opBuilder(t, "xGoNameInParams", "../testdata/enhancements/2167/swagger-error.yml")
				require.NoError(t, err)

				t.Run("should NOT make an operation", func(t *testing.T) {
					_, err = gen.MakeOperation()
					require.Error(t, err)
					assert.StringContainsT(t, err.Error(), `GET /test/{test_name}, parameter "test_name": "x-go-name" field must be a string, not a []interface {}`)
				})
			})
		})
	})
}
