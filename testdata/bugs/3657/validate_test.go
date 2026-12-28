// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestRecursiveInlineAllOf(t *testing.T) {
	const payload = `{"assigner":{"display":"a","identifier":{"assigner":{},"value":"toolong"}},"value":"ok"}`

	var identifier Identifier
	require.NoError(t, json.Unmarshal([]byte(payload), &identifier))
	require.NotNil(t, identifier.Assigner.Identifier)
	assert.ErrorContains(t, identifier.Validate(strfmt.Default), "assigner.identifier.value")

	data, err := json.Marshal(identifier)
	require.NoError(t, err)
	assert.JSONEqT(t, payload, string(data))
}

func TestRecursiveSingleRefAllOf(t *testing.T) {
	var direct Direct
	require.NoError(t, json.Unmarshal([]byte(`{"next":{"name":"toolong"}}`), &direct))
	require.NotNil(t, direct.Next)
	assert.ErrorContains(t, direct.Validate(strfmt.Default), "next.name")

	patient := Patient{Organization: &Organization{Contact: &Patient{}}}
	assert.NoError(t, patient.Validate(strfmt.Default))
}

func TestRecursiveAllOfForms(t *testing.T) {
	assert.NotNil(t, &NullableHead{Tail: &NullableTail{Head: &NullableHead{}}})
	assert.NotNil(t, &TypedNode{Next: &TypedNode{}})
	assert.NotNil(t, &NestedNode{Next: &NestedNode{}})
	assert.NotNil(t, &EncodedNode{Next: &EncodedNode{}})
	assert.NotNil(t, &Holder{Dog: &Dog{}})
}

func TestPolymorphicReferenceIsNotAnEmbed(t *testing.T) {
	field, ok := reflect.TypeFor[Envelope]().FieldByName("Wrapper")
	require.True(t, ok)
	assert.Equal(t, reflect.Struct, field.Type.Kind())
}

func TestNonRecursiveWrappersKeepTheirForm(t *testing.T) {
	meta, ok := reflect.TypeFor[Node]().FieldByName("Meta")
	require.True(t, ok)
	assert.Equal(t, reflect.Struct, meta.Type.Kind())

	shipment, ok := reflect.TypeFor[Order]().FieldByName("Shipment")
	require.True(t, ok)
	assert.Equal(t, reflect.Struct, shipment.Type.Kind())
}
