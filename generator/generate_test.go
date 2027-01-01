// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

const testServerPkg = "nrcodegen-server"

func TestGenerateAndTest(t *testing.T) {
	// Full codegen test, with advanced assertions, which may be:
	// * simple assertions about generated folders or code
	// * inclusion of a test program to exercise the generated program
	// * inclusion of test dependencies to exercise the build
	//
	// All generated code is built as go modules in t.TempDir().
	t.Parallel()

	root := t.TempDir()
	t.Run("server build", testHarnessBuildServers(root, generateServerFixtures())) // debugging mode: add selected fixture keys to limit the scope
	t.Run("client build", testHarnessBuildClients(root, generateClientFixtures())) // debugging mode: add selected testdata keys to limit the scope
}

func generateServerFixtures() map[string]generateFixture {
	return map[string]generateFixture{
		"go_run_generate_3000":            fixtureServerGoRunGenerate3000(),
		"name_conflicts_1857":             fixtureServerNameConflicts1857(),
		"name_conflicts_options_1857":     fixtureServerNameConflictsOptions1857(),
		"deep_copy_2129":                  fixtureServerDeepCopy2129(),
		"alias_3690":                      fixtureServerValidateModels("3690"),
		"deep_copy_matrix":                fixtureServerDeepCopyMatrix(),
		"deep_copy_ref_3683":              fixtureServerValidateModels("3683", func(o *GenOpts) { o.WantsDeepCopy = true }),
		"vendor_extensions_839":           fixtureServerVendorExtensions839(),
		"unique_items":                    fixtureServerUniqueItems(),
		"local_names":                     fixtureLocalNames(defaultServerOpts),
		"x_go_type_allof_1879":            fixture1879("fixture-1879.yaml", defaultServerOpts),
		"x_go_type_allof_operations_1879": fixture1879("fixture-1879-operations.yaml", defaultServerOpts),
		"novalidation_body_2724":          fixture2724(defaultServerOpts),
		"external_default_imports_3649":   fixtureBuildAndTestModels("3649", defaultServerOpts),
		"external_interface_ref_3650":     fixtureBuildAndTestModels("3650", defaultServerOpts),
		"external_ref_alias":              fixtureBuildAndTestModels("external-ref-alias", withDeepCopy(defaultServerOpts)),
		"external_kinds":                  fixtureBuildAndTestModels("external-kinds", withDeepCopy(defaultServerOpts)),
		"object_any_1450":                 fixture1450(defaultServerOpts, false),
		"object_as_map_1450":              fixture1450(defaultServerOpts, true),
		"payload_value_1457":              fixtureOperationsProgram("1457", "fixture-1457.yaml", "server_payload_value_test.go"),
		"response_code_2316":              fixtureOperationsProgram("2316", "fixture-2316.yaml", "server_code_test.go"),
		"allof_single_ref_2956":           fixtureModelsProgram("2956", "fixture-2956.yaml", "models_test.go"),
		"allof_inlined_members_2862":      fixtureModelsProgram("2862", "fixture-2862.yaml", "models_test.go"),
		"allof_map_members_1880":          fixtureModelsProgram("1880", "fixture-1880.yaml", "models_test.go"),
		"allof_strict_2269":               fixture2269(),
		"polymorphic_tuple_element_3641":  fixture3641(),
		"polymorphic_additional_3640":     fixtureModelsProgram("3640", "fixture-3640.yaml", "models_test.go"),
		"renamed_polymorphic_3643":        fixtureModelsProgram("3643", "fixture-3643.yaml", "models_test.go"),
		"polymorphic_inline_allof_3679":   fixtureModelsProgram("3679", "fixture-3679.yaml", "models_test.go"),
		"base_type_hoisting_3642":         fixtureModelsProgram("3642", "fixture-3642.yaml", "models_test.go"),
		"base_name_payload_3639":          fixtureModelsProgram("3639", "fixture-3639.yaml", "models_test.go"),
		"deep_copy_intermediate":          fixtureDeepCopyIntermediate(),
		"allof_ref_member":                fixtureModelsProgram("allof-ref-member", "fixture-allof-ref-member.yaml", "models_test.go"),
		"allof_ref_member_strict":         fixtureAllOfRefMemberStrict(),
		"namesakes":                       fixtureNamesakes(nil),
		"namesakes_strict":                fixtureNamesakes(func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"namesakes_options": fixtureNamesakes(func(o *GenOpts) {
			o.WantsDeepCopy = true
			o.WantsGetters = true
			o.StructTags = []string{"xml"}
		}),
		"namesakes_build":                         fixtureNamesakesBuild(defaultServerOpts),
		"operation_names_3651":                    fixtureServerProgram("3651", "routes_test.go", nil),
		"parameter_names":                         fixtureServerProgram("parameter-names", "params_test.go", nil),
		"scheme_names_with_auth_3652":             fixtureServerProgram("3652", "schemes_test.go", func(g *GenOpts) { g.WithAuth = true }),
		"scheme_names_3652":                       fixtureServerBuild3652(nil),
		"scheme_names_context_3652":               fixtureServerBuild3652(func(g *GenOpts) { g.WithAuthContext = true }),
		"scheme_names_request_3652":               fixtureServerBuild3652(func(g *GenOpts) { g.WithAuthRequest = true }),
		"scheme_names_stratoscale_3652":           fixtureServerBuild3652(func(g *GenOpts) { g.Template, g.ExcludeSpec = "stratoscale", false }),
		"map_field_name":                          fixtureModelsProgram("map-field-name", "fixture-map-field-name.yaml", "models_test.go"),
		"map_field_name_strict":                   withModelOpts(fixtureModelsProgram("map-field-name", "fixture-map-field-name.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"map_field_name_deep_copy":                withModelOpts(fixtureModelsProgram("map-field-name", "fixture-map-field-name.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"objmap_true":                             withModelOpts(fixtureModelsProgram("objmap-true", "fixture-objmap-true.yaml", "models_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"objmap_true_default":                     fixtureModelsProgram("objmap-true", "fixture-objmap-true.yaml", "models_test.go"),
		"intermediate_map":                        fixtureModelsProgram("intermediate-map", "fixture-intermediate-map.yaml", "models_test.go"),
		"intermediate_map_strict":                 withModelOpts(fixtureModelsProgram("intermediate-map", "fixture-intermediate-map.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"intermediate_map_deep_copy":              withModelOpts(fixtureModelsProgram("intermediate-map", "fixture-intermediate-map.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"strict_polymorphic":                      withModelOpts(fixtureModelsProgram("strict-polymorphic", "fixture-strict-polymorphic.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"allof_map":                               fixtureModelsProgram("allof-map", "fixture-allof-map.yaml", "models_test.go"),
		"external_ref_alias_strict":               withModelOpts(fixtureModelsProgram("external-ref-alias", "fixture-external-ref-alias.yaml", "strict_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"external_kinds_validate":                 fixtureModelsProgram("external-kinds", "fixture-external-kinds-validate.yaml", "validate_test.go"),
		"allof_map_strict":                        withModelOpts(fixtureModelsProgram("allof-map", "fixture-allof-map.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"allof_map_deep_copy":                     withModelOpts(fixtureModelsProgram("allof-map", "fixture-allof-map.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"polymorphic_additional_3640_deep_copy":   withModelOpts(fixtureModelsProgram("3640", "fixture-3640.yaml", "deep_copy_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"polymorphic_inline_allof_3674_deep_copy": fixtureServerValidateModels("3674", func(o *GenOpts) { o.WantsDeepCopy = true }),
		"undeclared_discriminator":                fixtureModelsProgram("undeclared-discriminator", "fixture-undeclared-discriminator.yaml", "models_test.go"),
		"undeclared_discriminator_objmap":         withModelOpts(fixtureModelsProgram("undeclared-discriminator", "fixture-undeclared-discriminator.yaml", "models_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"hierarchy_maps":                          fixtureModelsProgram("hierarchy-maps", "fixture-hierarchy-maps.yaml", "models_test.go"),
		"hierarchy_maps_strict":                   withModelOpts(fixtureModelsProgram("hierarchy-maps", "fixture-hierarchy-maps.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"hierarchy_maps_objmap":                   withModelOpts(fixtureModelsProgram("hierarchy-maps", "fixture-hierarchy-maps.yaml", "models_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"hierarchy_maps_deep_copy":                withModelOpts(fixtureModelsProgram("hierarchy-maps", "fixture-hierarchy-maps.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"implicit_intermediate":                   fixtureModelsProgram("implicit-intermediate", "fixture-implicit-intermediate.yaml", "models_test.go"),
		"implicit_intermediate_strict":            withModelOpts(fixtureModelsProgram("implicit-intermediate", "fixture-implicit-intermediate.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"implicit_intermediate_objmap":            withModelOpts(fixtureModelsProgram("implicit-intermediate", "fixture-implicit-intermediate.yaml", "models_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"implicit_intermediate_deep_copy":         withModelOpts(fixtureModelsProgram("implicit-intermediate", "fixture-implicit-intermediate.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"switched_discriminator_3656":             fixtureModelsProgram("3656", "fixture-3656.yaml", "models_test.go"),
		"switched_discriminator_3656_strict":      withModelOpts(fixtureModelsProgram("3656", "fixture-3656.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"switched_discriminator_3656_objmap":      withModelOpts(fixtureModelsProgram("3656", "fixture-3656.yaml", "models_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"switched_discriminator_3656_deep_copy":   withModelOpts(fixtureModelsProgram("3656", "fixture-3656.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"switched_maps_3656":                      fixtureModelsProgram("3656", "fixture-3656-maps.yaml", "maps_test.go"),
		"switched_maps_3656_strict":               withModelOpts(fixtureModelsProgram("3656", "fixture-3656-maps.yaml", "maps_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"switched_maps_3656_objmap":               withModelOpts(fixtureModelsProgram("3656", "fixture-3656-maps.yaml", "maps_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"switched_maps_3656_deep_copy":            withModelOpts(fixtureModelsProgram("3656", "fixture-3656-maps.yaml", "maps_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"intermediate_go_name":                    fixtureModelsProgram("intermediate-go-name", "fixture-intermediate-go-name.yaml", "models_test.go"),
		"two_base_types":                          fixtureModelsProgram("two-base-types", "fixture-two-base-types.yaml", "models_test.go"),
		"base_member_map":                         fixtureModelsProgram("base-member-map", "fixture-base-member-map.yaml", "models_test.go"),
		"base_member_map_strict":                  withModelOpts(fixtureModelsProgram("base-member-map", "fixture-base-member-map.yaml", "models_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"base_member_map_objmap":                  withModelOpts(fixtureModelsProgram("base-member-map", "fixture-base-member-map.yaml", "models_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"base_member_map_strict_keys":             withModelOpts(fixtureModelsProgram("base-member-map", "fixture-base-member-map.yaml", "strict_test.go"), func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"base_member_map_objmap_keys":             withModelOpts(fixtureModelsProgram("base-member-map", "fixture-base-member-map.yaml", "objmap_test.go"), func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"base_member_map_deep_copy":               withModelOpts(fixtureModelsProgram("base-member-map", "fixture-base-member-map.yaml", "models_test.go"), func(o *GenOpts) { o.WantsDeepCopy = true }),
		"hierarchy_matrix":                        fixtureServerHierarchyMatrix(nil),
		"hierarchy_matrix_strict":                 fixtureServerHierarchyMatrix(func(o *GenOpts) { o.StrictAdditionalProperties = true }),
		"hierarchy_matrix_objmap":                 fixtureServerHierarchyMatrix(func(o *GenOpts) { o.WantsObjectAsMap = true }),
		"hierarchy_matrix_deep_copy":              fixtureServerHierarchyMatrix(func(o *GenOpts) { o.WantsDeepCopy = true }),
		"nullable_headers_2249":                   fixture2249(defaultServerOpts, "server_nullable_headers_test.go", defaultServerTarget),
		"go_run_generate_default_3000":            fixtureServerGoRunGenerateDefault3000(),
		"yamlpc_import_1603":                      fixtureServerYamlpcImport1603(),
		"issue 1943":                              fixtureServer1943(),
		"issue 3139":                              fixtureServerPolymorphicResponse3139(),
		"issue 2382":                              fixtureServerNullArrayItems2382(),
		"issue 3278":                              fixtureServerContextValidationArrayItem3278(),
		"runtime_panics":                          fixtureServerRuntimePanics(),
		"external_novalidation_format":            fixtureServerExternalNoValidationFormat(),
		"integer_bounds_2755":                     fixtureServerIntegerBounds2755(),
		"required_map_values_2635":                fixtureServerRequiredMapValues2635(),
		"empty_param_values_2670":                 fixtureServerEmptyParamValues2670(),
		"multi_file_spec_2469":                    fixtureServerMultiFileSpec2469(),
		"custom_served_spec":                      fixtureServerCustomServedSpec(),
		"exclude_spec_multi_file_2469":            fixtureServerExcludeSpecMultiFile2469(),
		"x_go_type_builtin_1863":                  fixtureServerXGoTypeBuiltin1863(),
		"binary_format_1863":                      fixtureServerBinaryFormat1863(),
		"nested_array_enum":                       fixtureServerNestedArrayEnum(),
		"nested_array_enum_params":                fixtureServerNestedArrayEnumParams(),
		"polymorphic_inline_allof_3674":           fixtureServerValidateModels("3674"),
		"required_any_3675":                       fixtureServerValidateModels("3675"),
		"recursive_inline_allof_3657":             fixtureServerValidateModels("3657"),
		"required_inline_allof_3676":              fixtureServerValidateModels("3676"),
		"inline_object_path_3677":                 fixtureServerValidateModels("3677"),
		"yaml_inline_3653": fixtureServerValidateModels("3653", func(o *GenOpts) {
			o.StructTags = []string{"yaml"}
			o.ValidateSpec = false // a property declared twice is not valid
		}),
		"inline_tuple_path_3680": fixtureServerValidateModels("3680", func(o *GenOpts) {
			o.ValidateSpec = false // additionalItems is not valid in Swagger 2.0
		}),
		"inline_tuple_order_3682": fixtureServerValidateModels("3682", func(o *GenOpts) {
			o.ValidateSpec = false // additionalItems is not valid in Swagger 2.0
			o.WantsDeepCopy = true
		}),
		"map_inline_tuple_3691": fixtureServerValidateModels("3691", func(o *GenOpts) {
			o.ValidateSpec = false // additionalItems is not valid in Swagger 2.0
			o.WantsDeepCopy = true
		}),
		"array_enum_params_3671":  fixtureServerArrayEnumParams3671(),
		"nested_inline_enum_3648": fixtureServerNestedInlineEnum3648(defaultServerOpts),
		"nested_inline_enum_3648_expand": fixtureServerNestedInlineEnum3648(func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.FlattenOpts = &analysis.FlattenOpts{Expand: true}

			return g
		}),
		"trailing_slash_1858":              fixtureServerTrailingSlash1858(),
		"handler_for":                      fixtureServerHandlerFor(),
		"auth_context_2070":                fixtureServerAuthContext2070("models.Principal", false),
		"auth_context_option_2070":         fixtureServerAuthContext2070("models.Principal", true),
		"auth_context_any_2070":            fixtureServerAuthContext2070("", false),
		"auth_context_autoconfigure_2070":  fixtureServerAuthAutoConfigure2070("impl_auth.go", nil),
		"auth_context_implementation_2070": fixtureServerAuthAutoConfigure2070("impl_auth_context.go", func(g *GenOpts) { g.WithAuthContext = true }),
		"auth_request_2070":                fixtureServerAuthRequest2070("models.Principal"),
		"auth_request_any_2070":            fixtureServerAuthRequest2070(""),
		"auth_request_implementation_2070": fixtureServerAuthAutoConfigure2070("impl_auth_request.go", func(g *GenOpts) { g.WithAuthRequest = true }),
		"with_auth_2070":                   fixtureServerWithAuth2070("models.Principal", false),
		"with_auth_any_2070":               fixtureServerWithAuth2070("", false),
		"with_auth_request_2070":           fixtureServerWithAuth2070("models.Principal", true),
		"with_auth_request_any_2070":       fixtureServerWithAuth2070("", true),
		"with_auth_implementation_2070":    fixtureServerAuthAutoConfigure2070("impl_with_auth.go", func(g *GenOpts) { g.WithAuth = true }),
		"with_auth_request_impl_2070": fixtureServerAuthAutoConfigure2070("impl_with_auth_request.go", func(g *GenOpts) {
			g.WithAuth = true
			g.WithAuthRequest = true
		}),
		"autoconfigure_codec":              fixtureServerAutoConfigureCodec(),
		"with_auth_no_scheme":              fixtureServerWithAuthNoScheme(),
		"x_go_cookie_3111":                 fixtureServerGoCookie3111(),
		"flags_pflag":                      fixtureServerFlags("pflag"),
		"flags_flag":                       fixtureServerFlags("flag"),
		"tls_key_go_flags_1379":            fixtureServerTLSKey1379("go-flags"),
		"tls_key_pflag_1379":               fixtureServerTLSKey1379("pflag"),
		"tls_key_flag_1379":                fixtureServerTLSKey1379("flag"),
		"client_cert_2877":                 fixtureServerClientCert2877("by_hand_test.go", nil),
		"client_cert_context_2877":         fixtureServerClientCert2877("by_hand_context_test.go", func(g *GenOpts) { g.WithAuthContext = true }),
		"client_cert_request_2877":         fixtureServerClientCert2877("by_hand_request_test.go", func(g *GenOpts) { g.WithAuthRequest = true }),
		"client_cert_with_auth_2877":       fixtureServerClientCert2877("with_auth_test.go", func(g *GenOpts) { g.WithAuth = true }),
		"client_cert_impl_2877":            fixtureServerClientCertImpl2877("impl_auth.go", nil),
		"client_cert_impl_context_2877":    fixtureServerClientCertImpl2877("impl_context.go", func(g *GenOpts) { g.WithAuthContext = true }),
		"client_cert_impl_request_2877":    fixtureServerClientCertImpl2877("impl_request.go", func(g *GenOpts) { g.WithAuthRequest = true }),
		"client_cert_impl_with_auth_2877":  fixtureServerClientCertImpl2877("impl_check.go", func(g *GenOpts) { g.WithAuth = true }),
		"x_go_file_1863":                   fixtureServerGoFile1863(),
		"packages_mangling":                fixtureServerPackageMangling(),
		"packages_flattening":              fixtureServerPackageFlattening(),
		"main_package":                     fixtureServerMainPackage(),
		"external_model":                   fixtureServerExternalModel(),
		"external_models_hints":            fixtureServerExternalModelsHints(),
		"conflict_name_api_issue_2405_1":   fixtureServerNameConflict2405_1(),
		"conflict_name_api_issue_2405_2":   fixtureServerNameConflict2405_2(),
		"conflict_name_api_issue_2405_3":   fixtureServerNameConflict2405_3(),
		"ext_types_issue_2385":             fixtureServerExternalTypes2385(),
		"ext_types_full_example":           fixtureServerExternalTypesFull(),
		"conflict_name_server_issue_2730":  fixtureServerNameConflictServer2730(),
		"tag_package_name_issue_2866":      fixtureServerTagPackageName2866(),
		"tag_package_name_regression_3143": fixtureServerTagPackageName3143(),
	}
}

func generateClientFixtures() map[string]generateFixture {
	return map[string]generateFixture{
		"namesakes_build":                 fixtureNamesakesBuild(defaultClientOpts),
		"issue1083":                       fixtureClientRoundTrip1083(),
		"name_conflicts_1857":             fixtureClientNameConflicts1857(),
		"name_conflicts_options_1857":     fixtureClientNameConflictsOptions1857(),
		"conflict_name_client_issue_2730": fixtureClientNameConflict2730(),
		"type conversions":                fixtureClientTypeConversions(),
		"empty_param_values_2670":         fixtureClientEmptyParamValues2670(),
		"x_go_type_builtin_1863":          fixtureClientXGoTypeBuiltin1863(),
		"binary_format_1863":              fixtureClientBinaryFormat1863(),
		"x_go_file_1863":                  fixtureClientGoFile1863(),
		"cli_enum_completion":             fixtureCliEnumCompletion(),
		"with_auth":                       fixtureClientWithAuth("WithAuth", "Authentication"),
		"authentication":                  fixtureClientWithAuth("Authentication", "ClientAuthentication"), // the name of the client
		"with_auth_no_scheme":             fixtureClientWithAuthNoScheme(),
		"local_names":                     fixtureLocalNames(defaultClientOpts),
		"x_go_type_allof_1879":            fixture1879("fixture-1879.yaml", defaultClientOpts),
		"x_go_type_allof_operations_1879": fixture1879("fixture-1879-operations.yaml", defaultClientOpts),
		"novalidation_body_2724":          fixture2724(defaultClientOpts),
		"external_default_imports_3649":   fixtureBuildAndTestModels("3649", defaultClientOpts),
		"external_interface_ref_3650":     fixtureBuildAndTestModels("3650", defaultClientOpts),
		"external_ref_alias":              fixtureBuildAndTestModels("external-ref-alias", withDeepCopy(defaultClientOpts)),
		"external_kinds":                  fixtureBuildAndTestModels("external-kinds", withDeepCopy(defaultClientOpts)),
		"object_as_map_1450":              fixture1450(defaultClientOpts, true),
		"nullable_headers_2249":           fixture2249(defaultClientOpts, "client_nullable_headers_test.go", defaultClientTarget),
	}
}

// fixtureClientXGoTypeBuiltin1863 runs a client whose binary bodies use x-go-type with a builtin type (string,
// []byte) and no import, against an echo server.
func fixtureClientXGoTypeBuiltin1863() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/1863/fixture-x-go-type-builtin.yaml",
		prepare: defaultClientOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1863/client_builtin_test.go")
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultClientTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, "client_builtin_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should send builtin bodies", gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

// fixtureClientWithAuth runs a client generated with --with-auth against a test server: each operation sends the
// credentials it requires.
//
// clientType and authType are the generated types of the client and of its credentials. The client is named after the
// fixture.
func fixtureClientWithAuth(clientType, authType string) generateFixture {
	return generateFixture{
		spec: "../testdata/client-auth/fixture.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultClientOpts(t, spec, target)
			g.WithAuth = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/client-auth/auth_test.go")
				require.NoError(t, err)
				for from, to := range map[string]string{
					"github.com/go-swagger/go-swagger/testdata/client-auth": gentest.SanitizeGoModPath(target),
					"client.Authentication{":                                "client." + authType + "{",
					"*client.Tenants":                                       "*client." + clientType,
				} {
					input = bytes.ReplaceAll(input, []byte(from), []byte(to))
				}
				require.NoError(t, os.WriteFile(filepath.Join(target, "auth_test.go"), removeBuildTags(input), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should send the credentials", gentest.GoExecInDir(target, "test", "-race", "."))
			}
		},
	}
}

func fixtureClientWithAuthNoScheme() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1858/fixture-1858.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultClientOpts(t, spec, target)
			g.WithAuth = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoBuild(filepath.Join(target, defaultClientTarget)))
			}
		},
	}
}

// fixtureClientBinaryFormat1863 runs a client with "format": "binary" in every position against a test server:
// streams for the body and the response, strfmt.Binary values encoded for the path, query, header and form.
func fixtureClientBinaryFormat1863() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/1863/fixture-1863.yaml",
		prepare: defaultClientOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1863/client_binary_test.go")
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultClientTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, "client_binary_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should send binary values", gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

// fixtureClientGoFile1863 runs a client whose upload is a formData string with "x-go-file": true: it sends a file
// part.
func fixtureClientGoFile1863() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/1863/fixture-x-go-file.yaml",
		prepare: defaultClientOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1863/client_go_file_test.go")
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultClientTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, "client_go_file_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should upload a file", gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

// fixtureCliEnumCompletion runs the shell completion of enum flags in a generated CLI:
// an integer enum used to panic.
func fixtureCliEnumCompletion() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/runtime-panics/fixture-cli-enum-completion.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			return NewGenOpts(ForCli(), WithSpec(spec), WithTarget(target))
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/runtime-panics/cli_completion_test.go")
				require.NoError(t, err)
				cliTarget := filepath.Join(target, defaultCliTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(cliTarget, "cli_completion_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should complete enum flags",
					gentest.GoExecInDir(cliTarget, "test", "."),
				)
			}
		},
	}
}

func fixtureServerNullArrayItems2382() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2382/fixture-2382.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/2382/validation_test.go")
				require.NoError(t, err)
				modelInput, err := os.ReadFile("../testdata/bugs/2382/models_validation_test.go")
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultServerTarget, defaultOperationsTarget)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, "validation_test.go"),
					removeBuildTags(input),
					0o600,
				))
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "models_validation_test.go"),
					removeBuildTags(modelInput),
					0o600,
				))

				t.Run("should tidy go.mod", gentest.GoModTidy(target))
				t.Run("should reject null array items unless explicitly nullable",
					gentest.GoExecInDir(operationsTarget, "test", "."),
				)
				t.Run("should validate generated models",
					gentest.GoExecInDir(modelsTarget, "test", "."),
				)
			}
		},
	}
}

// fixtureServerNestedArrayEnum validates enums on the items of nested arrays: the validator called a
// validate<Prop>ItemsEnum helper defined for one level of items only.
func fixtureServerNestedArrayEnum() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/nested-array-enum/fixture-nested-array-enum.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/nested-array-enum/nested_enum_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "nested_enum_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should validate enums in nested arrays", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

// fixtureServerHandlerFor serves requests with a handler from HandlerFor, without api.Serve.
func fixtureServerHandlerFor() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/handler-for/fixture-handler-for.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/handler-for/handler_for_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/handler-for"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "handler_for_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should serve requests with a handler from HandlerFor", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// fixtureServerAuthContext2070 runs a server with authentication functions that use the request context, for each type of
// scheme. It uncomments the examples in configure_test_case.go, so they are built too: KeyAuthCtx by default, or KeyAuth with
// --with-auth-context, which makes KeyAuthCtx the function to fill in.
func fixtureServerAuthContext2070(principal string, authContext bool) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2070/fixture-2070.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.Principal = principal
			g.WithAuthContext = authContext

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				configure := filepath.Join(serverTarget, "configure_test_case.go")
				code, err := os.ReadFile(configure)
				require.NoError(t, err)

				live, commented := "Auth", "AuthCtx"
				if authContext {
					live, commented = commented, live
				}
				stub := regexp.MustCompile(`(?m)^\tapi\.\w+` + live + ` = func`)
				require.Len(t, stub.FindAll(code, -1), 4, "configure_test_case.go should hold a stub for each scheme")
				example := regexp.MustCompile(`(?m)^\t// (api\.\w+` + commented + ` = .*)\n\t// (.*)\n\t// }$`)
				require.Len(t, example.FindAll(code, -1), 4, "configure_test_case.go should hold an example for each scheme")
				code = example.ReplaceAll(code, []byte("\t$1\n$2\n}"))
				if !bytes.Contains(code, []byte("\t\"context\"\n")) {
					code = bytes.Replace(code, []byte("import (\n"), []byte("import (\n\t\"context\"\n"), 1)
				}
				require.NoError(t, os.WriteFile(configure, code, 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

				copyAuthContext2070(t, target, "auth_context_test.go", serverTarget, principalAlias(principal))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should authenticate with the request context", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// fixtureServerAuthRequest2070 runs a server generated with --with-auth-request: its authentication functions read the request.
func fixtureServerAuthRequest2070(principal string) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2070/fixture-2070.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.Principal = principal
			g.WithAuthRequest = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				copyAuthContext2070(t, target, "auth_request_test.go", serverTarget, principalAlias(principal))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should authenticate with the request", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// fixtureServerWithAuth2070 runs a server generated with --with-auth: configureAuth sets simple authentication functions.
// With --with-auth-request, they get the request instead of the context: the test program is rewritten.
func fixtureServerWithAuth2070(principal string, authRequest bool) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2070/fixture-2070.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.Principal = principal
			g.WithAuth = true
			g.WithAuthRequest = authRequest

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				copyAuthContext2070(t, target, "with_auth_test.go", serverTarget, func(input []byte) []byte {
					if authRequest {
						input = bytes.ReplaceAll(input, []byte("func(ctx context.Context, "), []byte("func(r *http.Request, "))
						input = bytes.ReplaceAll(input, []byte("check(ctx, "), []byte("check(r.Context(), "))
					}

					return principalAlias(principal)(input)
				})

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should authenticate with simple functions", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// fixtureServerWithAuthNoScheme builds a server generated with --with-auth from a spec without a security scheme.
func fixtureServerWithAuthNoScheme() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1858/fixture-1858.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.WithAuth = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoBuild(filepath.Join(target, defaultServerTarget)))
			}
		},
	}
}

// fixtureServerGoCookie3111 runs a server and its client with an API key in a cookie ("x-go-cookie"), next to an API key
// in a header.
func fixtureServerGoCookie3111() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/3111/fixture-3111.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.WithAuthRequest = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				g := defaultClientOpts(t, "../testdata/bugs/3111/fixture-3111.yaml", target)
				g.WithAuth = true
				require.NoError(t, GenerateClient("Sessions", nil, nil, g))

				serverTarget := filepath.Join(target, defaultServerTarget)
				input, err := os.ReadFile("../testdata/bugs/3111/cookie_test.go")
				require.NoError(t, err)
				input = bytes.ReplaceAll(input, []byte("github.com/go-swagger/go-swagger/testdata/bugs/3111"), []byte(gentest.SanitizeGoModPath(target)))
				require.NoError(t, os.WriteFile(filepath.Join(serverTarget, "cookie_test.go"), removeBuildTags(input), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should read the cookie", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// fixtureServerFlags checks that the generated main creates the server after it parses the flags: NewServer reads them.
func fixtureServerFlags(flagStrategy string) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1379/fixture-1379.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.IncludeMain = true
			g.ExcludeSpec = false
			g.FlagStrategy = flagStrategy

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				mains, err := filepath.Glob(filepath.Join(target, "cmd", "*", "main.go"))
				require.NoError(t, err)
				require.Len(t, mains, 1)
				main, err := os.ReadFile(mains[0])
				require.NoError(t, err)

				_, parsed, found := bytes.Cut(main, []byte("flag.Parse()"))
				require.TrueT(t, found)
				assert.StringContainsT(t, string(parsed), "server = restapi.NewServer(api)")
			}
		},
	}
}

// fixtureServerTLSKey1379 starts the generated server with an encrypted private key.
func fixtureServerTLSKey1379(flagStrategy string) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1379/fixture-1379.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.IncludeMain = true
			g.ExcludeSpec = false
			g.Name = "TLSKey"
			g.FlagStrategy = flagStrategy

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				for _, name := range []string{"server_test.go", "cert.pem", "encrypted-key.pem"} {
					input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "1379", name))
					require.NoError(t, err)
					require.NoError(t, os.WriteFile(filepath.Join(target, name), removeBuildTags(input), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory
				}

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should vet", gentest.GoExecInDir(target, "vet", "./..."))
				t.Run("should serve with the encrypted key", gentest.GoExecInDir(target, "test", "."))
			}
		},
	}
}

// fixtureServerClientCert2877 runs a server and its client with a TLS client certificate as a credential
// ("x-go-client-cert"). The file setup configures the authentication of the API by hand.
func fixtureServerClientCert2877(setup string, withOption func(*GenOpts)) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2877/fixture-2877.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.Name = "Partners"
			g.Principal = "models.Principal"
			if withOption != nil {
				withOption(g)
			}

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				runClientCert2877(t, target, map[string]string{setup: serverTarget, "by_hand.go": serverTarget})
			}
		},
	}
}

// fixtureServerClientCertImpl2877 is the same as fixtureServerClientCert2877 with --implementation-package: the file auth
// has the authentication method of the implementation.
func fixtureServerClientCertImpl2877(auth string, withOption func(*GenOpts)) generateFixture {
	fixture := fixtureServerClientCert2877("", withOption)
	prepare := fixture.prepare
	fixture.prepare = func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()

		g := prepare(t, spec, target)
		g.ImplementationPackage = gentest.SanitizeGoModPath(target) + "/impl"

		return g
	}
	fixture.verify = func(target string) func(*testing.T) {
		return func(t *testing.T) {
			implTarget := filepath.Join(target, "impl")
			require.NoError(t, os.MkdirAll(implTarget, 0o750))
			runClientCert2877(t, target, map[string]string{
				"impl.go":      implTarget,
				auth:           implTarget,
				"impl_test.go": filepath.Join(target, defaultServerTarget),
			})
		}
	}

	return fixture
}

// runClientCert2877 generates the client, copies the test programs to their folders, and runs them.
func runClientCert2877(t *testing.T, target string, files map[string]string) {
	t.Helper()

	g := defaultClientOpts(t, "../testdata/bugs/2877/fixture-2877.yaml", target)
	g.Principal = "models.Principal"
	g.WithAuth = true
	require.NoError(t, GenerateClient("Partners", nil, nil, g))

	serverTarget := filepath.Join(target, defaultServerTarget)
	files["client_cert_test.go"] = serverTarget
	for name, to := range files {
		input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "2877", name))
		require.NoError(t, err)
		rebased := bytes.ReplaceAll(input,
			[]byte("github.com/go-swagger/go-swagger/testdata/bugs/2877"),
			[]byte(gentest.SanitizeGoModPath(target)),
		)
		require.NoError(t, os.WriteFile(filepath.Join(to, name), removeBuildTags(rebased), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory
	}

	t.Run("should tidy go mod", gentest.GoModTidy(target))
	t.Run("should vet", gentest.GoExecInDir(target, "vet", "./..."))
	t.Run("should authenticate with the certificate", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
}

// principalAlias rewrites the principal type of a test program when the server is generated without one.
func principalAlias(principal string) func([]byte) []byte {
	return func(input []byte) []byte {
		if principal != "" {
			return input
		}

		return bytes.Replace(input, []byte("type principal = *models.Principal"), []byte("type principal = any"), 1)
	}
}

// fixtureServerAuthAutoConfigure2070 runs an auto-configured server. The file auth has the authentication methods of its
// implementation: without an option, it sets a function that uses the request context in CustomConfigure.
func fixtureServerAuthAutoConfigure2070(auth string, withOption func(*GenOpts)) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2070/fixture-2070.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.Principal = "models.Principal"
			g.ImplementationPackage = gentest.SanitizeGoModPath(target) + "/impl"
			if withOption != nil {
				withOption(g)
			}

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				implTarget := filepath.Join(target, "impl")
				require.NoError(t, os.MkdirAll(implTarget, 0o750))
				asIs := func(input []byte) []byte { return input }
				copyAuthContext2070(t, target, "impl.go", implTarget, asIs)
				copyAuthContext2070(t, target, auth, implTarget, asIs)
				copyAuthContext2070(t, target, "autoconfigure_test.go", serverTarget, asIs)

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should authenticate with the request context", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// fixtureServerAutoConfigureCodec runs an auto-configured server for media types without a codec in runtime: its
// implementation registers them in CustomConfigure.
func fixtureServerAutoConfigureCodec() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/autoconfigure-codec/fixture.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			g.ImplementationPackage = gentest.SanitizeGoModPath(target) + "/impl"

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				implTarget := filepath.Join(target, "impl")
				require.NoError(t, os.MkdirAll(implTarget, 0o750))
				for name, to := range map[string]string{"impl.go": implTarget, "codec_test.go": serverTarget} {
					input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "autoconfigure-codec", name))
					require.NoError(t, err)
					rebased := bytes.ReplaceAll(input,
						[]byte("github.com/go-swagger/go-swagger/testdata/bugs/autoconfigure-codec"),
						[]byte(gentest.SanitizeGoModPath(target)),
					)
					require.NoError(t, os.WriteFile(filepath.Join(to, name), removeBuildTags(rebased), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory
				}

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should read and write the media types", gentest.GoExecInDir(serverTarget, "test", "-race", "."))
			}
		},
	}
}

