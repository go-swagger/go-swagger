// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestMapOfInlineTuples(t *testing.T) {
	const input = `{"pairs":{"a":["one",1]},"sets":{"outer":{"inner":["two",2]}}}`
	var config Config
	require.NoError(t, json.Unmarshal([]byte(input), &config))
	assert.Equal(t, ConfigPairsAnon{P0: new("one"), P1: new(int64(1))}, config.Pairs["a"])
	assert.NoError(t, config.Validate(strfmt.Default))

	copied := config.DeepCopy()
	*config.Sets["outer"]["inner"].P1 = 0
	assert.ErrorContains(t, config.Validate(strfmt.Default), "sets.outer.inner.1 in body")
	delete(config.Sets["outer"], "inner")
	*config.Pairs["a"].P1 = 2

	data, err := json.Marshal(copied)
	require.NoError(t, err)
	assert.EqualT(t, input, string(data))

	var invalid Config
	require.NoError(t, json.Unmarshal([]byte(`{"pairs":{"a":["one"]}}`), &invalid))
	assert.ErrorContains(t, invalid.Validate(strfmt.Default), "pairs.a.1 in body")
	assert.Error(t, json.Unmarshal([]byte(`{"pairs":{"a":["one","wrong"]}}`), &invalid))
}

func TestTupleMapAdditionalItems(t *testing.T) {
	const input = `{"a":["one",1,"ok","end"]}`
	var pairs PairMap
	require.NoError(t, json.Unmarshal([]byte(input), &pairs))
	assert.NoError(t, pairs.Validate(strfmt.Default))

	var copied PairMap
	pairs.DeepCopyInto(&copied)
	pairs["a"].PairMapAnonItems[1] = "long"
	assert.ErrorContains(t, pairs.Validate(strfmt.Default), "a.3 in body")
	pairs["a"].PairMapAnonItems[1] = "ok"
	*pairs["a"].P1 = 0
	assert.ErrorContains(t, pairs.Validate(strfmt.Default), "a.1 in body")

	data, err := json.Marshal(copied)
	require.NoError(t, err)
	assert.EqualT(t, input, string(data))
}

func TestTupleAdditionalProperties(t *testing.T) {
	const input = `{"name":"example","extra":["one",1]}`
	var mixed Mixed
	require.NoError(t, json.Unmarshal([]byte(input), &mixed))
	assert.EqualT(t, "example", mixed.Name)
	assert.Equal(t, &MixedTuple0{P0: new("one"), P1: new(int64(1))}, mixed.Mixed["extra"])
	assert.NoError(t, mixed.Validate(strfmt.Default))

	copied := mixed.DeepCopy()
	*mixed.Mixed["extra"].P0 = "x"
	assert.ErrorContains(t, mixed.Validate(strfmt.Default), "extra.0 in body")

	data, err := json.Marshal(copied)
	require.NoError(t, err)
	assert.EqualT(t, input, string(data))
}
