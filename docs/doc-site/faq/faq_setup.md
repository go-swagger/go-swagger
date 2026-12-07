---
title: Install & Setup
weight: 5
description: Installation, setup and environment questions
---

<!-- Questions about install, setup and dependencies -->

See also [Installing](../install/_index.md) and [Build requirements](../use-cases/codegen/requirements.md).

## Installation and environment

### What is the minimal go version required?

Our policy is to support the two latest versions of the go compiler.

Given the clockwork pace of the go team, this means that it leaves you about one year before being required
to upgrade your go compiler.

Our CI is aligned to test on versions `stable` (the latest minor) and `oldstable`.

Whenever a new language feature appears we guard it behind go `//go:build` directive until the required go version
becomes the new `oldstable`.

Originally from issue [#636](https://github.com/go-swagger/go-swagger/issues/636).

### How do I uninstall go-swagger?
_Use-Case_: I want to remove go-swagger from my Ubuntu 20.04. How can I do this?

**Answer**: it depends on how you installed it:

| Installed with | Remove with |
|---|---|
| the Debian package | `sudo apt remove go-swagger`, then delete `/etc/apt/sources.list.d/go-swagger-go-swagger.list` |
| the RPM package | `sudo dnf remove go-swagger`, then delete `/etc/yum.repos.d/go-swagger-go-swagger.repo` |
| `go install` | `rm "$(go env GOPATH)/bin/swagger"` |
| a release binary | delete the file, such as `/usr/local/bin/swagger` |
| docker | remove the alias, then `docker rmi quay.io/goswagger/swagger` |

The "Uninstall" section of each [install page](../install/_index.md) gives the full steps.

Originally from issue [#2636](https://github.com/go-swagger/go-swagger/issues/2636).

## Building generated code

### The generated code does not build: `undefined: strfmt`, or a missing go-openapi module
_Use-Case_: the generated code fails to build, with one of:

- `undefined: strfmt` in a file that uses `strfmt.URI`, in CI;
- `no required module provides package github.com/go-openapi/strfmt`;
- `can't find $GOPATH/pkg/mod/github.com/go-openapi/spec@v0.21.0/swagger.go: no such file or directory`.

**Answer**: the generated code imports `go-openapi` modules that your module must require. Generation ends with the
list:

```
For this generation to compile you need to have some packages in your go.mod.
	* github.com/go-openapi/errors
	* github.com/go-openapi/loads
	...
You can get these now with: go mod tidy
```

Run `go mod tidy` in your module after each generation, and before `go build`. In CI, run it (or commit the updated
`go.mod` and `go.sum`) before the build step.

Older releases removed the imports they could not resolve at generation time: a file then used `strfmt` with no
import, and failed with `undefined: strfmt`. Current releases keep the imports, and `go build` names the missing
module instead. If you still see `undefined: strfmt`, upgrade go-swagger, or `go get` the listed modules before you
generate.

`no such file or directory` on a file of the module cache (`$GOPATH/pkg/mod`) is a problem of the cache, not of the
generated code. Run `go mod verify`. If it reports a damaged module, run `go clean -modcache`, then `go mod download`.

See [Build requirements](../use-cases/codegen/requirements.md#about-dependencies).

Originally from issues [#1987](https://github.com/go-swagger/go-swagger/issues/1987),
[#2884](https://github.com/go-swagger/go-swagger/issues/2884) and
[#3140](https://github.com/go-swagger/go-swagger/issues/3140).

<!-- Obsolete stuff : should be resourceful FAQ, though: TODO
### Swagger installation issues
_Use-Case_: I've installed go-swagger using brew ... (story goes on)
Originally from issue [#554](https://github.com/go-swagger/go-swagger/issues/554).

### What is the proper way to vendor go-swagger?
Originally from issue [#730](https://github.com/go-swagger/go-swagger/issues/730).
-->

