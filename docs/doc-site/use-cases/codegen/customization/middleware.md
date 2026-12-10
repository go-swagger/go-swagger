---
title: Injecting middleware
description: Customizing your server with middleware.
weight: 30
---
## Build Your Own middleware

`go-swagger` relies on `net/http` as its base abstraction.

You can reuse _any_ middleware that follows the standard `func(http.Handler) http.Handler` pattern.

<!--more-->

Many projects provide middleware libraries for logging, metrics, rate limiting or CORS. go-swagger does not ship
its own: it serves your spec.

The server takes care of a number of things when a request arrives:

* routing
* authentication
* input validation
* content negotiation
* parameter and body binding

If you're unfamiliar with the concept of golang net/http middlewares you can read up on it here:
[Making and Using HTTP Middleware](https://www.alexedwards.net/blog/making-and-using-middleware)

The server also serves the spec document at `/swagger.json`, and the docs UI at `{basePath}/docs`. To move them, see
[Serve the docs or the spec at another path](../../docgen/_index.md#serve-the-docs-or-the-spec-at-another-path).

### Add middleware

The generated server has 3 places to add middleware. They match the lifecycle of a request. You find them in
`restapi/configure_{name}.go`.

The first one is `setupGlobalMiddleware`. It wraps everything the server serves, `/swagger.json` and `/docs`
included, and runs before routing.

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return handler
}
```

The second one is `setupMiddlewares`. It wraps each operation handler: it runs after routing, and before
authentication, binding and validation. It does not apply to `/swagger.json`, `/docs`, or to requests that match no
route (404, 405).

```go
func setupMiddlewares(handler http.Handler) http.Handler {
	return handler
}
```

The third one adds a middleware to one operation, by HTTP method and path. Call `api.AddMiddlewareFor` in
`configureAPI`:

```go
func configureAPI(api *operations.PetstoreAPI) http.Handler {
	// ... assign every handler first

	api.AddMiddlewareFor("GET", "/pets", customMiddlewareFunc)

	return setupGlobalMiddleware(api.Serve(setupMiddlewares))
}
```

The path is the path of the spec, without `basePath`. `AddMiddlewareFor` builds the handler table from the handlers
assigned at that point: assign every handler before you call it. A handler assigned later is ignored.

Use the global middleware for panic handling, request logging and metrics. Use `setupMiddlewares` when the middleware
needs the matched route: `middleware.MatchedRouteFrom(r)` returns it.

#### Add logging and panic handling

A very common requirement for HTTP APIs is to include some form of logging. Another one is to handle panics from your
API requests. This example uses the community middleware [recovr](https://github.com/dre1080/recovr) to catch panics.

```go
import "github.com/dre1080/recovr"

func setupGlobalMiddleware(handler http.Handler) http.Handler {
	recovery := recovr.New()
	return recovery(handler)
}
```

Middleware that follows the `net/http` pattern can be used directly. You can also write a small adapter for
framework-specific behavior. For example, this request logger uses only the standard library:

```go
func logRequest(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		handler.ServeHTTP(w, r)
		log.Printf("%s %s completed in %s", r.Method, r.URL.Path, time.Since(started))
	})
}

func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return logRequest(handler)
}
```

You can compose these middlewares into a stack using functions.

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	handlePanic := recovr.New()

	return handlePanic(logRequest(handler))
}
```

#### Log responses

To see the response, wrap the `http.ResponseWriter` before you call the next handler. Do not write the wrapper by
hand: a plain struct that embeds `http.ResponseWriter` hides `http.Flusher`, `http.Hijacker` and `io.ReaderFrom`, so
streaming and websockets break. Use [`github.com/felixge/httpsnoop`](https://github.com/felixge/httpsnoop): it keeps
the interfaces the original writer has.

`httpsnoop.CaptureMetrics` returns the status code, the number of bytes written and the duration:

```go
import "github.com/felixge/httpsnoop"

func logResponse(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m := httpsnoop.CaptureMetrics(handler, w, r)
		log.Printf("%s %s -> %d %s (%d bytes in %s)",
			r.Method, r.URL.Path, m.Code, http.StatusText(m.Code), m.Written, m.Duration)
	})
}
```

To log the body, hook `Write` with `httpsnoop.Wrap` and copy what goes through. The copy stays in memory: cap its
size.

```go
const maxLoggedBody = 4096

func logResponseBody(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body bytes.Buffer
		code := http.StatusOK

		ww := httpsnoop.Wrap(w, httpsnoop.Hooks{
			WriteHeader: func(next httpsnoop.WriteHeaderFunc) httpsnoop.WriteHeaderFunc {
				return func(c int) {
					code = c
					next(c)
				}
			},
			Write: func(next httpsnoop.WriteFunc) httpsnoop.WriteFunc {
				return func(b []byte) (int, error) {
					if room := maxLoggedBody - body.Len(); room > 0 {
						body.Write(b[:min(len(b), room)])
					}
					return next(b)
				}
			},
		})

		handler.ServeHTTP(ww, r)
		log.Printf("%s %s -> %d: %s", r.Method, r.URL.Path, code, body.String())
	})
}
```

Install these in `setupGlobalMiddleware`. If you also compress responses, put the logger inside the compression
middleware, so it sees the uncompressed body: `compress(logResponse(handler))`.

#### Run code before and after a request

Code before `next.ServeHTTP(w, r)` runs before the request is handled. Code after it runs once the handler has
written the response. This middleware opens a database transaction, passes it to the handler in the request context,
and commits it or rolls it back depending on the status code:

```go
type txKey struct{}

func withTx(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// before: open a transaction and hand it to the handler
		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		ctx := context.WithValue(r.Context(), txKey{}, tx)

		m := httpsnoop.CaptureMetrics(next, w, r.WithContext(ctx))

		// after: the response is already sent
		if m.Code < http.StatusBadRequest {
			err = tx.Commit()
		} else {
			err = tx.Rollback()
		}
		if err != nil {
			log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		}
	})
}
```

Install it in `setupMiddlewares`, so it runs only for operations:

```go
func setupMiddlewares(handler http.Handler) http.Handler {
	return withTx(db, handler)
}
```

The handler reads the transaction from `params.HTTPRequest.Context().Value(txKey{})`.

The handler has written the response before the commit runs. If the commit fails, the client has already received a
success status. When the client must see a failed commit, commit in the handler instead, before you return the
responder.

#### Add rate limiting

You can also add rate limiting in a similar way. Let's say we just want to rate limit the valid requests to our swagger
API. To do so we could use [tollbooth](https://github.com/didip/tollbooth).

```go
import (
	"github.com/didip/tollbooth/v8"
	"github.com/didip/tollbooth/v8/limiter"
)

func setupMiddlewares(handler http.Handler) http.Handler {
	lmt := tollbooth.NewLimiter(1, nil) // 1 request per second
	lmt.SetIPLookup(limiter.IPLookup{Name: "RemoteAddr"})

	return tollbooth.LimitHandler(lmt, handler)
}
```

Behind a proxy, set `Name` to the header the proxy sets, such as `X-Real-IP`.

#### Add middleware to certain routes

You can add standard `net/http` middleware to certain routes.

```go
func myMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// do some middleware logic here
		handler.ServeHTTP(w, r)
	})
}

// in configureAPI, after the handlers are assigned
api.AddMiddlewareFor("POST", "/example", myMiddleware)
```
