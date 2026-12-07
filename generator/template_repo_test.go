// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"

	codegenfuncs "github.com/go-openapi/codegen/funcmaps"
	templatesrepo "github.com/go-openapi/codegen/templates-repo"
)

func TestTemplates_CustomTemplates(t *testing.T) {
	t.Run("should load custom template", func(t *testing.T) {
		var buf bytes.Buffer
		dir := t.TempDir()
		err := os.MkdirAll(filepath.Join(dir, "server"), 0o755)
		require.NoError(t, err)
		err = os.WriteFile(filepath.Join(dir, "server", "custom.gotmpl"), []byte(`{{ printf "%v" "here" }}`), 0o600)
		require.NoError(t, err)

		opts := NewGenOpts(ForServer())
		opts.TemplateDir = dir
		// new template must be added to roots or it will be pruned if not used
		opts.Sections = opts.Sections.overrideWith(SectionOpts{
			PostModels: []TemplateOpts{
				{
					Name:     "custom",
					Source:   "serverCustom",
					Target:   `{{ print "folder" }}`,
					FileName: `{{ print "extra.go" }}`,
				},
			},
		})
		require.NoError(t, opts.Seed())

		customTempl, err := opts.templates.Get("serverCustom")
		require.NoError(t, err)
		require.NotNil(t, customTempl)
		require.NoError(t, customTempl.Execute(&buf, nil))
		assert.EqualT(t, "here", buf.String())
	})

	t.Run("should override existing template with a custom version", func(t *testing.T) {
		var buf bytes.Buffer
		dir := t.TempDir()
		err := os.MkdirAll(filepath.Join(dir, "server"), 0o755)
		require.NoError(t, err)
		err = os.WriteFile(filepath.Join(dir, "server", "builder.gotmpl"), []byte(`{{ printf "%v" "here" }}`), 0o600)
		require.NoError(t, err)

		opts := NewGenOpts(ForServer())
		opts.TemplateDir = dir
		// this template is already part of the server tree: no need to add it as a root
		require.NoError(t, opts.Seed())

		builderTempl, err := opts.templates.Get("serverBuilder")
		require.NoError(t, err)
		require.NotNil(t, builderTempl)
		require.NoError(t, builderTempl.Execute(&buf, nil))
		assert.EqualT(t, "here", buf.String())
	})

	t.Run("should override a single define that other templates call", func(t *testing.T) {
		// schematype/schemaType.gotmpl replaces the "schemaType" define of schematype.gotmpl,
		// which schemabody.gotmpl and others call by its bare name
		var buf bytes.Buffer
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "schematype"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "schematype", "schemaType.gotmpl"), []byte(`custom type`), 0o600))

		opts := NewGenOpts(ForServer())
		opts.TemplateDir = dir
		require.NoError(t, opts.Seed())

		typeTempl, err := opts.templates.Get("schematypeSchemaType")
		require.NoError(t, err)
		require.NoError(t, typeTempl.Execute(&buf, nil))
		assert.EqualT(t, "custom type", buf.String())
	})

	t.Run("should warn about a custom template that overrides nothing", func(t *testing.T) {
		dir := t.TempDir()
		for _, file := range []string{
			"server/builder.gotmpl",                 // overrides a shipped template
			"server/custom.gotmpl",                  // a new template, rendered by a section
			"serializers/basetypeserializer.gotmpl", // a v0.36 path: no shipped template lives there
			"custom/helpers.gotmpl",                 // a new template nothing renders
		} {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, filepath.Dir(file)), 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte(`{{ printf "%v" "here" }}`), 0o600))
		}

		opts := NewGenOpts(ForServer())
		opts.TemplateDir = dir
		opts.Sections = opts.Sections.overrideWith(SectionOpts{
			PostModels: []TemplateOpts{
				{
					Name:     "custom",
					Source:   "serverCustom",
					Target:   `{{ print "folder" }}`,
					FileName: `{{ print "extra.go" }}`,
				},
			},
		})

		// the log output is shared with other tests capturing it
		var logCapture bytes.Buffer
		modelTestMutex.Lock()
		log.SetOutput(&logCapture)
		err := opts.Seed()
		log.SetOutput(io.Discard)
		modelTestMutex.Unlock()
		require.NoError(t, err)

		logs := logCapture.String()
		assert.StringContainsT(t, logs, `template "serializers/basetypeserializer.gotmpl" in --template-dir doesn't override anything`)
		assert.StringContainsT(t, logs, `template "custom/helpers.gotmpl" in --template-dir doesn't override anything`)
		assert.StringNotContainsT(t, logs, "server/builder.gotmpl")
		assert.StringNotContainsT(t, logs, "server/custom.gotmpl")
	})
}

