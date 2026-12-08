// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package specs

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"testing"

	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

//nolint:dupword // the specs repeat "properties:" on purpose: a property may be named properties
func TestAddXOrder(t *testing.T) {
	for _, tc := range []struct {
		name, src, want string
	}{
		{
			name: "block and flow property schemas, nested",
			src: `definitions:
  P:
    type: object
    properties:
      zeta: # first
        type: string
      alpha:
        type: object
        properties:
          b: {type: string}
          a: {}
      nul:
      last: {type: integer}
`,
			want: `definitions:
  P:
    type: object
    properties:
      zeta: # first
        x-order: 0
        type: string
      alpha:
        x-order: 1
        type: object
        properties:
          b: {"x-order": 0, type: string}
          a: {"x-order": 1}
      nul:
      last: {"x-order": 3, type: integer}
`,
		},
		{
			name: "JSON stays JSON",
			src:  `{"definitions": {"P": {"type": "object", "properties": {"zeta": {"type": "string"}, "alpha": {}, "x-y": {"type": "string"}}}}}`,
			want: `{"definitions": {"P": {"type": "object", "properties": {"zeta": {"x-order": 0, "type": "string"}, "alpha": {"x-order": 1}, "x-y": {"x-order": 2, "type": "string"}}}}}`,
		},
		{
			name: "indented JSON, with x-order first and last",
			src: `{
  "P": {
    "properties": {
      "zeta": {
        "type": "string"
      },
      "alpha": {"x-order": 9, "type": "string"},
      "beta": {"type": "string", "x-order": 9}
    }
  }
}
`,
			want: `{
  "P": {
    "properties": {
      "zeta": {"x-order": 0,
        "type": "string"
      },
      "alpha": {"x-order": 1, "type": "string"},
      "beta": {"x-order": 2, "type": "string"}
    }
  }
}
`,
		},
		{
			name: "an existing x-order is replaced, with its comment",
			src: `P:
  properties:
    z:
      x-order: 7 # old
      type: string
    a:
      type: string
      x-order: 3
    m:
      type: string
      x-order: 3
      description: d
`,
			want: `P:
  properties:
    z:
      x-order: 0
      type: string
    a:
      x-order: 1
      type: string
    m:
      x-order: 2
      type: string
      description: d
`,
		},
		{
			name: "duplicate keys",
			src: `P:
  properties:
    a: {type: string}
    a: {type: integer}
    b:
      type: string
      x-order: 4
      x-order: 5
`,
			want: `P:
  properties:
    a: {"x-order": 0, type: string}
    a: {"x-order": 1, type: integer}
    b:
      x-order: 2
      type: string
`,
		},
		{
			name: "a property named properties",
			src: `P:
  properties:
    properties:
      type: object
      properties:
        b: {type: string}
        a: {type: string}
    zz:
      type: string
`,
			want: `P:
  properties:
    properties:
      x-order: 0
      type: object
      properties:
        b: {"x-order": 0, type: string}
        a: {"x-order": 1, type: string}
    zz:
      x-order: 1
      type: string
`,
		},
		{
			name: "examples and extensions are left alone",
			src: `P:
  type: object
  example:
    properties:
      b: 1
  x-thing:
    properties:
      b: {type: string}
  properties:
    b: {type: string}
`,
			want: `P:
  type: object
  example:
    properties:
      b: 1
  x-thing:
    properties:
      b: {type: string}
  properties:
    b: {"x-order": 0, type: string}
`,
		},
		{
			name: "parameters, responses, items and allOf",
			src: `swagger: '2.0'
parameters:
  body:
    in: body
    schema:
      properties:
        b: {type: string}
        a: {type: string}
paths:
  /x:
    parameters:
      - in: body
        schema: {properties: {b: {type: string}, a: {type: string}}}
    get:
      responses:
        default:
          schema:
            type: array
            items:
              allOf:
                - properties:
                    b: {type: string}
                    a: {type: string}
`,
			want: `swagger: '2.0'
parameters:
  body:
    in: body
    schema:
      properties:
        b: {"x-order": 0, type: string}
        a: {"x-order": 1, type: string}
paths:
  /x:
    parameters:
      - in: body
        schema: {properties: {b: {"x-order": 0, type: string}, a: {"x-order": 1, type: string}}}
    get:
      responses:
        default:
          schema:
            type: array
            items:
              allOf:
                - properties:
                    b: {"x-order": 0, type: string}
                    a: {"x-order": 1, type: string}
`,
		},
		{
			name: "anchors and tags",
			src: `P:
  properties:
    b: &s
      type: string
    a: !!map
      type: string
    c: *s
`,
			want: `P:
  properties:
    b: &s
      x-order: 0
      type: string
    a: !!map
      x-order: 1
      type: string
    c: *s
`,
		},
		{
			name: "a document of named schemas, as a $ref reaches it",
			src: `Pet:
  properties:
    name: {type: string}
    id: {type: integer}
`,
			want: `Pet:
  properties:
    name: {"x-order": 0, type: string}
    id: {"x-order": 1, type: integer}
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := addXOrder([]byte(tc.src))
			require.NoError(t, err)
			assert.EqualT(t, tc.want, string(got))

			_, err = toJSON(got)
			require.NoError(t, err)
			if json.Valid([]byte(tc.src)) {
				assert.TrueT(t, json.Valid(got))
			}
		})
	}
}

// laxIndent lists the specs of testdata that libyaml reads and go-yaml rejects: a quoted scalar continues, or a flow
// mapping closes, at the column of its key, where YAML 1.2 asks for one more space.
//
// TODO(fredbi): drop with the lax indentation option of go-yaml v0.0.4.
var laxIndent = map[string]bool{
	"bugs/2919/edge-api/management/edge-routers.yml": true,
	"bugs/2919/edge-api/shared/base-entity.yml":      true,
	"canary/docker-v1.41/swagger-fixed.yaml":         true,
	"canary/docker-v1.41/swagger.yaml":               true,
	"canary/docker-v19.03.13/swagger.yaml":           true,
}

// TestAddXOrder_Corpus runs addXOrder on every spec of testdata: the result parses, a JSON spec stays JSON, and
// nothing but x-order changes.
func TestAddXOrder_Corpus(t *testing.T) {
	root, err := os.OpenRoot(filepath.Join("..", "..", "..", "testdata"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = root.Close() })
	testdata := root.FS()

	require.NoError(t, fs.WalkDir(testdata, ".", func(pth string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch path.Ext(pth) {
		case ".yaml", ".yml", ".json":
		default:
			return nil
		}

		src, err := fs.ReadFile(testdata, pth)
		if err != nil {
			return err
		}
		want, err := toGeneric(src)
		if err != nil {
			return nil //nolint:nilerr // not a document yaml.v3 reads: loads would reject it before the transform
		}

		t.Run(pth, func(t *testing.T) {
			got, err := addXOrder(src)
			if laxIndent[pth] {
				require.Error(t, err)

				return
			}
			require.NoError(t, err)

			doc, err := toGeneric(got)
			require.NoError(t, err)
			assert.Equal(t, withoutXOrder(want), withoutXOrder(doc))
			if json.Valid(src) {
				assert.TrueT(t, json.Valid(got))
			}
		})

		return nil
	}))
}

func toJSON(data []byte) (json.RawMessage, error) {
	doc, err := yamlutils.BytesToYAMLDoc(data)
	if err != nil {
		return nil, err
	}

	return yamlutils.YAMLToJSON(doc)
}

func toGeneric(data []byte) (any, error) {
	raw, err := toJSON(data)
	if err != nil {
		return nil, err
	}

	var doc any
	err = json.Unmarshal(raw, &doc)

	return doc, err
}

// withoutXOrder returns a copy of doc with no x-order key.
func withoutXOrder(doc any) any {
	switch v := doc.(type) {
	case map[string]any:
		m := make(map[string]any, len(v))
		for k, e := range v {
			if k != "x-order" {
				m[k] = withoutXOrder(e)
			}
		}

		return m
	case []any:
		l := make([]any, len(v))
		for i, e := range v {
			l[i] = withoutXOrder(e)
		}

		return l
	default:
		return v
	}
}
