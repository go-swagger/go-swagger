// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package formats

import (
	"net/netip"
	"path/filepath"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
	numbers "github.com/go-swagger/go-swagger/testdata/enhancements/custom-formats/custom"
	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/addr"
	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/errors"
	"github.com/go-swagger/go-swagger/testdata/enhancements/plugin-formats/parts/custom"
)

// TestWithFormats_Run sends values of each format to a server generated with [generator.WithFormats].
func TestWithFormats_Run(t *testing.T) {
	t.Parallel()

	register := func(registry strfmt.ExtendedRegistry) error {
		registry.Add("code", new(errors.Code), errors.IsCode)
		registry.Add("part", new(custom.Part), custom.IsPart)
		registry.Add("private-ip", new(netip.Addr), addr.IsPrivate)

		return registry.AddNumber("number", "decimal", new(numbers.Decimal), numbers.IsDecimal)
	}

	gentest.RunFormatsServer(t, "../../../..", func(target, fixture string) error {
		cfg, err := generator.ReadConfig(filepath.Join(fixture, "config.yaml"))
		require.NoError(t, err)
		o := generator.NewGenOpts(
			generator.ForServer(), generator.WithSpec(filepath.Join(fixture, "swagger.yaml")), generator.WithTarget(target),
			generator.WithViper(cfg), generator.WithFormats(register),
		)
		o.ValidateSpec = true

		return generator.GenerateServer("formats", nil, nil, o)
	})
}
