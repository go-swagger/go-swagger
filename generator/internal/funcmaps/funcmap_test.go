// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package funcmaps

import (
	"bytes"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	templatesrepo "github.com/go-openapi/codegen/templates-repo"
	"github.com/go-swagger/go-swagger/generator/internal/language"
)

// TestDefaultFuncMap runs the funcs that DefaultFuncMap binds to the language options.
//
// The funcs that read a model are tested against a real GenDefinition in package generator.
func TestDefaultFuncMap(t *testing.T) {
	const tpl = `
Snakize={{ snakize "WeArePonies_Of_the_round table" }}
Snakize1={{ snakize "endingInOsNameLinux" }}
Snakize2={{ snakize "endingInArchNameLinuxAmd64" }}
Snakize3={{ snakize "endingInTest" }}
toPackageName={{ toPackageName "d-e/f-g" }}
`

	repo, err := templatesrepo.New(
		templatesrepo.FromTemplate("test", []byte(tpl)),
		templatesrepo.WithFuncMap(DefaultFuncMap(language.GolangOpts(), true)),
	)
	require.NoError(t, err)

	templ, err := repo.Get("test")
	require.NoError(t, err)
	require.NotNil(t, templ)

	var buf bytes.Buffer
	require.NoError(t, templ.Execute(&buf, nil))
	rendered := buf.String()

	assert.StringContainsT(t, rendered, "Snakize=we_are_ponies_of_the_round_table\n")
	assert.StringContainsT(t, rendered, "Snakize1=ending_in_os_name_linux_swagger\n")
	assert.StringContainsT(t, rendered, "Snakize2=ending_in_arch_name_linux_amd64_swagger\n")
	assert.StringContainsT(t, rendered, "Snakize3=ending_in_test_swagger\n")
	assert.StringContainsT(t, rendered, "toPackageName=f_g\n")
}

// TestExtensionFuncs runs hasExtension and extension on a map of vendor extensions, a nil map and a key in another case.
func TestExtensionFuncs(t *testing.T) {
	const tpl = `
{{- hasExtension .Ext "x-foo" }},{{ hasExtension .Ext "x-FOO" }},{{ hasExtension .None "x-foo" }}
{{ extension .Ext "x-foo" }} {{ index (extension .Ext "x-list") 1 }} {{ with extension .Ext "x-bar" }}bar{{ else }}none{{ end }}`

	repo, err := templatesrepo.New(
		templatesrepo.FromTemplate("test", []byte(tpl)),
		templatesrepo.WithFuncMap(DefaultFuncMap(language.GolangOpts(), false)),
	)
	require.NoError(t, err)

	templ, err := repo.Get("test")
	require.NoError(t, err)

	var buf bytes.Buffer
	data := struct {
		Ext  map[string]any
		None map[string]any
	}{
		Ext: map[string]any{"x-foo": "foo", "x-list": []any{"a", "b"}},
	}
	require.NoError(t, templ.Execute(&buf, data))
	assert.Equal(t, "true,false,false\nfoo b none", buf.String())
}
