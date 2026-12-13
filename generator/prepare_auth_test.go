// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

func TestPrepare_WithAuthExcludesWithAuthContext(t *testing.T) {
	opts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/2070/fixture-2070.yaml"), WithTarget(t.TempDir()))
	opts.WithAuth = true
	opts.WithAuthContext = true

	require.ErrorContains(t, opts.Prepare(), "--with-auth and --with-auth-context exclude each other")
}
