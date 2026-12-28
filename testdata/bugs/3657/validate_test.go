// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

// The cases of this fixture come from AbdAlrahmanAlQaroot (go-swagger/go-swagger#3702).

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

func TestSingleRefWrappersAreTheirType(t *testing.T) {
	for typ, name := range map[reflect.Type]string{
		reflect.TypeFor[Envelope](): "Wrapper",
		reflect.TypeFor[Node]():     "Meta",
		reflect.TypeFor[Order]():    "Shipment",
	} {
		field, ok := typ.FieldByName(name)
		require.True(t, ok)
		assert.Equal(t, reflect.Pointer, field.Type.Kind(), name)
		assert.NotEmpty(t, field.Type.Elem().Name(), name)
	}
}

func TestBaseTypeMemberOfAnInlineAllOf(t *testing.T) {
	const payload = `{"carrier":{"kind":"Party","note":"n","order":{}}}`

	var shipment Shipment
	require.NoError(t, json.Unmarshal([]byte(payload), &shipment))
	require.NotNil(t, shipment.Carrier)
	require.NotNil(t, shipment.Carrier.Party)
	assert.Equal(t, "n", shipment.Carrier.Note)
	assert.ErrorContains(t, (&Shipment{Carrier: &ShipmentCarrier{Note: "toolong"}}).Validate(strfmt.Default), "carrier.note")

	data, err := json.Marshal(shipment)
	require.NoError(t, err)
	assert.JSONEqT(t, payload, string(data))
}
