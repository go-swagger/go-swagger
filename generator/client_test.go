// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const (
	basicFixture        = "../testdata/petstores/petstore.json"
	fakeRemoteYAMLSpec  = "../testdata/petstores/petstore.yaml"
	fakeRemoteJSONSpec  = basicFixture
	routeRemoteYAMLSpec = "/OAI/OpenAPI-Specification/old-v3.2.0-dev/examples/v2.0/yaml/petstore.yaml"
	routeRemoteJSONSpec = "/OAI/OpenAPI-Specification/blob/old-v3.2.0-dev/examples/v2.0/json/petstore.json"
	routeRemoteHTMLSpec = "/OAI/OpenAPI-Specification/blob/old-v3.2.0-dev/examples/v2.0/json/petstore.html"
)

func TestGenerateClient(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	ts := httptest.NewServer(serveTestRemotes(t))
	t.Cleanup(func() {
		ts.Close()
	})

	const clientName = "test"

	t.Run("with error", func(t *testing.T) {
		t.Run("exercise codegen safeguards", func(t *testing.T) {
			t.Run("should fail on nil options", func(t *testing.T) {
				require.Error(t,
					GenerateClient(clientName, []string{"model1"}, []string{"op1", "op2"}, nil),
				)
			})

			t.Run("should fail on invalid templates location (1)", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.TemplateDir = "dir/nowhere"
				require.Error(t,
					GenerateClient(clientName, []string{"model1"}, []string{"op1", "op2"}, opts),
				)
			})

			t.Run("should fail on invalid templates location (2)", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.TemplateDir = "http://nowhere.com"
				require.Error(t,
					GenerateClient(clientName, []string{"model1"}, []string{"op1", "op2"}, opts),
				)
			})

			t.Run("should fail on invalid spec location", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = "dir/nowhere.yaml"
				require.Error(t,
					GenerateClient(clientName, []string{"model1"}, []string{"op1", "op2"}, opts),
				)
			})

			t.Run("should fail on invalid model name", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = basicFixture
				require.Error(t,
					GenerateClient(clientName, []string{"model1"}, []string{}, opts),
				)
			})

			t.Run("should fail on bad content in spec (HTML, not json)", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = ts.URL + routeRemoteHTMLSpec
				require.Error(t,
					GenerateClient(clientName, []string{}, []string{}, opts),
				)
			})

			t.Run("should fail when no valid operation is selected", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = ts.URL + routeRemoteYAMLSpec
				require.Error(t,
					GenerateClient(clientName, []string{}, []string{"wrongOperationID"}, opts),
				)
			})

			t.Run("should refuse to generate from garbled parameters", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = filepath.Join("..", "testdata", "bugs", "2527", "swagger.yml")
				opts.ValidateSpec = false
				err := GenerateClient(clientName, []string{}, []string{"GetDeposits"}, opts)
				require.Error(t, err)
				require.ErrorContains(t, err, `GET /deposits, "" has an invalid parameter definition`)
			})
		})
	})

	t.Run("with happy path", func(t *testing.T) {
		root := t.TempDir()

		t.Run("should generate client", func(t *testing.T) {
			t.Run("from remote spec", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = ts.URL + routeRemoteYAMLSpec
				opts.Target = prepareClientTarget(t, root)

				require.NoError(t,
					GenerateClient(clientName, []string{}, []string{}, opts),
				)
			})

			t.Run("from fixed spec (issue #2527)", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = filepath.Join("..", "testdata", "bugs", "2527", "swagger-fixed.yml")
				opts.Target = prepareClientTarget(t, root)

				require.NoError(t,
					GenerateClient(clientName, []string{}, []string{}, opts),
				)
			})

			t.Run("should dump template data", func(t *testing.T) {
				opts := testClientGenOpts(t)
				opts.Spec = ts.URL + routeRemoteYAMLSpec
				opts.Target = prepareClientTarget(t, root)
				opts.DumpData = true

				origStdout := os.Stdout
				capture := filepath.Join(opts.Target, "stdout")
				writer, err := os.Create(capture)
				require.NoError(t, err)
				defer func() {
					if writer != nil {
						_ = writer.Close()
					}
					os.Stdout = origStdout
				}()

				os.Stdout = writer

				require.NoError(t,
					GenerateClient(clientName, []string{}, []string{}, opts),
				)
				require.NoError(t, writer.Close())
				writer = nil // so we don't close it again

				t.Run("make sure this did not fail and we have some output", func(t *testing.T) {
					stat, err := os.Stat(capture)
					require.NoError(t, err)
					require.PositiveT(t, stat.Size()) // i.e. StrictlyPositive
				})
			})
		})
	})
}

func TestGenClientFixtures(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()

	t.Run("generate client", func(t *testing.T) {
		for idx, tt := range clientFixtures() {
			i := idx
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				base := prepareClientTarget(t, root)
				opts := testClientGenOpts(t)
				opts.Spec = basicFixture
				opts.Template = tt.template
				opts.Target = filepath.Join(
					base,
					opts.LanguageOpts.ManglePackageName(tt.name, "client_test"+strconv.Itoa(i)),
				)
				err := os.MkdirAll(opts.Target, readableDir)
				require.NoError(t, err)

				if tt.spec == "" {
					opts.Spec = basicFixture
				} else {
					opts.Spec = tt.spec
				}

				if tt.prepare != nil {
					tt.prepare(opts)
				}

				err = GenerateClient("foo", nil, nil, opts)
				if tt.wantError {
					require.Errorf(t, err, "expected an error for client build fixture: %s", opts.Spec)
				} else {
					require.NoError(t, err, "unexpected error for client build fixture: %s", opts.Spec)
				}

				if tt.verify != nil {
					tt.verify(t, opts.Target)
				}
			})
		}
	})
}