// copyAuthContext2070 copies a test program to the folder to, and rewrites its imports.
func copyAuthContext2070(t *testing.T, target, name, to string, rewrite func([]byte) []byte) {
	t.Helper()

	input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "2070", name))
	require.NoError(t, err)
	rebased := bytes.ReplaceAll(
		rewrite(input),
		[]byte("github.com/go-swagger/go-swagger/testdata/bugs/2070"),
		[]byte(gentest.SanitizeGoModPath(target)),
	)
	require.NoError(t, os.WriteFile(filepath.Join(to, name), removeBuildTags(rebased), 0o600))
}

// fixtureServerTrailingSlash1858 runs a server for GET /fruit/banana and POST /fruit/banana/: it starts, and routes each
// method to its operation with or without the trailing slash.
func fixtureServerTrailingSlash1858() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1858/fixture-1858.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1858/server_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/1858"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "trailing_slash_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should route both methods with or without the trailing slash", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerNestedArrayEnumParams runs a server with nested array parameters in every location: it binds them and
// validates the enum of their innermost items at every depth.
func fixtureServerNestedArrayEnumParams() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/nested-array-enum/fixture-nested-params.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/nested-array-enum/nested_params_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/nested-array-enum"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "nested_params_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should validate nested array parameters", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerArrayEnumParams3671 runs a server whose array parameters have an enum of whole arrays, in every location.
func fixtureServerArrayEnumParams3671() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/3671/fixture-3671.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/3671/array_enum_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/3671"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "array_enum_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should validate the enum of array parameters", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerNestedInlineEnum3648 validates the enums of properties nested in an inline allOf: the validator called a
// helper that was not declared, or the one of another property with the same name.
func fixtureServerNestedInlineEnum3648(prepare func(t *testing.T, spec, target string) *GenOpts) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/3648/fixture-3648.yaml",
		prepare: prepare,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/3648/nested_enum_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "nested_enum_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should validate nested enums", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

