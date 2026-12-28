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

func TestDeepCopyNamedRef(t *testing.T) {
	newAlias := func() *Aliased {
		name := "original"

		return &Aliased{Named: Named{
			Name:   &name,
			Tags:   []string{"tag"},
			Labels: map[string]string{"key": "value"},
			Child:  &NamedChild{Value: "child"},
		}}
	}
	newItem := func() *Item {
		return &Item{
			Aliased:           *newAlias(),
			Size:              1,
			Direct:            newAlias(),
			List:              []*Aliased{newAlias(), nil},
			ByName:            map[string]Aliased{"a": *newAlias()},
			Chain:             &Chain{Aliased: *newAlias()},
			DeepCopyIntoField: "reserved",
		}
	}

	original := newItem()
	copied := original.DeepCopy()
	require.Equal(t, original, copied)

	*copied.Name = "changed"
	copied.Tags[0] = "changed"
	copied.Labels["key"] = "changed"
	copied.Child.Value = "changed"
	*copied.Direct.Name = "changed"
	copied.List[0].Tags[0] = "changed"
	copied.ByName["a"].Labels["key"] = "changed"
	copied.Chain.Child.Value = "changed"
	assert.Equal(t, newItem(), original)
}

func TestDeepCopyIntoTupleRef(t *testing.T) {
	original := PairAlias{Pair: Pair{P1: []string{"original"}}}
	var copied PairAlias
	original.DeepCopyInto(&copied)
	require.Equal(t, original, copied)

	copied.P1[0] = "changed"
	assert.EqualT(t, "original", original.P1[0])
}
