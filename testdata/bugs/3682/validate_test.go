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

func TestInlineTupleOrder(t *testing.T) {
	const row = `[0,1,2,3,4,5,6,7,8,9,10]`
	// A round trip alone would hide the same permutation in both directions.
	want := &ConfigRowTuple0{
		P0: new(int64(0)), P1: new(int64(1)), P2: new(int64(2)), P3: new(int64(3)),
		P4: new(int64(4)), P5: new(int64(5)), P6: new(int64(6)), P7: new(int64(7)),
		P8: new(int64(8)), P9: new(int64(9)), P10: new(int64(10)),
	}

	var config Config
	require.NoError(t, json.Unmarshal([]byte(`{"row":`+row+`}`), &config))
	assert.Equal(t, want, config.Row)
	assert.NoError(t, config.Validate(strfmt.Default))

	data, err := json.Marshal(want)
	require.NoError(t, err)
	assert.EqualT(t, row, string(data))
}

func TestInlineTupleAdditionalItems(t *testing.T) {
	const row = `[0,1,2,3,4,5,6,7,8,9,10,"ok","long"]`
	var config Config
	require.NoError(t, json.Unmarshal([]byte(`{"row":`+row+`}`), &config))
	assert.ErrorContains(t, config.Validate(strfmt.Default), "row.12 in body")

	cloned := config.DeepCopy()
	*config.Row.P10 = 9
	config.Row.ConfigRowTuple0Items[1] = "ok"
	assert.ErrorContains(t, config.Validate(strfmt.Default), "row.10 in body")

	data, err := json.Marshal(cloned.Row)
	require.NoError(t, err)
	assert.EqualT(t, row, string(data))
}

func TestInlineTupleObjectOrder(t *testing.T) {
	// Only the object's properties follow x-order and then lexicographic order.
	const mixed = `[{"z":1,"P10":10,"P2":2},"last"]`
	var config Config
	require.NoError(t, json.Unmarshal([]byte(`{"mixed":`+mixed+`}`), &config))
	data, err := json.Marshal(config.Mixed)
	require.NoError(t, err)
	assert.EqualT(t, mixed, string(data))
}