// fixtureServerValidateModels generates the fixture of an issue, and runs its validate_test.go in the models.
// options change the default server options.
func fixtureServerValidateModels(issue string, options ...func(*GenOpts)) generateFixture {
	fixtures := filepath.Join("..", "testdata", "bugs", issue)

	return generateFixture{
		spec: filepath.Join(fixtures, "fixture-"+issue+".yaml"),
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			opts := defaultServerOpts(t, spec, target)
			for _, apply := range options {
				apply(opts)
			}

			return opts
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join(fixtures, "validate_test.go"))
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "validate_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should validate the models", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

func fixtureServerContextValidationArrayItem3278() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/3278/fixture-3278.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/3278/context_validation_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "context_validation_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should validate items after an optional zero array item",
					gentest.GoExecInDir(filepath.Join(target, defaultModelsTarget), "test", "."),
				)
			}
		},
	}
}

// fixtureServerExternalNoValidationFormat runs the validation of external types with the noValidation hint
// and a format: the format check used to reject every value.
func fixtureServerExternalNoValidationFormat() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/external-novalidation-format/fixture-external-novalidation-format.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/external-novalidation-format/novalidation_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "novalidation_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should skip the format check",
					gentest.GoExecInDir(modelsTarget, "test", "."),
				)
			}
		},
	}
}

