---
title: Configuring a server
weight: 50
description: Which generated files are yours, the hooks in configure_{name}.go, and how to give handlers their dependencies.
---

## Which files are yours

`swagger generate server` writes three kinds of files:

| File | Regenerated? | What to do with it |
|---|---|---|
| `restapi/configure_{name}.go` | No: written once, kept on later runs | Edit it. `--regenerate-configureapi` overwrites it. |
| `cmd/{name}-server/main.go` | Yes | Leave it, or generate with `--exclude-main` and write your own. |
| everything else (`restapi/server.go`, `restapi/operations/...`, `models/...`) | Yes | Do not edit. Add your own files to these packages if you need to. |

`configure_{name}.go` starts with a `//go:generate swagger generate server ...` line. Delete it if you do not
want `go generate` to run the generator.

## Regenerate after a spec change

Run the same `swagger generate server` command again, or `go generate ./...` to run the `//go:generate` line of
`configure_{name}.go`. Use `--with-go-run` to make that line call `go run github.com/go-swagger/go-swagger/cmd/swagger`
instead of the `swagger` binary on your `$PATH`.

Regeneration overwrites the generated files and keeps `configure_{name}.go`. Two things are left to you:

- go-swagger does not delete files. When you remove an operation or a definition from the spec, delete its files from
  `restapi/operations/` or `models/`.
- `configure_{name}.go` still assigns the handlers of removed operations, and the build fails with
  `api.DoEmptyRequiredHandler undefined`. Delete these assignments. When you add an operation, assign its handler:
  until you do, it answers `501 Not Implemented`.

To regenerate part of the server, use `--skip-models`, `--skip-operations`, `--skip-support` or `--exclude-main`, or
the [`generate model`](../../../usage/generate_model.md), [`generate operation`](../../../usage/generate_operation.md)
and [`generate support`](../../../usage/generate_support.md) commands. `--existing-models` points the server at
models generated in another package.

## The hooks in `configure_{name}.go`

| Function or field | Called | Use it to |
|---|---|---|
| `configureFlags(api)` | before the command line is parsed | add flag groups to `api.CommandLineOptionsGroups` |
| `configureAPI(api)` | once, after the flags are parsed | assign handlers, consumers, producers, authenticators, `api.ServeError`, `api.Logger` |
| `configureTLS(tlsConfig)` | before the HTTPS listener starts | change the `*tls.Config` |
| `configureServer(server, scheme, addr)` | once per listener (`http`, `https`, `unix`) | change the `*http.Server`: timeouts, `ErrorLog` |
| `setupMiddlewares(handler)` | wraps each operation handler | middleware that needs the matched route |
| `setupGlobalMiddleware(handler)` | wraps everything, `/swagger.json` and `/docs` included | logging, CORS, panics, extra routes |
| `api.PreServerShutdown`, `api.ServerShutdown` | before and after the listeners stop | close connections, flush buffers |

`setupMiddlewares` runs after routing and before authentication, binding and validation. `setupGlobalMiddleware` runs
before routing. See [Injecting middleware](../customization/middleware.md).

## Assign your handlers

`configureAPI` assigns each handler a "not implemented" stub:

```go
api.PetOperationsGetPetsHandler = pet_operations.GetPetsHandlerFunc(func(params pet_operations.GetPetsParams) middleware.Responder {
	return middleware.NotImplemented("operation pet_operations.GetPets has not yet been implemented")
})
```

Replace the stub with your handler:

```go
api.PetOperationsGetPetsHandler = pet_operations.GetPetsHandlerFunc(getPets)
```

Up to v0.36, the generated `configure_xxx.go` wrapped each assignment in `if api.XxxHandler == nil`, and each
authenticator in `if api.XxxAuth == nil`. These guards never fire: `NewPetstoreAPI` already sets every handler and
authenticator to a stub. go-swagger never overwrites an existing configure file, so an older one keeps its guards: move
your assignments out of the `if`.

## Give handlers their dependencies

`configureAPI` receives only the API. To pass a database, a client or a logger to your handlers, make the handlers
methods of a struct that holds them, and assign the methods to the API.

Generate with `--exclude-main` and write your own `main`. It builds the dependencies, assigns the handlers, then lets
the generated server do the rest:

