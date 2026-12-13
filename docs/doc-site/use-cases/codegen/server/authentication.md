---
title: Securing a server
weight: 60
description: Declare security schemes, check credentials, authorize requests, and protect /docs and /swagger.json.
---

The examples on this page come from one spec, generated with:

```sh
swagger generate server -A tenants -P models.Principal -f spec.yaml
```

They go in `restapi/configure_tenants.go`. For the other hooks in that file, see
[Configuring a server](server-configuration.md).

## Declare the schemes

Swagger 2.0 has three scheme types: `basic`, `apiKey` (in a header or in the query) and `oauth2`.

```yaml
securityDefinitions:
  basic:
    type: basic
  key:
    type: apiKey
    in: header
    name: X-API-Key
  bearer:
    type: oauth2
    flow: accessCode
    authorizationUrl: https://example.com/authorize
    tokenUrl: https://example.com/token
    scopes:
      admin: administer tenants
security:
  - key: []
paths:
  /health:
    get:
      operationId: health
      security: []
      # ...
  /tenants/{tenant_id}/users:
    get:
      operationId: listUsers
      # ...
  /admin:
    get:
      operationId: admin
      security:
        - bearer: [admin]
        - basic: []
      # ...
```

- The top-level `security` applies to every operation that has none of its own: `listUsers` requires `key`.
- An operation's `security` replaces the top-level list. `security: []` makes `health` public.
- Each item of the list is an alternative: `admin` accepts a bearer token with the `admin` scope, or basic auth.
  Schemes listed in the same item must all pass.

Swagger 2.0 has no `bearer` type. Declare `type: oauth2`: the runtime reads the token from the
`Authorization: Bearer <token>` header, or from the `access_token` query parameter. The `flow` and the URLs are
documentation only. The generated server does not run the OAuth2 flow: it checks the token on each request.

### Read an API key from a cookie

Swagger 2.0 cannot declare a key in a cookie. Declare the `Cookie` header, and name the cookie with `x-go-cookie`:

```yaml
securityDefinitions:
  session:
    type: apiKey
    in: header
    name: Cookie
    x-go-cookie: sid
```

`api.SessionAuth` gets the value of the `sid` cookie. Generated clients send it in this cookie. Tools that do not know
`x-go-cookie` see a key in the `Cookie` header.

To accept a session cookie or a bearer token, list both as alternatives:

```yaml
security:
  - bearer: []
  - session: []
```

The server tries them in this order, and goes on when one fails: a request with a valid token and an expired cookie is
accepted.