// fixtureServerIntegerBounds2755 builds and runs validators for integer bounds that used to render as float
// literals: the int64 and uint64 limits overflowed, a fractional bound did not convert to int64.
func fixtureServerIntegerBounds2755() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/int64-bounds/fixture-int64-bounds.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/int64-bounds/bounds_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "bounds_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build the server", gentest.GoBuild(filepath.Join(target, defaultServerTarget)))
				t.Run("should validate the bounds", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

// fixtureServerRequiredMapValues2635 validates the values of a required map of objects: zero values
// such as "", 0 or false used to be rejected as missing.
func fixtureServerRequiredMapValues2635() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2635/fixture-2635.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/2635/required_map_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "required_map_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should accept zero values in a required map",
					gentest.GoExecInDir(modelsTarget, "test", "."),
				)
			}
		},
	}
}

// fixtureServerEmptyParamValues2670 binds query and formData parameters sent with an empty value: with
// allowEmptyValue, a string parameter binds "" and a missing one stays nil.
func fixtureServerEmptyParamValues2670() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2670/fixture-2670.yaml",
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/2670/server_params_test.go")
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultServerTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, "server_params_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should bind empty values", gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

// fixtureServerMultiFileSpec2469 runs a server generated for a spec split in several files: it routes the
// operation from paths/test.yaml and serves a flattened spec, with local $ref's only.
func fixtureServerMultiFileSpec2469() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2469/valid/swagger.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/2469/served_spec_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/2469"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.FileExists(t, filepath.Join(serverTarget, "swagger.json"))
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "served_spec_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should route and serve the flattened spec", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerXGoTypeBuiltin1863 runs a server whose binary bodies use x-go-type with a builtin type (string,
// []byte) and no import: the handlers get the octets as that type, not as a stream.
func fixtureServerXGoTypeBuiltin1863() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1863/fixture-x-go-type-builtin.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1863/server_builtin_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/1863"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "server_builtin_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should bind builtin bodies", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerBinaryFormat1863 runs a server with "format": "binary" in every position: streams for the body and
// the response, strfmt.Binary values decoded from the path, query, header and form.
func fixtureServerBinaryFormat1863() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1863/fixture-1863.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1863/server_binary_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/1863"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "server_binary_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should bind binary values", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerGoFile1863 runs a server whose upload is a formData string with "x-go-file": true: the handler
// gets the uploaded file.
func fixtureServerGoFile1863() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1863/fixture-x-go-file.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/1863/server_go_file_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/1863"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "server_go_file_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should bind an uploaded file", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerExcludeSpecMultiFile2469 runs a server generated with --exclude-spec on a spec split in several files:
// LoadFlatSpec flattens it at startup, so the server routes the operation from paths/test.yaml and serves local $ref's.
func fixtureServerExcludeSpecMultiFile2469() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2469/valid/swagger.yaml",
		prepare: defaultServerOpts, // with --exclude-spec
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				spec, err := filepath.Abs("../testdata/bugs/2469/valid/swagger.yaml")
				require.NoError(t, err)
				input, err := os.ReadFile("../testdata/bugs/2469/load_spec_test.go")
				require.NoError(t, err)

				// rewrite imports for the relocated test program, and point it at the spec
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/2469"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				rebased = bytes.Replace(rebased, []byte(`"SPEC_PATH"`), []byte(strconv.Quote(spec)), 1)

				serverTarget := filepath.Join(target, defaultServerTarget)
				require.FileNotExists(t, filepath.Join(serverTarget, "swagger.json"))
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "load_spec_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should flatten the spec at startup", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerCustomServedSpec uncomments the example in setupGlobalMiddleware (configure_*.go) that serves another
// document at /swagger.json, then runs the server.
func fixtureServerCustomServedSpec() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2469/valid/swagger.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				serverTarget := filepath.Join(target, defaultServerTarget)
				configure := filepath.Join(serverTarget, "configure_test_case.go")
				code, err := os.ReadFile(configure)
				require.NoError(t, err)

				const example = "// handler = docui.ServeSpec(mySpec, handler)"
				require.TrueT(t, bytes.Contains(code, []byte(example)), "configure_test_case.go should hold the example")
				code = bytes.Replace(code, []byte(example), []byte("handler = docui.ServeSpec(mySpec, handler)"), 1)
				code = bytes.Replace(code, []byte("import (\n"),
					[]byte("import (\n\t\"github.com/go-openapi/runtime/server-middleware/docui\"\n"), 1)
				require.NoError(t, os.WriteFile(configure, code, 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

				input, err := os.ReadFile("../testdata/bugs/2469/custom_spec_test.go")
				require.NoError(t, err)
				rebased := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/2469"),
					[]byte(gentest.SanitizeGoModPath(target)),
				)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(serverTarget, "custom_spec_test.go"),
					removeBuildTags(rebased),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should serve the custom spec", gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerRuntimePanics runs generated models that used to compile, then panic at runtime.
func fixtureServerRuntimePanics() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/runtime-panics/fixture-runtime-panics.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.StructTags = []string{"yaml"}

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/runtime-panics/runtime_panics_test.go")
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, "runtime_panics_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should not panic at runtime",
					gentest.GoExecInDir(modelsTarget, "test", "."),
				)
			}
		},
	}
}

