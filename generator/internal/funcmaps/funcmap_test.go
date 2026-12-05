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
toPackage1={{ toPackage "a/b-c/d-e" }}
toPackage2={{ toPackage "a.a/b_c/d_e" }}
toPackage3={{ toPackage "d_e" }}
toPackage4={{ toPackage "d-e" }}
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
	assert.StringContainsT(t, rendered, "toPackage1=a/b-c/d_e\n")
	assert.StringContainsT(t, rendered, "toPackage2=a.a/b_c/d_e\n")
	assert.StringContainsT(t, rendered, "toPackage3=d_e\n")
	assert.StringContainsT(t, rendered, "toPackage4=d_e\n")
	assert.StringContainsT(t, rendered, "toPackageName=f_g\n")
}