- The scheme must have `type: apiKey`, `in: header` and `name: Cookie`. Otherwise the generation fails.
- The server does not set the cookie. Your login operation does, with a `Set-Cookie` response header.
- Browsers send cookies with requests that come from other sites. Set the `SameSite` attribute on the cookie, or check
  the `Origin` header [in the authentication function](#read-the-request-in-an-authentication-function).

### Use a client certificate as a credential

Swagger 2.0 cannot declare a TLS client certificate. Declare the `Client-Cert` header, and add `x-go-client-cert`:

```yaml
securityDefinitions:
  partner:
    type: apiKey
    in: header
    name: Client-Cert
    x-go-client-cert: true
paths:
  /transfers:
    get:
      security:
        - partner: []
```

The spec says nothing about the accepted certificates: you decide at run time. `api.PartnerAuth` gets the certificate once it
is verified, and returns the principal:

```go
api.PartnerAuth = func(cert *x509.Certificate) (*models.Principal, error) {
	return &models.Principal{Name: security.CertSubject(cert)}, nil
}
```

`api.PartnerAuthCtx` also gets the context, and `api.PartnerAuthRequest` the request, as for the other schemes. With
`--implementation-package`, your implementation has the method `PartnerAuth`. With `--with-auth`, `Authentication` has the field
`Partner`, and `security.StaticSubjects` is a ready-made function for it:

```go
configureAuth(api, Authentication{
	Partner: security.StaticSubjects(map[string]*models.Principal{
		"CN=billing,O=Acme": {Name: "billing"},
	}),
})
```

A subject is unique within one authority only. Some certificates have no subject, and name their holder in
`cert.DNSNames` or `cert.URIs`.

The server must get the certificate, and something must verify it. Choose one of these:

| You want | Set |
|---|---|
| a certificate from every client | `--tls-ca` |
| a certificate for some operations only | `--tls-ca`, and `tlsConfig.ClientAuth = tls.VerifyClientCertIfGiven` in `configureTLS` |
| to verify the certificate in the API, not in the TLS handshake | `tlsConfig.ClientAuth = tls.RequestClientCert` in `configureTLS`, and `security.WithClientCAs(pool)` in `api.ClientCertOptions` |
| a proxy that terminates TLS | `security.WithClientCertHeader(trusted)` in `api.ClientCertOptions` |

```go
api.ClientCertOptions = []security.ClientCertOption{security.WithClientCAs(partnerCAs)}
```

Set `api.ClientCertOptions` in `configureAPI`, or in `CustomConfigure` with `--implementation-package`. The options apply to
every client certificate scheme of the API.

- Behind a proxy, the certificate comes from the `Client-Cert` header ([RFC 9440](https://www.rfc-editor.org/rfc/rfc9440)).
  Any client can send this header: `trusted` must return true only for a request from your proxy, and the proxy must remove
  the header from the requests it receives. See
  [Behind a proxy](https://go-openapi.github.io/runtime/usage/server/security/#behind-a-proxy).
- Generated servers do not check revocation.

This is not the same as requiring mutual TLS. `--tls-ca` alone refuses the connection of a client without a certificate, for
the whole server, with or without a security scheme in the spec. With `x-go-client-cert` and an optional certificate, any
client can connect, and the server checks the credential for each request. The server also asks every client for a
certificate: a browser that has one may prompt its user. To refuse the connection for some operations only, run two servers,
each with its own spec.

### Annotations

To write these declarations as annotations in Go source, see
[Security](https://go-openapi.github.io/codescan/tutorials/security/) in the codescan docs.

## What the generator adds

For each scheme, the generated API in `restapi/operations/tenants_api.go` gets a field named after the scheme, plus
`Auth`:

| Scheme | Type | Field | Signature |
|---|---|---|---|
| `basic` | `basic` | `api.BasicAuth` | `func(user, password string) (*models.Principal, error)` |
| `key` | `apiKey` | `api.KeyAuth` | `func(token string) (*models.Principal, error)` |
| `bearer` | `oauth2` | `api.BearerAuth` | `func(token string, scopes []string) (*models.Principal, error)` |

A scheme named `api_key` gives `api.APIKeyAuth`. The generated `configure_tenants.go` sets each field to a stub that
returns `501 Not Implemented`. Replace the stubs with your own functions.

These fields exist only if the spec has `securityDefinitions`. The API always has three other fields,
`BasicAuthenticator`, `APIKeyAuthenticator` and `BearerAuthenticator`: they build the authenticators from your
functions. You seldom need to change them. If your check needs the request, see
[Read the request in an authentication function](#read-the-request-in-an-authentication-function).

The handler of a secured operation gets the principal as its second argument:

```go
type ListUsersHandler interface {
	Handle(ListUsersParams, *models.Principal) middleware.Responder
}
```

## Choose the principal type

The principal is the value your auth functions return to describe the caller. Set its type with `-P` (`--principal`):

| Flag | Principal type in handlers and auth functions |
|---|---|
| none | `any` |
| `-P models.Principal` | `*models.Principal`, a model of your spec |
| `-P github.com/example/auth.User` | `*auth.User`, from any package |
| `-P github.com/example/auth.Identity --principal-is-interface` | `auth.Identity`, an interface: no pointer |

Use the same `-P` for `swagger generate client` if you generate both.

## Check credentials

Assign your functions in `configureAPI`:

```go
api.KeyAuth = func(token string) (*models.Principal, error) {
	p, ok := lookupKey(token)
	if !ok {
		return nil, errors.New(http.StatusUnauthorized, "invalid API key")
	}
	return p, nil
}

api.BasicAuth = func(user, password string) (*models.Principal, error) {
	p, ok := checkUser(user, password)
	if !ok {
		return nil, errors.New(http.StatusUnauthorized, "invalid user or password")
	}
	return p, nil
}

api.BearerAuth = func(token string, scopes []string) (*models.Principal, error) {
	p, granted, ok := lookupToken(token)
	if !ok {
		return nil, errors.New(http.StatusUnauthorized, "invalid token")
	}
	if !hasAll(granted, scopes) {
		return nil, errors.New(http.StatusForbidden, "missing scope")
	}
	return p, nil
}
```

`errors` is `github.com/go-openapi/errors`; `lookupKey`, `checkUser`, `lookupToken` and `hasAll` are yours.

- Return a principal to accept the request. The handler gets it.
- Return an error to reject it. `errors.New(code, ...)` sets the status code and the message.
- `scopes` holds the scopes the operation requires (`[admin]` for `admin`). Check them in `BearerAuth`.
- With a 401 or a 403, the server sends the `WWW-Authenticate` header for the `basic` and `oauth2` schemes of the
  operation. There is none for `apiKey`. See
  [the runtime docs](https://go-openapi.github.io/runtime/usage/server/security/#www-authenticate-challenges).
- If the request carries no credential at all, the runtime answers
  `401 {"code":401,"message":"unauthenticated for invalid credentials"}` without calling your function.

The runtime docs have one example per scheme: [API key](https://go-openapi.github.io/runtime/usage/examples/auth/api-key/),
[Basic](https://go-openapi.github.io/runtime/usage/examples/auth/basic/),
[Bearer / JWT](https://go-openapi.github.io/runtime/usage/examples/auth/bearer-jwt/),
[Composed schemes](https://go-openapi.github.io/runtime/usage/examples/auth/composed/).

## Use simple authentication functions

Generate the server with `--with-auth` to write less code. go-swagger adds the file `restapi/auth_tenants.go`, with a
function for each scheme of the spec. A new `configure_tenants.go` calls `configureAuth`:

```go
configureAuth(api, Authentication{
	Key: security.StaticKeys(map[string]*models.Principal{
		os.Getenv("TENANTS_KEY"): {Name: "robot"},
	}),
	Basic: func(ctx context.Context, user, password string) (*models.Principal, error) {
		p, ok := checkUser(ctx, user, password)
		if !ok {
			return nil, errors.Unauthenticated("user")
		}
		return p, nil
	},
	Bearer: func(ctx context.Context, token string) (*models.Principal, []string, error) {
		p, granted, ok := lookupToken(ctx, token)
		if !ok {
			return nil, nil, errors.Unauthenticated("token")
		}
		return p, granted, nil
	},
})
```

- `Bearer` returns the scopes granted to the token. The generated code compares them with the scopes required by the
  operation, and answers 403 if one is missing. Scopes are compared as plain strings: if `admin` implies `read`,
  return both.
- `security.StaticKeys` looks a key up in a fixed set, in constant time. If a key of the set is empty, for instance when
  the environment variable is not set, every request with an API key gets a 500. `security` is
  `github.com/go-openapi/runtime/security`.
- Return `errors.Unauthenticated(...)` for a bad credential. A plain error gives a 500: use it when the check itself
  fails, such as a database error.
- `configureAuth` panics at startup if a function is missing. go-swagger regenerates `auth_tenants.go` each time, so
  this also finds a scheme that you add to the spec later.
- To add this to an existing server, generate it again with `--with-auth`, then call `configureAuth` in your
  `configure_tenants.go` in place of `api.KeyAuth = ...` and the others.
- With `--implementation-package`, your implementation has the methods `BasicCheck`, `KeyCheck` and `BearerCheck`, with
  the signatures above.

These functions cannot add a value to the request context. For that, see
[Use the request context](#use-the-request-context): `--with-auth` and `--with-auth-context` exclude each other.

## Authorize requests

After a scheme accepts the request, the runtime calls `api.APIAuthorizer.Authorize(r, principal)`. The default,
`security.Authorized()`, accepts every request. Set your own to check what the principal may do.

`Authorize` runs after routing and before the parameters are bound: `middleware.MatchedRouteFrom(r)` returns the
route and its path parameters, but the body is not read yet. This authorizer checks the `tenant_id` path parameter
against the principal:

```go
api.APIAuthorizer = runtime.AuthorizerFunc(func(r *http.Request, principal any) error {
	tenant := middleware.MatchedRouteFrom(r).Params.Get("tenant_id")
	if tenant == "" {
		return nil // this operation has no tenant_id
	}

	p, _ := principal.(*models.Principal)
	if p == nil || p.Tenant != tenant {
		return errors.New(http.StatusForbidden, "no access to tenant %s", tenant)
	}
	return nil
})
```

`GET /tenants/other/users` with a key for tenant `acme` now returns
`403 {"code":403,"message":"no access to tenant other"}`. An error that is not an `errors.Error` also returns 403.
Public operations (`security: []`) skip the authorizer.

See also the runtime example [Custom authorizer](https://go-openapi.github.io/runtime/usage/examples/auth/custom-authorizer/#a-role-based-authorizer).

## Use the request context

Each scheme has a second field, with the suffix `AuthCtx`. Its function gets the request context, and returns the
context passed on to the handler:

| Field | Signature |
|---|---|
| `api.BasicAuthCtx` | `func(ctx context.Context, user, password string) (context.Context, *models.Principal, error)` |
| `api.KeyAuthCtx` | `func(ctx context.Context, token string) (context.Context, *models.Principal, error)` |
| `api.BearerAuthCtx` | `func(ctx context.Context, token string, scopes []string) (context.Context, *models.Principal, error)` |

Use it to pass the trace or the deadline of the request to a database call, or to add a value for the handler:

```go
api.KeyAuthCtx = func(ctx context.Context, token string) (context.Context, *models.Principal, error) {
	p, err := lookupKey(ctx, token)
	if err != nil {
		return ctx, nil, errors.New(http.StatusUnauthorized, "invalid API key")
	}
	return context.WithValue(ctx, tenantKey{}, p.Tenant), p, nil
}
```

The handler reads the value from `params.HTTPRequest.Context()`.

- These fields are `nil` by default. When you set `api.KeyAuthCtx`, it takes precedence over `api.KeyAuth`, so you can
  leave the stub of `api.KeyAuth` in place. `api.APIKeyAuthenticator` is not used for that scheme.
- Always return a context, also with an error: return `ctx` if you have nothing to add.
- A new `configure_tenants.go` has the stub of `api.KeyAuth`, and `api.KeyAuthCtx` as a commented example. Generate the
  server with `--with-auth-context` to swap them, for every scheme.
- go-swagger does not overwrite an existing `configure_tenants.go`, with or without this flag: add the function yourself.
- With `--implementation-package`, `--with-auth-context` changes the methods that your implementation must have:
  `BasicAuthCtx`, `KeyAuthCtx` and `BearerAuthCtx`, with the signatures above, instead of `BasicAuth`, `KeyAuth` and
  `BearerAuth`. To use the context for some schemes only, do without this flag and set the fields in your
  `CustomConfigure(api)` method.

## Read the request in an authentication function

If the check needs the request itself, such as the client IP or another header, generate the server with
`--with-auth-request`. Each scheme gets a third field, with the suffix `AuthRequest`:

| Field | Signature |
|---|---|
| `api.BasicAuthRequest` | `func(r *http.Request, user, password string) (context.Context, *models.Principal, error)` |
| `api.KeyAuthRequest` | `func(r *http.Request, token string) (context.Context, *models.Principal, error)` |
| `api.BearerAuthRequest` | `func(r *http.Request, token string, scopes []string) (context.Context, *models.Principal, error)` |

```go
api.KeyAuthRequest = func(r *http.Request, token string) (context.Context, *models.Principal, error) {
	p, ok := checkKeyFrom(token, r.RemoteAddr)
	if !ok {
		return r.Context(), nil, errors.Unauthenticated("API key")
	}
	return r.Context(), p, nil
}
```

- When set, `api.KeyAuthRequest` takes precedence over `api.KeyAuthCtx` and `api.KeyAuth`.
- The parameters of the operation are not bound yet. If your function reads `r.Body`, replace it with a new reader, so
  that the handler can read the body again.
- Keep the flag each time you generate the server: without it, the API does not have these fields, and your
  `configure_tenants.go` no longer compiles. The `//go:generate` line has the flag.
- With `--with-auth`, the functions of `Authentication` take `r *http.Request` in place of `ctx`. `StaticKeys` takes a
  context, so wrap it:

  ```go
  keys := security.StaticKeys(map[string]*models.Principal{os.Getenv("TENANTS_KEY"): {Name: "robot"}})

  configureAuth(api, Authentication{
  	Key: func(r *http.Request, key string) (*models.Principal, error) {
  		return keys(r.Context(), key)
  	},
  	// ...
  })
  ```
- With `--implementation-package`, your implementation has the methods `BasicAuthRequest`, `KeyAuthRequest` and
  `BearerAuthRequest`. If you also use `--with-auth`, it has `BasicCheck`, `KeyCheck` and `BearerCheck`, with the request
  in place of the context.
- `--with-auth-request` and `--with-auth-context` exclude each other: the request has the context.

## Read the request in an authenticator

Without `--with-auth-request`, you can still read the request: replace `api.APIKeyAuthenticator` and leave
`api.KeyAuthCtx` unset. It builds the authenticator for every `apiKey` scheme from the scheme's `name` and `in`:

```go
api.APIKeyAuthenticator = func(name, in string, _ security.TokenAuthentication) runtime.Authenticator {
	return security.HTTPAuthenticator(func(r *http.Request) (bool, any, error) {
		return security.APIKeyAuth(name, in, func(token string) (any, error) {
			return checkKeyFrom(token, r.RemoteAddr)
		}).Authenticate(r)
	})
}
```

`security` is `github.com/go-openapi/runtime/security`. The closure reads the key the usual way, and `r` is in scope.
This replaces the call to `api.KeyAuth`: `checkKeyFrom` does the whole check. With several `apiKey` schemes, switch
on `name`.

`api.BearerAuthenticator` works the same way. `security.ScopedAuthRequest` carries the request:

```go
api.BearerAuthenticator = func(name string, _ security.ScopedTokenAuthentication) runtime.Authenticator {
	return security.ScopedAuthenticator(func(r *security.ScopedAuthRequest) (bool, any, error) {
		return security.BearerAuth(name, func(token string, scopes []string) (any, error) {
			return checkTokenFrom(token, scopes, r.Request)
		}).Authenticate(r)
	})
}
```

If the check can wait until the caller is known, use `api.APIAuthorizer` instead: it gets the request and the
principal.

## Read the principal outside the handler

The handler gets the principal as an argument. `middleware.SecurityPrincipalFrom(params.HTTPRequest)` returns it too.

In a middleware, the principal is not there yet when the request comes in: authentication runs later, inside the
operation handler.

- In `setupMiddlewares`, read it after `handler.ServeHTTP` returns. The generated operation handler copies the
  authenticated request into `r`:

  ```go
  func setupMiddlewares(handler http.Handler) http.Handler {
  	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  		handler.ServeHTTP(w, r)

  		if p, ok := middleware.SecurityPrincipalFrom(r).(*models.Principal); ok {
  			log.Printf("%s %s user=%s", r.Method, r.URL.Path, p.Name)
  		}
  	})
  }
  ```

- In `setupGlobalMiddleware`, `SecurityPrincipalFrom(r)` always returns `nil`: the router passes a copy of the
  request down. Put a holder in the context, and fill it in `api.APIAuthorizer`:

  ```go
  type principalKey struct{}

  type principalHolder struct {
  	principal *models.Principal
  }

  func setupGlobalMiddleware(handler http.Handler) http.Handler {
  	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  		holder := &principalHolder{}
  		ctx := context.WithValue(r.Context(), principalKey{}, holder)
  		handler.ServeHTTP(w, r.WithContext(ctx))

  		name := "-"
  		if holder.principal != nil {
  			name = holder.principal.Name
  		}
  		log.Printf("%s %s user=%s", r.Method, r.URL.Path, name)
  	})
  }

  // in configureAPI
  api.APIAuthorizer = runtime.AuthorizerFunc(func(r *http.Request, principal any) error {
  	if holder, ok := r.Context().Value(principalKey{}).(*principalHolder); ok {
  		holder.principal, _ = principal.(*models.Principal)
  	}
  	return nil
  })
  ```

  Use this form when the logger wraps `api.Serve(...)` from outside, as in your own `main`.

In both cases the principal is `nil` when authentication fails, and for public operations.

## Act on requests without credentials

The runtime rejects a request with no credential before your auth function runs. To log it, check the request in
`setupGlobalMiddleware`:

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" && r.Header.Get("X-API-Key") == "" {
			log.Printf("no API key: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		}
		handler.ServeHTTP(w, r)
	})
}
```

## Protect /docs and /swagger.json

The generated server serves the documentation UI at `/docs` and the spec at `/swagger.json`, without
authentication. `setupMiddlewares` does not wrap them: it wraps the operations only. Check credentials for these
paths in `setupGlobalMiddleware`:

```go
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/swagger.json" || strings.HasPrefix(r.URL.Path, "/docs") {
			user, pass, ok := r.BasicAuth()
			if !ok || user != "docs" ||
				subtle.ConstantTimeCompare([]byte(pass), []byte(os.Getenv("DOCS_PASSWORD"))) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="docs"`)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		handler.ServeHTTP(w, r)
	})
}
```

To remove the documentation instead, see
[Remove the docs](../../docgen/_index.md#remove-the-docs).

`swagger serve` has no authentication option. Do not expose it publicly.