func fixtureServerPolymorphicResponse3139() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/3139/fixture-3139.yaml",
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go.mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(filepath.Join(target, defaultServerTarget)))
			}
		},
	}
}

func fixtureServer1943() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1943/fixture-1943.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false

			input, err := os.ReadFile("../testdata/bugs/1943/datarace_test.go")
			require.NoError(t, err)

			// rewrite imports for the relocated test program
			rebasedContent := bytes.ReplaceAll(
				input,
				[]byte("github.com/go-swagger/go-swagger/testdata/bugs/1943"),
				[]byte(gentest.SanitizeGoModPath(target)),
			)

			rebasedContent = removeBuildTags(rebasedContent)
			require.NoError(t, os.WriteFile(filepath.Join(target, "datarace_test.go"), rebasedContent, 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				if runtime.GOOS == winOS {
					// don't run race tests on windows (why so?)
					t.Skipf("warn: race test skipped on os %s", runtime.GOOS)

					return
				}

				testPrg := "datarace_test.go"
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("go get", gentest.GoExecInDir(target, "get", "./..."))
				t.Run("running data race test on generated server",
					gentest.GoExecInDir(target, "test", "-v", "-race", testPrg),
				)
			}
		},
	}
}

func fixtureServerPackageMangling() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2111/fixture-2111.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.IncludeMain = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				require.DirExists(t, filepath.Join(target, defaultServerTarget))
				assert.FileExists(t, filepath.Join(target, "cmd", "unsafe-tag-names-server", "main.go"))

				srvTarget := filepath.Join(target, defaultServerTarget)
				opsTarget := filepath.Join(srvTarget, defaultOperationsTarget)
				require.DirExists(t, srvTarget)
				require.DirExists(t, opsTarget)

				for _, fileOrDir := range []string{
					"abc_linux", "abc_test",
					apiPkg,
					"custom",
					"hash_donuts",
					"one_hundred_and_twenty_three_abc", "at_donuts", "plus_donuts",
					"strfmt",
					"forced",
					"gtl",
					"twelve_nasty",
					"override",
					"get_notag.go",
					"operationsops",
				} {
					if strings.HasSuffix(fileOrDir, ".go") {
						assert.FileExists(t, filepath.Join(opsTarget, fileOrDir))

						continue
					}
					assert.DirExists(t, filepath.Join(opsTarget, fileOrDir))
				}

				buf, err := os.ReadFile(filepath.Join(srvTarget, "configure_unsafe_tag_names.go"))
				require.NoError(t, err)

				code := string(buf)

				// assert imports, with deconfliction
				base := gentest.SanitizeGoModPath(target)
				baseImport := path.Join(base, `restapi/operations`)
				assertImports(t, baseImport, code)

				assertInCode(t, `api.APIGetConflictHandler = apiops.GetConflictHandlerFunc(`, code)
				assertInCode(t, `api.StrfmtGetAnotherConflictHandler = strfmtops.GetAnotherConflictHandlerFunc(`, code)
				assertInCode(t, `api.GetNotagHandler = operations.GetNotagHandlerFunc(`, code)

				buf2, err := os.ReadFile(filepath.Join(opsTarget, "unsafe_tag_names_api.go"))
				require.NoError(t, err)

				api := string(buf2)
				assertImports(t, baseImport, api)

				assertInCode(t, `APIGetConflictHandler: apiops.GetConflictHandlerFunc(func(params apiops.GetConflictParams) middleware.Responder {`, api)
				assertInCode(t, `StrfmtGetAnotherConflictHandler: strfmtops.GetAnotherConflictHandlerFunc(func(params strfmtops.GetAnotherConflictParams) middleware.Responder {`, api)
				assertInCode(t, `GetNotagHandler: GetNotagHandlerFunc(func(params GetNotagParams) middleware.Responder {`, api)

				assertInCode(t, `OverrideDeleteTestOverrideHandler override.DeleteTestOverrideHandler`, api)
				assertInCode(t, `StrfmtGetAnotherConflictHandler strfmtops.GetAnotherConflictHandler`, api)
				assertInCode(t, `APIGetConflictHandler apiops.GetConflictHandler`, api)
				assertInCode(t, `CustomGetCustomHandler custom.GetCustomHandler`, api)
				assertInCode(t, `AbcLinuxGetMultipleHandler abc_linux.GetMultipleHandler`, api)
				assertInCode(t, `GetNotagHandler`, api)
				assertInCode(t, `AbcLinuxGetOtherReservedHandler abc_linux.GetOtherReservedHandler`, api)
				assertInCode(t, `PlusDonutsGetOtherUnsafeHandler plus_donuts.GetOtherUnsafeHandler`, api)
				assertInCode(t, `AbcTestGetReservedHandler abc_test.GetReservedHandler`, api)
				assertInCode(t, `GtlGetTestOverrideHandler gtl.GetTestOverrideHandler`, api)
				assertInCode(t, `HashDonutsGetUnsafeHandler hash_donuts.GetUnsafeHandler`, api)
				assertInCode(t, `AtDonutsGetYetAnotherUnsafeHandler at_donuts.GetYetAnotherUnsafeHandler`, api)
				assertInCode(t, `ForcedPostTestOverrideHandler forced.PostTestOverrideHandler`, api)
				assertInCode(t, `TwelveNastyPutTestOverrideHandler twelve_nasty.PutTestOverrideHandler`, api)
				assertInCode(t, `OneHundredAndTwentyThreeAbcTestIDHandler one_hundred_and_twenty_three_abc.TestIDHandler`, api)
			}
		},
	}
}

