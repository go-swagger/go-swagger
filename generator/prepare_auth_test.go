// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

func TestPrepare_ExclusiveAuthOptions(t *testing.T) {
	for _, tc := range []struct {
		with func(*GenOpts)
		want string
	}{
		{func(g *GenOpts) { g.WithAuth = true }, "--with-auth and --with-auth-context exclude each other"},
		{func(g *GenOpts) { g.WithAuthRequest = true }, "--with-auth-request and --with-auth-context exclude each other"},
	} {
		opts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/2070/fixture-2070.yaml"), WithTarget(t.TempDir()))
		opts.WithAuthContext = true
		tc.with(opts)

		require.ErrorContains(t, opts.Prepare(), tc.want)
	}
}
