---
title: About generating a server
date: 2023-01-01T01:01:01-08:00
weight: 40
description: Questions about generated servers
---
<!-- Questions about server generation -->

See also [Configuring a server](../../use-cases/codegen/server/server-configuration.md),
[Securing a server](../../use-cases/codegen/server/authentication.md),
[Injecting middleware](../../use-cases/codegen/customization/middleware.md) and [About authentication](../faq_auth.md).

## Wiring the server

### My handlers are not called: the server answers "has not yet been implemented"
_Use-Case_: I have just upgraded and noticed that the `configure_xxx.go` file now has `if api.*Handler == nil` guards.
However, `xxx_api.go` sets these handlers to return "operation has not yet been implemented".
I used to simply add my handler into the configure file, but this no longer works as my code isn't called.

**Answer**: the guard never fires. `NewXxxAPI` already sets every handler to the "not implemented" stub, so
`api.XxxHandler == nil` is always false. Assign your handler outside the `if`, or remove the block:

```go
api.TasksListTasksHandler = tasks.ListTasksHandlerFunc(listTasks)
```

See [Assign your handlers](../../use-cases/codegen/server/server-configuration.md#assign-your-handlers).

Originally from issues [#1930](https://github.com/go-swagger/go-swagger/issues/1930) and
[#2380](https://github.com/go-swagger/go-swagger/issues/2380).

### How do I pass dependencies (a database, a logger) to my handlers?
_Use-Case_: I'm trying to avoid globals and pass dependencies into the objects that require them.
The examples mostly land with `NotImplemented` stubs, and `configureAPI` receives only the API.
How do I give a handler its database connection?

**Answer**: make the handlers methods of a struct that holds the dependencies, and assign the methods to the API.
Build that struct in your own `main` (generate with `--exclude-main`), assign the handlers, then call
`server.ConfigureAPI()`. A full example is in
[Give handlers their dependencies](../../use-cases/codegen/server/server-configuration.md#give-handlers-their-dependencies).

Originally from issues [#1412](https://github.com/go-swagger/go-swagger/issues/1412) and
[#1678](https://github.com/go-swagger/go-swagger/issues/1678).

### How to access the API struct inside an operation handler?
_Use-Case_:
my question is how can I access the generated API interface from within an operation handler function?
Can I pass it somehow via context or any other way to do that?

>I created a module like apache access module ACL based on IP address for different URLs.
>Instead of URL for lookup key I decided to use Operation.ID.

**Answer**: the handler does not receive the API. Two ways to reach the matched operation:

- in a middleware installed by `setupMiddlewares`, which runs after routing:
  `middleware.MatchedRouteFrom(r)` returns the route. `route.Operation.ID` is the spec's `operationId`, empty when the
  spec has none: use `route.PathPattern` and `r.Method` then;
- in an authenticator or authorizer: `api.APIAuthorizer` gets the `*http.Request`, so the same call works there.

For dependencies such as a database, see the previous question.

Originally from issue [#661](https://github.com/go-swagger/go-swagger/issues/661).

### How do I pass a value (a logger, a request id) from a middleware to a handler?
_Use-Case_: I would like the middleware to inject a zap logger in the context, that I can later re-use in the handlers.

**Answer**: store it in the request context in the middleware, and read it from `params.HTTPRequest.Context()` in the
handler:

```go
type loggerKey struct{}

func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), loggerKey{}, logger.With(zap.String("path", r.URL.Path)))
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getPets(params pet_operations.GetPetsParams) middleware.Responder {
	log := params.HTTPRequest.Context().Value(loggerKey{}).(*zap.Logger)
	// ...
}
```

Originally from issue [#2406](https://github.com/go-swagger/go-swagger/issues/2406).

### Can I group the handlers of a tag into a single interface?
_Use-Case_: instead of assigning `api.GetV1EntityHandler` and `api.PostV1EntityPathHandler` one by one, I'd like a
single interface for the tag "Entity". Right now I have 50 different routes.

**Answer**: no. Each operation has its own handler interface. Two things help:

- `tags` on operations: each tag gets its own package under `restapi/operations`;
- one struct can implement many handler interfaces. Make its methods the handlers, and assign
  `api.XxxHandler = tag.XxxHandlerFunc(h.Xxx)` for each.

`operationId` sets the handler names: pick short ones.

Originally from issue [#2408](https://github.com/go-swagger/go-swagger/issues/2408).

### Can I remove the `//go:generate` line from `configure_xxx.go`?
_Use-Case_: we would like to disable the creation of the `go:generate` comment. It conflicts with our CI flows.

**Answer**: yes, delete it. `configure_xxx.go` is written once and never overwritten, unless you pass
`--regenerate-configureapi`.

Originally from issue [#2318](https://github.com/go-swagger/go-swagger/issues/2318).

### What are the dependencies required by the generated server?
The code generation process ends with a message indicating package dependencies for your generated code.

The required packages are:
- [`github.com/go-openapi/errors`](https://github.com/go-openapi/errors)
- [`github.com/go-openapi/loads`](https://github.com/go-openapi/loads)
- [`github.com/go-openapi/runtime`](https://github.com/go-openapi/runtime)
- [`github.com/go-openapi/spec`](https://github.com/go-openapi/spec)
- [`github.com/go-openapi/strfmt`](https://github.com/go-openapi/strfmt)
- [`github.com/go-openapi/swag`](https://github.com/go-openapi/swag)
- [`github.com/go-openapi/validate`](https://github.com/go-openapi/validate)

And depending on `--flag-strategy`, a command line flags package:
- [`github.com/jessevdk/go-flags`](https://github.com/jessevdk/go-flags) (default), or
- [`github.com/spf13/pflag`](https://github.com/spf13/pflag), or
- `flag` from the standard library.

See [Build requirements](../../use-cases/codegen/requirements.md).

Originally from issue [#1085](https://github.com/go-swagger/go-swagger/issues/1085).

## Flags

### How to add custom flags?
**Answer**: with the default `--flag-strategy go-flags`, register a flag group in `configureFlags`. See
[Add flags](../../use-cases/codegen/server/server-configuration.md#add-flags).

You may also skip the generation of the main package (`--exclude-main`) and provide your own.
Example: [kv store](https://github.com/go-openapi/kvstore/blob/master/cmd/kvstored/main.go).

Originally from issue [#1036](https://github.com/go-swagger/go-swagger/issues/1036).

### How do I add a `--version` flag?
_Use-Case_: I want to print a version number with the flag `--version`, before the server starts.
If I take the normal route, `--version` fails with:
`the required flags '--tls-certificate' and '--tls-key' were not specified`.

**Answer**: generate with `--exclude-main` and write your own `main`. Check `--version` in `os.Args` before
`parser.Parse()`, print and exit. `configureFlags` and the middleware hooks run too late for this.

Originally from issue [#1831](https://github.com/go-swagger/go-swagger/issues/1831).

### How do you integrate the flag sets of go-swagger and other packages, in particular, glog?
_Use-case_: logger
>I am trying to integrate a package into a go-swagger generated API that is using the `github.com/golang/glog` logger.
>When I initialize the glog logger it appears to shield the flags defined in the go-swagger runtime.

**Answer**: the generated API has a `Logger` field, a function with signature `func(string, ...any)`.
You can set it to any logger that exposes this signature.

_Use-case_: logger flags
>Still having a problem with how and where to initialize glog so that both sets of flags are honored:
>the runtime flags, such as `--tls-certificate` and the glog flags like `-log_dir` and `-stderrthreshold`.

**Answer**: generate the server with `--flag-strategy pflag`, then add the standard library flags in your `main`.
Generate with `--exclude-main` so your `main` is kept.

See also: https://github.com/spf13/pflag#supporting-go-flags-when-using-pflag

```go
import (
    goflag "flag"
    flag "github.com/spf13/pflag"
)

func main() {
    flag.CommandLine.AddGoFlagSet(goflag.CommandLine)
    flag.Parse()
}
```

Originally from issue [#762](https://github.com/go-swagger/go-swagger/issues/762).

## Middleware, routes and errors

### How do I add middleware without editing `configure_xxx.go`?
_Use-Case_: I need to add CORS middleware, such as `github.com/rs/cors`. The docs tell me to modify
`setupMiddlewares()` or `setupGlobalMiddleware()`. Because I regenerate the server on every build, this will not work
for me.

**Answer**: `configure_xxx.go` is not regenerated: your edits stay. If you still prefer to keep it untouched, wrap the
handler yourself in your own `main`, after `server.ConfigureAPI()`:

```go
server.ConfigureAPI()
server.SetHandler(cors.Default().Handler(server.GetHandler()))
```

For one route only, use `api.AddMiddlewareFor(method, path, builder)`.

Originally from issue [#2259](https://github.com/go-swagger/go-swagger/issues/2259).

### How do I serve routes that are not in the spec?
_Use-Case_: we want to introduce additional paths and handlers without disturbing the swagger spec.

**Answer**: the generated router returns 404 for any path not in the spec. Dispatch your extra paths in
`setupGlobalMiddleware`, before the generated handler:

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthz)
	mux.Handle("/", handler) // everything else goes to the API

	return mux
}
```

Originally from issue [#2712](https://github.com/go-swagger/go-swagger/issues/2712).

### How do I set a timeout on requests?
_Use-Case_: if the server cannot get the database response in a certain amount of time, I want it to return an error.
I call `context.WithTimeout` in `setupMiddlewares`, but how do I use the cancel function?

**Answer**: a context deadline does not stop your handler. The handler must pass `params.HTTPRequest.Context()` to its
database calls, which then fail with `context.DeadlineExceeded`. Return an error response when they do.

For a hard limit on the whole request, wrap the handler with `http.TimeoutHandler` in `setupGlobalMiddleware`. To limit
reads and writes on the connection, set `ReadTimeout` and `WriteTimeout` in `configureServer`, or use the generated
`--read-timeout` and `--write-timeout` flags.

Originally from issue [#1644](https://github.com/go-swagger/go-swagger/issues/1644).

### How do I change the error format?
_Use-Case_: is there any code sample to override the `ServeError` function in `configure_xxx.go`, to change the error
messages?

**Answer**: assign your own function to `api.ServeError` in `configureAPI`. It has the signature
`func(http.ResponseWriter, *http.Request, error)`. Start from a copy of `errors.ServeError` in
[`github.com/go-openapi/errors`](https://github.com/go-openapi/errors/blob/master/api.go): it unwraps the error types
the runtime raises (`*errors.CompositeError`, `*errors.MethodNotAllowedError`, `errors.Error`).

`ServeError` handles the errors raised before your handler runs: routing, authentication, validation. Errors from your
handler are responses: declare them in the spec and return the generated responder. See
[Errors](../../use-cases/codegen/server/server-configuration.md#errors).

Originally from issue [#1651](https://github.com/go-swagger/go-swagger/issues/1651).

### How do I set headers, or handle validation errors, for one operation only?
_Use-Case_: I cannot define specific HTTP headers (CORS, caching) for every service individually, since I have no
access to the HTTP response in the handler. And I want to handle parameter validation failures differently for each
service.

**Answer**: for headers, declare them in the spec under the response: the generated responder gets a setter, such as
`NewGetPetsOK().WithXExpires(...)`. For headers not in the spec, use
`api.AddMiddlewareFor(method, path, builder)`, which wraps a single route.

Validation errors go through `api.ServeError`. Inside it, `middleware.MatchedRouteFrom(r)` returns the matched route,
so `route.Operation.ID` (the spec's `operationId`) or `route.PathPattern` tells you which operation failed.

Originally from issue [#2102](https://github.com/go-swagger/go-swagger/issues/2102).

### Can I override how parameters are bound and validated?
_Use-Case_: please show me how to override `BindRequest` in `xxx_parameters.go`, because I want to implement my own
validation process.

**Answer**: `BindRequest` is generated from the `serverParameter` template. Copy
`generator/templates/server/parameter.gotmpl`, edit it, and pass its directory with `--template-dir`. See
[Customizing templates](../../use-cases/codegen/customization/templates/templates.md).

To add checks on top of the generated ones, keep the template and validate in your handler.

Originally from issue [#2820](https://github.com/go-swagger/go-swagger/issues/2820).

### Can I use another router than the generated one?
_Use-Case_: the generated server looks tightly coupled with the denco router. Can I use some other server and still
use this tool for routes and validation?

**Answer**: yes. Each operation is a plain `http.Handler`, with binding, validation and authentication.
`api.HandlerFor(method, path)` returns it, for a spec path such as `/pets/{id}`. Mount it in any `net/http` router:

```go
_ = api.Serve(nil) // builds the routes the operation handlers rely on

getPets, _ := api.HandlerFor("GET", "/pets")
mux := http.NewServeMux()
mux.Handle("GET /api/pets", getPets)
```

Call `api.Serve(nil)` first: without it, the handler panics on the first request. The handler still matches the
request against the spec to read path parameters, so mount it at `basePath` plus the spec path.

Originally from issue [#1594](https://github.com/go-swagger/go-swagger/issues/1594).

### How to serve two or more swagger specs from one server?
_Use-case_: I want a go-swagger generated server to serve 2 swagger specs that have no overlap on paths.
The built-in `server.go` template Server struct, by having exactly one API & handler, appears to prevent this.

**Suggestions**:
1. Use `swagger mixin` to merge the specs into a single one.
2. Write a top-level spec that includes the two others with `$ref`, and use `swagger flatten` on it.
3. Generate both servers with `--exclude-main` and write your own `main`. It mounts each `api.Serve(nil)` under its own
   path.

Originally from issue [#1005](https://github.com/go-swagger/go-swagger/issues/1005). *(comes with a sample main.go for
spec composition)*.

## Media types

### How do I accept any content type?
_Use-Case_: I'm trying to define an endpoint that accepts any arbitrary Content-Type as input.
I am stumped on the correct way to make `ByteStreamConsumer` the default consumer.

**Answer**: list the media types you accept in `consumes`. The generated server wires a consumer for each one:

```yaml
consumes:
  - application/zip
  - application/x-zip-compressed
  - application/octet-stream
```

`consumes: ["*/*"]` does not work today: the request passes the `Content-Type` check, then fails with
`500 no consumer registered for application/zip`. Registering a consumer, under `*/*` or under the concrete media type,
does not change this. This is a defect in the runtime.

Originally from issues [#1086](https://github.com/go-swagger/go-swagger/issues/1086) and
[#2267](https://github.com/go-swagger/go-swagger/issues/2267).

### How do I choose the response format from a query parameter?
_Use-Case_: I'd like my API to respond in both json and xml, depending on a query parameter.
The producer is set by the `WriteResponse` function, but how do I pass a producer to it?

**Answer**: the server picks the producer from the `Accept` header, among the operation's `produces`. Rewrite `Accept`
from the query parameter in `setupGlobalMiddleware`:

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("format") == "xml" {
			r.Header.Set("Accept", "application/xml")
		}
		handler.ServeHTTP(w, r)
	})
}
```

The operation must list both `application/json` and `application/xml` in `produces`.

Originally from issue [#1389](https://github.com/go-swagger/go-swagger/issues/1389).

### How do I return a file?
_Use-Case_: I'd like an API to respond with a file. The response schema is `type: file`, and the generated `Payload` is
an `io.ReadCloser`. Is there any example showing how to use it?

**Answer**: open the file and pass it as the payload:

```go
f, err := os.Open(path)
if err != nil {
	return files.NewGetDownloadFileNotFound()
}

return files.NewGetDownloadFileOK().WithPayload(f)
```

The operation must produce a binary media type, such as `application/octet-stream`. With `application/json`, the JSON
producer encodes the `*os.File` as `{}`.

Originally from issue [#2262](https://github.com/go-swagger/go-swagger/issues/2262).

### My error response panics when the operation produces CSV or binary
_Use-Case_: I return a file (`text/csv`) for 200 OK, and JSON for errors. When I return a 400 error, I get:
`http: panic serving: csv producer has not yet been implemented`.

**Answer**: every response of an operation, errors included, goes through the producer negotiated from the request's
`Accept` header among the operation's `produces`. Two fixes:

- register a producer for every media type in `produces`: `api.RegisterProducer("text/csv", myCSVProducer)`;
- write the error with an explicit producer, whatever was negotiated:

```go
return middleware.ResponderFunc(func(w http.ResponseWriter, _ runtime.Producer) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = runtime.JSONProducer().Produce(w, &models.Error{Message: "bad request"})
})
```

An operation-level `produces` replaces the global one: add `application/json` to it if some responses are JSON.

Originally from issues [#2275](https://github.com/go-swagger/go-swagger/issues/2275) and
[#2290](https://github.com/go-swagger/go-swagger/issues/2290).

### Support streaming responses
_Use-Case_: Docker client expects a stream of JSON structs from daemon to show a progress bar, as in:
```cmd
curl -i -X POST http://IP:PORT/images/create?fromImage=alpine&tag=latest
```
*How could I write a server providing a streaming response?*

**Answer**: handlers return a `middleware.Responder`:

```go
type Responder interface {
    WriteResponse(http.ResponseWriter, runtime.Producer)
}
```

Return a `middleware.ResponderFunc`, a `func(http.ResponseWriter, runtime.Producer)`, and write to the
`http.ResponseWriter` as the data comes. Call `Flush` on it (through `http.NewResponseController`) after each chunk.

Originally from issue [#305](https://github.com/go-swagger/go-swagger/issues/305).

## Templates

### Use go-swagger to generate different client or servers
_Use-Case_:
I am using go-swagger to generate some part of a server application automatically
and I would love to reuse our code by transforming the code in go templates.

**Answer**: you can provide your own templates for go-swagger.

The client and server generators allow you to specify a directory on disk to add custom templates: `--template-dir`.
A template with the same name as a built-in one replaces it.

Here are some docs: [Code generation templates](../../use-cases/codegen/customization/templates/_index.md).

>In VIC they do this: https://github.com/vmware/vic/tree/master/lib/apiservers/templates

*Wouldn't this generate roughly the same structure of the server?*

>I don't want to change minor details, I want to have code that looks totally different
>(but only for the server part, models and clients are more than okay) while using code the parsing and validation from go-swagger.
>This means different number of files and different functionalities.

**Answer**: the config file sets which templates run and which files they write: see
[Template layout](../../use-cases/codegen/customization/templates/template_layout.md). Templates can generate
artifacts in other languages than Go.

`go-openapi` and `go-swagger` are a _toolkit_. The `swagger` command line and standard templates cover general
purpose use-cases.

### OAuth authentication does not redirect to the authorization server
_Use-Case_: oauth2 accessCode flow does not redirect to the authorization server.

> In my understanding, if the accessCode flow is used for oauth2 securitydefinition, the generated server could
> redirect the authentication to the oauth2 server, e.g., https://accounts.google.com/o/oauth2/v2/auth.
> However, my generated code does not perform the redirection.

**Answer**: the generated server does not implement the OAuth2 flow. It only checks the bearer token on each request,
with the `api.XxxAuth` function you provide. Add the login and callback routes yourself. See the runtime example
[OAuth2 access code](https://go-openapi.github.io/runtime/usage/examples/auth/oauth2-access-code/).
