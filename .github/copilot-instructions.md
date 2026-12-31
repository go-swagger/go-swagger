# Copilot instructions — go-swagger

The full instructions are in `AGENTS.md`, at the root of the repository. Read it if you can open files.
This file repeats the essentials for the Copilot surfaces that do not load `AGENTS.md`.

- go-swagger is a Go implementation of OpenAPI 2.0 (Swagger). It generates server, client, CLI and model code
  from specs, and specs from annotated Go source.
- The CLI is in `cmd/swagger/`, the code generation engine in `generator/`, its templates in `generator/templates/`.
- All `.go` files must have SPDX license headers (Apache-2.0).
- Commits require DCO sign-off (`git commit -s`).
- Support the 2 latest stable Go minor versions.
- Linting: `golangci-lint run`. Every `//nolint` directive must have an inline comment explaining why.
- Tests: `go test ./...`, with `github.com/go-openapi/testify/v2` (not `stretchr/testify`).
- Every bug fix or feature needs tests.
- Detailed rules are in `.claude/rules/`.