```go
// Store is whatever your handlers need: a database, a client, a logger.
type Store interface {
	ListPets(ctx context.Context) ([]*models.Pet, error)
}

// App holds the dependencies. Its methods are the handlers.
type App struct {
	Store Store
}

func (a *App) GetPets(params pet_operations.GetPetsParams) middleware.Responder {
	pets, err := a.Store.ListPets(params.HTTPRequest.Context())
	if err != nil {
		return pet_operations.NewGetPetsDefault(500)
	}

	return pet_operations.NewGetPetsOK().WithPayload(pets)
}

func main() {
	swaggerSpec, err := loads.Analyzed(restapi.SwaggerJSON, "")
	if err != nil {
		log.Fatalln(err)
	}

	app := &App{Store: newStore()}

	api := operations.NewPetstoreAPI(swaggerSpec)
	api.PetOperationsGetPetsHandler = pet_operations.GetPetsHandlerFunc(app.GetPets)

	server := restapi.NewServer(api)
	defer func() { _ = server.Shutdown() }()

	server.Port = 8080
	server.ConfigureAPI()

	if err := server.Serve(); err != nil {
		log.Fatalln(err)
	}
}
```

`server.ConfigureAPI()` still calls your `configureAPI`. Keep the generated guards there, or remove the handler
assignments from it: an unconditional assignment in `configureAPI` replaces the one made in `main`.

Pass `params.HTTPRequest.Context()` to your calls, so that they stop when the client goes away.

This `main` skips the command line. To keep the generated flags (`--port`, `--tls-certificate`, ...), copy the
generated `main.go` and add your code between `NewPetstoreAPI` and `server.ConfigureAPI()`.

## Use an encrypted private key

When the private key of `--tls-key` is encrypted, write its passphrase to a file and pass the file to the server:

```sh
petstore-server --tls-certificate server.pem --tls-key server.key --tls-key-passphrase-file /run/secrets/tls-passphrase
```

The server ignores line breaks at the end of the file. There is no flag for the passphrase itself, because the other users
of the machine can see the arguments of a process.

Make the file readable by the server only. A passphrase protects a key that is copied or backed up without the passphrase:
do not store the two files together.

The key must be in PKCS#8 format (`BEGIN ENCRYPTED PRIVATE KEY`), encrypted with AES-CBC and PBKDF2 (HMAC-SHA-256, SHA-384 or
SHA-512). The server returns an error for older encryptions. To convert a key:

```sh
openssl pkcs8 -topk8 -v2 aes-256-cbc -v2prf hmacWithSHA256 -in old.key -out new.key
```

To get the key or the passphrase from somewhere else, such as a secret manager, do not set `--tls-certificate` and
`--tls-key`. Load the certificate in `configureTLS`:

```go
func configureTLS(tlsConfig *tls.Config) {
	cert, err := security.X509KeyPair(certPEM, keyPEM, passphrase)
	if err != nil {
		log.Fatal(err)
	}
	tlsConfig.Certificates = []tls.Certificate{cert}
}
```

`security` is the package `github.com/go-openapi/runtime/security`.

## Add flags

With the default `--flag-strategy go-flags`, put your flags in a struct with `go-flags` tags, and register it in
`configureFlags`:

```go
var appFlags struct {
	DSN string `long:"dsn" description:"database connection string" env:"APP_DSN"`
}

func configureFlags(api *operations.PetstoreAPI) {
	api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{
		{ShortDescription: "Application", LongDescription: "Application options", Options: &appFlags},
	}
}
```

`configureAPI` runs after parsing, so it can read `appFlags.DSN`.

`--flag-strategy pflag` or `--flag-strategy flag` changes the flag package of the generated `main`. With these,
`CommandLineOptionsGroups` is not used: add your flags to the flag set in your own `main`.

A flag that must act before the server checks its own options, such as `--version`, needs your own `main`: handle it
before `parser.Parse()`.

## Errors

`api.ServeError` writes every error the runtime raises: route not found, method not allowed, invalid parameters, failed
authentication. The default, `errors.ServeError` from `github.com/go-openapi/errors`, writes a JSON body
`{"code":...,"message":"..."}`. Assign your own function with the same signature to change the format.

Errors from your own code are responses: declare them in the spec (a `default` response, or a status code) and return
the generated responder, such as `NewGetPetsDefault(500)`.

## Logging

`api.Logger` takes any `func(string, ...any)`, such as `log.Printf`. The server uses it for its own messages:
listening addresses, shutdown.
