---
title: Generating a server
weight: 30
description: Generate a full API server.
---
## Generate a server from a swagger spec

{{< try preset="todo-list" action="server" open="restapi/configure_private_to_do_list.go" >}}

The toolkit has a command that will let you generate a docker friendly server with support for TLS.
You can configure it through environment variables that are commonly used on PaaS services.

<!--more-->

The generated server uses _no reflection_ except for the required validation, and for enums whose values cannot be Go
constants, such as dates.
The server builds all the necessary plans and execution paths at startup time so that at runtime
there is only the absolute minimum processing required to respond to requests.

> The default router for go-swagger is [naoina's denco](https://github.com/naoina/denco)
> which is a [**very** fast](https://github.com/julienschmidt/go-http-routing-benchmark#github) ternary search tree
> based router that allows for much greater flexibility than the trie based router implementation of julienschmidt
> at almost the same and sometimes lower cost.

You can provide your own router implementation if you want: it's abstracted through an interface with this use case in mind.

> **NOTE**: as an alternative to the generated server, our runtime also supports and _untyped_ server, reflection-based.
> See the [runtime documentation](https://go-openapi.github.io/runtime) for more details and some examples.

For all options, see [`generate server`](../../../usage/generate_server.md).

### Build a server

```sh
mkdir todo && cd todo
swagger generate server -f swagger.yaml -A todo-list --module-path example.com/todo
go mod tidy
go build ./cmd/todo-list-server
```

go-swagger writes:

| Path | Content |
|---|---|
| `cmd/todo-list-server/main.go` | the `main` package: parses the flags and starts the server |
| `restapi/configure_todo_list.go` | your code: handlers, authentication, middleware. Written once, never overwritten |
| `restapi/server.go`, `restapi/doc.go` | the listeners |
| `restapi/swagger.json`, `restapi/embedded_spec.go` | the flattened spec, and the `SwaggerJSON` variable that embeds it |
| `restapi/operations/todo_list_api.go` | the API type, with one handler field per operation |
| `restapi/operations/{tag}/{operation}*.go` | per operation: the handler interface, the parameters, the responses, a URL builder |
| `models/` | one file per definition |

The server starts right away. Every operation answers `501 Not Implemented` until you assign a handler, and an
invalid request gets a `4xx` before it reaches a handler.

[Configuring a server](server-configuration.md) explains which files are yours and the hooks of
`configure_todo_list.go`. [Implementing handlers](handlers.md) shows how to write a handler.

### Run it

The generated server takes these flags. Some also read an environment variable, shown in brackets.

```
      --scheme=            the listeners to enable, this can be repeated and
                           defaults to the schemes in the swagger spec
      --cleanup-timeout=   grace period for which to wait before killing idle
                           connections (default: 10s)
      --graceful-timeout=  grace period for which to wait before shutting down
                           the server (default: 15s)
      --max-header-size=   controls the maximum number of bytes the server will
                           read parsing the request header's keys and values,
                           including the request line. It does not limit the
                           size of the request body. (default: 1MiB)
      --socket-path=       the unix socket to listen on (default:
                           /var/run/todo-list.sock)
      --host=              the IP to listen on (default: localhost) [$HOST]
      --port=              the port to listen on for insecure connections,
                           defaults to a random value [$PORT]
      --listen-limit=      limit the number of outstanding requests
      --keep-alive=        sets the TCP keep-alive timeouts on accepted
                           connections. It prunes dead TCP connections ( e.g.
                           closing laptop mid-download) (default: 3m)
      --read-timeout=      maximum duration before timing out read of the
                           request (default: 30s)
      --write-timeout=     maximum duration before timing out write of the
                           response (default: 30s)
      --tls-host=          the IP to listen on for tls, when not specified it's
                           the same as --host [$TLS_HOST]
      --tls-port=          the port to listen on for secure connections,
                           defaults to a random value [$TLS_PORT]
      --tls-certificate=   the certificate to use for secure connections
                           [$TLS_CERTIFICATE]
      --tls-key=           the private key to use for secure connections
                           [$TLS_PRIVATE_KEY]
      --tls-key-passphrase-file=
                           the file with the passphrase of the private key,
                           when the key is encrypted
                           [$TLS_PRIVATE_KEY_PASSPHRASE_FILE]
      --tls-ca=            the certificate authority file to be used with
                           mutual tls auth [$TLS_CA_CERTIFICATE]
      --tls-listen-limit=  limit the number of outstanding requests
      --tls-keep-alive=    sets the TCP keep-alive timeouts on accepted
                           connections. It prunes dead TCP connections ( e.g.
                           closing laptop mid-download)
      --tls-read-timeout=  maximum duration before timing out read of the
                           request
      --tls-write-timeout= maximum duration before timing out write of the
                           response
```

This is the default `--flag-strategy go-flags`. With `pflag` or `flag`, the names are the same. To add your own flags,
see [Add flags](server-configuration.md#add-flags). The TLS settings of the HTTPS listener depend on
`--compatibility-mode` (see [`generate server`](../../../usage/generate_server.md)).

`--scheme` defaults to the `schemes` of the spec. Swagger 2.0 only allows `http`, `https`, `ws` and `wss` there. To
listen on a unix socket by default, add `unix` to the `x-schemes` extension, at the root of the spec or on an
operation:

```yaml
schemes:
  - http
x-schemes:
  - unix
```

The server then listens on `http` and on the socket at `--socket-path`. `generate markdown` lists the `x-schemes`
with the other URI schemes. Without the extension, `--scheme unix` still enables the socket at run time.

### What happens to a request

Before your handler runs, the server routes the request, authenticates it, negotiates the content type, then binds
and validates the parameters and the body. Your handler receives the parameters as a Go struct, and the principal if
the operation has security. It returns a responder, which writes the response.

These steps run in `go-openapi/runtime`. See [the request pipeline](https://go-openapi.github.io/runtime/usage/server/pipeline/)
in the runtime documentation.

A parameter with an `enum` is checked as it is bound. Its values are exported as constants in the package of the
operation, such as `ListPetsParamsStatusSold`, with a function that lists them. `--with-enum-types` gives such a
parameter its own Go type. See [Parameters and headers](../models/enums.md#parameters-and-headers).

### Consumers and producers

The API type has one consumer field per `consumes` media type of the spec, and one producer field per `produces`
media type: `api.JSONConsumer`, `api.JSONProducer`... `configureAPI` sets them. To read or write another media
type, register your own:

```go
func configureAPI(api *operations.TodoListAPI) http.Handler {
	// ...
	api.RegisterConsumer("application/pkcs10", myCustomConsumer)
	api.RegisterProducer("application/pkcs10", myCustomProducer)
	// ...
}
```

A consumer implements `runtime.Consumer`, a producer `runtime.Producer`.

### Authentication

Each security definition of the spec adds an authenticator field to the API type, named after it: `api.KeyAuth` for a
definition named `key`. See
[Authentication](authentication.md).

### API documentation

The server serves its spec at `/swagger.json` and a documentation UI at `/docs`. See
[The docs page of a generated server](../../docgen/_index.md#the-docs-page-of-a-generated-server) to switch the UI,
move it, protect it or remove it.
