This command generates a complete server skeleton.

### Options

[Common options](./reference/codegen_options)

[Model options](./reference/model_options)

Operations options:

* `--skip-tag-packages`: do not construct packages per operation tag (which is the default)
* `--tags`: filter to generate only operations with the specified tags
* `--api-package`: target folder beneath `./restapi` (`--server-package`) to hold operations

Server options:

* `--skip-support`: do not generate the supporting files: `main.go`, `configure_{name}.go`, `doc.go`, `swagger.json`,
  `embedded_spec.go`, `{name}_api.go` and `server.go`. Models and operations are generated. Use it to regenerate models and operations
  without touching the rest of the server.
* `--exclude-spec`: do not write `swagger.json` and `embedded_spec.go`. The server no longer carries the spec: it loads
  it at startup from the file given by its own `--spec` flag, JSON or YAML, and flattens it (`LoadFlatSpec` in the
  server package), so a spec split in several files works. Use it to change what needs no regeneration, such as the
  security of an operation, or to remove or move a route. The spec must still match the generated code.
* `--compatibility-mode=[modern|intermediate]`: the TLS settings of the HTTPS listener (default: `modern`).
  `modern` requires TLS 1.2 or later, restricts the cipher suites to six ECDHE suites with AES-GCM or ChaCha20-Poly1305,
  and advertises HTTP/2. `intermediate` sets none of these and leaves the Go `crypto/tls` defaults in place.
* `--implementation-package`: the import path of a package that implements every handler. go-swagger then writes
  `auto_configure_{name}.go` instead of `configure_{name}.go`. That file is regenerated each time: it calls
  `New()` from your package and expects the returned value to implement the `Handler` interface it declares
  (one method per operation, plus the security and configuration hooks). To read or write a media type that
  the runtime does not support, call `api.RegisterConsumer` or `api.RegisterProducer` in the `CustomConfigure` hook.
  See the [auto-configure example](https://goswagger.io/examples/guides/servers/auto-configure/).
  `generate support` takes this flag too.
* `--with-auth-context`: authentication functions get the request context and return a context. The stubs in a new
  `configure_{name}.go` are `api.KeyAuthCtx` instead of `api.KeyAuth`. With `--implementation-package`, so are the
  methods that your implementation must have. `generate support` takes this flag too.
  See [Use the request context](../use-cases/codegen/server/authentication.md#use-the-request-context).
* `--with-auth`: write `auth_{name}.go`, which lets you give one simple function for each security scheme. The generated
  code checks the scopes. It is regenerated each time. `generate support` takes this flag too, and it excludes
  `--with-auth-context`.
  See [Use simple authentication functions](../use-cases/codegen/server/authentication.md#use-simple-authentication-functions).
* `--with-auth-request`: authentication functions get the HTTP request. The API has one more field for each security
  scheme, such as `api.KeyAuthRequest`, and the stubs in a new `configure_{name}.go` set it. With `--with-auth`, the
  functions take the request in place of the context. `generate support` takes this flag too, and it excludes
  `--with-auth-context`.
  See [Read the request in an authentication function](../use-cases/codegen/server/authentication.md#read-the-request-in-an-authentication-function).
* `--with-go-run`: the `//go:generate` line in the configure file runs
  `go run github.com/go-swagger/go-swagger/cmd/swagger` instead of the `swagger` binary on your `$PATH`.
  Your module must then require go-swagger, for instance with a `tool` directive in `go.mod`.

### Example

Several complete commented examples of generated servers are presented [on the examples doc site][server-example].

[server-example]: https://goswagger.io/examples/guides/servers/

```cmd
swagger generate server --server-package server --model-package data --api-package handlers ./testdata/petstores/petstore.json
```

This generates the data models, the server supporting files (main, configure, http server, ...), the API interface and the handlers.

```cmd
$ find ./cmd ./data ./server

cmd/swagger-petstore-server/
cmd/swagger-petstore-server/main.go
data
data/error.go
data/pet.go
server
server/configure_swagger_petstore.go
server/doc.go
server/embedded_spec.go
server/swagger.json
server/server.go
server/handlers
server/handlers/pet_operations
server/handlers/pet_operations/get_pets_urlbuilder.go
server/handlers/pet_operations/get_pets_parameters.go
server/handlers/pet_operations/get_pets_responses.go
server/handlers/pet_operations/get_pets.go
server/handlers/swagger_petstore_api.go
```