func TestTemplates_CustomTemplatesMultiple(t *testing.T) {
	var buf bytes.Buffer
	opts := opts(t)
	withTemplate(t, opts, "server/parameter/bindprimitiveparam", `custom primitive`)
	headerTempl, err := opts.templates.Get("serverParameterBindprimitiveparam")
	require.NoError(t, err)
	require.NoError(t, headerTempl.Execute(&buf, nil))
	assert.EqualT(t, "custom primitive", buf.String())
}

func TestTemplates_CustomNewTemplates(t *testing.T) {
	var buf bytes.Buffer
	opts := opts(t)
	withTemplate(t, opts, "newtemplate", "new template")
	withTemplate(t, opts, "server/parameter/bindprimitiveparam", `{{ template "newtemplate" }}`)
	headerTempl, err := opts.templates.Get("serverParameterBindprimitiveparam")
	require.NoError(t, err)
	require.NoError(t, headerTempl.Execute(&buf, nil))
	assert.EqualT(t, "new template", buf.String())
}

// Test that definitions are available to templates
// TODO: should test also with the codeGenApp context

// Test copyright definition.
func TestTemplates_DefinitionCopyright(t *testing.T) {
	defer discardOutput()()

	const copyright = `{{ .Copyright }}`

	repo, err := templatesrepo.New(templatesrepo.FromTemplate("copyright", []byte(copyright)))
	require.NoError(t, err)
	templ, err := repo.Get("copyright")
	require.NoError(t, err)
	require.NotNil(t, templ)

	opts := opts(t)
	const expected = "My copyright clause"
	opts.Copyright = expected

	// executes template against model definitions
	genModel, err := getModelEnvironment("../testdata/codegen/todolist.models.yml", opts)
	require.NoError(t, err)
	require.NotNil(t, genModel)
	rendered := bytes.NewBuffer(nil)
	require.NoError(t, templ.Execute(rendered, genModel))
	assert.EqualT(t, expected, rendered.String())

	// executes template against operations definitions
	genOperation, err := getOperationEnvironment(t, "get", "/media/search", "../testdata/codegen/instagram.yml", opts)
	require.NoError(t, err)
	require.NotNil(t, genOperation)
	rendered.Reset()
	require.NoError(t, templ.Execute(rendered, genOperation))
	assert.EqualT(t, expected, rendered.String())
}

// Test TargetImportPath definition.
func TestTemplates_DefinitionTargetImportPath(t *testing.T) {
	const targetImportPath = `{{ .TargetImportPath }}`
	defer discardOutput()()

	repo, err := templatesrepo.New(templatesrepo.FromTemplate("targetimportpath", []byte(targetImportPath)))
	require.NoError(t, err)
	templ, err := repo.Get("targetimportpath")
	require.NoError(t, err)
	require.NotNil(t, templ)

	// Non existing target would panic: to be tested too, but in another module
	opts := opts(t)
	opts.Target = "../testdata"
	expected := "github.com/go-swagger/go-swagger/testdata"

	// executes template against model definitions
	genModel, err := getModelEnvironment("../testdata/codegen/todolist.models.yml", opts)
	require.NoError(t, err)
	require.NotNil(t, genModel)

	rendered := bytes.NewBuffer(nil)
	require.NoError(t, templ.Execute(rendered, genModel))
	assert.EqualT(t, expected, rendered.String())

	// executes template against operations definitions
	genOperation, err := getOperationEnvironment(t, "get", "/media/search", "../testdata/codegen/instagram.yml", opts)
	require.NoError(t, err)
	require.NotNil(t, genOperation)

	rendered.Reset()
	require.NoError(t, templ.Execute(rendered, genOperation))
	assert.EqualT(t, expected, rendered.String())
}

