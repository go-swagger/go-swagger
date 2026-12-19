---
title: Generated code
weight: 40
description: How the generated code differs from v0.36
---
## No breaking change

With `--legacy-naming --with-sprig`, v0.37 generates code with the same types, names and behaviour as v0.36. Your
own code keeps building against it.

The output is not byte-identical. This page lists every difference. They come from the new formatter and from
bug fixes, and they apply with or without the two switches.

The generated code needs no newer go-openapi packages than v0.36 did: it builds against `runtime` v0.33.5,
`strfmt` v0.27.4 and `validate` v1.0.3. Use the latest versions anyway, to get their own fixes.

## Formatting

go-swagger formats every go file it writes with
[`github.com/go-openapi/codegen/formatting`](https://pkg.go.dev/github.com/go-openapi/codegen/formatting), in place
of `goimports`. The formatter prints the code as `gofmt` does, and sorts the imports into four groups:

  1. the standard library;
  2. `github.com/go-openapi`;
  3. the target module;
  4. everything else.

Expect the import blocks of almost every file to change on the first run.

The formatter never adds an import, and drops the imports a file does not use. A custom template that relied on
`goimports` to add an import now fails to build: see [Custom templates](templates.md#imports).

The shipped templates write every import, and formatting never calls the go toolchain. You may generate into a new
module, or with an empty module cache, and run `go mod tidy` afterwards. v0.36 needed the go-openapi packages in the
module cache: without them, `goimports` could not add the imports some templates left out, such as `strfmt`, and the
generated code did not build.

To format with [gofumpt](https://github.com/mvdan/gofumpt), set `formatting.gofumpt` in the configuration file: see
[Options](options.md#new-flags-and-configuration-keys).

## Bug fixes that change the output

| Change | Where | Effect on your code |
|---|---|---|
| the server no longer pins TLS to the P-256 curve ([#3541](https://github.com/go-swagger/go-swagger/pull/3541)) | `restapi/server.go` | TLS uses the Go defaults, including hybrid post-quantum key exchange |
| a new configure file assigns handlers and authenticators without the `== nil` guard, which never fired ([#2380](https://github.com/go-swagger/go-swagger/issues/2380)) | `restapi/configure_xxx.go` | none: an existing configure file is never overwritten. See [the FAQ](../../faq/codegen/faq_server.md#my-handlers-are-not-called-the-server-answers-has-not-yet-been-implemented) |
| an enum flag completes from string literals | `cli/*_model.go` | completing an integer, number or boolean enum flag no longer panics |
| `Validate` checks for nil elements in an array of a discriminated base type | models | a nil element fails as required, or is skipped when `x-nullable: true`, instead of panicking |
| a nullable embedded external type (`x-go-type` with `embedded: true` and `hints.nullable: true`) gets its own `MarshalJSON` and `UnmarshalJSON` | models | a nil value marshals as `null` instead of panicking |
| `--struct-tags` copies the `json` tag without its `,string` option | models | `yaml.Marshal` no longer panics on `x-go-json-string` properties |

## Bug fixes that reject a spec

go-swagger now fails to generate a model whose `enum` holds a value that does not decode into the Go type: a string
in an integer enum, a fraction in an integer enum, or a number out of range of the type picked by `format`.

v0.36 generated such a model, and every program that imported it panicked at start-up.

## Markdown

`generate markdown` writes `--output` to the path as given. v0.36 joined an absolute path under `--target`, and
renamed the file as a Go file: `x-old.md` became `x_old.md`.
