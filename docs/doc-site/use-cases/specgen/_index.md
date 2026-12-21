---
title: Spec generation from source
weight: 20
description: Code-first generation of your API spec
---

## How it works

The toolkit has a command that will let you generate a swagger spec document from your code.

The command integrates with go doc comments, and makes use of structs when it needs to know of types.

Currently, the command only produces an OpenAPI v2.0 specification.

The goal of the syntax is to make it look as a natural part of the documentation for the application code.

---

The generator is passed a package (not necessarily the main package) and it uses that to discover all the code in use.
Once the parser has encountered a comment that matches one of its known tags, the parser will assume that the rest of the comment block is for swagger.

---

> NOTE: to do this it makes use of go's loader package, which requires a go compiler.
> The same package that is used by tools like goimports to discover which files to format.

For a complete reference of the syntax of code annotations, examples and tutorials, see the
[documentation of the `codescan` package][codescan-doc-url].

You may also try our playground there and see it in action in your browser: [codescan playground][playground-url].

> **Other useful readings**
>
> If it is your first time using this library for generating swagger specification, you may also take a look at 
> [this getting started guide][contrib-medium-url] on Medium to get the big picture and then return here to read more 
> about all annotations and commands provided by this package. This is an old post, but it gives you an independent opinion.


> **Acknowledgement**
>
> This solution was originally based on the work from https://github.com/yvasiyarov/swagger.
>
> Many thanks for this starter!
>
> We use a similar concept but with expanded annotations. It produces a swagger 2.0 spec.

## Options

For all options, see [`generate spec`](../../usage/generate_spec.md).

### Parsing rules

{{% callout style="warning" %}}
This command relies heavily on the way godoc works.

This means you should be very aware of all the things godoc supports.

* [godoc documenting go code](http://blog.golang.org/godoc-documenting-go-code)
* [godoc ToHTML](https://golang.org/pkg/go/doc/#ToHTML)
* [commenting go effectively](https://golang.org/doc/effective_go.html#commentary)
* [godoc documentation](https://pkg.go.dev/golang.org/x/tools/cmd/godoc)

Single page which documents all the currently supported godoc rules:

* [godoc tricks](https://pkg.go.dev/github.com/fluhus/godoc-tricks)
{{% /callout %}}

When an object has a title and a description field, it will use the go rules to parse those.

So the first line of the comment block will become the title, or a header when rendered as godoc.

The rest of the comment block will be treated as description up to either the end of the comment block,
or a line that starts with a known annotation.

## Alternatives

For years, `go-swagger` has been the CLI front-end that generates your spec.

Now the `codescan` library which powers `go-swagger` provides standalone tools to generate, experiment and test
your annotated code. They ship independently as soon as the library releases, without waiting for the longer
release cycle in `go-swagger`, which consolidates many other features and dependencies.

`go-swagger` will continue to support this feature and maintain parity. So you may safely stick with it.

* [`genspec`][genspec-url]: a headless CLI
* [`genspec-tui`][genspec-tui-url]: a TUI that shows your spec generated live, next to your code
* `genspec-wasi`: the same as the TUI, as a WASI build with no go toolchain. It runs our [playground page][playground-url].

### Other projects with a similar goal

* [swaggo/swag](https://github.com/swaggo/swag)

[codescan-doc-url]: https://go-openapi.github.io/codescan/
[contrib-medium-url]: https://medium.com/@pedram.esmaeeli/generate-swagger-specification-from-go-source-code-648615f7b9d9?source=friends_link&sk=b402acc563e8d2bfadd1ac02abddc3bb
[playground-url]: https://go-openapi.github.io/codescan/playground/
[genspec-url]: https://go-openapi.github.io/codescan/getting-started/usage-as-a-headless-cli/
[genspec-tui-url]: https://go-openapi.github.io/codescan/getting-started/usage-as-a-tui/
