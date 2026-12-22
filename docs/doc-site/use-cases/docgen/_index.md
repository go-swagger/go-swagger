---
title: Documenting your API
weight: 50
description: Publish your spec with Swagger UI or ReDoc, or generate a markdown document from it.
---

go-swagger documents an API from its spec in two ways:

* **Publish it** in a browser, with [Swagger UI](https://swagger.io/tools/swagger-ui/) or
  [ReDoc](https://github.com/Redocly/redoc). Use `swagger serve` for any spec, or the docs page built into a
  generated server.
* **Generate a markdown document** with `swagger generate markdown`, and commit it or publish it with the rest of
  your documentation.

Validate the spec first with [`swagger validate`](../../usage/validate.md): both ways render what the spec says,
mistakes included.

## Browse a spec with `swagger serve`

```cmd
swagger serve ./swagger.yaml
```

The command starts a local server, opens your browser on the docs page, and serves:

| Path | Content |
|---|---|
| `/docs` | ReDoc, or Swagger UI with `--flavor swagger` |
| `/swagger.json` | the spec, as JSON |

The server sends CORS headers, so a page on another domain can load `/swagger.json`.

| You want | Use |
|---|---|
| Swagger UI instead of ReDoc | `-F swagger` |
| a fixed port | `--port 8080`, or the `PORT` environment variable |
| everything under a prefix, such as `/v2/docs` and `/v2/swagger.json` | `--base-path /v2` |
| the UI at another path, such as `/api-docs` | `--path api-docs` |
| a spec split across several files | `--flatten`: it copies the schemas of remote `$ref`s into `definitions`, because the server only serves the main document |
| several specs in the same page | `swagger serve a.yaml b.yaml` |
| only the spec, for your own UI | `--no-ui` |
| no browser window | `--no-open` |

The page loads the UI scripts from a CDN: `cdn.jsdelivr.net` for ReDoc 3, `unpkg.com` for Swagger UI. The browser
needs internet access. Use `--assets-url` to point at a copy you host. For ReDoc, it must be a ReDoc 3 bundle.

See [`swagger serve`](../../usage/serve.md) for every flag.

## The docs page of a generated server

A server generated with [`swagger generate server`](../codegen/server/server.md) serves its own documentation:

| Path | Content |
|---|---|
| `{basePath}/docs` | Swagger UI, titled with the spec's `info.title` |
| `/swagger.json` | the spec, as JSON: the flattened spec the server routes on, from `restapi/swagger.json` |

With `basePath: /v2`, the UI is at `/v2/docs`, and the spec stays at `/swagger.json`. To move the spec, see
[Serve the docs or the spec at another path](#serve-the-docs-or-the-spec-at-another-path).

The choice of UI is made in `restapi/configure_{name}.go`, which you own:

```go
func configureAPI(api *operations.PetstoreAPI) http.Handler {
	// ...
	api.UseSwaggerUI()
	// To continue using redoc as your UI, uncomment the following line
	// api.UseRedoc()
```

Call `api.UseRedoc()` instead of `api.UseSwaggerUI()` to serve ReDoc 3 at the same path. As with `swagger serve`, the
page loads the UI scripts from a CDN.
Without either call, the server serves ReDoc.

### Serve the docs or the spec at another path

Set `api.Middleware` in `configureAPI`. It replaces the handler that serves the operations, the UI and the spec. This
serves Swagger UI at `/api-docs`:

```go
api.Middleware = func(builder middleware.Builder) http.Handler {
	return api.Context().APIHandlerSwaggerUI(builder, middleware.WithUIPath("api-docs"))
}
```

`middleware.WithUISpecURL` moves the spec. The handler serves the spec at that path, and the UI page loads it from
there. This serves the spec under the base path, at `/v2/swagger.json`:

```go
api.Middleware = func(builder middleware.Builder) http.Handler {
	return api.Context().APIHandlerSwaggerUI(builder, middleware.WithUISpecURL("/v2/swagger.json"))
}
```

`/swagger.json` then returns 404. This helps when a gateway exposes the service under its base path only.

`api.Middleware` replaces the handler that `api.Serve` builds, so `api.UseSwaggerUI()` and `api.UseRedoc()` no
longer apply: pick the UI in `api.Middleware`. Use `api.Context().APIHandler(...)` for ReDoc. The generated
`configure_{name}.go` holds this example as a comment.

### Serve another spec

The server serves the spec it routes on. Generation flattens it: a spec split in several files becomes one document,
with its `$ref`s pulled into `definitions`. To serve another document at `/swagger.json`, e.g. a spec written for your
users, wrap the handler in `setupGlobalMiddleware` with `docui.ServeSpec` from
`github.com/go-openapi/runtime/server-middleware/docui`:

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	handler = docui.ServeSpec(mySpec, handler) // mySpec is the JSON document, as []byte

	return handler
}
```

The server still routes on the embedded spec. The generated `configure_{name}.go` holds this example as a comment.

### Protect the docs

Anyone can read `/docs` and `/swagger.json`. `setupMiddlewares` does not protect them, because it wraps the
operations only. Check credentials in `setupGlobalMiddleware`, which wraps every request. See
[Protect /docs and /swagger.json](../codegen/server/authentication.md#protect-docs-and-swaggerjson).

### Remove the docs

To serve the operations only, set `api.Middleware` in `configureAPI`:

```go
api.Middleware = func(builder middleware.Builder) http.Handler {
	return api.Context().RoutesHandler(builder)
}
```

`/docs` and `/swagger.json` then return 404. To hide them in some environments only, return 404 for these paths in
`setupGlobalMiddleware` instead.

### A server you write yourself

To add a docs page to a server you write yourself, use the `docui` middleware of `go-openapi/runtime`: see
[Doc UIs & spec serving](https://go-openapi.github.io/runtime/usage/standalone/doc-ui/).

## Generate a markdown document

```cmd
swagger generate markdown -f ./swagger.yaml --output docs/api.md
```

The document has these sections: information, tags, content negotiation, access control, a table of all endpoints
by tag, one section per operation (parameters and responses, with their Go types), and one section per model. See the [petstore example](../../usage/markdown/petstore.md).

The generator prepares the spec as it does for code: names and Go types in the document match those of the
generated code. Inline schemas are listed under "Inlined models". The document leaves out
validations such as `maximum` or `pattern`.

To change the layout, copy
[`markdown/docs.gotmpl`](https://github.com/go-swagger/go-swagger/blob/master/generator/templates/markdown/docs.gotmpl)
into a directory of your own, as `markdown/docs.gotmpl`, edit it, and pass that directory with `-T`:

```cmd
swagger generate markdown -f ./swagger.yaml -T ./my-templates --output docs/api.md
```

### Several pages, for Hugo

`swagger generate markdown site` writes one page per operation and per model, for a site built with [Hugo](https://gohugo.io):

```cmd
swagger generate markdown site -f ./swagger.yaml --target ./content/api --ensure-target
```

The pages work with any theme, and you may add them to an existing site. See [generate markdown site](../../usage/generate_markdown_site.md).

### More

See [`swagger generate markdown`](../../usage/generate_markdown.md) for every flag, and
[Templates](../codegen/customization/templates/_index.md) for how overrides work.
