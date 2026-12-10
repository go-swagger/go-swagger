// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
	"github.com/go-swagger/go-swagger/generator/internal/specs"
)

const (
	invalidSpecExample = "../testdata/bugs/825/swagger.yml"
	apiPkg             = "api"
)

func TestServer_UrlEncoded(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/codegen/simplesearch.yml", "search")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("search_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(formatted)
	assert.RegexpT(t, `UrlformConsumer:\s+runtime\.ByteStreamConsumer\(\)`, res)

	buf = bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverConfigureapi").Execute(buf, app))

	formatted, err = app.GenOpts.LanguageOpts.FormatContent("configure_search_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	assertInCode(t, "api.UrlformConsumer = runtime.ByteStreamConsumer()", string(formatted))
}

func TestServer_MultipartForm(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/codegen/shipyard.yml", "shipyard")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	assert.RegexpT(t, `MultipartformConsumer:\s+runtime\.ByteStreamConsumer\(\)`, string(formatted))

	buf = bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverConfigureapi").Execute(buf, app))

	formatted, err = app.GenOpts.LanguageOpts.FormatContent("configure_shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	assertInCode(t, "api.MultipartformConsumer = runtime.ByteStreamConsumer()", string(formatted))
}

func TestServer_StreamingMultipartForm(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/codegen/streaming-form.yml", "streaming multipart")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverConfigureapi").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("configure_streaming_multipart.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	code := string(formatted)
	assertInCode(t, "operations.StreamingUploadMaxBodySize = 32 << 20", code)
	assertNotInCode(t, "operations.StreamingUploadMaxParseMemory", code)
	assertInCode(t, "operations.BufferedUploadMaxParseMemory = 32 << 20", code)
}

func TestServer_ConfigureAPIAssignsStubs(t *testing.T) {
	// Issue #2380: NewXxxAPI sets every handler and authenticator to a 501 stub,
	// so a "== nil" guard in configure_xxx.go never fires and hides the code a user writes inside it.
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/enhancements/184/fixture-184.yaml", "greeter")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverConfigureapi").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("configure_greeter.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	code := string(formatted)
	assertNotInCode(t, "== nil {", code)
	assertInCode(t, "api.APIKeyAuth = func(token string) (any, error) {", code)
	assertInCode(t, "api.PasswordAuth = func(user string, password string) (any, error) {", code)
	assertInCode(t, "api.TokenAuth = func(token string, scopes []string) (any, error) {", code)
	assertRegexpInCode(t, `(?m)^\tapi\.\w+Handler = \w+\.\w+HandlerFunc\(`, code)
}

func TestServer_ValidateNamesAuthField(t *testing.T) {
	// The api_key scheme sends its key in the x-api-key header: the field is APIKeyAuth, named from the scheme id.
	// Validate used to name the header instead, in "missing registration: XAPIKeyAuth".
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/enhancements/184/fixture-184.yaml", "greeter")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("greeter_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	code := string(formatted)
	assertInCode(t, "APIKeyAuth func(string) (any, error)", code)
	assertInCode(t, `unregistered = append(unregistered, "APIKeyAuth")`, code)
	assertInCode(t, `unregistered = append(unregistered, "PasswordAuth")`, code)
	assertInCode(t, `unregistered = append(unregistered, "TokenAuth")`, code)
	assertNotInCode(t, "XAPIKeyAuth", code)
}

func TestServer_InvalidSpec(t *testing.T) {
	defer discardOutput()()

	opts := testGenOpts(t)
	opts.Spec = invalidSpecExample
	opts.ValidateSpec = true

	require.Error(t, GenerateServer("foo", nil, nil, opts))
}

func TestServer_TrailingSlash(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/bugs/899/swagger.yml", "trailing slash")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("shipyard_api.go", buf.Bytes())
	require.NoError(t, err, buf.String())

	assertInCode(t, `o.handlers["GET"]["/trailingslashpath"]`, string(formatted))
}

func TestServer_Issue987(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/bugs/987/swagger.yml", "deeper consumes produces")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(formatted)
	assertRegexpInCode(t, `JSONConsumer:\s+runtime.JSONConsumer()`, res)
	assertRegexpInCode(t, `JSONProducer:\s+runtime.JSONProducer()`, res)
	assertInCode(t, `result["application/json"] = o.JSONConsumer`, res)
	assertInCode(t, `result["application/json"] = o.JSONProducer`, res)
}

func TestServer_FilterByTag(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/codegen/simplesearch.yml", "search")
	require.NoError(t, err)

	gen.GenOpts.Tags = []string{"search"}
	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("search_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(formatted)
	assertInCode(t, `o.handlers["POST"]["/search"]`, res)
	assertNotInCode(t, `o.handlers["POST"]["/tasks"]`, res)
}

func TestServer_BadTemplate(t *testing.T) {
	// Checking error handling code: panic on mismatched template

	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/bugs/899/swagger.yml", "trailing slash")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	badTemplateCall := func() {
		buf := bytes.NewBuffer(nil)
		_ = app.GenOpts.templates.MustGet("serverBuilderX").Execute(buf, app)
	}

	assert.Panics(t, badTemplateCall, "templates.MustGet() did not panic() as currently expected")
}

func TestServer_ErrorParsingTemplate(t *testing.T) {
	// Checking error handling code: panic on bad parsing template
	// High level test with AppGenerator

	defer discardOutput()()

	badParse := `{{{ define "T1" }}T1{{end}}{{ define "T2" }}T2{{end}}`

	gen, err := testAppGenerator(t, "../testdata/bugs/899/swagger.yml", "trailing slash")
	require.NoError(t, err)

	require.Error(t, templateError(gen.GenOpts, "badparse", badParse)) // the template is not loaded

	badParseCall := func() {
		_ = gen.GenOpts.templates.MustGet("badparse") // MustGet panics
	}

	assert.Panics(t, badParseCall, "templates.MustGet() did not panic() as currently expected")
}

func TestServer_OperationGroups(t *testing.T) {
	defer discardOutput()()
	defer func() {
		_ = os.RemoveAll(filepath.Join(".", "restapi"))
		_ = os.RemoveAll(filepath.Join(".", "search"))
		_ = os.RemoveAll(filepath.Join(".", "tasks"))
	}()

	gen, err := testAppGenerator(t, "../testdata/codegen/simplesearch.yml", "search")
	require.NoError(t, err)

	gen.GenOpts.Tags = []string{"search", "tasks"}
	gen.GenOpts.IncludeModel = false
	gen.GenOpts.IncludeHandler = true
	opGroupSection := TemplateOpts{
		Name:       "opGroupTest",
		Source:     "opGroupTest",
		Target:     "{{ joinFilePath .Target .Name }}",
		FileName:   "{{ (snakize (pascalize .Name)) }}_opgroup_test.gol",
		SkipFormat: true,
	}
	gen.GenOpts.Sections.OperationGroups = []TemplateOpts{opGroupSection}

	err = gen.Generate()
	require.Error(t, err)
	assert.StringContainsT(t, strings.ToLower(err.Error()), "is not declared in this repository")

	opGroupTpl := `
// OperationGroupName={{.Name}}
// RootPackage={{.RootPackage}}
{{ range .Operations }}
	// OperationName={{.Name}}
{{end}}`
	withSectionTemplate(t, gen.GenOpts, opGroupSection, opGroupTpl)
	require.NoError(t, gen.Generate())

	genContent, err := os.ReadFile("./search/search_opgroup_test_swagger.gol")
	require.NoError(t, err, "Generator should have written a file")

	assert.StringContainsT(t, string(genContent), "// OperationGroupName=search")
	assert.StringContainsT(t, string(genContent), "// RootPackage=operations")
	assert.StringContainsT(t, string(genContent), "// OperationName=search")

	genContent, err = os.ReadFile("./tasks/tasks_opgroup_test_swagger.gol")
	require.NoError(t, err, "Generator should have written a file")

	assert.StringContainsT(t, string(genContent), "// OperationGroupName=tasks")
	assert.StringContainsT(t, string(genContent), "// RootPackage=operations")
	assert.StringContainsT(t, string(genContent), "// OperationName=createTask")
	assert.StringContainsT(t, string(genContent), "// OperationName=deleteTask")
	assert.StringContainsT(t, string(genContent), "// OperationName=getTasks")
	assert.StringContainsT(t, string(genContent), "// OperationName=updateTask")
}

func TestServer_Issue1301(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/enhancements/1301/swagger.yml", "custom producers")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(formatted)

	// initialisation in New<Name>API function
	assertInCode(t, `customConsumers:     make(map[string]runtime.Consumer)`, res)
	assertInCode(t, `customProducers:     make(map[string]runtime.Producer)`, res)

	// declaration in struct
	assertInCode(t, `customConsumers map[string]runtime.Consumer`, res)
	assertInCode(t, `customProducers map[string]runtime.Producer`, res)
	assertRegexpInCode(t, `if c, ok := o\.customConsumers\[mt\]; ok \{\s+result\[mt\] = c\s+\}`, res)
	assertRegexpInCode(t, `if p, ok := o\.customProducers\[mt\]; ok \{\s+result\[mt\] = p\s+\}`, res)
	assertRegexpInCode(t, `func \(o \*CustomProducersAPI\) RegisterConsumer\(mediaType string, consumer runtime\.Consumer\) \{\s+	o\.customConsumers\[mediaType\] = consumer\s+\}`, res)
	assertRegexpInCode(t, `func \(o \*CustomProducersAPI\) RegisterProducer\(mediaType string, producer runtime\.Producer\) \{\s+	o\.customProducers\[mediaType\] = producer\s+\}`, res)
}

func TestServer_PreServerShutdown_Issue2108(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/enhancements/2108/swagger.yml", "pre server shutdown")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	// check the serverBuilder output
	buf := bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(formatted)
	assertInCode(t, `PreServerShutdown:   func() {},`, res)
	assertInCode(t, `PreServerShutdown func()`, res)

	buf = bytes.NewBuffer(nil)
	require.NoError(t, app.GenOpts.templates.MustGet("serverConfigureapi").Execute(buf, app))

	formatted, err = app.GenOpts.LanguageOpts.FormatContent("configure_shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res = string(formatted)
	// initialisation in New<Name>API function
	assertInCode(t, `api.PreServerShutdown = func() {}`, res)
}

func TestServer_Issue1557(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/enhancements/1557/swagger.yml", "generate consumer/producer handlers that are not whitelisted")
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, gen.GenOpts.templates.MustGet("serverBuilder").Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("shipyard_api.go", buf.Bytes())
	require.NoErrorf(t, err, buf.String())

	res := string(formatted)
	assertInCode(t, `ApplicationDummyConsumer runtime.Consumer`, res)
	assertInCode(t, `ApplicationDummyProducer runtime.Producer`, res)
	assertInCode(t, `ApplicationDummyConsumer: runtime.ConsumerFunc(func(r io.Reader, target any) error {`, res)
	assertInCode(t, `ApplicationDummyProducer: runtime.ProducerFunc(func(w io.Writer, data any) error {`, res)
	assertInCode(t, `BinConsumer: runtime.ByteStreamConsumer(),`, res)
	assertInCode(t, `BinProducer: runtime.ByteStreamProducer(),`, res)
	assertInCode(t, `result["application/pdf"] = o.BinConsumer`, res)
	assertInCode(t, `result["application/pdf"] = o.BinProducer`, res)
	assertInCode(t, `result["application/dummy"] = o.ApplicationDummyConsumer`, res)
	assertInCode(t, `result["application/dummy"] = o.ApplicationDummyProducer`, res)
}

func TestServer_Issue1648(t *testing.T) {
	defer discardOutput()()

	gen, err := testAppGenerator(t, "../testdata/bugs/1648/fixture-1648.yaml", "generate format with missing type in model")
	require.NoError(t, err)

	_, err = gen.makeCodegenApp()
	require.NoError(t, err)
}

func TestServer_Issue1746(t *testing.T) {
	defer discardOutput()()

	specPath, err := filepath.Abs(filepath.Join("..", "testdata"))
	require.NoError(t, err)

	targetdir := t.TempDir()
	t.Chdir(targetdir) // all the following tests are executed relative to the current working directory
	const target = "x"

	opts := testGenOpts(t)
	opts.Target = target
	opts.Spec = filepath.Join(specPath, "bugs", "1746", "fixture-1746.yaml")
	relative, err := filepath.Rel(filepath.Join(targetdir, target), opts.Spec) // attention: on windows, this means that TempDir is located on the same drive as your code
	require.NoError(t, err)
	tgtSpec := regexp.QuoteMeta(filepath.ToSlash(filepath.Join("..", relative))) // the directive runs from the server package inside the target

	t.Run("should generate a server in spite of reserved words in API name", func(t *testing.T) {
		require.NoError(t, os.Mkdir(opts.Target, readableDir))
		t.Run("shoud init go.mod", gentest.GoModInit(opts.Target))
		require.NoError(t, GenerateServer("", nil, nil, opts))

		gulp, err := os.ReadFile(filepath.Join("x", "restapi", "configure_example_swagger_server.go"))
		require.NoError(t, err)

		res := string(gulp)

		tgtPath := regexp.QuoteMeta("../../" + target)
		assertRegexpInCode(t, `go:generate swagger generate server.+\-\-target `+tgtPath, res)
		assertRegexpInCode(t, `go:generate swagger generate server.+\-\-name\s+ExampleSwaggerServer`, res)
		assertRegexpInCode(t, `go:generate swagger generate server.+\-\-spec\s+`+tgtSpec, res)
	})
}

func TestServer_EmbeddedSpec(t *testing.T) {
	defer discardOutput()()

	res := doGenAppTemplateWithEmbed(t, "../testdata/bugs/1816/fixture-1816.yaml", "swaggerJsonEmbed")
	assertInCode(t, `import _ "embed"`, res)
	assertRegexpInCode(t, `//go:embed swagger.json\s+var SwaggerJSON \[\]byte`, res)
	assertNotInCode(t, "FlatSwaggerJSON", res)
}

func TestServer_Issue1816(t *testing.T) {
	defer discardOutput()()

	t.Run("should resolve $ref from embedded spec correctly", func(t *testing.T) {
		// fixed regression: gob encoding in $ref
		res := doGenAppSpecWithEmbed(t, "../testdata/bugs/1816/fixture-1816.yaml")
		assertNotInCode(t, `"$ref": "#"`, res)
	})

	t.Run("should resolve security requirements from embedded spec correctly", func(t *testing.T) {
		// fixed regression: gob encoding in operation security requirements
		res := doGenAppSpecWithEmbed(t, "../testdata/bugs/1824/swagger.json")
		assertInCode(t, `"api_key": []`, res)
		assertNotInCode(t, `"api_key": null`, res)
	})
}

func TestServer_Issue2346(t *testing.T) {
	defer discardOutput()()
	specPath, err := filepath.Abs(filepath.Join("..", "testdata"))
	require.NoError(t, err)

	targetdir := t.TempDir()
	t.Chdir(targetdir) // all the following tests are executed relative to the current working directory

	t.Run("should build server with flatten Expand option", func(t *testing.T) {
		const target = "x"

		opts := testGenOpts(t)
		opts.Target = target
		opts.FlattenOpts.Expand = true // this issue pops up spcifically when using this option
		opts.Spec = filepath.Join(specPath, "bugs", "2346", "swagger.yaml")

		require.NoError(t, os.Mkdir(opts.Target, readableDir))
		t.Run("shoud init go.mod", gentest.GoModInit(opts.Target))
		require.NoError(t, GenerateServer("api-2346", nil, nil, opts))
	})

	t.Run("should build server with flatten Minimal (no expand)", func(t *testing.T) {
		const target = "y"

		opts := testGenOpts(t)
		opts.Target = target
		opts.FlattenOpts.Minimal = true
		opts.FlattenOpts.Expand = false
		opts.Spec = filepath.Join(specPath, "bugs", "2346", "swagger.yaml")

		require.NoError(t, os.Mkdir(opts.Target, readableDir))
		t.Run("shoud init go.mod", gentest.GoModInit(opts.Target))
		require.NoError(t, GenerateServer("api-2346", nil, nil, opts))
	})
}

func testAppGeneratorWithEmbed(t *testing.T, specPath, name string) (*appGenerator, error) {
	t.Helper()

	opts := NewGenOpts(ForServer())
	opts.Target = "."
	opts.ExcludeSpec = false
	ensureMachinery(t, opts)

	return testAppGeneratorWithOptions(t, specPath, name, opts)
}

func testAppGenerator(t *testing.T, specPath, name string) (*appGenerator, error) {
	t.Helper()

	opts := testGenOpts(t)

	return testAppGeneratorWithOptions(t, specPath, name, opts)
}

func testAppGeneratorWithOptions(t *testing.T, specPath, name string, opts *GenOpts) (*appGenerator, error) {
	t.Helper()

	specDoc, err := loads.Spec(specPath)
	require.NoError(t, err)
	analyzed := analysis.New(specDoc.Spec())

	models, err := specs.GatherModels(specDoc, nil)
	require.NoError(t, err)

	mangler := opts.LanguageOpts.Mangler
	operations := gatherOperations(opts, analyzed, nil)
	if len(operations) == 0 {
		return nil, errors.New("no operations were selected")
	}

	opts.Spec = specPath
	apiPackage := opts.LanguageOpts.MangleName(mangler.FileName(opts.APIPackage), apiPkg)

	flatSpec, err := marshalFlatSpec(specDoc)
	require.NoError(t, err)

	return &appGenerator{
		Name:            appNameOrDefault(opts.LanguageOpts, specDoc, name, "swagger"),
		Receiver:        "o",
		SpecDoc:         specDoc,
		Analyzed:        analyzed,
		Models:          models,
		Operations:      operations,
		Target:          ".",
		DumpData:        opts.DumpData,
		Package:         apiPackage,
		APIPackage:      apiPackage,
		ModelsPackage:   opts.LanguageOpts.MangleName(mangler.FileName(opts.ModelPackage), "definitions"),
		ServerPackage:   opts.LanguageOpts.MangleName(mangler.FileName(opts.ServerPackage), "server"),
		ClientPackage:   opts.LanguageOpts.MangleName(mangler.FileName(opts.ClientPackage), "client"),
		Principal:       opts.Principal,
		DefaultScheme:   "http",
		DefaultProduces: runtime.JSONMime,
		DefaultConsumes: runtime.JSONMime,
		GenOpts:         opts,
		flatSpec:        flatSpec,
		mangler:         mangler,
	}, nil
}

/*
func doGenAppTemplate(t *testing.T, fixture, template string) string {
	t.Helper()

	gen, err := testAppGenerator(t, fixture, "generate: "+fixture)
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, gen.GenOpts.templates.MustGet(template).Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("foo.go", buf.Bytes())
	require.NoError(t, err)

	return string(formatted)
}
*/

// doGenAppSpecWithEmbed renders the swagger.json asset of a server for fixture, and checks that it is valid JSON.
func doGenAppSpecWithEmbed(t *testing.T, fixture string) string {
	t.Helper()

	gen, err := testAppGeneratorWithEmbed(t, fixture, "generate: "+fixture)
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, gen.GenOpts.templates.MustGet("swaggerJson").Execute(buf, app))
	require.TrueT(t, json.Valid(buf.Bytes()), "swagger.json should be valid JSON")

	return buf.String()
}

func doGenAppTemplateWithEmbed(t *testing.T, fixture, template string) string {
	t.Helper()

	gen, err := testAppGeneratorWithEmbed(t, fixture, "generate: "+fixture)
	require.NoError(t, err)

	app, err := gen.makeCodegenApp()
	require.NoError(t, err)

	buf := bytes.NewBuffer(nil)
	require.NoError(t, gen.GenOpts.templates.MustGet(template).Execute(buf, app))

	formatted, err := app.GenOpts.LanguageOpts.FormatContent("foo.go", buf.Bytes())
	require.NoError(t, err)

	return string(formatted)
}
