// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package initcmd

import (
	"path/filepath"
	"testing"

	"github.com/go-viper/mapstructure/v2"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator"
)

func TestConfig(t *testing.T) {
	for _, format := range []string{"yaml", "yml", "toml", "json"} {
		t.Run("should write a "+format+" file that generate reads back", func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "config")
			cmd := Config{Format: format, Destination: dest}
			require.NoError(t, cmd.Execute(nil))

			v, err := generator.ReadConfig(dest + "." + format)
			require.NoError(t, err)

			var decoded generator.LanguageDefinition
			require.NoError(t, v.Unmarshal(&decoded, func(c *mapstructure.DecoderConfig) { c.ErrorUnused = true }),
				"every key the file holds must be one the configuration reader knows")

			assert.Empty(t, decoded.Layout.Application, "the layout is command-specific and must not be seeded")
			assert.False(t, decoded.Formatting.GoFumpt.Enabled)
			assert.False(t, decoded.Naming.Legacy)
			assert.False(t, decoded.Templates.Sprig)

			opts := generator.NewGenOpts(generator.WithViper(v))
			require.NoError(t, opts.Seed())
		})
	}
}
