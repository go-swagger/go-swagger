// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestGenerateModels_EnumValues_Issue2292(t *testing.T) {
	t.Parallel()

	target := t.TempDir()
	gentest.GoModInit(target)(t)

	opts := NewGenOpts(ForServer(), WithSpec("../testdata/bugs/2292/fixture-2292.yaml"), WithTarget(target))
	opts.ExcludeSpec = true
	require.NoError(t, GenerateModels(nil, opts))

	gentest.GoModTidy(target)(t)

	input, err := os.ReadFile("../testdata/bugs/2292/enum_values_test.go")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(target, defaultModelPackage, "enum_values_test.go"), removeBuildTags(input), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

	gentest.GoExecInDir(filepath.Join(target, defaultModelPackage), "test", "-count=1")(t)
}
