---
title: About documenting your API
date: 2023-01-01T01:01:01-08:00
weight: 60
description: Questions about documenting and serving your API
---
<!-- Questions about the serve UI use-case -->

See [Documenting your API](../../use-cases/docgen/_index.md) for the full picture: `swagger serve`, the docs page of
a generated server, and `swagger generate markdown`.

### API Browser (SwaggerUI/ReDoc) on Generated Servers

**Answer**: a generated server serves its documentation with no extra work:

| Path | Content |
|---|---|
| `{basePath}/docs` | Swagger UI, titled with the spec's `info.title` |
| `/swagger.json` | the spec, as JSON |

With `basePath: /v2`, the UI is at `/v2/docs`. The spec stays at `/swagger.json`.

To serve ReDoc instead, edit `restapi/configure_{name}.go`: replace `api.UseSwaggerUI()` with `api.UseRedoc()`.

Originally from issue [#2401](https://github.com/go-swagger/go-swagger/issues/2401).

### Serving swagger-ui with the API Server

_Use-Case_: I was trying to serve swagger-ui from the generated API Server and
I didn't find a straightforward enough way in the docs.

**Answer**: a generated server serves Swagger UI at `{basePath}/docs`. See the previous answer.

The page loads the Swagger UI scripts from `unpkg.com`, so the browser needs internet access. The server does not
bundle the UI assets.

Originally from issue [#370](https://github.com/go-swagger/go-swagger/issues/370).

### How to serve Swagger UI from a preexisting web app?

_Use-Case_: Does go-swagger provide an `http.HandlerFunc` or other easy method for serving Swagger UI from a preexisting web app?
I want my web app to expose `/swagger-ui`, without using code generation, and without hosting a separate server.

**Answer**: use the `docui` package of `go-openapi/runtime`. It provides `net/http` middlewares that serve
Swagger UI, ReDoc or RapiDoc, and the spec document. See
[Doc UIs & spec serving](https://go-openapi.github.io/runtime/usage/standalone/doc-ui/).

Originally from issues [#1029](https://github.com/go-swagger/go-swagger/issues/1029) and [#976](https://github.com/go-swagger/go-swagger/issues/976).

### How to use swagger-ui cors?

**Answer**: `swagger serve` already sends CORS headers.

For a generated server, add a CORS middleware, such as [`github.com/rs/cors`](https://github.com/rs/cors), in
`setupGlobalMiddleware` of `configure_{name}.go`. That function wraps every request, `/swagger.json` included.
`setupMiddlewares` does not apply to `/swagger.json`.

```go
import "github.com/rs/cors"

func setupGlobalMiddleware(handler http.Handler) http.Handler {
    handleCORS := cors.Default().Handler
    return handleCORS(handler)
}
```

See [Injecting middleware](../../use-cases/codegen/customization/middleware.md).

Originally from issue [#481](https://github.com/go-swagger/go-swagger/issues/481).

### How to serve my UI files?

_Use-Case_: I generated server code using go-swagger with my swagger.yaml file like below.
```cmd
$ swagger generate server --exclude-main -A myapp -t gen -f ./swagger.yaml
```
And I want to add new handler to serve my own UI files.
In this case, is middleware only solution to serve UI files? Or can I add new handler to serve files without middleware?

**Answer**: use a middleware in `setupGlobalMiddleware`. The generated router only knows the paths of the spec, and
returns 404 for any other path before your handlers run.

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") {
			handler.ServeHTTP(w, r)
			return
		}
		http.FileServer(http.Dir("./static")).ServeHTTP(w, r)
	})
}
```

See [Injecting middleware](../../use-cases/codegen/customization/middleware.md).

Originally from issue [#1375](https://github.com/go-swagger/go-swagger/issues/1375).
