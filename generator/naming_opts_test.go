// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/spf13/viper"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestNamingOpts pins how GenOpts picks the mangler: a word in upper case keeps its case by default,
// TitleCaseCapsRuns title-cases it, and LegacyNaming wins over both (go-openapi/codescan#199).
func TestNamingOpts(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name               string
		opts               GenOpts
		wantType, wantFile string
	}{
		{name: "default", wantType: "ACMEChallengeType", wantFile: "acme_challenge_type"},
		{name: "title-cased", opts: GenOpts{TitleCaseCapsRuns: true}, wantType: "AcmeChallengeType", wantFile: "acme_challenge_type"},
		{name: "legacy", opts: GenOpts{LegacyNaming: true, TitleCaseCapsRuns: true}, wantType: "ACMEChallengeType", wantFile: "a_c_m_e_challenge_type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := tc.opts
			g.buildMachinery()

			m := g.LanguageOpts.Mangler
			assert.EqualT(t, tc.wantType, m.GoName("ACMEChallengeType"))
			assert.EqualT(t, tc.wantFile, m.FileName("ACMEChallengeType"))
		})
	}

	t.Run("should read title_case_caps_runs from the naming section", func(t *testing.T) {
		t.Parallel()

		v := viper.New()
		v.Set("naming.title_case_caps_runs", true)

		g := GenOpts{Viper: v}
		require.NoError(t, g.readConfig())
		assert.True(t, g.TitleCaseCapsRuns)
	})

	t.Run("should not turn off what a flag turned on", func(t *testing.T) {
		t.Parallel()

		v := viper.New()
		v.Set("naming.title_case_caps_runs", false)

		g := GenOpts{Viper: v, TitleCaseCapsRuns: true}
		require.NoError(t, g.readConfig())
		assert.True(t, g.TitleCaseCapsRuns)
	})
}
