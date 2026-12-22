---
title: About documenting your API
date: 2023-01-01T01:01:01-08:00
weight: 60
description: Questions about documenting and serving your API
---
<!-- Questions about the serve UI use-case -->

See [Documenting your API](../../use-cases/docgen/_index.md) for the full picture: `swagger serve`, the docs page of
a generated server, and `swagger generate markdown`.

## The docs page of a generated server

### API Browser (SwaggerUI/ReDoc) on Generated Servers

**Answer**: a generated server serves its documentation with no extra work:

| Path | Content |
|---|---|
| `{basePath}/docs` | Swagger UI, titled with the spec's `info.title` |
| `/swagger.json` | the spec, as JSON |

With `basePath: /v2`, the UI is at `/v2/docs`, and the spec stays at `/swagger.json`. To serve the spec at
`/v2/swagger.json`, see [Serve the docs or the spec at another path](../../use-cases/docgen/_index.md#serve-the-docs-or-the-spec-at-another-path).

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

### How do I set the favicon of the docs page?
_Use-Case_: is there any option to add a favicon? If yes, which file should I edit?

**Answer**: only Swagger UI has a favicon option. Set `Favicon16` and `Favicon32` in `docui.SwaggerUIOptions`
(`github.com/go-openapi/runtime/server-middleware/docui`). Set both: if either is empty, the page uses the default
icons from `unpkg.com`. ReDoc and RapiDoc have no favicon option: give them your own page with `docui.WithUITemplate`.

The generated `api.UseSwaggerUI()` takes no options. Serve your own Swagger UI page in `setupGlobalMiddleware`
instead, at the same path: it answers before the generated one.

```go
import "github.com/go-openapi/runtime/server-middleware/docui"

func setupGlobalMiddleware(handler http.Handler) http.Handler {
	swaggerUI := docui.UseSwaggerUI(
		docui.WithUIBasePath("/api"), // the basePath of your spec
		docui.WithUITitle("My API"),
		docui.WithSwaggerUIOptions(docui.SwaggerUIOptions{
			Favicon16: "/static/favicon-16x16.png",
			Favicon32: "/static/favicon-32x32.png",
		}),
	)

	return swaggerUI(handler)
}
```

The page at `/api/docs` then links your icons. Serve the image files yourself, or use absolute URLs.

See [Doc UIs & spec serving](https://go-openapi.github.io/runtime/usage/standalone/doc-ui/#common-options) on the
runtime doc site.

Originally from issue [#2668](https://github.com/go-swagger/go-swagger/issues/2668).

## Serving docs with `swagger serve`

### Can I generate static docs instead of serving them?
_Use-Case_: I see that I can serve docs. But I don't see any method to generate static files to serve them separately
from the service.

**Answer**: `swagger generate markdown` writes a static document. `swagger serve` and the `/docs` page of a generated
server are not static: they serve a small HTML page that loads ReDoc or Swagger UI from a CDN, and the browser renders
the spec.

```cmd
swagger generate markdown -f ./swagger.yaml --output docs/api.md
```

go-swagger does not export HTML. To host the UI on a static web server, put `swagger.json` next to an HTML page that
loads the UI script and points it at the spec.

See [Generate a markdown document](../../use-cases/docgen/_index.md#generate-a-markdown-document).

Originally from issue [#1634](https://github.com/go-swagger/go-swagger/issues/1634).

### `swagger serve` fails with "no screen found"
_Use-Case_: `swagger serve` fails with `webbrowser: tried to open "http://localhost:39971/docs", no screen found`. I
run it from the docker image, or in a container on Kubernetes.

**Answer**: `swagger serve` opens a browser on the docs page, and a container or a headless host has none. Up to v0.38,
the command stops with this error. Later versions log a warning and serve the docs. With all versions, pass `--no-open`,
and a fixed `--port` that you publish:

```cmd
docker run --rm -p 8080:8080 -v "$PWD:$PWD" -w "$PWD" quay.io/goswagger/swagger \
  serve --no-open --port 8080 ./swagger.yaml
```

The server listens on `0.0.0.0` by default, so the published port reaches it. Open `http://localhost:8080/docs`.

See [Browse a spec with `swagger serve`](../../use-cases/docgen/_index.md#browse-a-spec-with-swagger-serve).

Originally from issues [#1923](https://github.com/go-swagger/go-swagger/issues/1923) and
[#2656](https://github.com/go-swagger/go-swagger/issues/2656).
