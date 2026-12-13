---
title: New features
weight: 40
description: Options and extensions you can adopt after the upgrade
---
None of these changes your code until you use them.

## Authentication

| Feature | Use it to |
|---|---|
| [`generate server --with-auth`](../../use-cases/codegen/server/authentication.md#use-simple-authentication-functions) | write one function per scheme. The generated code checks the scopes |
| [`KeyAuthCtx`, `BasicAuthCtx`…](../../use-cases/codegen/server/authentication.md#use-the-request-context) fields on every server, and `--with-auth-context` | use the request context in an authentication function ([#2070](https://github.com/go-swagger/go-swagger/issues/2070)) |
| [`--with-auth-request`](../../use-cases/codegen/server/authentication.md#read-the-request-in-an-authentication-function) | read the whole request in an authentication function |
| [`generate client --with-auth`](../../use-cases/codegen/client/client.md#authentication) | set each credential once. An operation sends only those its `security` asks for. Tokens of the OAuth2 client credentials flow are fetched and refreshed ([#2891](https://github.com/go-swagger/go-swagger/issues/2891)) |
| [`x-go-cookie`](../../use-cases/codegen/server/authentication.md#read-an-api-key-from-a-cookie) | read an API key from a cookie ([#3111](https://github.com/go-swagger/go-swagger/issues/3111)) |
| [`x-go-client-cert`](../../use-cases/codegen/server/authentication.md#use-a-client-certificate-as-a-credential) | accept a TLS client certificate on some operations ([#2877](https://github.com/go-swagger/go-swagger/issues/2877)) |
| `--tls-key-passphrase-file` on generated servers | start with an encrypted private key ([#1379](https://github.com/go-swagger/go-swagger/issues/1379)) |

If you replaced `api.APIKeyAuthenticator` to reach the context or a cookie, one of these can take its place.

## Spec generation

`generate spec` can find the required fields without a `required: true` comment
([#3275](https://github.com/go-swagger/go-swagger/issues/3275)): `--infer-required` uses the Go type and the `json` tag,
and `--validation-tags` reads the rules of gin and go-playground/validator.
See [generate spec](../../usage/generate_spec.md).

## Other

  - [`x-go-file`](../../use-cases/codegen/server/handlers.md#file-uploads-from-a-converted-openapi-3-spec-x-go-file):
    receive an upload declared as a string, as converters from OpenAPI 3 usually write it.
  - [`swagger serve --watch`](../../usage/serve.md): reload the spec when a file changes.
  - [`swagger completion`](../../usage/completion.md): shell completion for bash, zsh, fish and powershell.
  - `swagger generate` warns when the media types in `produces` or `consumes` cannot decode the schema of an operation.
  - Distros support: packages for Alpine (apk), and deb and rpm packages for arm64: see [Install](../../install/_index.md).
