---
title: About testing
date: 2023-01-01T01:01:01-08:00
weight: 70
description: Questions about testing a generated API
---
<!-- Questions about testing -->

See also [Configuring a server](../use-cases/codegen/server/server-configuration.md) and
[Generating a client](../use-cases/codegen/client/client.md).

## API testing

### Any suggestions how to leverage the generated client for benchmarking the API?
_Use-Case_: I want to benchmark the throughput and latency of different API calls.

>I can think of using the go testing/benchmarking framework and hand role the API calls, or I can leverage the generated client and augment it with a benchmarking framework.

*What have others done?*

**Answer**: the toolkit does not generate tests or benchmarks. Use the generated client in a Go benchmark
(`func BenchmarkXxx(b *testing.B)`) against a running server, or against the handler of the previous question served
with `httptest.NewServer`.

Originally from issue [#787](https://github.com/go-swagger/go-swagger/issues/787).

### Using httptest
_Use-Case_: I would like to use httptest for testing my handlers.
Go-swagger provides a Server, but not a configured handler.

**Answer**: build the handler as the generated `main` does, and ask the server for it with `GetHandler`. The test
can live in any package that imports `restapi`, so there is no import cycle:

```go
func TestListPets(t *testing.T) {
	spec, err := loads.Analyzed(restapi.SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	api := operations.NewPetstoreAPI(spec)
	// assign the handlers under test, or let configureAPI assign them
	server := restapi.NewServer(api)
	server.ConfigureAPI() // runs configureAPI and the middleware of configure_{name}.go

	ts := httptest.NewServer(server.GetHandler())
	defer ts.Close()

	res, err := http.Get(ts.URL + "/api/v1/pets")
	// ...
}
```

`GetHandler` returns `nil` until `ConfigureAPI` has run.

To call the handler with the generated client and no listener, see
[Can the client call the server in the same process?](#can-the-client-call-the-server-in-the-same-process).

**Hint**: you don't need httptest to test a handler.
A handler is a function from parameters to a responder.
The responder knows how to write itself to a `http.ResponseWriter`, and that part is generated.
So to test a handler, test just your code.

To test the AddOne operation from the todo list example, there are 2 functions involved in the implementation.

The first function uses the data from the request to write the todo item to a store. Test it separately.
```go
func addItem(item *models.Item) error {
    if item == nil {
        return errors.New(500, "item must be present")
    }

    itemsLock.Lock()
    defer itemsLock.Unlock()

    newID := newItemID()
    item.ID = newID
    items[newID] = item

    return nil
}
```

Then there is the actual handler:

```go
todos.AddOneHandlerFunc(func(params todos.AddOneParams) middleware.Responder {
    if err := addItem(params.Body); err != nil {
        return todos.NewAddOneDefault(500).WithPayload(&models.Error{Code: 500, Message: swag.String(err.Error())})
    }
    return todos.NewAddOneCreated().WithPayload(params.Body)
})
```
To test this second function, call it with a set of parameters and check the type of the responder it returns.

Originally from issue [#719](https://github.com/go-swagger/go-swagger/issues/719).

### Can the client call the server in the same process?
_Use-Case_: I want to test my server through the generated client, without starting a listener. Or one program is
both the client and the server of an API, and calls itself with the same code as a remote instance.

**Answer**: yes, with go-openapi/runtime v0.36.0 or later. Set `InProcessTransport` as the transport of the client,
with the handler of the server:

```go
spec, err := loads.Analyzed(restapi.SwaggerJSON, "")
if err != nil {
	t.Fatal(err)
}
server := restapi.NewServer(operations.NewPetstoreAPI(spec))
server.ConfigureAPI()

rt := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
rt.Transport = httptransport.InProcessTransport(server.GetHandler())
c := apiclient.New(rt, strfmt.Default)

res, err := c.Pets.ListPets(pets.NewListPetsParams())
```

The calls are still HTTP calls: the client encodes each request, and the server binds and validates it. Streamed
responses work. The handler's request has no TLS state, so client certificate authentication fails. See the
[limitations](https://go-openapi.github.io/runtime/usage/client/transport/#in-process-calls--inprocesstransport).

Originally from issues [#279](https://github.com/go-swagger/go-swagger/issues/279) and
[#444](https://github.com/go-swagger/go-swagger/issues/444).

### How do I serve the API over another protocol?
_Use-Case_: requests reach my program over something other than HTTP, such as a message queue or an RPC framework. I
want to route them to the generated handlers.

**Answer**: the generated server is an `http.Handler`. Build an `*http.Request` from each message, call the handler,
and read the response from an `httptest.ResponseRecorder`:

```go
// dispatch serves one message with the handler of the generated server.
func dispatch(ctx context.Context, handler http.Handler, method, path string, body []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec.Code, rec.Body.Bytes(), nil
}
```

Get the handler with `server.GetHandler()`, as in the questions above. The path includes `basePath`. The recorder
keeps the whole response in memory until the handler returns. For a streamed response, pass your own
`http.ResponseWriter` instead.

Originally from issue [#279](https://github.com/go-swagger/go-swagger/issues/279).

### How do I check a request and a response against the spec?
_Use-Case_: I have the JSON of a request and of its response, and want to validate both against a Swagger file, as
`swagger-tools` or `sway` do in Node.js: give the path, let the library find the operation, and get a list of
validation errors.

**Answer**: no single call does this, but the go-openapi packages provide the parts:

- `middleware.Context.LookupRoute` (`github.com/go-openapi/runtime/middleware`) finds the operation of a request;
- `Context.BindAndValidate` validates the request: path, query, headers and body;
- `validate.AgainstSchema` (`github.com/go-openapi/validate`) validates the response body against the schema of the
  response.

```go
// checker finds the operation of a request and validates the request and
// the response body against the spec.
type checker struct {
	ctx *middleware.Context
}

func newChecker(specPath string) (*checker, error) {
	doc, err := loads.Spec(specPath)
	if err != nil {
		return nil, err
	}
	doc, err = doc.Expanded() // resolve $ref so schemas stand alone
	if err != nil {
		return nil, err
	}

	// the router only knows operations with a handler: register a no-op one for each
	api := untyped.NewAPI(doc)
	noop := runtime.OperationHandlerFunc(func(any) (any, error) { return nil, nil })
	for method, paths := range doc.Analyzer.Operations() {
		for path := range paths {
			api.RegisterOperation(method, path, noop)
		}
	}

	ctx := middleware.NewContext(doc, api, nil)
	_ = ctx.RoutesHandler(nil) // builds the router used by LookupRoute

	return &checker{ctx: ctx}, nil
}

func (c *checker) checkRequest(r *http.Request) (*middleware.MatchedRoute, error) {
	route, ok := c.ctx.LookupRoute(r)
	if !ok {
		return nil, fmt.Errorf("%s %s: no operation in the spec", r.Method, r.URL.Path)
	}
	_, _, err := c.ctx.BindAndValidate(r, route)

	return route, err
}

func (c *checker) checkResponse(route *middleware.MatchedRoute, status int, body []byte) error {
	resp, ok := route.Operation.Responses.StatusCodeResponses[status]
	if !ok {
		if route.Operation.Responses.Default == nil {
			return fmt.Errorf("status %d is not in the spec", status)
		}
		resp = *route.Operation.Responses.Default
	}
	if resp.Schema == nil {
		return nil
	}
	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	return validate.AgainstSchema(resp.Schema, data, strfmt.Default)
}
```

Rebuild an `*http.Request` from your recorded request with `httptest.NewRequest`, and set its `Content-Type`.
The path includes `basePath`. Errors list every failure, such as `id in path should be greater than or equal to 1`
or `tag in body should be one of [cat dog]`.

`ctx.RoutesHandler(nil)` is there for its side effect. `NewContext` with a `nil` router builds the router later, when
the handler is built: `LookupRoute` on a fresh context panics with a nil pointer dereference.

This checks the response body only. Response headers are not checked.

Originally from issue [#1738](https://github.com/go-swagger/go-swagger/issues/1738).

### How do I read a spec to drive API tests?
_Use-Case_: I want to parse the swagger file, get the url, body and method of each operation, send a request, and check
the response against the spec.

**Answer**: load the spec with `go-openapi/loads`. `doc.Analyzer` (from `go-openapi/analysis`) lists the operations,
and `doc.Spec()` gives the full `spec.Swagger` document:

```go
doc, err := loads.Spec("swagger.yaml")
if err != nil {
	log.Fatal(err)
}
for method, paths := range doc.Analyzer.Operations() {
	for path, op := range paths {
		fmt.Println(method, doc.BasePath()+path, op.ID)
	}
}
```

To check the response, use the checker of the previous question. To send typed requests, generate a client and drive
it from your tests.

Originally from issue [#2097](https://github.com/go-swagger/go-swagger/issues/2097).
