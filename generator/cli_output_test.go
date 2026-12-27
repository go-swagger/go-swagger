// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestCLIYAMLOutput(t *testing.T) {
	target := t.TempDir()
	gentest.GoModInit(target)(t)
	opts := NewGenOpts(ForCli(),
		WithSpec("../testdata/enhancements/cli-yaml-output/fixture.yaml"),
		WithTarget(target),
	)
	require.NoError(t, GenerateClient("cli-yaml", nil, nil, opts))

	cliFile := filepath.Join(target, defaultCliTarget, "cli.go")
	cliSrc, err := os.ReadFile(cliFile)
	require.NoError(t, err)
	cliCode := string(cliSrc)

	assertInCode(t, `rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "json"`, cliCode)
	assertInCode(t, "func marshalCLIOutput(v any) ([]byte, error)", cliCode)
	assertInCode(t, "return codec.FromJSON(raw)", cliCode)
	assertInCode(t, `r.Consumers["application/json"] = runtime.JSONConsumer()`, cliCode)
	assertNotInCode(t, "yamlpc.", cliCode)

	opSrc, err := os.ReadFile(filepath.Join(target, defaultCliTarget, "list_widgets_operation.go"))
	require.NoError(t, err)
	opCode := string(opSrc)

	assertInCode(t, "marshalCLIOutput(resp0.Payload)", opCode)
	assertNotInCode(t, "json.Marshal(resp0.Payload)", opCode)
}

func TestCLIBuild(t *testing.T) {
	target := t.TempDir()
	gentest.GoModInit(target)(t)
	opts := NewGenOpts(ForCli(),
		WithSpec("../testdata/bugs/3661/fixture-3661.yaml"),
		WithTarget(target),
	)
	require.NoError(t, GenerateClient("cli-build", nil, nil, opts))

	t.Run("should tidy go mod", gentest.GoModTidy(target))
	t.Run("should build the cli", gentest.GoExecInDir(target, "build", "./..."))

	code, err := os.ReadFile(filepath.Join(target, "cli", "get_mail_operation.go"))
	require.NoError(t, err)
	assertInCode(t, "registerOperationOperationsGetMailParamLabelsFlags(", string(code))
	assertInCode(t, "retrieveOperationOperationsGetMailParamLabelsFlag(", string(code))
}
