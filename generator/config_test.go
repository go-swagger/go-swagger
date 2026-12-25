// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"reflect"
	"slices"
	"testing"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestDefaultConfig(t *testing.T) {
	v := viper.New()
	require.NoError(t, v.MergeConfigMap(DefaultConfig()))

	t.Run("should hold every key a configuration file may set, except the layout", func(t *testing.T) {
		want := configKeys(reflect.TypeFor[LanguageDefinition](), "")
		want = slices.DeleteFunc(want, func(key string) bool { return key == "layout" })

		got := v.AllKeys()
		slices.Sort(got)

		assert.Equal(t, want, got)
	})

	t.Run("should decode without unknown keys, to the zero settings", func(t *testing.T) {
		var decoded LanguageDefinition
		require.NoError(t, v.Unmarshal(&decoded, func(c *mapstructure.DecoderConfig) { c.ErrorUnused = true }))

		assert.Equal(t, LanguageDefinition{Formatting: FormattingOpts{GoFumpt: GoFumptOpts{ExtraRules: []string{}}}}, decoded)
	})
}

// configKeys lists the dotted keys a configuration file sets for a type, from its mapstructure tags.
//
// A struct field descends one level. The fields of the layout sections are not descended,
// since they hold lists.
func configKeys(typ reflect.Type, prefix string) []string {
	var keys []string

	for field := range typ.Fields() {
		key := prefix + field.Tag.Get("mapstructure")

		if field.Type.Kind() == reflect.Struct && key != "layout" {
			keys = append(keys, configKeys(field.Type, key+".")...)

			continue
		}
		if field.Type.Kind() == reflect.Map {
			// an empty map writes no key, and a configuration file may still set one
			continue
		}

		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}
