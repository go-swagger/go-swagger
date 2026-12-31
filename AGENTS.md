# Instructions for coding agents — go-swagger

This file holds the instructions shared by all agents. `.claude/CLAUDE.md` imports it, and
`.github/copilot-instructions.md` repeats the essentials for the Copilot surfaces that do not read it.

## Project overview

Go implementation of [OpenAPI 2.0](https://swagger.io/specification/v2/) (Swagger).
Generates server, client, CLI, model code and markdown from specs — or specs from annotated Go source.

**Entry point:** `cmd/swagger/main.go`, command line in `cmd/swagger/internal/app` — CLI built on `jessevdk/go-flags`.

### Layout

| Path | Purpose |
|------|---------|
| `cmd/swagger/commands/` | CLI commands: validate, verify, init, generate, build, serve, expand, flatten, mixin, diff, self-update |
| `cmd/swagger/commands/generate/` | `swagger generate` subcommands: model, operation, support, server, client, cli, spec, markdown |
| `generator/` | Template-based code generation engine |
| `generator/internal/` | Engine internals: naming, funcmaps, spec loading and analysis, plugins, test helpers |
| `generator/templates/` | Go templates by target (client, server, cli, markdown, contrib) |
| `hack/` | Codegen regression tests and their configs, documentation site build, playground |
| `hack/codegen-playground/` | Browser playground (wasm + Svelte), a separate go module |
| `docs/doc-site/` | Content of the Hugo documentation site (goswagger.io) |
| `testdata/` | Specs and expected outputs for tests |

Two parts live in other repositories:

- the source scanner behind `swagger generate spec`: `github.com/go-openapi/codescan`
- the example projects: `github.com/go-swagger/examples`. CI regenerates them from pull requests that change codegen.

### Key dependencies

| Dependency | Role |
|------------|------|
| `go-openapi/spec` | OpenAPI 2.0 document model |
| `go-openapi/analysis` | Spec analysis, flattening, mixin |
| `go-openapi/loads` | Spec loading and unmarshaling |
| `go-openapi/validate` | Spec and data validation |
| `go-openapi/codescan` | Go source scanning, builds a spec from annotations |
| `go-openapi/codegen` | Code generation building blocks: template rendering, formatting, name mangling |
| `go-openapi/runtime` | Runtime support for generated code |
| `go-openapi/strfmt` | String format types |
| `go-openapi/swag` | JSON/YAML utilities |
| `jessevdk/go-flags` | CLI flag parsing |

## Conventions

Read the detailed rules in `.claude/rules/` before you change the matching files:

| Rule | Applies to |
|------|------------|
| `contributions.md` | every change |
| `go-conventions.md`, `linting.md` | `**/*.go` |
| `testing.md` | `**/*_test.go` |
| `github-workflows-conventions.md` | `.github/workflows/` |

### Summary

- All `.go` files must have SPDX license headers (Apache-2.0).
- Commits require DCO sign-off (`git commit -s`). The author must be a human; list agents as `Co-Authored-By:`.
- Go version policy: support the 2 latest stable Go minor versions.
- Linting: `golangci-lint run` — config in `.golangci.yml` (posture: `default: all` with explicit disables,
  rationale in `.github/STYLE.md`).
- Every `//nolint` directive **must** have an inline comment explaining why.
- Tests: `go test ./...` from the root. CI runs on `{ubuntu, macos, windows} x {stable, oldstable}` with `-race`.
- Test framework: `github.com/go-openapi/testify/v2` (not `stretchr/testify`; `testifylint` does not work).
- Every bug fix or feature needs tests.

### Scope of contributions

Check the labels and the milestone of an issue before you work on it. Issues marked for v2 are not open to
external contributions: they require a redesign and breaking changes. The "Announcements" section of
`README.md` gives the current milestone.

## Documentation

When you change CLI options or commands, regenerate the usage documentation:

```sh
go install ./cmd/swagger
cd docs/doc-site/usage
swagger doc -d . -w 173 -i
```

With `-i`, each generated page includes an `xx_include.md` file. Write the longer description there:
the generated page is overwritten on the next run.

When you add a flag to `swagger generate`, also update `hack/codegen-playground/web/src/lib/flags.json`,
then run the playground tests:

```sh
cd hack/codegen-playground
GOWORK=off go test ./...
```

## CI and release

`.github/workflows/README.md` describes the workflows. The main ones:

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `go-test.yml` | PR, push to master | Linting, unit tests, coverage |
| `integration-test.yml` | PR, push to master | Docker build, CLI smoke tests, codegen regression tests |
| `regen-examples.yml` | PR | Regenerate `go-swagger/examples` when codegen changes |
| `update-doc.yml` | PR, push to master, release | Build the documentation site; publish it except on PRs |
| `webhook-announcements.yml` | push to master changing `README.md` | Post new announcements to Discord |
| `release.yml` | tag `v*` | Documentation, Docker images, goreleaser (signed binaries and packages), release notes |