func fixtureServerPackageFlattening() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2111/fixture-2111.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.SkipTagPackages = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				require.DirExists(t, filepath.Join(target, defaultServerTarget))

				srvTarget := filepath.Join(target, defaultServerTarget)
				opsTarget := filepath.Join(srvTarget, defaultOperationsTarget)
				require.DirExists(t, srvTarget)
				require.DirExists(t, opsTarget)

				for _, fileOrDir := range []string{
					"abc_linux", "abc_test",
					apiPkg,
					"custom",
					"hash_donuts",
					"one_hundred_and_twenty_three_abc", "at_donuts", "plus_donuts",
					"strfmt",
					"forced",
					"gtl",
					"twelve_nasty",
					"override",
					"operationsops",
				} {
					assert.FalseTf(t, fileExists(opsTarget, fileOrDir), "did not expect %s in %s", fileOrDir, opsTarget)
				}

				assert.TrueTf(t, fileExists(opsTarget, "get_notag.go"), "expected %s in %s", "get_notag.go", opsTarget)

				buf, err := os.ReadFile(filepath.Join(srvTarget, "configure_unsafe_tag_names.go"))
				require.NoError(t, err)
				code := string(buf)

				base := gentest.SanitizeGoModPath(target)
				baseImport := path.Join(base, `restapi/operations`)
				assertRegexpInCode(t, baseImport, code)

				assertInCode(t, `api.GetConflictHandler = operations.GetConflictHandlerFunc(`, code)
				assertInCode(t, `api.GetAnotherConflictHandler = operations.GetAnotherConflictHandlerFunc(`, code)
				assertInCode(t, `api.GetNotagHandler = operations.GetNotagHandlerFunc(`, code)

				buf2, err := os.ReadFile(filepath.Join(opsTarget, "unsafe_tag_names_api.go"))
				require.NoError(t, err)
				api := string(buf2)

				assertInCode(t, `GetConflictHandler: GetConflictHandlerFunc(func(params GetConflictParams) middleware.Responder {`, api)
				assertInCode(t, `GetAnotherConflictHandler: GetAnotherConflictHandlerFunc(func(params GetAnotherConflictParams) middleware.Responder {`, api)
				assertInCode(t, `NotagHandler: GetNotagHandlerFunc(func(params GetNotagParams) middleware.Responder {`, api)

				assertInCode(t, `DeleteTestOverrideHandler`, api)
				assertInCode(t, `GetAnotherConflictHandler`, api)
				assertInCode(t, `GetConflictHandler`, api)
				assertInCode(t, `GetCustomHandler`, api)
				assertInCode(t, `GetMultipleHandler`, api)
				assertInCode(t, `GetNotagHandler`, api)
				assertInCode(t, `GetOtherReservedHandler`, api)
				assertInCode(t, `GetOtherUnsafeHandler`, api)
				assertInCode(t, `GetReservedHandler`, api)
				assertInCode(t, `GetTestOverrideHandler`, api)
				assertInCode(t, `GetUnsafeHandler`, api)
				assertInCode(t, `GetYetAnotherUnsafeHandler`, api)
				assertInCode(t, `PostTestOverrideHandler`, api)
				assertInCode(t, `PutTestOverrideHandler`, api)
				assertInCode(t, `TestIDHandler`, api)
			}
		},
	}
}

func fixtureServerMainPackage() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2111/fixture-2111.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.IncludeMain = true
			g.MainPackage = "custom-api"
			g.SkipTagPackages = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				assert.FileExists(t, filepath.Join(target, "cmd", "custom-api", "main.go"))
			}
		},
	}
}