// Simulates a definition environment for model templates.
func getModelEnvironment(_ string, opts *GenOpts) (*GenDefinition, error) {
	defer discardOutput()()

	specDoc, err := loads.Spec("../testdata/codegen/todolist.models.yml")
	if err != nil {
		return nil, err
	}

	definitions := specDoc.Spec().Definitions
	if len(definitions) == 0 {
		return nil, errors.New("todolist.models.yml did not return any definition")
	}

	var (
		name   string
		schema spec.Schema
	)
	for k, sch := range definitions {
		name = k
		schema = sch
		// one is enough
		break
	}

	genModel, err := makeGenDefinition(name, "models", schema, specDoc, opts)
	if err != nil {
		return nil, err
	}

	return genModel, nil
}

// Simulates a definition environment for operation templates.
func getOperationEnvironment(t *testing.T, operation string, path string, spec string, opts *GenOpts) (*GenOperation, error) {
	t.Helper()

	defer discardOutput()()

	b, err := methodPathOpBuilder(t, operation, path, spec)
	if err != nil {
		return nil, err
	}
	b.GenOpts = opts
	g, err := b.MakeOperation()
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// Adding a template to the repository of a run.
//
// Any template may be replaced: a template the generator ships is a default, never a fixture, and
// the repository holds no notion of one that may not be overridden.
func TestTemplates_AddTemplate(t *testing.T) {
	defer discardOutput()()

	const funcTpl = `{{ pascalize "hello world" }}`

	t.Run("should add a template of its own", func(t *testing.T) {
		opts := opts(t)
		withTemplate(t, opts, "functpl", funcTpl)

		_, err := opts.templates.Get("functpl")
		require.NoError(t, err)
	})

	t.Run("should replace one the generator ships", func(t *testing.T) {
		opts := opts(t)
		withTemplate(t, opts, "schemabody", funcTpl)

		var buf bytes.Buffer
		require.NoError(t, opts.templates.MustGet("schemabody").Execute(&buf, nil))
		assert.EqualT(t, "HelloWorld", buf.String())
	})

	t.Run("should reach the templates depending on the one replaced", func(t *testing.T) {
		opts := opts(t)
		withTemplate(t, opts, "docstring", `{{ define "docstring" }}// replaced{{ end }}`)

		var buf bytes.Buffer
		require.NoError(t, opts.templates.MustGet("docstring").Execute(&buf, nil))
		assert.EqualT(t, "// replaced", buf.String())
	})
}

// Test LoadContrib.
func TestTemplates_LoadContrib(t *testing.T) {
	tests := []struct {
		name      string
		template  string
		wantError bool
	}{
		{
			name:      "None_existing_contributor_template",
			template:  "NonExistingContributorTemplate",
			wantError: true,
		},
		{
			name:      "Existing_contributor",
			template:  "stratoscale",
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// a client run, since the templates this contrib set replaces are rendered by one
			opts := NewGenOpts(ForClient())
			ensureMachinery(t, opts)
			opts.Template = tt.template

			err := opts.buildTemplates(opts.scope()...)
			if tt.wantError {
				require.Error(t, err)

				return
			}

			require.NoError(t, err)
			assert.TrueT(t, opts.templates.Has("clientFacade"), "a contrib set replaces what it ships")
		})
	}
}

// Documenting the templates the generator ships.
func TestTemplates_Dump(t *testing.T) {
	var buf bytes.Buffer

	opts := opts(t)
	require.NoError(t, opts.templates.Dump(&buf))

	document := buf.String()
	assert.StringContainsT(t, document, "### serializersTuple")
	assert.StringContainsT(t, document, "## serializers/tuple.gotmpl")
	assert.StringContainsT(t, document, "`schematypeSchemaType`")
}

