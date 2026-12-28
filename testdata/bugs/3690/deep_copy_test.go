// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestDeepCopyNamedRefAliases(t *testing.T) {
	original := &Config{
		Tags:   AliasOfTags{"first", "second"},
		Labels: AliasOfLabels{"key": "value"},
	}
	copied := original.DeepCopy()
	require.Equal(t, original, copied)

	original.Tags[0] = "changed"
	original.Labels["key"] = "changed"
	assert.EqualT(t, "first", copied.Tags[0])
	assert.EqualT(t, "value", copied.Labels["key"])
}
