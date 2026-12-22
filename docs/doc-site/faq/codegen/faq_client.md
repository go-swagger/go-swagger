---
title: About generating a client
weight: 20
description: Questions about generated clients
---
<!-- Questions about client generation -->

See also [Generating a client](../../use-cases/codegen/client/client.md) and the
[client runtime documentation](https://go-openapi.github.io/runtime/usage/client/transport/).
For credentials, see [About authentication](../faq_auth.md).

## Error responses

### How do I get the payload of an error response?
_Use-Case_: an API returns useful messages when something is off, and as far as I can tell I can only get those
messages from `Error()`. I tried a type switch on `*models.ErrorResponse`, and it does not compile:
`err (variable of type error) cannot have dynamic type *models.ErrorResponse (missing method Error)`.

**Answer**: every response the spec declares has its own generated type, and the non-2xx ones implement `error`.
Switch on the response type, not on the model: `*user.GetUserBadRequest` for a 400, `*user.GetUserDefault` for
`default`. The model is in its `Payload`:

```go
_, err := c.User.GetUser(user.NewGetUserParams().WithUserID(id))
var badRequest *user.GetUserBadRequest
if errors.As(err, &badRequest) {
	log.Println(badRequest.Payload.Message)
}
```

See [Handle error responses](../../use-cases/codegen/client/client.md#handle-error-responses).

Originally from issues [#1544](https://github.com/go-swagger/go-swagger/issues/1544) and
[#2861](https://github.com/go-swagger/go-swagger/issues/2861).

### How do I handle the same error from every operation?
_Use-Case_: every operation of my API refers to `#/responses/Forbidden`. The client has a `GetFooForbidden`, a
`GetBarForbidden`, and so on: one type per operation. I don't want one `errors.As` per operation.

**Answer**: match an interface instead of a type. Each response type has `Code()`, and `GetPayload()` when it has a
body. When the shared response refers to a definition, every operation's response returns the same model:

```go
// apiError matches every error response whose payload is a models.Error.
type apiError interface {
	error
	Code() int
	GetPayload() *models.Error
}

var e apiError
if errors.As(err, &e) {
	log.Printf("%d: %s", e.Code(), e.GetPayload().Message)
}
```

This needs the payload in `definitions`. An inline schema in a shared response becomes one body type per operation,
such as `GetFooForbiddenBody` and `GetBarForbiddenBody`, with no common type. Move the schema to `definitions` and
refer to it.

Response headers are fields, with no getter, so an interface cannot reach them.

Originally from issue [#3126](https://github.com/go-swagger/go-swagger/issues/3126).

### How do I read the body of a response the spec does not declare?
_Use-Case_: only the `200` response is defined in my spec. On a 401, I get a `runtime.APIError`. `Code()` and
`Message()` work, but reading `Body()` fails with `http: read on closed response body`. The server may answer with
`application/json`, `text/plain` or `text/html`, and I cannot list every status in the spec.

**Answer**: the runtime closes the body when the operation method returns, so the `runtime.ClientResponse` in
`APIError.Response` has no body left to read. Two ways out:

- declare the status, or a `default` response with a schema. The generated reader then decodes the body into the
  `Payload` of a generated error type;
- read the body before it is closed: pass a `ClientOption` that wraps the generated reader and copies the body into
  `APIError.Response`. The option is `keepErrorBody` in
  [Read the body of an undeclared response](../../use-cases/codegen/client/client.md#read-the-body-of-an-undeclared-response).

`DEBUG=1` prints the full response, body included.

Originally from issue [#1470](https://github.com/go-swagger/go-swagger/issues/1470).

### A proxy in front of the API returns an error, and I get an unmarshal error instead
_Use-Case_: when the service is not running, the Kubernetes proxy returns an error. The generated client parses that
body as if it came from the service, and returns
`json: cannot unmarshal object into Go struct field APIStatus.details of type []*run_model.ProtobufAny`.
The original error is hidden.

**Answer**: the client cannot tell the proxy from the service. Your `default` response says that every non-200
answer has the `apiStatus` schema, so the client decodes the proxy body with it. If the proxy sends other bodies,
declare its status codes (for example `502` and `503`) with their own schema, or with `type: string` for a text or
HTML body.

To see the raw response while you debug, set `DEBUG=1`, or wrap the transport in your own `http.RoundTripper`. Call the
wrapped transport first: the `*http.Response` it returns has the status, headers and body before the client
decodes them.

Originally from issue [#1762](https://github.com/go-swagger/go-swagger/issues/1762).

### My `302` response has no response object
_Use-Case_: an endpoint returns `302` with a `Location` header. I cannot reach that header from the generated client.

**Answer**: Go's `http.Client` follows redirects. The client returns the response from the final URL, and never
sees the `302`. To stop at the `302`, give the runtime an `http.Client` whose `CheckRedirect` returns
`http.ErrUseLastResponse`:

```go
noFollow := &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}
rt := httptransport.NewWithClient(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes, noFollow)
c := apiclient.New(rt, strfmt.Default)

_, err := c.Users.Redirect(users.NewRedirectParams())
var found *users.RedirectFound
if errors.As(err, &found) {
	fmt.Println(found.Location)
}
```

The generated client returns every non-2xx response as an `error`, so the `302` comes back as `*users.RedirectFound`.
Declared headers, such as `Location`, are fields of that type. If the `Location` marks a success, use `201` instead:
the client returns it as the success value.

Originally from issue [#2344](https://github.com/go-swagger/go-swagger/issues/2344).

### Why do I get "cannot decode text into ..." or "... is not supported by the TextConsumer"?
_Use-Case_: on a `400` response, or on a `200` from my test server, the client fails with
`consume "text/plain" response (status 200): text consumer: cannot decode text into *models.ErrorResponse`.
Older runtimes print `&{} (*models.ErrorResponse) is not supported by the TextConsumer, can be resolved by supporting
TextUnmarshaler interface`.

**Answer**: the client picks the consumer from the `Content-Type` of the response, not from `produces`. The server
answered `text/plain`, so the text consumer got the body. It fills only a `*string` or an `encoding.TextUnmarshaler`,
and fails on a struct, a slice or a map. An empty `text/plain` body does not fail: the payload stays empty. The JSON
in the body may be correct: the client never parsed it.

There are two cases:

- the spec says `produces: [application/json]`, and the server sends `text/plain`. Fix the server so it sends
  `Content-Type: application/json`. Mock servers often forget it: with `ghttp`, use
  `ghttp.RespondWithJSONEncodedPtr`;
- the spec says `produces: [text/plain]`, but the server sends JSON under that media type. Fix the spec: add
  `application/json` to `produces`. `swagger generate` warns about it:
  `warning: operation "getItems" produces only text/plain, which cannot decode the object, array or map schema of
  response(s) 200`. It warns the same way about an object body parameter under `consumes: [text/plain]`: the
  generated server cannot decode that body.

If you cannot fix the server, decode `text/plain` as JSON on your side:

```go
rt := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
rt.Consumers["text/plain"] = runtime.JSONConsumer()
```

`DEBUG=1` shows the `Content-Type` the server sent.

Originally from issues [#1787](https://github.com/go-swagger/go-swagger/issues/1787),
[#1929](https://github.com/go-swagger/go-swagger/issues/1929) and
[#2135](https://github.com/go-swagger/go-swagger/issues/2135).

## Media types, uploads and downloads

### The client fails with `no consumer: "image/png"`
_Use-Case_: we answer with binary data and set the `Content-Type` from the data: `image/png`, `image/jpeg`. curl and
browsers are happy, but the generated client fails with `no consumer: "image/png"`.

**Answer**: the transport has a fixed set of consumers, keyed by media type. Add yours in your own code, without
editing the generated code:

```go
rt := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
rt.Consumers["image/png"] = runtime.ByteStreamConsumer()
rt.Consumers["*/*"] = runtime.ByteStreamConsumer() // catch-all, used when no other entry matches
c := apiclient.New(rt, strfmt.Default)
```

Declare the response as `type: file` (or `type: string, format: binary`): the operation method then takes an
`io.Writer`. See [Download a file](../../use-cases/codegen/client/client.md#download-a-file).

Originally from issue [#1244](https://github.com/go-swagger/go-swagger/issues/1244).

### How do I download a file (zip, text) with the generated client?
_Use-Case_: the server returns `application/x-zip-compressed`. I registered `runtime.JSONConsumer()` for it and got
`invalid character 'P' looking for beginning of value`. With a `text/plain` file, passing a `bytes.Buffer` as the
writer fails with `cannot decode text into *bytes.Buffer` (older runtimes: `(*bytes.Buffer) is not supported by the
TextConsumer`).

**Answer**: register `runtime.ByteStreamConsumer()` for the media type the server sends. It copies the body into the
`io.Writer` you pass to the operation method. The JSON consumer tries to parse the zip, and the text consumer cannot
write to an `io.Writer`:

```go
rt.Consumers["application/x-zip-compressed"] = runtime.ByteStreamConsumer()
rt.Consumers["text/plain"] = runtime.ByteStreamConsumer()
```

Declare `Content-Disposition` as a response header: the generated response gets a `ContentDisposition` field, from
which you take the file name. See [Download a file](../../use-cases/codegen/client/client.md#download-a-file).

Originally from issues [#2185](https://github.com/go-swagger/go-swagger/issues/2185) and
[#2851](https://github.com/go-swagger/go-swagger/issues/2851).

### How do I upload a file?
_Use-Case_: my server consumes `multipart/form-data` and has a field of type `file`. How do I pass a file from the Go
client?

**Answer**: declare a `formData` parameter with `type: file`, and `consumes: [multipart/form-data]`. The generated
parameter is a `runtime.NamedReadCloser`: pass an `*os.File`, or wrap a reader with
`runtime.NamedReader("notes.txt", r)`. See [Upload a file](../../use-cases/codegen/client/client.md#upload-a-file).

Originally from issue [#2295](https://github.com/go-swagger/go-swagger/issues/2295).

### The server rejects the `Accept` header. Can I send none?
_Use-Case_: the API returns `406` if I send any `Accept` header. When I leave out `consumes` and `produces`, the
generated code has `ProducesMediaTypes: []string{""}`.

**Answer**: the generator no longer emits `[""]`. Without `consumes` or `produces`, it uses `--default-consumes` and
`--default-produces`, which both default to `application/json`. To send no `Accept` header, clear the produced media
types with a `ClientOption`:

```go
func noAccept(op *runtime.ClientOperation) {
	op.ProducesMediaTypes = nil
}

resp, err := c.Operations.Abc(operations.NewAbcParams(), noAccept)
```

When the operations of a package declare more than one media type, the package also has `WithAccept(mime)` and
`WithContentType(mime)` options to force these headers.

Originally from issue [#1894](https://github.com/go-swagger/go-swagger/issues/1894).

### Compressed responses: `invalid character '\x1f' looking for beginning of value`
_Use-Case_: I added `Accept-Encoding` as a header parameter in the spec and a gzip middleware on the server. With
`Accept-Encoding: gzip`, the client fails with `invalid character '\x1f' looking for beginning of value`.

**Answer**: remove `Accept-Encoding` from the spec. Go's `http.Transport` asks for gzip by itself, and decompresses
the response for you. If you set `Accept-Encoding` yourself, it leaves the body compressed, and the JSON consumer
reads gzip bytes. On the server, wrap the handler in `setupGlobalMiddleware` with a gzip handler such as
`gziphandler.GzipHandler`. See [Injecting middleware](../../use-cases/codegen/customization/middleware.md).

Originally from issue [#2607](https://github.com/go-swagger/go-swagger/issues/2607).

## Transport: headers, TLS, proxies

### How do I add a header (User-Agent, request id) to every request?
_Use-Case_: we would like to set an arbitrary `User-Agent` header, at generation time or at compile time. We use the
same spec to generate many clients. I found that I need an `http.RoundTripper`, but `NewHTTPClientWithConfig` returns
the transport as an interface, and I cannot set it.

**Answer**: build the transport yourself and set its `Transport` field to your `http.RoundTripper`.
`NewHTTPClientWithConfig` is only a shortcut for `httptransport.New` followed by the generated `New`:

```go
// headerTransport adds a header to every request.
type headerTransport struct {
	next http.RoundTripper
}

func (t headerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", "my-tool/1.0")
	return t.next.RoundTrip(req)
}

rt := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
rt.Transport = headerTransport{next: rt.Transport}
c := apiclient.New(rt, strfmt.Default)
```

Set `rt.Transport` before the first call: the runtime builds its `http.Client` from it on the first request. With
`httptransport.NewWithClient`, the runtime ignores `rt.Transport`: set the `Transport` of your `http.Client` instead.

The round tripper runs last before the request goes out, so it can also sign requests (AWS Signature v4).

Originally from issues [#911](https://github.com/go-swagger/go-swagger/issues/911),
[#2015](https://github.com/go-swagger/go-swagger/issues/2015) and
[#2726](https://github.com/go-swagger/go-swagger/issues/2726). See also issue
[#935](https://github.com/go-swagger/go-swagger/issues/935).

### How do I read a response header?
_Use-Case_: I send `X-Amzn-Trace-Id` through a round tripper. How do I get custom headers back from the response?

**Answer**: declare the header in the spec, under the response's `headers`. The generated response type then has a
field for it, such as `Location` or `ContentDisposition`. Error responses get the same fields.

For a header the spec does not declare, wrap the generated response reader in a `ClientOption`:

```go
// readHeader copies a response header the spec does not declare into dst.
func readHeader(name string, dst *string) func(*runtime.ClientOperation) {
	return func(op *runtime.ClientOperation) {
		next := op.Reader
		op.Reader = runtime.ClientResponseReaderFunc(func(resp runtime.ClientResponse, cons runtime.Consumer) (any, error) {
			*dst = resp.GetHeader(name)
			return next.ReadResponse(resp, cons)
		})
	}
}

var traceID string
resp, err := c.Users.GetUser(users.NewGetUserParams().WithID(id), readHeader("X-Amzn-Trace-Id", &traceID))
```

Originally from issue [#2726](https://github.com/go-swagger/go-swagger/issues/2726).

### How do I propagate a tracing context to outgoing requests?
_Use-Case_: OpenTracing injects span metadata into the HTTP headers of the request. With a generated client, the HTTP
client is deep inside the framework. If I pass a context, is it set on the outgoing request?

**Answer**: yes. Pass it to the `XxxContext` method: `c.Users.GetUserContext(ctx, params)`. The runtime builds the
`*http.Request` with that context. `params.WithContext(ctx)` still works but is deprecated, and the `--with-context`
generation flag is gone.

For OpenTelemetry, wrap the transport: `apiclient.New(rt.WithOpenTelemetry(), strfmt.Default)`. It starts a span per
call and injects the propagation headers. `WithOpenTracing` is deprecated and now returns the OpenTelemetry
transport. For other tracers, inject the headers in your own `http.RoundTripper`, as in the question about headers
above: it gets the request with your context.

See [`Submit` vs `SubmitContext`](https://go-openapi.github.io/runtime/usage/client/requests/#submit-vs-submitcontext).

Originally from issue [#1682](https://github.com/go-swagger/go-swagger/issues/1682).

### How do I use HTTPS with my own CA, or send a client certificate?
_Use-Case_: when the scheme is `https`, should the generated code use `TLSClient`? My server rejects the call with
`400 No required SSL certificate was sent`. How do I give the generated client a certificate?

**Answer**: HTTPS works with the default transport when the server certificate chains to a system CA. For a private
CA, a client certificate or other TLS settings, pass `httptransport.TLSClientOptions` to `httptransport.TLSClient`,
and give the `*http.Client` it returns to `NewWithClient`:

```go
httpClient, err := httptransport.TLSClient(httptransport.TLSClientOptions{
	Certificate: "client.crt",
	Key:         "client.key",
	CA:          "ca.crt",
})
if err != nil {
	return nil, err
}

rt := httptransport.NewWithClient(apiclient.DefaultHost, apiclient.DefaultBasePath, []string{"https"}, httpClient)
c := apiclient.New(rt, strfmt.Default)
```

`TLSClientOptions` also takes loaded values (`LoadedCertificate`, `LoadedKey`, `LoadedCA`, `LoadedCAPool`),
`ServerName` and `InsecureSkipVerify`. Use `httptransport.TLSTransport(opts)` to get the transport alone, for
`rt.Transport`.

Since runtime v0.33.6, the transport of `TLSClient` and `TLSTransport` has the settings of `http.DefaultTransport`:
the proxy from the environment, the dial, idle and TLS handshake timeouts, and HTTP/2. Up to v0.33.5 it had none of
them. With an older runtime, build the `*tls.Config` with `httptransport.TLSClientAuth` and set it on
`http.DefaultTransport.(*http.Transport).Clone()`.

See [TLS](https://go-openapi.github.io/runtime/usage/client/transport/#tls--tlsclient-and-tlsclientoptions).

Originally from issues [#1240](https://github.com/go-swagger/go-swagger/issues/1240),
[#1910](https://github.com/go-swagger/go-swagger/issues/1910) and
[#2320](https://github.com/go-swagger/go-swagger/issues/2320).

### `HTTP_PROXY` is ignored
_Use-Case_: setting the `HTTP_PROXY` environment variable has no effect on the generated client. `HTTPS_PROXY` works.

**Answer**: the client uses Go's `http.DefaultTransport`, which reads the proxy variables with
`http.ProxyFromEnvironment`. That function uses `HTTP_PROXY` for `http://` URLs only, and `HTTPS_PROXY` for
`https://` URLs. It never proxies `localhost` or loopback addresses, and it skips hosts listed in `NO_PROXY`. Set
`HTTPS_PROXY` when your API uses `https`.

`httptransport.TLSClient` and `httptransport.TLSTransport` read the proxy from the environment since runtime
v0.33.6. Up to v0.33.5 they ignored it.

A transport you build from an `http.Transport` literal has no proxy unless you set one. To force a proxy, clone the
default transport:

```go
proxyURL, _ := url.Parse("http://proxy.example.com:3128")
tr := http.DefaultTransport.(*http.Transport).Clone()
tr.Proxy = http.ProxyURL(proxyURL)
rt.Transport = tr
```

Originally from issue [#2970](https://github.com/go-swagger/go-swagger/issues/2970).

## Timeouts and connections

### Why do I get `context deadline exceeded`? How do I change the timeout?
_Use-Case_: I needed to set a timeout or I got the error `context deadline exceeded`. And: the default timeout is 30
seconds. I want 5 seconds for all my requests, without calling `WithTimeout` on each.

**Answer**: `NewXxxParams()` sets the timeout of the call to `httptransport.DefaultTimeout` (30 seconds). A params
struct built by hand, `&XxxParams{}`, has no timeout at all. Older versions failed at once with a zero timeout: this
is no longer the case.

To change the timeout:

- for one call: `NewXxxParamsWithTimeout(5*time.Second)`, or `params.WithTimeout(5*time.Second)`;
- for every client of the program: set `httptransport.DefaultTimeout = 5 * time.Second` before you build params;
- with a context: pass a context with a deadline to `XxxContext(ctx, params)`. The shortest of the context deadline
  and the params timeout wins.

There is no per-client setting. To bound every call of one client, wrap its transport:

```go
// timeoutTransport bounds every call of the client with a deadline.
type timeoutTransport struct {
	runtime.ContextualTransport
	timeout time.Duration
}

func (t timeoutTransport) SubmitContext(ctx context.Context, op *runtime.ClientOperation) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()
	return t.ContextualTransport.SubmitContext(ctx, op)
}

c := apiclient.New(timeoutTransport{ContextualTransport: rt, timeout: 5 * time.Second}, strfmt.Default)
```

This can only shorten the params timeout, not extend it.

Originally from issues [#1660](https://github.com/go-swagger/go-swagger/issues/1660) and
[#2583](https://github.com/go-swagger/go-swagger/issues/2583).

### The client gets `EOF` after 60 seconds
_Use-Case_: server A calls server B with the generated client. B takes 4 minutes to answer. After 1 minute, the client
fails with `Post http://my-server-ip/api/v1/clusters/1/replicator: EOF`, whatever timeouts I set.

**Answer**: something between the two closed the connection. Here it was an AWS load balancer, with a 60 second
idle timeout. Raise the idle timeout of the load balancer, then set `--read-timeout` and `--write-timeout` on the
server and `WithTimeout` on the params.

To see what happens on the wire, set `DEBUG=1`: the client prints each request and response. Set `rt.Trace = true`
to log the connection steps: DNS, connect, TLS, reuse of idle connections.

Originally from issue [#1927](https://github.com/go-swagger/go-swagger/issues/1927).

### Connections are reused only when `DEBUG` is set
_Use-Case_: with `DEBUG` set, `httptrace` shows `Reused:true`. Without it, each request opens a new connection.

**Answer**: Go returns a connection to the pool only when the response body is read to the end. The debug dump reads
the whole body. Without it, the JSON decoder may stop before the end, and the connection is closed. Call
`rt.EnableConnectionReuse()`: it drains the rest of the body when the client closes it.

See [Keepalive](https://go-openapi.github.io/runtime/usage/client/transport/#keepalive--enableconnectionreuse).

Originally from issue [#2324](https://github.com/go-swagger/go-swagger/issues/2324).

## Generated code

### Why do query parameters have no `json` tags?
_Use-Case_: my query parameter `username` is generated as `Username string`, with no `json` tag. The backend expects
a JSON tag.

**Answer**: query, path, header and form parameters go in the URL or the headers, not in a JSON body. The client
writes them by name from the spec (`r.SetQueryParam("username", ...)`), so a `json` tag would do nothing. Tags are
generated for body parameters, responses and models.

Originally from issue [#1915](https://github.com/go-swagger/go-swagger/issues/1915).

### The spec of a third-party API is wrong. Can I change a type, or add responses?
_Use-Case_: how can I change an `integer`/`int64` field to `string` in the generated client? I also need to add
responses that the API does not document.

**Answer**: the generator follows the spec, so change the spec. Keep a patched copy of the vendor's spec, and
generate from it:

- if the API sends the number as a JSON string (`"id": "123"`), keep `type: integer, format: int64` and add
  `x-go-json-string: true`. The field stays an `int64`, and its `json` tag gets the `string` option.
  See [Numbers as strings](../../use-cases/codegen/models/tags.md#numbers-as-strings-x-go-json-string);
- if the value is not a number, use `type: string`;
- add the undocumented status codes to the operation's `responses`, or add a `default` response. A status the spec
  does not declare comes back as a `*runtime.APIError`.

Originally from issue [#2674](https://github.com/go-swagger/go-swagger/issues/2674).

### Can I build a client at run time from a spec, without code generation?
_Use-Case_: I have the swagger spec of a third-party REST service. Like the untyped server, can a client load the
spec at run time, and send requests and parse responses from it, without generating and compiling code?

**Answer**: no. There is no dynamic client.

You can use the runtime without generated code, but you write by hand what the generator writes for you: fill a
`runtime.ClientOperation` (method, path, parameters as a `runtime.ClientRequestWriterFunc`, a
`runtime.ClientResponseReaderFunc` for the response), then call `rt.SubmitContext(ctx, op)`. Redo it each time the API
changes. See
[Building and submitting requests](https://go-openapi.github.io/runtime/usage/client/requests/).

Originally from issue [#996](https://github.com/go-swagger/go-swagger/issues/996).