func fixtureServerExternalModel() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1897/fixture-1897.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			// generate a module for external models in {test dir}/external
			t.Run("should generate external model", generateExternalModel(
				g,
				filepath.Join("..", "testdata", "bugs", "1897", "model.yaml"),  // the spec for the external model
				"github.com/go-swagger/go-swagger/testdata/bugs/1897/external", // the external package in imports
			))

			g.IncludeMain = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			// verify that all dependencies are found and that a complete server can build
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", "repro1897-server")
				require.DirExists(t, location)

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerExternalModelsHints() generateFixture {
	return generateFixture{
		spec: "../testdata/enhancements/2224/fixture-2224.yaml",
		// in this test case, we have a mix of generated models and external models
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			// generate a module for external models in {test dir}/external
			t.Run("should generate external model", generateExternalModel(
				g,
				filepath.Join("..", "testdata", "enhancements", "2224", "fixture-2224-models.yaml"), // the spec for the external model
				"github.com/go-swagger/go-swagger/testdata/enhancements/2224/external",              // the external package in imports
			))

			t.Run("external models should be available", func(t *testing.T) {
				require.DirExists(t, filepath.Join(target, "external"))

				for _, model := range []string{
					"access_point.go", "base.go",
					"hotspot.go", "hotspot_type.go",
					"incorrect.go", "json_message.go",
					"json_object.go", "json_object_with_alias.go",
					"object_with_embedded.go", "object_with_externals.go",
					"raw.go", "request.go",
					"request_pointer.go", "time_as_object.go", "time.go",
				} {
					require.FileExists(t, filepath.Join(target, "external", model))
				}
			})

			g.IncludeMain = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				// generated models (not external)
				require.DirExists(t, filepath.Join(target, "models"))
				for _, model := range []string{"error.go", "external_with_embed.go"} {
					require.FileExists(t, filepath.Join(target, "models", model))
				}

				location := filepath.Join(target, "cmd", "external-types-with-hints-server")
				require.DirExists(t, location)
				// verify that all dependencies are found and that a complete server can build
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerNameConflict2405_1() generateFixture {
	return generateFixture{
		spec: "../testdata/codegen/todolist.example.yml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.ServerPackage = apiPkg
			g.IncludeMain = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", "simple-to-do-list-api-server")
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerNameConflict2405_2() generateFixture {
	return generateFixture{
		spec: "../testdata/codegen/todolist.example.yml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.ServerPackage = "loads"
			g.IncludeMain = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", "simple-to-do-list-api-server")
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerNameConflict2405_3() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2405/fixture-2405.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.ServerPackage = "server"
			g.APIPackage = apiPkg
			g.IncludeMain = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", "simple-to-do-list-api-server")
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerExternalTypes2385() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2385/fixture-2385.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.MainPackage = testServerPkg
			g.IncludeMain = true
			location := filepath.Join(target, "models")

			// add some custom model to the generated models
			addModelsToLocation(t, location, "my_type.go")

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", testServerPkg)
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))

				location = filepath.Join(target, "models")
				require.DirExists(t, location)
				t.Run("building generated models", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerExternalTypesFull() generateFixture {
	return generateFixture{
		spec: "../testdata/codegen/external-types/example-external-types.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.MainPackage = testServerPkg
			g.IncludeMain = true
			g.ValidateSpec = false // the spec contains AdditionalItems

			// add some custom model to the generated models
			location := filepath.Join(target, "models")
			addModelsToLocation(t, location, "my_type.go")

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", testServerPkg)
				require.DirExists(t, location)
				here, err := os.Getwd()
				require.NoError(t, err)
				t.Run("should replace go-swagger in go.mod", gentest.GoModReplace(target, "github.com/go-swagger/go-swagger", filepath.Dir(here)))
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
				location = filepath.Join(target, "models")
				t.Run("building generated models", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerNameConflictServer2730() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2730/2730.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.MainPackage = testServerPkg
			g.IncludeMain = true
			g.ValidateSpec = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", testServerPkg)
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerTagPackageName2866() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2866/2866.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.MainPackage = testServerPkg
			g.IncludeMain = true
			g.ValidateSpec = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", testServerPkg)
				require.DirExists(t, location)
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "version1"))
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "version3"))
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "v2_validations"))
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "v3_validations"))
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "v3_actual"))
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "v3_planned"))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerTagPackageName3143() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/3143/3143.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.MainPackage = testServerPkg
			g.IncludeMain = true
			g.ValidateSpec = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "cmd", testServerPkg)
				require.DirExists(t, location)
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "av2on"))
				require.DirExists(t, filepath.Join(target, "restapi", "operations", "trailingv2"))
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated server", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureServerGoRunGenerate3000() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2111/fixture-2111.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultServerOpts(t, spec, target)
			g.WithGoRunGoGenerate = true

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				content, err := os.ReadFile(filepath.Join(target, "restapi", "configure_unsafe_tag_names.go"))
				require.NoError(t, err)
				require.Contains(t, string(content), "//go:generate go run github.com/go-swagger/go-swagger/cmd/swagger generate server")
			}
		},
	}
}

func fixtureServerGoRunGenerateDefault3000() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/2111/fixture-2111.yaml",
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				content, err := os.ReadFile(filepath.Join(target, "restapi", "configure_unsafe_tag_names.go"))
				require.NoError(t, err)
				require.Contains(t, string(content), "//go:generate swagger generate server")
				require.NotContains(t, string(content), "go run github.com/go-swagger/go-swagger/cmd/swagger")
			}
		},
	}
}

func fixtureServerYamlpcImport1603() generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/1603/fixture-1603.yaml",
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				configureContent, err := os.ReadFile(filepath.Join(target, "restapi", "configure_yamlpc_import_must_be_registered_explicitly.go"))
				require.NoError(t, err)
				require.Contains(t, string(configureContent), `"github.com/go-openapi/runtime/yamlpc"`)

				apiContent, err := os.ReadFile(filepath.Join(target, "restapi", "operations", "yamlpc_import_must_be_registered_explicitly_api.go"))
				require.NoError(t, err)
				require.Contains(t, string(apiContent), `"github.com/go-openapi/runtime/yamlpc"`)
			}
		},
	}
}

func fixtureClientRoundTrip1083() generateFixture {
	return generateFixture{
		// exercise generated client + untyped server
		spec: "../testdata/bugs/1083/petstore.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaultClientOpts(t, spec, target)
			targetImport := gentest.SanitizeGoModPath(target) // the generated module

			t.Run("should relocate test program", func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "1083", "pathparam_test.go"))
				require.NoError(t, err)

				// rewrite imports and relocates test program to the codegen target directory.
				//
				// Imports are rewritten such that there is no need for a replace directive in the generated go.mod
				rebasedContent := bytes.ReplaceAll(
					input,
					[]byte("github.com/go-swagger/go-swagger/testdata/bugs/1083/codegen"),
					[]byte(targetImport),
				)
				rebasedContent = removeBuildTags(rebasedContent)
				require.NoError(t, os.WriteFile(filepath.Join(target, "pathparam_test.go"), rebasedContent, 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory
			})

			g.ExcludeSpec = false

			t.Run("should copy spec for untyped usage", func(t *testing.T) {
				f, err := os.Open(filepath.Join("..", "testdata", "bugs", "1083", "petstore.yaml"))
				require.NoError(t, err)
				defer func() {
					_ = f.Close()
				}()

				w, err := os.Create(filepath.Join(target, "petstore.yaml"))
				require.NoError(t, err)
				defer func() {
					_ = w.Close()
				}()
				_, err = io.Copy(w, f)
				require.NoError(t, err)
			})

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				testPrg := "pathparam_test.go"

				t.Run("go get", gentest.GoExecInDir(target, "get", "./..."))
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("running runtime request test on generated client",
					// This test runs a generated client against an untyped API server.
					// It verifies that path parameters are properly escaped and unescaped.
					// It exercises the full stack of runtime client and server.
					gentest.GoExecInDir(target, "test", "-v", testPrg),
				)
			}
		},
	}
}

func fixtureClientNameConflict2730() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2730/2730.yaml",
		prepare: nil,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "client")
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated client", gentest.GoBuild(location))
			}
		},
	}
}

func fixtureClientTypeConversions() generateFixture {
	return generateFixture{
		spec:    "../testdata/codegen/conversions.yaml",
		prepare: nil,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				location := filepath.Join(target, "client")
				require.DirExists(t, location)
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("building generated client", gentest.GoBuild(location))
			}
		},
	}
}

// fixtureClientEmptyParamValues2670 writes query and formData parameters: with allowEmptyValue, an empty
// value is sent and a nil pointer is left out.
func fixtureClientEmptyParamValues2670() generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2670/fixture-2670.yaml",
		prepare: defaultClientOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile("../testdata/bugs/2670/client_params_test.go")
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultClientTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, "client_params_test.go"),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should write empty values", gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

func addModelsToLocation(t *testing.T, location, file string) {
	// writes some external model to a file to supplement codegen
	// (test external types)
	t.Helper()

	require.NoError(t, os.MkdirAll(location, 0o700))

	require.NoError(t, os.WriteFile(filepath.Join(location, file), []byte(`
package models

import (
	"context"
	"io"

	"github.com/go-openapi/strfmt"
)

// MyType ...
type MyType string

// Validate MyType
func (MyType) Validate(strfmt.Registry) error { return nil }

// ContextValidate ...
func (MyType) ContextValidate(context.Context, strfmt.Registry) error { return nil }

// MyInteger ...
type MyInteger int

// Validate MyInteger
func (MyInteger) Validate(strfmt.Registry) error { return nil }
func (MyInteger) ContextValidate(context.Context, strfmt.Registry) error { return nil }

// MyString ...
type MyString string

// Validate MyString
func (MyString) Validate(strfmt.Registry) error { return nil }
func (MyString) ContextValidate(context.Context, strfmt.Registry) error { return nil }

// MyOtherType ...
type MyOtherType struct{}

// Validate MyOtherType
func (MyOtherType) Validate(strfmt.Registry) error { return nil }

// ContextValidate ...
func (MyOtherType) ContextValidate(context.Context, strfmt.Registry) error { return nil }

// MyStreamer ...
type MyStreamer io.Reader
`),
		readableFile))
}

