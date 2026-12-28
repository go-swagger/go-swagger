// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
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

func TestCLISameNameParameters(t *testing.T) {
	// Parameters may share a name in different locations: each has its own flag, named after its location.
	target := t.TempDir()
	gentest.GoModInit(target)(t)
	opts := NewGenOpts(ForCli(),
		WithSpec("../testdata/bugs/3669/fixture-3669.yaml"),
		WithTarget(target),
	)
	require.NoError(t, GenerateClient("cli-same-name", nil, nil, opts))

	t.Run("should tidy go mod", gentest.GoModTidy(target))

	// The cli must run: a flag registered twice builds, then panics at startup.
	run := func(args ...string) func(*testing.T) {
		return gentest.GoExecInDir(target, append([]string{"run", "./cmd/cli", "operations", "postA"}, args...)...)
	}
	t.Run("should start", run("--help"))

	t.Run("should set every parameter", func(t *testing.T) {
		type request struct {
			path, header, body string
			ids, pages         []string
		}
		received := make(chan request, 1)
		server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			query := r.URL.Query()
			received <- request{
				path: r.URL.Path, header: r.Header.Get("Id"), body: string(body),
				ids: query["id"], pages: query["page"],
			}
		}))
		defer server.Close()

		run(
			"--hostname", strings.TrimPrefix(server.URL, "http://"),
			"--path.id", "in-path",
			"--query.id", "in-query",
			"--header.id", "12",
			"--body.id", `{"title":"in-body"}`,
			"--page", "3",
		)(t)

		require.Len(t, received, 1)
		got := <-received
		assert.EqualT(t, "/a/in-path", got.path)
		assert.Equal(t, []string{"in-query"}, got.ids)
		assert.EqualT(t, "12", got.header)
		assert.JSONEq(t, `{"title":"in-body"}`, got.body)
		assert.Equal(t, []string{"3"}, got.pages, "a name used once has no prefix")
	})
}

func TestCLIBuildTagNamedAfterImport(t *testing.T) {
	for _, tc := range []struct {
		cli                       bool
		clientPackage, cliPackage string
	}{
		{cli: true},
		{cli: false},
		{cli: true, clientPackage: "thing", cliPackage: "tools"},
	} {
		t.Run(fmt.Sprintf("with cli %t %s %s", tc.cli, tc.clientPackage, tc.cliPackage), func(t *testing.T) {
			target := t.TempDir()
			gentest.GoModInit(target)(t)
			options := []Option{WithSpec("../testdata/bugs/3668/fixture-3668.yaml"), WithTarget(target)}
			if tc.cli {
				options = append(options, ForCli())
			} else {
				options = append(options, ForClient())
			}
			opts := NewGenOpts(options...)
			if tc.clientPackage != "" {
				opts.ClientPackage = tc.clientPackage
				opts.CliPackage = tc.cliPackage
			}
			require.NoError(t, GenerateClient("cli-tag-names", nil, nil, opts))

			t.Run("should tidy go mod", gentest.GoModTidy(target))
			t.Run("should build the client", gentest.GoExecInDir(target, "build", "./..."))
		})
	}
}
