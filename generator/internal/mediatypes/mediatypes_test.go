// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package mediatypes

import (
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/testify/v2/assert"
)

func TestName(t *testing.T) {
	w, ok := Name(runtime.JSONMime)
	assert.TrueT(t, ok)
	assert.EqualT(t, JSON, w)

	w, ok = Name(runtime.YAMLMime)
	assert.TrueT(t, ok)
	assert.EqualT(t, "yaml", w)

	w, ok = Name(runtime.JSONMime + "+version=1;param=1")
	assert.TrueT(t, ok)
	assert.EqualT(t, JSON, w)

	w, ok = Name("unknown")
	assert.FalseT(t, ok)
	assert.Empty(t, w)
}

func TestMIME(t *testing.T) {
	params := "param=1;param=2"
	withParams := runtime.JSONMime + ";" + params
	assert.EqualT(t, runtime.JSONMime, MIME(runtime.JSONMime))
	assert.EqualT(t, runtime.JSONMime, MIME(withParams))

	assert.EqualT(t, params, Parameters(withParams))
	assert.Empty(t, Parameters(runtime.JSONMime))
}

func TestConsumerProducer(t *testing.T) {
	c, ok := Consumer(JSON)
	assert.TrueT(t, ok)
	assert.EqualT(t, "runtime.JSONConsumer()", c)

	p, ok := Producer("yaml")
	assert.TrueT(t, ok)
	assert.EqualT(t, "yamlpc.YAMLProducer()", p)

	_, ok = Consumer("protobuf")
	assert.FalseT(t, ok)
}

func TestImport(t *testing.T) {
	alias, path, ok := Import("yamlpc.YAMLProducer()")
	assert.TrueT(t, ok)
	assert.EqualT(t, "yamlpc", alias)
	assert.EqualT(t, "github.com/go-openapi/runtime/yamlpc", path)

	alias, path, ok = Import("runtime.JSONConsumer()")
	assert.TrueT(t, ok)
	assert.EqualT(t, "runtime", alias)
	assert.EqualT(t, "github.com/go-openapi/runtime", path)

	_, _, ok = Import("custom.FunnyConsumer()")
	assert.FalseT(t, ok)
}

func TestIsTextOnly(t *testing.T) {
	for mediaType, want := range map[string]bool{
		"text/plain":                true,
		"text/plain; charset=utf-8": true,
		"text/html":                 true,
		"application/octet-stream":  true,
		"application/json":          false,
		"application/problem+json":  false,
		"application/xml":           false,
		"application/x-yaml":        false,
		"text/csv":                  false, // CSVConsumer fills a [][]string
		"application/x-custom":      false, // may have a custom consumer
	} {
		assert.Equal(t, want, IsTextOnly(mediaType), mediaType)
	}
}