// Every template a section renders has its paths in one file mirroring its own place in the tree:
// templates/filepaths/server/parameter.gotmpl places templates/server/parameter.gotmpl, and
// declares filepathsServerParameterTarget and filepathsServerParameterFileName.
func TestTemplates_Paths(t *testing.T) {
	// opts is pruned to the templates a server run renders, so the shipped tree is checked against
	// a repository holding every template
	shipped := allTemplates(t)

	opts := opts(t)

	var placedAddresses []string
	require.NoError(t, fs.WalkDir(embeddedPaths(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, templatesrepo.DefaultExtension) {
			return err
		}
		placedAddresses = append(placedAddresses, strings.TrimSuffix(p, templatesrepo.DefaultExtension))

		return nil
	}))
	require.NotEmpty(t, placedAddresses)

	t.Run("should place a template that exists", func(t *testing.T) {
		for _, address := range placedAddresses {
			placed := templatesrepo.TemplateName(address)
			assert.Truef(t, shipped.Has(placed),
				"filepaths/%s.gotmpl places %q, which the generator does not ship", address, placed)
		}
	})

	t.Run("should give every placed template both of its paths", func(t *testing.T) {
		for _, address := range placedAddresses {
			for _, define := range []string{"target", "fileName"} {
				declared := templatesrepo.TemplateName(path.Join("filepaths", address, define))
				assert.Truef(t, shipped.Has(declared), "filepaths/%s.gotmpl has no %s", address, declared)
			}
		}
	})

	t.Run("should place every template a default section renders", func(t *testing.T) {
		defaultSectionOpts(opts)

		for _, section := range [][]TemplateOpts{
			opts.Sections.Application, opts.Sections.Operations, opts.Sections.OperationGroups,
			opts.Sections.Models, opts.Sections.PostModels,
		} {
			for _, entry := range section {
				target, fileName := entry.pathTemplates()

				assert.Truef(t, opts.templates.Has(target), "section %q has no %s", entry.Name, target)
				assert.Truef(t, opts.templates.Has(fileName), "section %q has no %s", entry.Name, fileName)
			}
		}
	})
}

// allTemplates builds a repository holding every template the generator ships, contrib sets aside.
//
// A run prunes its repository to the templates it renders, and binds the cli and markdown funcs
// only when it renders those templates. allTemplates builds without roots and binds both.
func allTemplates(t *testing.T) *templatesrepo.Repository {
	t.Helper()

	g := opts(t)
	codegenfuncs.Coalesce(g.funcMap, cliFuncMap(g.LanguageOpts.Mangler))
	codegenfuncs.Coalesce(g.funcMap, markdownFuncMap())
	require.NoError(t, g.buildTemplates())

	return g.templates
}

// withTemplate derives the repository of a run, holding one more template.
//
// A repository is sealed once built, so adding a template means building another one from the
// sources of the first plus the new one. That is what a caller does, and what these tests do.
func withTemplate(t *testing.T, opts *GenOpts, name, content string) {
	t.Helper()

	templates, err := templatesrepo.Clone(opts.templates, addedTemplate(opts.templates, name, content)...)
	require.NoError(t, err)

	opts.templates = templates
}

// templateError returns the error of adding a template to the repository of a run.
func templateError(opts *GenOpts, name, content string) error {
	_, err := templatesrepo.Clone(opts.templates, addedTemplate(opts.templates, name, content)...)

	return err
}

// addedTemplate declares one more template, and keeps it out of the pruning where there is any.
//
// A repository scoped to what a run renders drops a template no root reaches, so addedTemplate
// adds the new template as a root of its own. A repository holding every template ignores the
// extra root.
//
// name may be an asset path, such as "server/parameter/bindprimitiveparam", to override a shipped
// template. FromTemplate takes the path, and WithExtraRoots takes the name derived from it.
func addedTemplate(repo *templatesrepo.Repository, name, content string) []templatesrepo.Option {
	return []templatesrepo.Option{
		templatesrepo.FromTemplate(name, []byte(content)),
		templatesrepo.WithExtraRoots(repo.NameOf(name)),
	}
}

// withSectionTemplate declares what a section entry needs of the repository: the template it
// renders, and the two placing where it writes.
//
// A run declares all three when it builds the repository, so a test rendering an entry of its own
// declares them the same way. Nothing is resolved while a run goes, here no more than there.
func withSectionTemplate(t *testing.T, opts *GenOpts, entry TemplateOpts, content string) {
	t.Helper()

	withTemplate(t, opts, entry.templateName(), content)

	target, fileName := entry.pathTemplates()
	withTemplate(t, opts, target, entry.Target)
	withTemplate(t, opts, fileName, entry.FileName)
}
