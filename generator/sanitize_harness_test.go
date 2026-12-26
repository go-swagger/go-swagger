// SPDX-FileCopyrightText: Copyright 2015-2026 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/testify/v2/require"
)

// TestSanitizeGenHarness is the adversarial verification harness for
// untrusted-spec code injection (see .claude/plans/harden-generated-code-untrusted-spec.md).
//
// Each fixture stuffs a spec field with a Go breakout payload. Generation must
// either REJECT it (identifier overrides — x-go-name, x-go-type) or NEUTRALISE
// it (x-go-custom-tag), so the generated source never gains an injected
// top-level declaration.
//
// Identifier and tag vectors are addressed by Phase 1; comment vectors (summary /
// description) are addressed by the comment-helper unification (lineComment /
// linePadComment), which wraps every line so free text cannot break out. All are
// asserted here.
func TestSanitizeGenHarness(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	t.Run("x-go-custom-tag is contained (model)", func(t *testing.T) {
		target := harnessTarget(t, "custom_tag", "model_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/x-go-custom-tag.yaml", target)

		require.NoError(t, GenerateModels([]string{"", ""}, opts))
		assertNoInjectedDecl(t, filepath.Join(opts.Target, defaultModelsTarget))
	})

	t.Run("x-go-type is contained (model)", func(t *testing.T) {
		target := harnessTarget(t, "x_go_type", "model_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/x-go-type.yaml", target)

		// The hostile extension is skipped (warning logged); generation succeeds
		// with the field falling back to a plain string.
		require.NoError(t, GenerateModels([]string{"", ""}, opts))
		assertNoInjectedDecl(t, filepath.Join(opts.Target, defaultModelsTarget))
	})

	t.Run("x-go-name on discriminator is contained (model)", func(t *testing.T) {
		target := harnessTarget(t, "go_name_disc", "model_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/x-go-name-discriminator.yaml", target)

		// The hostile overrides are skipped (warning logged); the types fall back
		// to their mangled schema names.
		require.NoError(t, GenerateModels([]string{"", ""}, opts))
		assertNoInjectedDecl(t, filepath.Join(opts.Target, defaultModelsTarget))
	})

	t.Run("x-go-name on parameter is rejected (server)", func(t *testing.T) {
		target := harnessTarget(t, "go_name_param", "server_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/x-go-name-param.yaml", target)

		require.Error(t, GenerateServer("", nil, nil, opts),
			"generation must reject a hostile x-go-name parameter override")
	})

	t.Run("comment injection is contained (server)", func(t *testing.T) {
		target := harnessTarget(t, "comments", "server_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/comments.yaml", target)

		// info.description and the operation summary carry Go breakout payloads
		// (block "*/", newline, //go: directive). Generation succeeds: the free
		// text is not rejected, but the comment helpers wrap every line so the
		// payload can never become a top-level declaration.
		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("content-type injection is contained (server)", func(t *testing.T) {
		target := harnessTarget(t, "mediatype", "server_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/mediatype-injection.yaml", target)

		// consumes/produces carry content-type values that try to break out of the
		// Go string literals emitted by the server builder (ConsumersFor/ProducersFor
		// comparisons and map keys) and the *Consumer/*Producer doc comments.
		// printf %q on the literals and linePadComment on the doc lines keep each
		// payload inside a single literal / comment.
		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("enum injection is contained (model)", func(t *testing.T) {
		target := harnessTarget(t, "enum", "model_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/enum-injection.yaml", target)

		// A string enum value carries a Go breakout payload. Enum values are
		// emitted into a raw-string JSON blob inside a generated func init()
		// (json.Unmarshal([]byte(`[...]`))). escapeBackticks keeps every value
		// inside the raw-string literal, so nothing runs at package init.
		require.NoError(t, GenerateModels([]string{"", ""}, opts))
		assertNoInjectedDecl(t, filepath.Join(opts.Target, defaultModelsTarget))
	})

	t.Run("default-value injection is contained (server)", func(t *testing.T) {
		target := harnessTarget(t, "default", "server_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/default-injection.yaml", target)

		// An array-of-array parameter default is emitted into a raw-string JSON
		// blob passed to json.Unmarshal in the parameter loader. escapeBackticks
		// keeps the default inside the raw-string literal.
		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("path injection is contained (client)", func(t *testing.T) {
		target := harnessTarget(t, "path", "client_test", root)
		opts := defaultClientOpts(t, "../testdata/codegen/sanitize/path-injection.yaml", target)

		// The operation path is baked into diagnostic strings (NewAPIError and the
		// response Error()/String() format strings). escapeDoubleQuoted keeps the
		// path inside the double-quoted literal so a quote cannot break out.
		require.NoError(t, GenerateClient("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("security and header names are contained (server)", func(t *testing.T) {
		target := harnessTarget(t, "names-server", "server_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/names-injection.yaml", target)

		// Security scheme id and api-key name are baked into the auth stubs
		// (errors.NotImplemented("api key auth (<id>) <name> ..."), if name ==
		// "<id>"). printf %q / escapeDoubleQuoted keep each inside a single literal.
		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("response header name is contained in struct tag (server)", func(t *testing.T) {
		target := harnessTarget(t, "hdr-tag-server", "server_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/response-header-tag-injection.yaml", target)

		// The response header name is emitted into a backtick `json:"..."` struct
		// tag of a top-level response type (server/responses.gotmpl). A backtick
		// closes the raw string early and injects a top-level func init() that runs
		// before main(). jsonFieldTag renders the whole tag with PrintTags
		// semantics, forcing it to a double-quoted literal so nothing breaks out.
		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("property name is contained in serializer struct tag (model)", func(t *testing.T) {
		target := harnessTarget(t, "prop-tag-model", "model_test", root)
		opts := defaultServerOpts(t, "../testdata/codegen/sanitize/property-name-tag-injection.yaml", target)

		// allOf inheritance and a discriminator route property names through the
		// serializer struct tags (schemabody.gotmpl / allofserializer.gotmpl),
		// which hand-write a backtick `json:"..."` tag and bypass PrintTags. A
		// backtick breaks out of the anonymous struct, yielding invalid Go written
		// to disk. jsonFieldTag keeps the whole tag in a double-quoted literal.
		require.NoError(t, GenerateModels([]string{"", ""}, opts))
		assertNoInjectedDecl(t, filepath.Join(opts.Target, defaultModelsTarget))
	})

	t.Run("response header name is contained (client)", func(t *testing.T) {
		target := harnessTarget(t, "names-client", "client_test", root)
		opts := defaultClientOpts(t, "../testdata/codegen/sanitize/names-injection.yaml", target)

		// The response header name is baked into response.GetHeader("<name>") in
		// the client's readResponse; printf %q keeps it inside the literal.
		require.NoError(t, GenerateClient("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("flag name is contained (cli)", func(t *testing.T) {
		target := harnessTarget(t, "names-cli", "cli_test", root)
		opts := NewGenOpts(ForCli(),
			WithSpec("../testdata/codegen/sanitize/names-injection.yaml"), WithTarget(target))

		// The parameter/flag name is baked into cmd.Flags().Changed("<name>") and
		// GetString("<name>"); printf %q keeps it inside the literal.
		require.NoError(t, GenerateClient("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("cli string-literal injection is contained (cli)", func(t *testing.T) {
		target := harnessTarget(t, "cli_injection", "cli_test", root)
		opts := NewGenOpts(ForCli(),
			WithSpec("../testdata/codegen/sanitize/cli-injection.yaml"), WithTarget(target))

		// A security-definition name/description and an operation summary carry
		// payloads that try to break out of the Go string literals emitted by the
		// CLI generator (flag names, cobra Use/Long, APIKeyAuth args). printf %q and
		// escapeBackticks keep each one inside a single literal.
		require.NoError(t, GenerateClient("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	const newlineSpec = "../testdata/codegen/sanitize/newline-name-injection.json"

	// A newline in a parameter, header, property or discriminator name, or in
	// a format, collectionFormat or enum value, ends the // comment that
	// prints it. escapeDoubleQuoted keeps each one on the comment line.
	t.Run("newline in names is contained (client)", func(t *testing.T) {
		target := harnessTarget(t, "newline-client", "client_test", root)
		opts := defaultClientOpts(t, newlineSpec, target)

		require.NoError(t, GenerateClient("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("newline in names is contained (server)", func(t *testing.T) {
		target := harnessTarget(t, "newline-server", "server_test", root)
		opts := defaultServerOpts(t, newlineSpec, target)

		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("newline in names is contained (server, enum types)", func(t *testing.T) {
		target := harnessTarget(t, "newline-server-enum-types", "server_test", root)
		opts := defaultServerOpts(t, newlineSpec, target)
		opts.WantsEnumTypes = true
		require.NoError(t, GenerateServer("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})

	t.Run("newline in names is contained (cli)", func(t *testing.T) {
		target := harnessTarget(t, "newline-cli", "cli_test", root)
		opts := NewGenOpts(ForCli(), WithSpec(newlineSpec), WithTarget(target))

		require.NoError(t, GenerateClient("", nil, nil, opts))
		assertNoInjectedDecl(t, opts.Target)
	})
}

// assertNoInjectedDecl walks generated .go files under dir and asserts each is
// valid Go with no broken-out payload.
//
// Every sanitize fixture's payload either calls the println builtin — which
// generated go-swagger code never does — or declares an "Injected*" identifier.
// A contained payload survives only inside a comment or a string literal, neither
// of which yields a CallExpr or a bare Ident, so these AST nodes are a reliable,
// false-positive-free signal that a payload escaped its intended slot. (A blanket
// "no func init" rule cannot be used: generated servers legitimately emit one.)
func assertNoInjectedDecl(t *testing.T, dir string) {
	t.Helper()

	fset := token.NewFileSet()
	var files int

	require.NoError(t, filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		files++

		f, perr := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		require.NoErrorf(t, perr, "generated file must be valid Go: %s", path)

		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if id, ok := x.Fun.(*ast.Ident); ok && id.Name == "println" {
					t.Errorf("unexpected injected println call in %s (code injection)", path)
				}
			case *ast.Ident:
				if strings.HasPrefix(x.Name, "Injected") {
					t.Errorf("unexpected injected identifier %q in %s (code injection)", x.Name, path)
				}
			}

			return true
		})

		return nil
	}))

	require.Positivef(t, files, "expected generated .go files under %s", dir)
}