// generateExternalModel prepares some independently generated models, before we generate a server
// or client which imports them.
//
// Models are generated as their own go module, in folder "external" located in the temporary test directory.
// The module must be named exactly as it is imported (e.g. declared import location in the server spec) and
// a "replace" clause is added to the consuming module to locate the newly generated models.
func generateExternalModel(opts *GenOpts, modelSpecPath string, modelsPackage string) func(t *testing.T) {
	return func(t *testing.T) {
		// we first generate an external model from model.yaml, as its own module
		modelOpts := *opts
		modelOpts.AcceptDefinitionsOnly = true
		// the location of the spec for external models
		modelOpts.Spec = modelSpecPath
		modelOpts.ModelPackage = "external"
		targetPackageLocation := filepath.Join(modelOpts.Target, modelOpts.ModelPackage)
		require.NoError(t, os.MkdirAll(targetPackageLocation, readableDir))

		// generate module "external" with its fully qualified name referenced by imports
		t.Run("models mod init", gentest.GoModInit(targetPackageLocation, gentest.WithGoModuleName(modelsPackage)))

		// generate the external models package in package "external/models"
		require.NoError(t, GenerateModels(nil, &modelOpts))

		// in the module of the target server, replace the reference to the external module by its actual generated location
		t.Run("should replace external package by test module",
			gentest.GoModReplace(opts.Target, modelsPackage, targetPackageLocation))
	}
}

// fixtureLocalNames builds code for parameters and headers named like the locals and the receiver of the generated
// methods: qs in the URL builder, o for the receiver, rw and payload in WriteResponse.
func fixtureLocalNames(prepare func(*testing.T, string, string) *GenOpts) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/local-names/fixture-local-names.yaml",
		prepare: prepare,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}

func fixture1879(spec string, prepare func(*testing.T, string, string) *GenOpts) generateFixture {
	return generateFixture{
		spec:    filepath.Join("..", "testdata", "bugs", "1879", spec),
		prepare: prepare,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}

func fixture2724(prepare func(*testing.T, string, string) *GenOpts) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2724/fixture-2724.yaml",
		prepare: prepare,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}

// fixtureBuildAndTestModels builds all the packages generated from the spec of an issue, and runs its test program
// models_test.go in the models package.
func fixtureBuildAndTestModels(issue string, prepare func(*testing.T, string, string) *GenOpts) generateFixture {
	fixture := fixtureModelsProgram(issue, "fixture-"+issue+".yaml", "models_test.go")
	fixture.prepare = prepare
	runProgram := fixture.verify
	fixture.verify = func(target string) func(*testing.T) {
		return func(t *testing.T) {
			runProgram(target)(t)
			t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
		}
	}

	return fixture
}

// withDeepCopy adds the --with-deep-copy option to prepare.
func withDeepCopy(prepare func(*testing.T, string, string) *GenOpts) func(*testing.T, string, string) *GenOpts {
	return func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()
		opts := prepare(t, spec, target)
		opts.WantsDeepCopy = true

		return opts
	}
}

// fixture1450 builds objects without properties, as any or with --with-object-as-map, and runs a test program in the
// models package.
func fixture1450(prepare func(*testing.T, string, string) *GenOpts, objectAsMap bool) generateFixture {
	program := "models_any_test.go"
	if objectAsMap {
		program = "models_map_test.go"
	}

	return generateFixture{
		spec: "../testdata/bugs/1450/fixture-1450.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := prepare(t, spec, target)
			g.WantsObjectAsMap = objectAsMap

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "1450", program))
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, program),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
				t.Run("should render objects without properties", gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

// fixtureNamesakes round-trips models whose properties have the same Go names.
func fixtureNamesakes(configure func(*GenOpts)) generateFixture {
	fixture := fixtureModelsProgram("namesakes", "fixture-namesakes.yaml", "models_test.go")
	fixture.prepare = func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()

		g := defaultServerOpts(t, spec, target)
		if configure != nil {
			configure(g)
		}

		return g
	}

	return fixture
}

// fixtureNamesakesBuild builds a server or a client whose parameters, headers and properties have the same Go names.
func fixtureNamesakesBuild(defaults optionsBuilder) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/namesakes/fixture-namesakes.yaml",
		prepare: defaults,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}

// fixtureModelsProgram runs a test program from testdata/bugs/{issue} in the models package of the server.
func fixtureModelsProgram(issue, spec, program string) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/" + issue + "/" + spec,
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", issue, program))
				require.NoError(t, err)
				modelsTarget := filepath.Join(target, defaultModelsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(modelsTarget, program),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should run "+program, gentest.GoExecInDir(modelsTarget, "test", "."))
			}
		},
	}
}

// fixtureAllOfRefMemberStrict decodes allOf properties with $ref members, with --strict-additional-properties.
func fixtureAllOfRefMemberStrict() generateFixture {
	return withModelOpts(
		fixtureModelsProgram("allof-ref-member", "fixture-allof-ref-member.yaml", "models_test.go"),
		func(o *GenOpts) { o.StrictAdditionalProperties = true },
	)
}

// withModelOpts returns fixture, generated with the options that tweak sets.
func withModelOpts(fixture generateFixture, tweak func(*GenOpts)) generateFixture {
	prepare := fixture.prepare
	fixture.prepare = func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()

		g := prepare(t, spec, target)
		tweak(g)

		return g
	}

	return fixture
}

// fixtureDeepCopyIntermediate copies the values of a hierarchy with an intermediate type, with --with-deep-copy.
func fixtureDeepCopyIntermediate() generateFixture {
	fixture := fixtureModelsProgram("deep-copy-intermediate", "fixture-deep-copy-intermediate.yaml", "models_test.go")
	fixture.prepare = func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()

		g := defaultServerOpts(t, spec, target)
		g.WantsDeepCopy = true

		return g
	}

	return fixture
}

// fixture2269 builds compositions with --strict-additional-properties, and runs a test program in the models package.
func fixture2269() generateFixture {
	fixture := fixtureModelsProgram("2269", "fixture-2269.yaml", "models_test.go")
	fixture.prepare = func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()

		g := defaultServerOpts(t, spec, target)
		g.StrictAdditionalProperties = true

		return g
	}

	return fixture
}

// fixtureOperationsProgram runs a test program from testdata/bugs/{issue} in the operations package of the server.
func fixtureOperationsProgram(issue, spec, program string) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/" + issue + "/" + spec,
		prepare: defaultServerOpts,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", issue, program))
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, defaultServerTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, program),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should run "+program, gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

// fixtureServerProgram runs a test program in the restapi package of a server, generated with its client.
func fixtureServerProgram(issue, program string, configure func(*GenOpts)) generateFixture {
	spec := "../testdata/bugs/" + issue + "/fixture-" + issue + ".yaml"

	return generateFixture{
		spec: spec,
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			g.ExcludeSpec = false
			if configure != nil {
				configure(g)
			}

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				g := defaultClientOpts(t, spec, target)
				g.WithAuth = true
				require.NoError(t, GenerateClient("", nil, nil, g))

				input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", issue, program))
				require.NoError(t, err)
				input = bytes.ReplaceAll(input, []byte("github.com/go-swagger/go-swagger/testdata/bugs/"+issue), []byte(gentest.SanitizeGoModPath(target)))
				serverTarget := filepath.Join(target, defaultServerTarget)
				require.NoError(t, os.WriteFile(filepath.Join(serverTarget, program), removeBuildTags(input), 0o600)) //nolint:gosec // G703 false positive: target is a test temp directory

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build the client", gentest.GoExecInDir(target, "build", "./client/..."))
				t.Run("should run "+program, gentest.GoExecInDir(serverTarget, "test", "."))
			}
		},
	}
}

// fixtureServerBuild3652 builds a server whose security schemes have the same Go name, for each
// variant of the authentication functions.
func fixtureServerBuild3652(configure func(*GenOpts)) generateFixture {
	return generateFixture{
		spec: "../testdata/bugs/3652/fixture-3652.yaml",
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			t.Helper()

			g := defaultServerOpts(t, spec, target)
			if configure != nil {
				configure(g)
			}

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}

// fixture2249 runs a test program against response headers with x-nullable, in the operations package of the server
// or the client.
func fixture2249(prepare func(*testing.T, string, string) *GenOpts, program, pkgTarget string) generateFixture {
	return generateFixture{
		spec:    "../testdata/bugs/2249/fixture-2249.yaml",
		prepare: prepare,
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				input, err := os.ReadFile(filepath.Join("..", "testdata", "bugs", "2249", program))
				require.NoError(t, err)
				operationsTarget := filepath.Join(target, pkgTarget, defaultOperationsTarget)
				require.NoError(t, os.WriteFile( //nolint:gosec // G703 false positive: target is a test temp directory
					filepath.Join(operationsTarget, program),
					removeBuildTags(input),
					0o600,
				))

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should handle nullable headers", gentest.GoExecInDir(operationsTarget, "test", "."))
			}
		},
	}
}

// fixture3641 builds tuples with a polymorphic element, and runs a test program in the models package. Tuples need
// --skip-validation.
func fixture3641() generateFixture {
	fixture := fixtureModelsProgram("3641", "fixture-3641.yaml", "models_test.go")
	fixture.prepare = func(t *testing.T, spec, target string) *GenOpts {
		t.Helper()

		g := defaultServerOpts(t, spec, target)
		g.ValidateSpec = false

		return g
	}

	return fixture
}