func TestGenClient_1518(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	// test client response handling when unexpected success response kicks in
	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "1518", "fixture-1518.yaml")
	opts.Target = prepareClientTarget(t, root)

	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/operations_client.go": { // generated file
			// expected code lines
			`success, ok := result.(*GetRecords1OK)`,
			`if ok {`,
			`return success, nil`,
			`msg := fmt.Sprintf(`,
			`panic(msg)`,
			// expected code lines
			`success, ok := result.(*GetRecords2OK)`,
			`if ok {`,
			`return success, nil`,
			`unexpectedSuccess := result.(*GetRecords2Default)`,
			`return nil, runtime.NewAPIError("unexpected success response: content available as default response in error", unexpectedSuccess, unexpectedSuccess.Code())`,
			// expected code lines
			`switch value := result.(type) {`,
			`case *GetRecords3OK:`,
			`return value, nil, nil`,
			`case *GetRecords3Created:`,
			`return nil, value, nil`,
			`msg := fmt.Sprintf(`,
			`panic(msg)`,
			// expected code lines
			`switch value := result.(type) {`,
			`case *GetRecords4OK:`,
			`return value, nil, nil`,
			`case *GetRecords4Created:`,
			`return nil, value, nil`,
			`unexpectedSuccess := result.(*GetRecords4Default)`,
			`return nil, runtime.NewAPIError("unexpected success response: content available as default response in error", unexpectedSuccess, unexpectedSuccess.Code())`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_2945(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "2945", "fixture-2945.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/get_version_responses.go": { // generated file
			// expected code lines
			`return nil, runtime.NewAPIError("[GET /version] getVersion", response, response.Code())`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_2471(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "2471", "fixture-2471.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/example_post_parameters.go": { // generated file
			`func (o *ExamplePostParams) WriteToRequest(r runtime.ClientRequest, reg strfmt.Registry) error {`,
			`	if err := r.SetTimeout(o.inner.timeout); err != nil {`,
			`	joinedFoo := o.bindParamFoo(reg)`,
			`	if len(joinedFoo) > 0 {`,
			`		if err := r.SetHeaderParam("Foo", joinedFoo[0]); err != nil {`,
			` joinedFooPath := o.bindParamFooPath(reg)`,
			`	if len(joinedFooPath) > 0 {`,
			`		if err := r.SetPathParam("FooPath", joinedFooPath[0]); err != nil {`,
			` joinedFooQuery := o.bindParamFooQuery(reg)`,
			`	if err := r.SetQueryParam("FooQuery", joinedFooQuery...); err != nil {`,
			`func (o *ExamplePostParams) bindParamFoo(formats strfmt.Registry) []string {`,
			`		fooIR := o.Foo`,
			`   var fooIC []string`,
			` 	for _, fooIIR := range fooIR {`,
			` 	  fooIIV := fooIIR`,
			` 	  fooIC = append(fooIC, fooIIV)`,
			` 	  fooIS := stringutils.JoinByFormat(fooIC, "")`,
			` 	  return fooIS`,
			`func (o *ExamplePostParams) bindParamFooPath(formats strfmt.Registry) []string {`,
			` 		fooPathIR := o.FooPath`,
			` 	 	var fooPathIC []string`,
			` 	 	for _, fooPathIIR := range fooPathIR {`,
			` 	 		fooPathIIV := fooPathIIR`,
			` 	    fooPathIC = append(fooPathIC, fooPathIIV)`,
			` 	    fooPathIS := stringutils.JoinByFormat(fooPathIC, "")`,
			`  return fooPathIS`,
			`func (o *ExamplePostParams) bindParamFooQuery(formats strfmt.Registry) []string {`,
			` 	  fooQueryIR := o.FooQuery`,
			` 	  var fooQueryIC []string`,
			` 	  for _, fooQueryIIR := range fooQueryIR {`,
			` 	    fooQueryIIV := fooQueryIIR`,
			` 	    fooQueryIC = append(fooQueryIC, fooQueryIIV)`,
			` 	    fooQueryIS := stringutils.JoinByFormat(fooQueryIC, "")`,
			`  return fooQueryIS`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_2096(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "2096", "fixture-2096.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/list_resources_parameters.go": { // generated file
			`type ListResourcesParams struct {`,
			`	Fields []string`,
			`func (o *ListResourcesParams) SetDefaults() {`,
			`	var (`,
			`		fieldsDefault = []string{"first", "second", "third"}`,
			`	val := ListResourcesParams{`,
			`		Fields: fieldsDefault,`,
			`	val.inner.timeout = o.inner.timeout`,
			`	val.inner.ctx = o.inner.ctx`,
			`	val.HTTPClient = o.HTTPClient`,
			`	*o = val`,
			`	joinedFields := o.bindParamFields(reg)`,
			`	if err := r.SetQueryParam("fields", joinedFields...); err != nil {`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_909_3(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "909", "fixture-909-3.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/get_optional_parameters.go": { // generated file
			`func (o *GetOptionalParams) WriteToRequest(r runtime.ClientRequest, reg strfmt.Registry) error {`,
			`	if err := r.SetTimeout(o.inner.timeout); err != nil {`,
			`	if o.IsAnOption2 != nil {`,
			`		joinedIsAnOption2 := o.bindParamIsAnOption2(reg)`,
			`		if err := r.SetQueryParam("isAnOption2", joinedIsAnOption2...); err != nil {`,
			`	if o.IsAnOption4 != nil {`,
			`		joinedIsAnOption4 := o.bindParamIsAnOption4(reg)`,
			`		if err := r.SetQueryParam("isAnOption4", joinedIsAnOption4...); err != nil {`,
			`	if o.IsAnOptionalHeader != nil {`,
			`		joinedIsAnOptionalHeader := o.bindParamIsAnOptionalHeader(reg)`,
			`		if len(joinedIsAnOptionalHeader) > 0 {`,
			`			if err := r.SetHeaderParam("isAnOptionalHeader", joinedIsAnOptionalHeader[0]); err != nil {`,
			`	if o.NotAnOption1 != nil {`,
			`		joinedNotAnOption1 := o.bindParamNotAnOption1(reg)`,
			`		if err := r.SetQueryParam("notAnOption1", joinedNotAnOption1...); err != nil {`,
			`	if o.NotAnOption3 != nil {`,
			`		if err := r.SetBodyParam(o.NotAnOption3); err != nil {`,
			`func (o *GetOptionalParams) bindParamIsAnOption2(formats strfmt.Registry) []string {`,
			`	isAnOption2IR := o.IsAnOption2`,
			`	var isAnOption2IC []string`,
			`	for _, isAnOption2IIR := range isAnOption2IR { // explode [][]strfmt.UUID`,
			`		var isAnOption2IIC []string`,
			`		for _, isAnOption2IIIR := range isAnOption2IIR { // explode []strfmt.UUID`,
			`			isAnOption2IIIV := isAnOption2IIIR.String() // strfmt.UUID as string`,
			`			isAnOption2IIC = append(isAnOption2IIC, isAnOption2IIIV)`,
			`		isAnOption2IIS := stringutils.JoinByFormat(isAnOption2IIC, "")`,
			`		isAnOption2IIV := isAnOption2IIS[0]`,
			`		isAnOption2IC = append(isAnOption2IC, isAnOption2IIV)`,
			`	isAnOption2IS := stringutils.JoinByFormat(isAnOption2IC, "pipes")`,
			`	return isAnOption2IS`,
			`func (o *GetOptionalParams) bindParamIsAnOption4(formats strfmt.Registry) []string {`,
			`	isAnOption4IR := o.IsAnOption4`,
			`	var isAnOption4IC []string`,
			`	for _, isAnOption4IIR := range isAnOption4IR { // explode [][][]strfmt.UUID`,
			`		var isAnOption4IIC []string`,
			`		for _, isAnOption4IIIR := range isAnOption4IIR { // explode [][]strfmt.UUID`,
			`			var isAnOption4IIIC []string`,
			`			for _, isAnOption4IIIIR := range isAnOption4IIIR { // explode []strfmt.UUID`,
			`				isAnOption4IIIIV := isAnOption4IIIIR.String() // strfmt.UUID as string`,
			`				isAnOption4IIIC = append(isAnOption4IIIC, isAnOption4IIIIV)`,
			`			isAnOption4IIIS := stringutils.JoinByFormat(isAnOption4IIIC, "pipes")`,
			`			isAnOption4IIIV := isAnOption4IIIS[0]`,
			`			isAnOption4IIC = append(isAnOption4IIC, isAnOption4IIIV)`,
			`		}`,
			`		isAnOption4IIS := stringutils.JoinByFormat(isAnOption4IIC, "tsv")`,
			`		isAnOption4IIV := isAnOption4IIS[0]`,
			`		isAnOption4IC = append(isAnOption4IC, isAnOption4IIV)`,
			`	isAnOption4IS := stringutils.JoinByFormat(isAnOption4IC, "csv")`,
			`	return isAnOption4IS`,
			`func (o *GetOptionalParams) bindParamIsAnOptionalHeader(formats strfmt.Registry) []string {`,
			`	isAnOptionalHeaderIR := o.IsAnOptionalHeader`,
			`	var isAnOptionalHeaderIC []string`,
			`	for _, isAnOptionalHeaderIIR := range isAnOptionalHeaderIR { // explode [][]strfmt.UUID`,
			`		var isAnOptionalHeaderIIC []string`,
			`		for _, isAnOptionalHeaderIIIR := range isAnOptionalHeaderIIR { // explode []strfmt.UUID`,
			`			isAnOptionalHeaderIIIV := isAnOptionalHeaderIIIR.String() // strfmt.UUID as string`,
			`			isAnOptionalHeaderIIC = append(isAnOptionalHeaderIIC, isAnOptionalHeaderIIIV)`,
			`		isAnOptionalHeaderIIS := stringutils.JoinByFormat(isAnOptionalHeaderIIC, "")`,
			`		isAnOptionalHeaderIIV := isAnOptionalHeaderIIS[0]`,
			`		isAnOptionalHeaderIC = append(isAnOptionalHeaderIC, isAnOptionalHeaderIIV)`,
			`	isAnOptionalHeaderIS := stringutils.JoinByFormat(isAnOptionalHeaderIC, "pipes")`,
			`	return isAnOptionalHeaderIS`,
			`func (o *GetOptionalParams) bindParamNotAnOption1(formats strfmt.Registry) []string {`,
			`	notAnOption1IR := o.NotAnOption1`,
			`	var notAnOption1IC []string`,
			`	for _, notAnOption1IIR := range notAnOption1IR { // explode [][]strfmt.DateTime`,
			`		var notAnOption1IIC []string`,
			`		for _, notAnOption1IIIR := range notAnOption1IIR { // explode []strfmt.DateTime`,
			`			notAnOption1IIIV := notAnOption1IIIR.String() // strfmt.DateTime as string`,
			`			notAnOption1IIC = append(notAnOption1IIC, notAnOption1IIIV)`,
			`		notAnOption1IIS := stringutils.JoinByFormat(notAnOption1IIC, "pipes")`,
			`		notAnOption1IIV := notAnOption1IIS[0]`,
			`		notAnOption1IC = append(notAnOption1IC, notAnOption1IIV)`,
			`	notAnOption1IS := stringutils.JoinByFormat(notAnOption1IC, "csv")`,
			`	return notAnOption1IS`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_909_5(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "909", "fixture-909-5.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/get_optional_responses.go": { // generated file
			`func NewGetOptionalOK() *GetOptionalOK {`,
			`	var (`,
			`		xIsAnOptionalHeader0Default = strfmt.DateTime{}`,
			`		xIsAnOptionalHeader0PrimitiveDefault = float32(345.55)`,
			`		xIsAnOptionalHeader0StringerDefault = strfmt.UUID("524fc6d5-66c6-46f6-90bc-34e0d0139e43")`,
			`		xIsAnOptionalHeader1Default = make([]strfmt.DateTime, 0, 50)`,
			`		xIsAnOptionalHeader2Default = make([][]int32, 0, 50)`,
			`		xIsAnOptionalHeader2NoFormatDefault = make([][]int64, 0, 50)`,
			`		xIsAnOptionalHeader3Default = make([][][]strfmt.UUID, 0, 50)`,
			`	)`,
			`	if err := xIsAnOptionalHeader0Default.UnmarshalText([]byte("2018-01-28T23:54:00.000Z")); err != nil {`,
			`		msg := fmt.Sprintf("invalid default value for xIsAnOptionalHeader0: %v", err)`,
			"	if err := json.Unmarshal([]byte(`[\"2018-01-28T23:54:00.000Z\",\"2018-02-28T23:54:00.000Z\",\"2018-03-28T23:54:00.000Z\",\"2018-04-28T23:54:00.000Z\"]`), &xIsAnOptionalHeader1Default); err != nil {",
			`		msg := fmt.Sprintf("invalid default value for xIsAnOptionalHeader1: %v", err)`,
			"	if err := json.Unmarshal([]byte(`[[21,22,23],[31,32,33]]`), &xIsAnOptionalHeader2Default); err != nil {",
			`		msg := fmt.Sprintf("invalid default value for xIsAnOptionalHeader2: %v", err)`,
			"	if err := json.Unmarshal([]byte(`[[21,22,23],[31,32,33]]`), &xIsAnOptionalHeader2NoFormatDefault); err != nil {",
			`		msg := fmt.Sprintf("invalid default value for xIsAnOptionalHeader2NoFormat: %v", err)`,
			"	if err := json.Unmarshal([]byte(`[[[\"524fc6d5-66c6-46f6-90bc-34e0d0139e43\",\"c8199a5f-f7ce-4fb1-b8af-082256125e89\"],[\"c8199a5f-f7ce-4fb1-b8af-082256125e89\",\"524fc6d5-66c6-46f6-90bc-34e0d0139e43\"]],[[\"c8199a5f-f7ce-4fb1-b8af-082256125e89\",\"524fc6d5-66c6-46f6-90bc-34e0d0139e43\"],[\"524fc6d5-66c6-46f6-90bc-34e0d0139e43\",\"c8199a5f-f7ce-4fb1-b8af-082256125e89\"]]]`), &xIsAnOptionalHeader3Default); err != nil {",
			`		msg := fmt.Sprintf("invalid default value for xIsAnOptionalHeader3: %v", err)`,
			`	return &GetOptionalOK{`,
			`		XIsAnOptionalHeader0:          xIsAnOptionalHeader0Default,`,
			`		XIsAnOptionalHeader0Primitive: xIsAnOptionalHeader0PrimitiveDefault,`,
			`		XIsAnOptionalHeader0Stringer:  xIsAnOptionalHeader0StringerDefault,`,
			`		XIsAnOptionalHeader1:          xIsAnOptionalHeader1Default,`,
			`		XIsAnOptionalHeader2:          xIsAnOptionalHeader2Default,`,
			`		XIsAnOptionalHeader2NoFormat:  xIsAnOptionalHeader2NoFormatDefault,`,
			`		XIsAnOptionalHeader3:          xIsAnOptionalHeader3Default,`,
			`func (o *GetOptionalOK) readResponse(response runtime.ClientResponse, consumer runtime.Consumer, formats strfmt.Registry) error {`,
			`	hdrXIsAnOptionalHeader0 := response.GetHeader("x-isAnOptionalHeader0")`,
			`	if hdrXIsAnOptionalHeader0 != "" {`,
			`		valxIsAnOptionalHeader0, err := formats.Parse("date-time", hdrXIsAnOptionalHeader0)`,
			`		if err != nil {`,
			`			return errors.InvalidType("x-isAnOptionalHeader0", "header", "strfmt.DateTime", hdrXIsAnOptionalHeader0)`,
			`		o.XIsAnOptionalHeader0 = *(valxIsAnOptionalHeader0.(*strfmt.DateTime))`,
			`	hdrXIsAnOptionalHeader0DirtSimple := response.GetHeader("x-isAnOptionalHeader0DirtSimple")`,
			`	if hdrXIsAnOptionalHeader0DirtSimple != "" {`,
			`		o.XIsAnOptionalHeader0DirtSimple = hdrXIsAnOptionalHeader0DirtSimple`,
			`	hdrXIsAnOptionalHeader0DirtSimpleArray := response.GetHeader("x-isAnOptionalHeader0DirtSimpleArray")`,
			`	if hdrXIsAnOptionalHeader0DirtSimpleArray != "" {`,
			`		valXIsAnOptionalHeader0DirtSimpleArray, err := o.bindHeaderXIsAnOptionalHeader0DirtSimpleArray(hdrXIsAnOptionalHeader0DirtSimpleArray, formats)`,
			`		o.XIsAnOptionalHeader0DirtSimpleArray = valXIsAnOptionalHeader0DirtSimpleArray`,
			`	hdrXIsAnOptionalHeader0DirtSimpleInteger := response.GetHeader("x-isAnOptionalHeader0DirtSimpleInteger")`,
			`	if hdrXIsAnOptionalHeader0DirtSimpleInteger != "" {`,
			`		valxIsAnOptionalHeader0DirtSimpleInteger, err := conv.ConvertInt64(hdrXIsAnOptionalHeader0DirtSimpleInteger)`,
			`			return errors.InvalidType("x-isAnOptionalHeader0DirtSimpleInteger", "header", "int64", hdrXIsAnOptionalHeader0DirtSimpleInteger)`,
			`		o.XIsAnOptionalHeader0DirtSimpleInteger = valxIsAnOptionalHeader0DirtSimpleInteger`,
			`	hdrXIsAnOptionalHeader0Primitive := response.GetHeader("x-isAnOptionalHeader0Primitive")`,
			`	if hdrXIsAnOptionalHeader0Primitive != "" {`,
			`		valxIsAnOptionalHeader0Primitive, err := conv.ConvertFloat32(hdrXIsAnOptionalHeader0Primitive)`,
			`			return errors.InvalidType("x-isAnOptionalHeader0Primitive", "header", "float32", hdrXIsAnOptionalHeader0Primitive)`,
			`		o.XIsAnOptionalHeader0Primitive = valxIsAnOptionalHeader0Primitive`,
			`	hdrXIsAnOptionalHeader0Stringer := response.GetHeader("x-isAnOptionalHeader0Stringer")`,
			`	if hdrXIsAnOptionalHeader0Stringer != "" {`,
			`		valxIsAnOptionalHeader0Stringer, err := formats.Parse("uuid", hdrXIsAnOptionalHeader0Stringer)`,
			`			return errors.InvalidType("x-isAnOptionalHeader0Stringer", "header", "strfmt.UUID", hdrXIsAnOptionalHeader0Stringer)`,
			`		o.XIsAnOptionalHeader0Stringer = *(valxIsAnOptionalHeader0Stringer.(*strfmt.UUID))`,
			`	hdrXIsAnOptionalHeader1 := response.GetHeader("x-isAnOptionalHeader1")`,
			`	if hdrXIsAnOptionalHeader1 != "" {`,
			`		valXIsAnOptionalHeader1, err := o.bindHeaderXIsAnOptionalHeader1(hdrXIsAnOptionalHeader1, formats)`,
			`		o.XIsAnOptionalHeader1 = valXIsAnOptionalHeader1`,
			`	hdrXIsAnOptionalHeader2 := response.GetHeader("x-isAnOptionalHeader2")`,
			`	if hdrXIsAnOptionalHeader2 != "" {`,
			`		valXIsAnOptionalHeader2, err := o.bindHeaderXIsAnOptionalHeader2(hdrXIsAnOptionalHeader2, formats)`,
			`		o.XIsAnOptionalHeader2 = valXIsAnOptionalHeader2`,
			`	hdrXIsAnOptionalHeader2NoFormat := response.GetHeader("x-isAnOptionalHeader2NoFormat")`,
			`	if hdrXIsAnOptionalHeader2NoFormat != "" {`,
			`		valXIsAnOptionalHeader2NoFormat, err := o.bindHeaderXIsAnOptionalHeader2NoFormat(hdrXIsAnOptionalHeader2NoFormat, formats)`,
			`		o.XIsAnOptionalHeader2NoFormat = valXIsAnOptionalHeader2NoFormat`,
			`	hdrXIsAnOptionalHeader3 := response.GetHeader("x-isAnOptionalHeader3")`,
			`	if hdrXIsAnOptionalHeader3 != "" {`,
			`		valXIsAnOptionalHeader3, err := o.bindHeaderXIsAnOptionalHeader3(hdrXIsAnOptionalHeader3, formats)`,
			`		o.XIsAnOptionalHeader3 = valXIsAnOptionalHeader3`,
			`	if err := consumer.Consume(response.Body(), &o.Payload); err != nil && !stderrors.Is(err, io.EOF) {`,
			`func (o *GetOptionalOK) bindHeaderXIsAnOptionalHeader0DirtSimpleArray(hdr string, formats strfmt.Registry) ([]int64, error) {`,
			`	xIsAnOptionalHeader0DirtSimpleArrayIV := hdr`,
			`	var (`,
			`		xIsAnOptionalHeader0DirtSimpleArrayIC []int64`,
			`	xIsAnOptionalHeader0DirtSimpleArrayIR := stringutils.SplitByFormat(xIsAnOptionalHeader0DirtSimpleArrayIV, "")`,
			`	for i, xIsAnOptionalHeader0DirtSimpleArrayIIV := range xIsAnOptionalHeader0DirtSimpleArrayIR {`,
			`		val, err := conv.ConvertInt64(xIsAnOptionalHeader0DirtSimpleArrayIIV)`,
			`			return nil, errors.InvalidType(fmt.Sprintf("%s.%v", "header", i), "headeritems.", "int64", xIsAnOptionalHeader0DirtSimpleArrayIIV)`,
			`		xIsAnOptionalHeader0DirtSimpleArrayIIC := val`,
			`		xIsAnOptionalHeader0DirtSimpleArrayIC = append(xIsAnOptionalHeader0DirtSimpleArrayIC, xIsAnOptionalHeader0DirtSimpleArrayIIC) // roll-up int64 into []int64`,
			`	return xIsAnOptionalHeader0DirtSimpleArrayIC, nil`,
			`func (o *GetOptionalOK) bindHeaderXIsAnOptionalHeader1(hdr string, formats strfmt.Registry) ([]strfmt.DateTime, error) {`,
			`	xIsAnOptionalHeader1IV := hdr`,
			`		xIsAnOptionalHeader1IC []strfmt.DateTime`,
			`	xIsAnOptionalHeader1IR := stringutils.SplitByFormat(xIsAnOptionalHeader1IV, "tsv")`,
			`	for i, xIsAnOptionalHeader1IIV := range xIsAnOptionalHeader1IR {`,
			`		val, err := formats.Parse("date-time", xIsAnOptionalHeader1IIV)`,
			`			return nil, errors.InvalidType(fmt.Sprintf("%s.%v", "header", i), "headeritems.", "strfmt.DateTime", xIsAnOptionalHeader1IIV)`,
			`		xIsAnOptionalHeader1IIC := val.(strfmt.DateTime)`,
			`		xIsAnOptionalHeader1IC = append(xIsAnOptionalHeader1IC, xIsAnOptionalHeader1IIC) // roll-up strfmt.DateTime into []strfmt.DateTime`,
			`	return xIsAnOptionalHeader1IC, nil`,
			`func (o *GetOptionalOK) bindHeaderXIsAnOptionalHeader2(hdr string, formats strfmt.Registry) ([][]int32, error) {`,
			`	xIsAnOptionalHeader2IV := hdr`,
			`		xIsAnOptionalHeader2IC [][]int32`,
			`	xIsAnOptionalHeader2IR := stringutils.SplitByFormat(xIsAnOptionalHeader2IV, "")`,
			`	for _, xIsAnOptionalHeader2IIV := range xIsAnOptionalHeader2IR {`,
			`			xIsAnOptionalHeader2IIC []int32`,
			`		xIsAnOptionalHeader2IIR := stringutils.SplitByFormat(xIsAnOptionalHeader2IIV, "pipes")`,
			`		for ii, xIsAnOptionalHeader2IIIV := range xIsAnOptionalHeader2IIR {`,
			`			val, err := conv.ConvertInt32(xIsAnOptionalHeader2IIIV)`,
			`				return nil, errors.InvalidType(fmt.Sprintf("%s.%v", "header", ii), "headeritems.items.", "int32", xIsAnOptionalHeader2IIIV)`,
			`			xIsAnOptionalHeader2IIIC := val`,
			`			xIsAnOptionalHeader2IIC = append(xIsAnOptionalHeader2IIC, xIsAnOptionalHeader2IIIC) // roll-up int32 into []int32`,
			`		xIsAnOptionalHeader2IC = append(xIsAnOptionalHeader2IC, xIsAnOptionalHeader2IIC) // roll-up []int32 into [][]int32`,
			`	return xIsAnOptionalHeader2IC, nil`,
			`func (o *GetOptionalOK) bindHeaderXIsAnOptionalHeader2NoFormat(hdr string, formats strfmt.Registry) ([][]int64, error) {`,
			`	xIsAnOptionalHeader2NoFormatIV := hdr`,
			`		xIsAnOptionalHeader2NoFormatIC [][]int64`,
			`	xIsAnOptionalHeader2NoFormatIR := stringutils.SplitByFormat(xIsAnOptionalHeader2NoFormatIV, "pipes")`,
			`	for _, xIsAnOptionalHeader2NoFormatIIV := range xIsAnOptionalHeader2NoFormatIR {`,
			`			xIsAnOptionalHeader2NoFormatIIC []int64`,
			`		xIsAnOptionalHeader2NoFormatIIR := stringutils.SplitByFormat(xIsAnOptionalHeader2NoFormatIIV, "tsv")`,
			`		for ii, xIsAnOptionalHeader2NoFormatIIIV := range xIsAnOptionalHeader2NoFormatIIR {`,
			`			val, err := conv.ConvertInt64(xIsAnOptionalHeader2NoFormatIIIV)`,
			`				return nil, errors.InvalidType(fmt.Sprintf("%s.%v", "header", ii), "headeritems.items.", "int64", xIsAnOptionalHeader2NoFormatIIIV)`,
			`			xIsAnOptionalHeader2NoFormatIIIC := val`,
			`			xIsAnOptionalHeader2NoFormatIIC = append(xIsAnOptionalHeader2NoFormatIIC, xIsAnOptionalHeader2NoFormatIIIC) // roll-up int64 into []int64`,
			`		xIsAnOptionalHeader2NoFormatIC = append(xIsAnOptionalHeader2NoFormatIC, xIsAnOptionalHeader2NoFormatIIC) // roll-up []int64 into [][]int64`,
			`	return xIsAnOptionalHeader2NoFormatIC, nil`,
			`func (o *GetOptionalOK) bindHeaderXIsAnOptionalHeader3(hdr string, formats strfmt.Registry) ([][][]strfmt.UUID, error) {`,
			`	xIsAnOptionalHeader3IV := hdr`,
			`		xIsAnOptionalHeader3IC [][][]strfmt.UUID`,
			`	xIsAnOptionalHeader3IR := stringutils.SplitByFormat(xIsAnOptionalHeader3IV, "")`,
			`	for _, xIsAnOptionalHeader3IIV := range xIsAnOptionalHeader3IR {`,
			`			xIsAnOptionalHeader3IIC [][]strfmt.UUID`,
			`		xIsAnOptionalHeader3IIR := stringutils.SplitByFormat(xIsAnOptionalHeader3IIV, "pipes")`,
			`		for _, xIsAnOptionalHeader3IIIV := range xIsAnOptionalHeader3IIR {`,
			`				xIsAnOptionalHeader3IIIC []strfmt.UUID`,
			`			xIsAnOptionalHeader3IIIR := stringutils.SplitByFormat(xIsAnOptionalHeader3IIIV, "")`,
			`			for iii, xIsAnOptionalHeader3IIIIV := range xIsAnOptionalHeader3IIIR {`,
			`				val, err := formats.Parse("uuid", xIsAnOptionalHeader3IIIIV)`,
			`					return nil, errors.InvalidType(fmt.Sprintf("%s.%v", "header", iii), "headeritems.items.", "strfmt.UUID", xIsAnOptionalHeader3IIIIV)`,
			`				xIsAnOptionalHeader3IIIIC := val.(strfmt.UUID)`,
			`				xIsAnOptionalHeader3IIIC = append(xIsAnOptionalHeader3IIIC, xIsAnOptionalHeader3IIIIC) // roll-up strfmt.UUID into []strfmt.UUID`,
			`			xIsAnOptionalHeader3IIC = append(xIsAnOptionalHeader3IIC, xIsAnOptionalHeader3IIIC) // roll-up []strfmt.UUID into [][]strfmt.UUID`,
			`		xIsAnOptionalHeader3IC = append(xIsAnOptionalHeader3IC, xIsAnOptionalHeader3IIC) // roll-up [][]strfmt.UUID into [][][]strfmt.UUID`,
			`	return xIsAnOptionalHeader3IC, nil`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_909_6(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "909", "fixture-909-6.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/operations/get_optional_responses.go": { // generated file
			`func NewGetOptionalOK() *GetOptionalOK {`,
			`	var (`,
			`		xaBoolDefault = bool(true)`,
			`		xaBsonObjectIDDefault = strfmt.ObjectId{}`,
			`		xaByteDefault = strfmt.Base64([]byte(nil))`,
			`		xaCreditCardDefault = strfmt.CreditCard("4111-1111-1111-1111")`,
			`		xaDateDefault = strfmt.Date{}`,
			`		xaDateTimeDefault = strfmt.DateTime{}`,
			`		xaDoubleDefault = float64(99.99)`,
			`		xaDurationDefault = strfmt.Duration(0)`,
			`		xaFloatDefault = float32(99.99)`,
			`		xaHexColorDefault = strfmt.HexColor("#FFFFFF")`,
			`		xaHostnameDefault = strfmt.Hostname("www.example.com")`,
			`		xaInt32Default = int32(-99)`,
			`		xaInt64Default = int64(-99)`,
			`		xaMacDefault = strfmt.MAC("01:02:03:04:05:06")`,
			`		xaPasswordDefault = strfmt.Password("secret")`,
			`		xargbColorDefault = strfmt.RGBColor("rgb(255,255,255)")`,
			`		xaSsnDefault = strfmt.SSN("111-11-1111")`,
			`		xauuidDefault = strfmt.UUID("a8098c1a-f86e-11da-bd1a-00112444be1e")`,
			`		xauuid3Default = strfmt.UUID3("bcd02e22-68f0-3046-a512-327cca9def8f")`,
			`		xauuid4Default = strfmt.UUID4("025b0d74-00a2-4048-bf57-227c5111bb34")`,
			`		xauuid5Default = strfmt.UUID5("886313e1-3b8a-5372-9b90-0c9aee199e5d")`,
			`		xaUint32Default = uint32(99)`,
			`		xaUint64Default = uint64(99)`,
			`		xauriDefault = strfmt.URI("http://foo.bar/?baz=qux#quux")`,
			`		xAnEmailDefault = strfmt.Email("fredbi@github.com")`,
			`		xAnISBNDefault = strfmt.ISBN("0321751043")`,
			`		xAnISBN10Default = strfmt.ISBN10("0321751043")`,
			`		xAnISBN13Default = strfmt.ISBN13("978 3401013190")`,
			`		xAnIPv4Default = strfmt.IPv4("192.168.224.1")`,
			`		xAnIPv6Default = strfmt.IPv6("::1")`,
			`	if err := xaBsonObjectIDDefault.UnmarshalText([]byte("507f1f77bcf86cd799439011")); err != nil {`,
			`		msg := fmt.Sprintf("invalid default value for xaBsonObjectID: %v", err)`,
			`	if err := xaByteDefault.UnmarshalText([]byte("ZWxpemFiZXRocG9zZXk=")); err != nil {`,
			`		msg := fmt.Sprintf("invalid default value for xaByte: %v", err)`,
			`	if err := xaDateDefault.UnmarshalText([]byte("1970-01-01")); err != nil {`,
			`		msg := fmt.Sprintf("invalid default value for xaDate: %v", err)`,
			`	if err := xaDateTimeDefault.UnmarshalText([]byte("1970-01-01T11:01:05.283185Z")); err != nil {`,
			`		msg := fmt.Sprintf("invalid default value for xaDateTime: %v", err)`,
			`	if err := xaDurationDefault.UnmarshalText([]byte("1 ms")); err != nil {`,
			`		msg := fmt.Sprintf("invalid default value for xaDuration: %v", err)`,
			`	return &GetOptionalOK{`,
			`		XABool:         xaBoolDefault,`,
			`		XABsonObjectID: xaBsonObjectIDDefault,`,
			`		XAByte:         xaByteDefault,`,
			`		XACreditCard:   xaCreditCardDefault,`,
			`		XADate:         xaDateDefault,`,
			`		XADateTime:     xaDateTimeDefault,`,
			`		XADouble:       xaDoubleDefault,`,
			`		XADuration:     xaDurationDefault,`,
			`		XAFloat:        xaFloatDefault,`,
			`		XAHexColor:     xaHexColorDefault,`,
			`		XAHostname:     xaHostnameDefault,`,
			`		XAInt32:        xaInt32Default,`,
			`		XAInt64:        xaInt64Default,`,
			`		XAMac:          xaMacDefault,`,
			`		XAPassword:     xaPasswordDefault,`,
			`		XARGBColor:     xargbColorDefault,`,
			`		XASsn:          xaSsnDefault,`,
			`		XAUUID:         xauuidDefault,`,
			`		XAUUID3:        xauuid3Default,`,
			`		XAUUID4:        xauuid4Default,`,
			`		XAUUID5:        xauuid5Default,`,
			`		XAUint32:       xaUint32Default,`,
			`		XAUint64:       xaUint64Default,`,
			`		XAURI:          xauriDefault,`,
			`		XAnEmail:       xAnEmailDefault,`,
			`		XAnISBN:        xAnISBNDefault,`,
			`		XAnISBN10:      xAnISBN10Default,`,
			`		XAnISBN13:      xAnISBN13Default,`,
			`		XAnIPv4:        xAnIPv4Default,`,
			`		XAnIPv6:        xAnIPv6Default,`,
			`func (o *GetOptionalOK) readResponse(response runtime.ClientResponse, consumer runtime.Consumer, formats strfmt.Registry) error {`,
			`	hdrXABool := response.GetHeader("X-aBool")`,
			`	if hdrXABool != "" {`,
			`		valxABool, err := conv.ConvertBool(hdrXABool)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aBool", "header", "bool", hdrXABool)`,
			`		o.XABool = valxABool`,
			`	hdrXABsonObjectID := response.GetHeader("X-aBsonObjectId")`,
			`	if hdrXABsonObjectID != "" {`,
			`		valxABsonObjectID, err := formats.Parse("bsonobjectid", hdrXABsonObjectID)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aBsonObjectId", "header", "strfmt.ObjectId", hdrXABsonObjectID)`,
			`		o.XABsonObjectID = *(valxABsonObjectID.(*strfmt.ObjectId))`,
			`	hdrXAByte := response.GetHeader("X-aByte")`,
			`	if hdrXAByte != "" {`,
			`		valxAByte, err := formats.Parse("byte", hdrXAByte)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aByte", "header", "strfmt.Base64", hdrXAByte)`,
			`		o.XAByte = *(valxAByte.(*strfmt.Base64))`,
			`	hdrXACreditCard := response.GetHeader("X-aCreditCard")`,
			`	if hdrXACreditCard != "" {`,
			`		valxACreditCard, err := formats.Parse("creditcard", hdrXACreditCard)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aCreditCard", "header", "strfmt.CreditCard", hdrXACreditCard)`,
			`		o.XACreditCard = *(valxACreditCard.(*strfmt.CreditCard))`,
			`	hdrXADate := response.GetHeader("X-aDate")`,
			`	if hdrXADate != "" {`,
			`		valxADate, err := formats.Parse("date", hdrXADate)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aDate", "header", "strfmt.Date", hdrXADate)`,
			`		o.XADate = *(valxADate.(*strfmt.Date))`,
			`	hdrXADateTime := response.GetHeader("X-aDateTime")`,
			`	if hdrXADateTime != "" {`,
			`		valxADateTime, err := formats.Parse("date-time", hdrXADateTime)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aDateTime", "header", "strfmt.DateTime", hdrXADateTime)`,
			`		o.XADateTime = *(valxADateTime.(*strfmt.DateTime))`,
			`	hdrXADouble := response.GetHeader("X-aDouble")`,
			`	if hdrXADouble != "" {`,
			`		valxADouble, err := conv.ConvertFloat64(hdrXADouble)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aDouble", "header", "float64", hdrXADouble)`,
			`		o.XADouble = valxADouble`,
			`	hdrXADuration := response.GetHeader("X-aDuration")`,
			`	if hdrXADuration != "" {`,
			`		valxADuration, err := formats.Parse("duration", hdrXADuration)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aDuration", "header", "strfmt.Duration", hdrXADuration)`,
			`		o.XADuration = *(valxADuration.(*strfmt.Duration))`,
			`	hdrXAFloat := response.GetHeader("X-aFloat")`,
			`	if hdrXAFloat != "" {`,
			`		valxAFloat, err := conv.ConvertFloat32(hdrXAFloat)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aFloat", "header", "float32", hdrXAFloat)`,
			`		o.XAFloat = valxAFloat`,
			`	hdrXAHexColor := response.GetHeader("X-aHexColor")`,
			`	if hdrXAHexColor != "" {`,
			`		valxAHexColor, err := formats.Parse("hexcolor", hdrXAHexColor)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aHexColor", "header", "strfmt.HexColor", hdrXAHexColor)`,
			`		o.XAHexColor = *(valxAHexColor.(*strfmt.HexColor))`,
			`	hdrXAHostname := response.GetHeader("X-aHostname")`,
			`	if hdrXAHostname != "" {`,
			`		valxAHostname, err := formats.Parse("hostname", hdrXAHostname)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aHostname", "header", "strfmt.Hostname", hdrXAHostname)`,
			`		o.XAHostname = *(valxAHostname.(*strfmt.Hostname))`,
			`	hdrXAInt32 := response.GetHeader("X-aInt32")`,
			`	if hdrXAInt32 != "" {`,
			`		valxAInt32, err := conv.ConvertInt32(hdrXAInt32)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aInt32", "header", "int32", hdrXAInt32)`,
			`		o.XAInt32 = valxAInt32`,
			`	hdrXAInt64 := response.GetHeader("X-aInt64")`,
			`	if hdrXAInt64 != "" {`,
			`		valxAInt64, err := conv.ConvertInt64(hdrXAInt64)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aInt64", "header", "int64", hdrXAInt64)`,
			`		o.XAInt64 = valxAInt64`,
			`	hdrXAMac := response.GetHeader("X-aMac")`,
			`	if hdrXAMac != "" {`,
			`		valxAMac, err := formats.Parse("mac", hdrXAMac)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aMac", "header", "strfmt.MAC", hdrXAMac)`,
			`		o.XAMac = *(valxAMac.(*strfmt.MAC))`,
			`	hdrXAPassword := response.GetHeader("X-aPassword")`,
			`	if hdrXAPassword != "" {`,
			`		valxAPassword, err := formats.Parse("password", hdrXAPassword)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aPassword", "header", "strfmt.Password", hdrXAPassword)`,
			`		o.XAPassword = *(valxAPassword.(*strfmt.Password))`,
			`	hdrXARGBColor := response.GetHeader("X-aRGBColor")`,
			`	if hdrXARGBColor != "" {`,
			`		valxARGBColor, err := formats.Parse("rgbcolor", hdrXARGBColor)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aRGBColor", "header", "strfmt.RGBColor", hdrXARGBColor)`,
			`		o.XARGBColor = *(valxARGBColor.(*strfmt.RGBColor))`,
			`	hdrXASsn := response.GetHeader("X-aSsn")`,
			`	if hdrXASsn != "" {`,
			`		valxASsn, err := formats.Parse("ssn", hdrXASsn)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aSsn", "header", "strfmt.SSN", hdrXASsn)`,
			`		o.XASsn = *(valxASsn.(*strfmt.SSN))`,
			`	hdrXAUUID := response.GetHeader("X-aUUID")`,
			`	if hdrXAUUID != "" {`,
			`		valxAUUID, err := formats.Parse("uuid", hdrXAUUID)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUUID", "header", "strfmt.UUID", hdrXAUUID)`,
			`		o.XAUUID = *(valxAUUID.(*strfmt.UUID))`,
			`	hdrXAUUID3 := response.GetHeader("X-aUUID3")`,
			`	if hdrXAUUID3 != "" {`,
			`		valxAUUID3, err := formats.Parse("uuid3", hdrXAUUID3)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUUID3", "header", "strfmt.UUID3", hdrXAUUID3)`,
			`		o.XAUUID3 = *(valxAUUID3.(*strfmt.UUID3))`,
			`	hdrXAUUID4 := response.GetHeader("X-aUUID4")`,
			`	if hdrXAUUID4 != "" {`,
			`		valxAUUID4, err := formats.Parse("uuid4", hdrXAUUID4)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUUID4", "header", "strfmt.UUID4", hdrXAUUID4)`,
			`		o.XAUUID4 = *(valxAUUID4.(*strfmt.UUID4))`,
			`	hdrXAUUID5 := response.GetHeader("X-aUUID5")`,
			`	if hdrXAUUID5 != "" {`,
			`		valxAUUID5, err := formats.Parse("uuid5", hdrXAUUID5)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUUID5", "header", "strfmt.UUID5", hdrXAUUID5)`,
			`		o.XAUUID5 = *(valxAUUID5.(*strfmt.UUID5))`,
			`	hdrXAUint32 := response.GetHeader("X-aUint32")`,
			`	if hdrXAUint32 != "" {`,
			`		valxAUint32, err := conv.ConvertUint32(hdrXAUint32)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUint32", "header", "uint32", hdrXAUint32)`,
			`		o.XAUint32 = valxAUint32`,
			`	hdrXAUint64 := response.GetHeader("X-aUint64")`,
			`	if hdrXAUint64 != "" {`,
			`		valxAUint64, err := conv.ConvertUint64(hdrXAUint64)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUint64", "header", "uint64", hdrXAUint64)`,
			`		o.XAUint64 = valxAUint64`,
			`	hdrXAURI := response.GetHeader("X-aUri")`,
			`	if hdrXAURI != "" {`,
			`		valxAURI, err := formats.Parse("uri", hdrXAURI)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-aUri", "header", "strfmt.URI", hdrXAURI)`,
			`		o.XAURI = *(valxAURI.(*strfmt.URI))`,
			`	hdrXAnEmail := response.GetHeader("X-anEmail")`,
			`	if hdrXAnEmail != "" {`,
			`		valxAnEmail, err := formats.Parse("email", hdrXAnEmail)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-anEmail", "header", "strfmt.Email", hdrXAnEmail)`,
			`		o.XAnEmail = *(valxAnEmail.(*strfmt.Email))`,
			`	hdrXAnISBN := response.GetHeader("X-anISBN")`,
			`	if hdrXAnISBN != "" {`,
			`		valxAnISBN, err := formats.Parse("isbn", hdrXAnISBN)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-anISBN", "header", "strfmt.ISBN", hdrXAnISBN)`,
			`		o.XAnISBN = *(valxAnISBN.(*strfmt.ISBN))`,
			`	hdrXAnISBN10 := response.GetHeader("X-anISBN10")`,
			`	if hdrXAnISBN10 != "" {`,
			`		valxAnISBN10, err := formats.Parse("isbn10", hdrXAnISBN10)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-anISBN10", "header", "strfmt.ISBN10", hdrXAnISBN10)`,
			`		o.XAnISBN10 = *(valxAnISBN10.(*strfmt.ISBN10))`,
			`	hdrXAnISBN13 := response.GetHeader("X-anISBN13")`,
			`	if hdrXAnISBN13 != "" {`,
			`		valxAnISBN13, err := formats.Parse("isbn13", hdrXAnISBN13)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-anISBN13", "header", "strfmt.ISBN13", hdrXAnISBN13)`,
			`		o.XAnISBN13 = *(valxAnISBN13.(*strfmt.ISBN13))`,
			`	hdrXAnIPv4 := response.GetHeader("X-anIpv4")`,
			`	if hdrXAnIPv4 != "" {`,
			`		valxAnIPv4, err := formats.Parse("ipv4", hdrXAnIPv4)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-anIpv4", "header", "strfmt.IPv4", hdrXAnIPv4)`,
			`		o.XAnIPv4 = *(valxAnIPv4.(*strfmt.IPv4))`,
			`	hdrXAnIPv6 := response.GetHeader("X-anIpv6")`,
			`	if hdrXAnIPv6 != "" {`,
			`		valxAnIPv6, err := formats.Parse("ipv6", hdrXAnIPv6)`,
			`		if err != nil {`,
			`			return errors.InvalidType("X-anIpv6", "header", "strfmt.IPv6", hdrXAnIPv6)`,
			`		o.XAnIPv6 = *(valxAnIPv6.(*strfmt.IPv6))`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_2590(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "2590", "2590.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	fixtureConfig := map[string][]string{
		"client/abc/create_responses.go": { // generated file
			// expected code lines
			`payload, _ := json.Marshal(o.Payload)`,
			`return fmt.Sprintf("[POST /abc][%d] createAccepted %s", 202, payload)`,
			`return fmt.Sprintf("[POST /abc][%d] createInternalServerError %s", 500, payload)`,
		},
	}

	for fileToInspect, expectedCode := range fixtureConfig {
		code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
		require.NoError(t, err)

		for line, codeLine := range expectedCode {
			if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
				t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
			}
		}
	}
}

func TestGenClient_2773(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	opts.Spec = filepath.Join("..", "testdata", "bugs", "2773", "2773.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	t.Run("generated operation should keep content type in the specified order", func(t *testing.T) {
		fixtureConfig := map[string][]string{
			"client/uploads/uploads_client.go": { // generated file
				// expected code lines
				`ProducesMediaTypes: []string{"application/octet-stream", "application/json"},`,
				`ConsumesMediaTypes: []string{"multipart/form-data", "application/x-www-form-urlencoded"},`,
			},
		}

		for fileToInspect, expectedCode := range fixtureConfig {
			code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
			require.NoError(t, err)

			for line, codeLine := range expectedCode {
				if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
					t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
				}
			}
		}
	})

	t.Run("generated operation should have options to set media type", func(t *testing.T) {
		fixtureConfig := map[string][]string{
			"client/uploads/uploads_client.go": { // generated file
				// free mime consumes option
				`func WithContentType(mime string) ClientOption {`,
				`	return func(r *runtime.ClientOperation) {`,
				`	r.ConsumesMediaTypes = []string{mime}`,
				// shorthand options
				`func WithContentTypeApplicationJSON(r *runtime.ClientOperation) {`,
				`	r.ConsumesMediaTypes = []string{"application/json"}`,
				`func WithContentTypeApplicationXWwwFormUrlencoded(r *runtime.ClientOperation) {`,
				`	r.ConsumesMediaTypes = []string{"application/x-www-form-urlencoded"}`,
				`func WithContentTypeMultipartFormData(r *runtime.ClientOperation) {`,
				`	r.ConsumesMediaTypes = []string{"multipart/form-data"}`,
				// free mime produces option
				`func WithAccept(mime string) ClientOption {`,
				`	return func(r *runtime.ClientOperation) {`,
				`		r.ProducesMediaTypes = []string{mime}`,
				// shorthand options
				`func WithAcceptApplicationJSON(r *runtime.ClientOperation) {`,
				`	r.ProducesMediaTypes = []string{"application/json"}`,
				`func WithAcceptApplicationOctetStream(r *runtime.ClientOperation) {`,
				`	r.ProducesMediaTypes = []string{"application/octet-stream"}`,
			},
		}

		for fileToInspect, expectedCode := range fixtureConfig {
			code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
			require.NoError(t, err)

			for line, codeLine := range expectedCode {
				if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
					t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
				}
			}
		}
	})
}

func TestGenClient_3432(t *testing.T) {
	t.Parallel()
	defer discardOutput()()

	root := t.TempDir()
	opts := testClientGenOpts(t)
	// the context guard is emitted for every operation, so any client fixture exercises it
	opts.Spec = filepath.Join("..", "testdata", "bugs", "2945", "fixture-2945.yaml")
	opts.Target = prepareClientTarget(t, root)
	require.NoError(t, GenerateClient("client", []string{}, []string{}, opts))

	t.Run("the non-context operation method should not dereference nil params", func(t *testing.T) {
		fixtureConfig := map[string][]string{
			"client/operations/operations_client.go": { // generated file
				// expected code lines
				`if params != nil && params.inner.ctx != nil {`,
				`ctx = params.inner.ctx`,
				`ctx = context.Background()`,
			},
		}

		for fileToInspect, expectedCode := range fixtureConfig {
			code, err := os.ReadFile(filepath.Join(opts.Target, filepath.FromSlash(fileToInspect)))
			require.NoError(t, err)

			for line, codeLine := range expectedCode {
				if !assertInCode(t, strings.TrimSpace(codeLine), string(code)) {
					t.Logf("Code expected did not match in codegenfile %s for expected line %d: %q", fileToInspect, line, expectedCode[line])
				}
			}
		}
	})
}

func testClientGenOpts(t *testing.T) *GenOpts {
	t.Helper()

	g := NewGenOpts(ForClient())
	g.Target = "."
	ensureMachinery(t, g)

	return g
}

func prepareClientTarget(t *testing.T, root string) string {
	target := clientDir(root)
	require.NoError(t, os.MkdirAll(target, readableDir))
	t.Run("go mod init", gentest.GoModInit(target))

	return target
}

func clientDir(root string) string {
	return filepath.Join(root, randWithPattern("generated"))
}

func assertImports(t *testing.T, baseImport, code string) {
	assertRegexpInCode(t, baseImport, code)
	assertRegexpInCode(t, `"`+baseImport+`/abc_linux"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/abc_linux"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/abc_test"`, code)
	assertRegexpInCode(t, `apiops\s+"`+baseImport+`/api"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/custom"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/hash_donuts"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/one_hundred_and_twenty_three_abc"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/at_donuts"`, code)
	assertRegexpInCode(t, `"`+baseImport+`/plus_donuts`, code)
	assertRegexpInCode(t, `strfmtops "`+baseImport+`/strfmt`, code)
	assertRegexpInCode(t, `"`+baseImport+`/forced`, code)
	assertRegexpInCode(t, `"`+baseImport+`/twelve_nasty`, code)
	assertRegexpInCode(t, `"`+baseImport+`/override`, code)
	assertRegexpInCode(t, `"`+baseImport+`/gtl`, code)
	assertRegexpInCode(t, `"`+baseImport+`/operationsops`, code)
}

// serveTestRemotes is a http handler to serve the yaml and json petStore specs.
func serveTestRemotes(t *testing.T) http.Handler {
	t.Helper()

	jsonPetStore, err := os.ReadFile(fakeRemoteJSONSpec)
	require.NoError(t, err)
	yamlPetStore, err := os.ReadFile(fakeRemoteYAMLSpec)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.HandleFunc(routeRemoteJSONSpec, func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json; charset=utf-8")
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write(jsonPetStore)
	})

	mux.HandleFunc(routeRemoteYAMLSpec, func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json; charset=utf-8")
		rw.WriteHeader(http.StatusOK)
		_, _ = rw.Write(yamlPetStore)
	})

	mux.HandleFunc(routeRemoteHTMLSpec, func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		rw.WriteHeader(http.StatusOK)
		content := make([]byte, 0, len(yamlPetStore)+100)
		content = append(content, []byte("<!DOCTYPE html><HTML><p>")...)
		content = append(content, yamlPetStore...)
		content = append(content, []byte("</p>></HTML>")...)
		_, _ = rw.Write(content)
	})

	return mux
}
