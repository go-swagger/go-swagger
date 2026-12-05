// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	codegenfuncs "github.com/go-openapi/codegen/funcmaps"
	"github.com/go-swagger/go-swagger/generator/internal/funcmaps"
	"github.com/go-swagger/go-swagger/generator/internal/language"
)

// TestTemplates_FuncMap_Model runs the funcs that read a model against a real GenDefinition.
//
// The context-free funcs are tested in internal/funcmaps.
func TestTemplates_FuncMap_Model(t *testing.T) {
	defer discardOutput()()

	const modelTpl = `
ContainsString={{ contains .DependsOn "x"}}
DoesNotContainString={{ contains .DependsOn "y"}}
Json={{ json .DefaultImports }}
PrettyJson={{ prettyjson . }}
`

	opts := opts(t)
	withTemplate(t, opts, "modeltpl", modelTpl)

	templ, err := opts.templates.Get("modeltpl")
	require.NoError(t, err)
	require.NotNil(t, templ)

	genModel, err := getModelEnvironment("../testdata/codegen/todolist.models.yml", opts)
	require.NoError(t, err)
	require.NotNil(t, genModel)

	genModel.DependsOn = []string{"x", "z"}
	rendered := bytes.NewBuffer(nil)
	require.NoError(t, templ.Execute(rendered, genModel))

	assert.StringContainsT(t, rendered.String(), "ContainsString=true\n")
	assert.StringContainsT(t, rendered.String(), "DoesNotContainString=false\n")
	assert.StringContainsT(t, rendered.String(), `Json={`+
		`"conv":"github.com/go-openapi/swag/conv",`+
		`"errors":"github.com/go-openapi/errors",`+
		`"jsonutils":"github.com/go-openapi/swag/jsonutils",`+
		`"netutils":"github.com/go-openapi/swag/netutils",`+
		`"runtime":"github.com/go-openapi/runtime",`+
		`"strfmt":"github.com/go-openapi/strfmt",`+
		`"stringutils":"github.com/go-openapi/swag/stringutils",`+
		`"typeutils":"github.com/go-openapi/swag/typeutils",`+
		`"validate":"github.com/go-openapi/validate"`+
		`}`,
	)
	assert.StringContainsT(t, rendered.String(), "\"TargetImportPath\": \"github.com/go-swagger/go-swagger/generator\"")
}

// TestTemplates_FuncMap_ShippedTemplates parses every shipped template with the functions of a CLI and markdown run, in
// both naming modes, with and without sprig: text/template rejects a call to a function that the map does not define.
func TestTemplates_FuncMap_ShippedTemplates(t *testing.T) {
	var files []string
	require.NoError(t, filepath.WalkDir("templates", func(pth string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(pth, ".gotmpl") {
			files = append(files, pth)
		}

		return err
	}))
	require.NotEmpty(t, files)

	for _, legacy := range []bool{false, true} {
		for _, withSprig := range []bool{false, true} {
			lang := language.GolangOpts()
			if legacy {
				lang.UseLegacyNaming()
			}

			fm := funcmaps.DefaultFuncMap(lang, withSprig)
			codegenfuncs.Coalesce(fm, cliFuncMap(lang.Mangler), markdownFuncMap())

			for _, file := range files {
				content, err := os.ReadFile(file)
				require.NoError(t, err)

				_, err = template.New(file).Funcs(fm).Parse(string(content))
				require.NoErrorf(t, err, "legacy %t, sprig %t: %s", legacy, withSprig, file)
			}
		}
	}
}
