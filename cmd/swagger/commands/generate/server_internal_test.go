// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"

	"github.com/go-swagger/go-swagger/generator"
)

func TestDeprecatedFlag(t *testing.T) {
	t.Run("should detect deprecated flag and force it to false", func(t *testing.T) {
		s := Server{
			WithContext: true,
		}
		s.apply(new(generator.GenOpts))
		assert.FalseT(t, s.WithContext)
	})

	t.Run("should ignore a deprecated shared flag", func(t *testing.T) {
		s := Server{}
		s.Shared.AllowTemplateOverride = true

		s.apply(new(generator.GenOpts))

		assert.FalseT(t, s.Shared.AllowTemplateOverride)
	})
}

func TestEnumCIFlags(t *testing.T) {
	// generate server applies the model options, then the operation options: neither may reset the other.
	t.Run("--with-model-enum-ci enables case-insensitive enums", func(t *testing.T) {
		s := Server{}
		s.Models.WithModelEnumCI = true
		opts := new(generator.GenOpts)

		s.apply(opts)

		assert.TrueT(t, opts.AllowEnumCI)
	})

	t.Run("--with-enum-ci enables case-insensitive enums", func(t *testing.T) {
		s := Server{}
		s.Operations.WithEnumCI = true
		opts := new(generator.GenOpts)

		s.apply(opts)

		assert.TrueT(t, opts.AllowEnumCI)
	})

	t.Run("no flag leaves enums case-sensitive", func(t *testing.T) {
		opts := new(generator.GenOpts)

		(&Server{}).apply(opts)

		assert.FalseT(t, opts.AllowEnumCI)
	})
}
