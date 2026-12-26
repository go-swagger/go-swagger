---
title: Build requirements
weight: 10
description: What you need to install to build a project.
---
## Requirements to build generated code

### First time with golang?

Go modules and generated code can confuse first-time users.

Before engaging further with `go-swagger`, please take a while to get comfortable with golang basics and conventions.

That will save yourself much time and frustration.

### About dependencies

Generate code into a Go module: the target directory, or one of its parents, must have a `go.mod`.

> **NOTE**: generated code imports these packages, and your target module must require them to build.

The generated code imports modules of the [`go-openapi`](https://github.com/go-openapi) toolkit. Generation ends
with an info diagnostic, `cmd.imports`, that lists the packages the generated code imports from other modules, for
example for a server:

```
INFO the generated code needs these packages in your go.mod, which you can get with go mod tidy:
github.com/go-openapi/errors, github.com/go-openapi/loads, github.com/go-openapi/runtime,
github.com/go-openapi/runtime/flagext, github.com/go-openapi/runtime/middleware, github.com/go-openapi/runtime/security,
github.com/go-openapi/spec, github.com/go-openapi/strfmt, github.com/go-openapi/swag/cmdutils,
github.com/go-openapi/swag/conv, github.com/go-openapi/swag/jsonutils, github.com/go-openapi/swag/netutils,
github.com/go-openapi/swag/typeutils, github.com/go-openapi/validate, github.com/jessevdk/go-flags,
golang.org/x/net/netutil severity=info diagnostic=cmd.imports
```

The list comes from the imports of the generated files, so it follows the spec and the options: the packages that
`x-go-type` names are in it, and a models-only run lists fewer packages. It lists packages, not modules:
`github.com/go-openapi/runtime/middleware` comes with the module `github.com/go-openapi/runtime`. It leaves out the
packages of your own module, and the files that generation leaves unformatted (`skip_format`) or keeps
(`skip_exists`, such as `configure_{name}.go`).

Run `go mod tidy` in your module after generation. It adds every module the generated code imports to `go.mod` and
`go.sum`. Run it again when a new generation imports new packages. With `--tidy`, go-swagger runs `go mod tidy`
itself, and prints no list.

{{% callout style="info" %}}
A build error such as `no required module provides package github.com/go-openapi/strfmt` means that `go.mod` lacks
a module: run `go mod tidy`. See [the FAQ](../../faq/faq_setup.md#building-generated-code).
{{% /callout %}}

#### What are the dependencies required by the generated server?

The modules above, and a command line flags package, picked with `--flag-strategy`:

- [`github.com/jessevdk/go-flags`](https://www.github.com/jessevdk/go-flags) (the default), or
- [`github.com/spf13/pflag`](https://www.github.com/spf13/pflag), or
- the standard library `flag` package.

#### What are the dependencies required by the generated client?

The same `go-openapi` modules as the server. The client needs no flags package.

### What are the dependencies required by the generated models?

The generated models import:

- [`github.com/go-openapi/errors`](https://www.github.com/go-openapi/errors)
- [`github.com/go-openapi/strfmt`](https://www.github.com/go-openapi/strfmt)
- [`github.com/go-openapi/swag`](https://www.github.com/go-openapi/swag) sub-modules, such as `swag/jsonutils`
- [`github.com/go-openapi/validate`](https://www.github.com/go-openapi/validate)

### How about generating specs?

The code that is scanned for spec generation _must_ resolve all its dependencies (i.e. must build).

The scanner requires a `go` compiler to be installed.
