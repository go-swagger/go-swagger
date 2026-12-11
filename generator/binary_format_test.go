// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/extensions"
)

// binaryContract is the resolved type expected for "format": "binary" in one position.
type binaryContract struct {
	GoType            string
	IsStream          bool
	IsCustomFormatter bool
	IsPrimitive       bool
	IsBinary          bool
}

func contractOf(rt resolvedType) binaryContract {
	return binaryContract{
		GoType:            rt.GoType,
		IsStream:          rt.IsStream,
		IsCustomFormatter: rt.IsCustomFormatter,
		IsPrimitive:       rt.IsPrimitive,
		IsBinary:          rt.IsBinary,
	}
}

var (
	// "format": "binary" at the top of a body parameter or a response.
	binaryStream = binaryContract{GoType: "io.ReadCloser", IsStream: true}
	// "format": "binary" anywhere else.
	binaryValue = binaryContract{GoType: "strfmt.Binary", IsCustomFormatter: true, IsPrimitive: true, IsBinary: true}
)

// TestBinaryFormat_Contract checks the resolved type of "format": "binary" in every position: a stream at the top of
// a body or a response, strfmt.Binary everywhere else, and the type given by x-go-type when there is one.
//
// See go-swagger/go-swagger#1863.
func TestBinaryFormat_Contract(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	const fixture = "../testdata/bugs/1863/fixture-1863.yaml"

	operation := func(t *testing.T, fixture, name string) GenOperation {
		t.Helper()

		gen, err := opBuilder(t, name, fixture)
		require.NoError(t, err)
		op, err := gen.MakeOperation()
		require.NoError(t, err)

		return op
	}

	param := func(t *testing.T, op GenOperation, name string) GenParameter {
		t.Helper()

		for _, p := range op.Params {
			if p.Name == name {
				return p
			}
		}
		require.Failf(t, "parameter not found", "%s has no parameter %q", op.Name, name)

		return GenParameter{}
	}

	successSchema := func(t *testing.T, op GenOperation) GenSchema {
		t.Helper()

		require.NotNil(t, op.SuccessResponse)
		require.NotNil(t, op.SuccessResponse.Schema)

		return *op.SuccessResponse.Schema
	}

	t.Run("should stream an inline binary body and response", func(t *testing.T) {
		op := operation(t, fixture, "postStream")

		body := param(t, op, "data")
		require.NotNil(t, body.Schema)
		assert.Equal(t, binaryStream, contractOf(body.Schema.resolvedType))
		assert.Equal(t, binaryStream, contractOf(successSchema(t, op).resolvedType))
	})

	t.Run("should stream a $ref to a binary definition in a body and a response", func(t *testing.T) {
		op := operation(t, fixture, "postStreamRef")

		body := param(t, op, "data")
		require.NotNil(t, body.Schema)
		assert.Equal(t, binaryStream, contractOf(body.Schema.resolvedType))
		assert.Equal(t, binaryStream, contractOf(successSchema(t, op).resolvedType))
	})

	t.Run("should use strfmt.Binary for simple parameters and headers", func(t *testing.T) {
		op := operation(t, fixture, "postSimple")

		for _, name := range []string{"pathBin", "queryBin", "X-Bin", "formBin"} {
			assert.Equalf(t, binaryValue, contractOf(param(t, op, name).resolvedType), "parameter %q", name)
		}

		items := param(t, op, "queryBins").Child
		require.NotNil(t, items)
		assert.Equal(t, binaryValue, contractOf(items.resolvedType), "items of queryBins")

		require.NotNil(t, op.SuccessResponse)
		require.Len(t, op.SuccessResponse.Headers, 1)
		assert.Equal(t, binaryValue, contractOf(op.SuccessResponse.Headers[0].resolvedType), "response header")
	})

	t.Run("should use strfmt.Binary in models", func(t *testing.T) {
		specDoc, err := loads.Spec(fixture)
		require.NoError(t, err)
		definitions := specDoc.Spec().Definitions
		opts := opts(t)

		blob, err := makeGenDefinition("blob", "models", definitions["blob"], specDoc, opts)
		require.NoError(t, err)
		assert.EqualT(t, "strfmt.Binary", blob.AliasedType)
		assert.FalseT(t, blob.IsStream)

		model, err := makeGenDefinition("withBinary", "models", definitions["withBinary"], specDoc, opts)
		require.NoError(t, err)

		props := make(map[string]GenSchema, len(model.Properties))
		for _, p := range model.Properties {
			props[p.Name] = p
		}

		assert.Equal(t, binaryValue, contractOf(props["raw"].resolvedType), "property raw")
		require.NotNil(t, props["raws"].Items)
		assert.Equal(t, binaryValue, contractOf(props["raws"].Items.resolvedType), "items of raws")
		assert.EqualT(t, "Blob", props["blob"].GoType, "a $ref property keeps the named type")
		assert.FalseT(t, props["blob"].IsStream)
	})

	t.Run("should use the x-go-type of a body instead of a stream", func(t *testing.T) {
		const builtins = "../testdata/bugs/1863/fixture-x-go-type-builtin.yaml"

		op := operation(t, builtins, "postString")
		body := param(t, op, "data")
		require.NotNil(t, body.Schema)
		assert.EqualT(t, "string", body.Schema.GoType)
		assert.FalseT(t, body.Schema.IsStream)

		op = operation(t, builtins, "postBytes")
		body = param(t, op, "data")
		require.NotNil(t, body.Schema)
		assert.EqualT(t, "[]byte", body.Schema.GoType, "the x-go-type of the definition replaces it")
		assert.FalseT(t, body.Schema.IsStream)
	})
}

func TestApplyGoFile(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	param := func(in, tpe string, ext any) spec.Parameter {
		p := spec.Parameter{ParamProps: spec.ParamProps{Name: "content", In: in}}
		p.Type = tpe
		p.Format = binary
		if ext != nil {
			p.AddExtension(extensions.GoFile, ext)
		}

		return p
	}

	t.Run("should turn a formData string into a file", func(t *testing.T) {
		p, err := applyGoFile(param(formData, str, true), "POST", "/upload")
		require.NoError(t, err)
		assert.EqualT(t, file, p.Type)
		assert.EqualT(t, "", p.Format)
	})

	t.Run("should leave the parameter alone without x-go-file or with false", func(t *testing.T) {
		for _, ext := range []any{nil, false} {
			p, err := applyGoFile(param(formData, str, ext), "POST", "/upload")
			require.NoError(t, err)
			assert.EqualT(t, str, p.Type)
			assert.EqualT(t, binary, p.Format)
		}
	})

	t.Run("should ignore x-go-file outside a formData string", func(t *testing.T) {
		p, err := applyGoFile(param("query", str, true), "POST", "/upload")
		require.NoError(t, err)
		assert.EqualT(t, str, p.Type)

		p, err = applyGoFile(param(formData, integer, true), "POST", "/upload")
		require.NoError(t, err)
		assert.EqualT(t, integer, p.Type)
	})

	t.Run("should reject x-go-file on an array", func(t *testing.T) {
		_, err := applyGoFile(param(formData, array, true), "POST", "/upload")
		require.Error(t, err)
		assert.StringContainsT(t, err.Error(), "not supported on an array")
	})

	t.Run("should reject a value that is not a boolean", func(t *testing.T) {
		_, err := applyGoFile(param(formData, str, "yes"), "POST", "/upload")
		require.Error(t, err)
		assert.StringContainsT(t, err.Error(), "must be a boolean")
	})
}
