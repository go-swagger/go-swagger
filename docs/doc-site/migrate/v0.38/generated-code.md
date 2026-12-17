---
title: Generated code
weight: 10
description: Changes that may break existing code, and changes in behaviour
---
## Breaking changes in the build

### Optional parameters with `allowEmptyValue`

An optional query or form parameter with `allowEmptyValue: true` is now a pointer
([#2670](https://github.com/go-swagger/go-swagger/issues/2670)).
`T` becomes `*T` in the server parameters, the client parameters and the URL builders. Required parameters do not change.

```go
// v0.37
params := operations.NewListItemsParams().WithQ("blue")

// v0.38
params := operations.NewListItemsParams().WithQ(new("blue"))
```

In a handler, check for `nil` before you read the value.

The values change too:

| Request | v0.37 server | v0.38 server |
|---|---|---|
| no `q` | `""` or the default | `nil` or the default |
| `?q=` on a string | `""` or the default | a pointer to `""`, also when there is a default |

A v0.37 client always sent the parameter, even empty. A v0.38 client leaves it out when it is `nil`, and sends `?q=` when it points to
an empty string. See [Parameters](../../use-cases/codegen/models/nullability.md#parameters).

### Binary data

A model property, an array item or a definition with `type: string, format: binary` is now a `strfmt.Binary`. It was an `io.ReadCloser`,
which JSON could not decode ([#1863](https://github.com/go-swagger/go-swagger/issues/1863)). `strfmt.Binary` is a `[]byte`.

A body or a response with `format: binary` is still a stream.

In JSON, a `strfmt.Binary` is a plain string: encoding fails if the bytes are not valid UTF-8. For arbitrary bytes in JSON, use `format: byte`,
which is base64.

Path, query, header and form parameters with `format: binary` are a `strfmt.Binary` too. They did not work in v0.37.
To receive a file in a form, use `type: file`, or
[`x-go-file`](../../use-cases/codegen/server/handlers.md#file-uploads-from-a-converted-openapi-3-spec-x-go-file)
typically when the spec was converted from OpenAPI 3. See [Binary data](../../use-cases/codegen/models/mapping.md#binary).

### The embedded spec

A server now embeds one spec: the flattened one. The generator writes it to `restapi/swagger.json`, and `embedded_spec.go` embeds this
file as `SwaggerJSON`, a `[]byte`. `FlatSwaggerJSON` is gone.

The generated `main.go` is up to date. Change your own code, such as tests or another `main.go`:

```go
// v0.37
doc, err := loads.Embedded(restapi.SwaggerJSON, restapi.FlatSwaggerJSON)

// v0.38
doc, err := loads.Analyzed(restapi.SwaggerJSON, "")
```

## Changes in behaviour

Your code builds without a change, but the server or the client does something else.

| Change | Effect |
|---|---|
| the server serves the flattened spec at `/swagger.json` | every `$ref` is local and resolves. The document may have more definitions than your source. To publish your own document, see [Serve another spec](../../use-cases/docgen/_index.md#serve-another-spec) |
| with `--exclude-spec`, the server flattens its spec when it starts | paths defined in another file now have routes |
| with `--flag-strategy pflag` or `flag`, the server reads its command line | v0.37 ignored `--port`, `--host` and all the other flags. Check the arguments your deployment passes: they now apply |
| a required map of any values accepts `""`, `0` and `false` ([#2635](https://github.com/go-swagger/go-swagger/issues/2635)) | only `null` is rejected |
| with `--skip-validation`, two operations of one path that share an `operationId` are both generated | the second gets a name made from its method and path |

### Changes in the runtime

These come with `github.com/go-openapi/runtime` v0.34.0. They apply as soon as you update the library, even if you do not
regenerate.

| Change | Effect |
|---|---|
| a 401 or a 403 response comes with a `WWW-Authenticate` header for basic and bearer schemes ([#2647](https://github.com/go-swagger/go-swagger/issues/2647)) | a browser may show its login dialog for a basic scheme. A header set by your middleware is kept |
| a required scheme with no authenticator gives a 401 | this concerns an API you build by hand: generated servers register all their schemes |
| `FailedBasicAuth` returns an empty string when another scheme accepts the request | check the middleware that calls it |
| an untyped API binds `?name=` to `""` for a string with `allowEmptyValue` | it was unset, or the default |

## Workarounds that you can remove

  - `--client-package`, `--api-package`, `--cli-package` and `--model-package` give code that builds: the imports follow the options.
  - Inside a module, go-swagger no longer reads `GOPATH`: you need not set it.
  - Enums in nested arrays build.
  - `--implementation-package` builds even when the API uses a media type without a codec.
  - `x-go-type: {type: string}` works without an `import`. See
    [Use a builtin type](../../use-cases/codegen/models/external-types.md#use-a-builtin-type).
