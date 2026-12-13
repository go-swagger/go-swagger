---
title: About authentication
date: 2023-01-01T01:01:01-08:00
weight: 7
description: Questions about security schemes, authenticated servers and clients
---
<!-- Questions about authentication and authorization -->

See also [Securing a server](../use-cases/codegen/server/authentication.md) and
[Client authentication](../use-cases/codegen/client/client.md#authentication).

## Generated servers

### The tutorial uses `api.KeyAuth`, but my API only has `APIKeyAuthenticator`
_Use-Case_: I followed the Authentication tutorial, but the generated code does not match it. My `TodoAPI` has
`BasicAuthenticator`, `APIKeyAuthenticator` and `BearerAuthenticator`, while the doc expects a `KeyAuth` property.

**Answer**: your spec has no `securityDefinitions`, so the generator adds no auth function. The API has two kinds of
fields:

- `api.XxxAuth`, one per scheme of `securityDefinitions` (`key` gives `api.KeyAuth`). It turns a token, or a user and
  password, into a principal. You must set it.
- `api.BasicAuthenticator`, `api.APIKeyAuthenticator`, `api.BearerAuthenticator`, always present. They build the
  authenticator from your `XxxAuth` function, with defaults from `github.com/go-openapi/runtime/security`. Leave
  them alone unless you need the request.

Declare the schemes in the spec, require them with `security`, and regenerate.

See [What the generator adds](../use-cases/codegen/server/authentication.md#what-the-generator-adds).

Originally from issue [#2043](https://github.com/go-swagger/go-swagger/issues/2043).

### Can my API key check see the request, for example the client IP?
_Use-Case_: my `api.APIKeyAuth` function checks the token against a database.
I would like to get the IP address of the requester in `api.APIKeyAuth`. Is that possible?

**Answer**: `api.XxxAuth` gets the token only. Replace `api.APIKeyAuthenticator`, which builds the authenticator for
every `apiKey` scheme, and wrap the default one so the request is in scope:

```go
api.APIKeyAuthenticator = func(name, in string, _ security.TokenAuthentication) runtime.Authenticator {
	return security.HTTPAuthenticator(func(r *http.Request) (bool, any, error) {
		return security.APIKeyAuth(name, in, func(token string) (any, error) {
			return checkKeyFrom(token, r.RemoteAddr)
		}).Authenticate(r)
	})
}
```

`checkKeyFrom` is yours, and replaces the call to `api.XxxAuth`. Do the same for bearer tokens with
`api.BearerAuthenticator` and `security.ScopedAuthenticator`. `security.HttpAuthenticator`, used in older answers, is
deprecated: use `security.HTTPAuthenticator`.

See [Read the request in an authenticator](../use-cases/codegen/server/authentication.md#read-the-request-in-an-authenticator).

Originally from issue [#1040](https://github.com/go-swagger/go-swagger/issues/1040).

### How do I check a path parameter (a tenant id) against the principal?
_Use-Case_: in a multi-tenant application, I need the `tenant_id` from the path `/tenants/{tenant_id}/users` to verify
the JWT's audience claim. Today each handler verifies it. How do I apply that to all routes?

**Answer**: set `api.APIAuthorizer`. The runtime calls it after authentication, with the request and the principal.
Routing is done, so `middleware.MatchedRouteFrom(r).Params.Get("tenant_id")` returns the path parameter:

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

The body is not bound yet when the authorizer runs: check body fields in the handler.

See [Authorize requests](../use-cases/codegen/server/authentication.md#authorize-requests).

Originally from issue [#2923](https://github.com/go-swagger/go-swagger/issues/2923).

### How do I log requests that come without an API key?
_Use-Case_: API key authentication works fine for wrong keys. I'd like to log a message when someone calls an endpoint
with no key. At present the request is filtered off at a lower level.

**Answer**: the runtime rejects a request with no credential, with
`401 unauthenticated for invalid credentials`, before your auth function runs. Check the header yourself in a
middleware set in `setupGlobalMiddleware`, in `configure_{name}.go`.

See [Act on requests without credentials](../use-cases/codegen/server/authentication.md#act-on-requests-without-credentials).

Originally from issue [#1674](https://github.com/go-swagger/go-swagger/issues/1674).

### How do I log the authenticated user in a middleware?
_Use-Case_: my logging middleware calls `middleware.SecurityPrincipalFrom(r)`, but it returns `nil`.
I set it up around `api.Serve(nil)`.

**Answer**: authentication runs inside the operation handler, after every middleware has started. So:

- in `setupMiddlewares`, `SecurityPrincipalFrom(r)` returns `nil` before `handler.ServeHTTP(w, r)`, and the principal
  after it returns;
- in `setupGlobalMiddleware`, or around `api.Serve(...)`, it always returns `nil`: the router passes a copy of the
  request down.

For the second case, put a holder in the context from your middleware, fill it in `api.APIAuthorizer`, and read it
after `handler.ServeHTTP` returns.

The runtime docs ([Reading the principal back](https://go-openapi.github.io/runtime/usage/server/security/)) say a
middleware mounted with a `Builder` can read the principal. It can only after the handler returns.

See [Read the principal outside the handler](../use-cases/codegen/server/authentication.md#read-the-principal-outside-the-handler).

Originally from issue [#1472](https://github.com/go-swagger/go-swagger/issues/1472).

### Can I require authentication for `/docs` and `/swagger.json`?
_Use-Case_: I serve the spec and a documentation UI at `/docs` and `/swagger.json`.
I want only authenticated people to see them, for example with a password.

**Answer**: in a generated server, yes: check credentials for these paths in `setupGlobalMiddleware`.
`setupMiddlewares` does not work: it wraps the operations only. `swagger serve` has no authentication option.

See [Protect /docs and /swagger.json](../use-cases/codegen/server/authentication.md#protect-docs-and-swaggerjson), and
[Disabling the API documentation](../use-cases/docgen/_index.md#remove-the-docs) to remove them.

Originally from issue [#2889](https://github.com/go-swagger/go-swagger/issues/2889).

### Can the private key of the server have a passphrase?
_Use-Case_: I want to protect my TLS key with a password.

**Answer**: yes. Write the passphrase to a file, and start the server with `--tls-key-passphrase-file`. See
[Use an encrypted private key](../use-cases/codegen/server/server-configuration.md#use-an-encrypted-private-key).

Originally from issue [#1379](https://github.com/go-swagger/go-swagger/issues/1379).

### Can I require mutual TLS for some operations only?
_Use-Case_: mutual TLS works for the whole API with `--tls-ca`. I only need it for a few operations, and not for the health
check.

**Answer**: not strictly. The TLS handshake ends before the server knows which operation is called, so mutual TLS applies to
the whole server. If other clients must not connect at all, split the spec and run two servers.

Most of the time, the client certificate can be a credential instead: any client can connect, and the operations that need a
certificate reject requests without one. Declare it with `x-go-client-cert`:

```yaml
securityDefinitions:
  partner: {type: apiKey, in: header, name: Client-Cert, x-go-client-cert: true}
```

See [Use a client certificate as a credential](../use-cases/codegen/server/authentication.md#use-a-client-certificate-as-a-credential).

Originally from issue [#2877](https://github.com/go-swagger/go-swagger/issues/2877).

### How do I accept a session cookie or a bearer token?
_Use-Case_: our API takes a bearer token in the `Authorization` header. We need to accept a session cookie too. OpenAPI 3
can declare a cookie, Swagger 2.0 cannot.

**Answer**: declare an `apiKey` scheme on the `Cookie` header, with the name of the cookie in `x-go-cookie`, and list both
schemes as alternatives:

```yaml
securityDefinitions:
  bearer: {type: apiKey, in: header, name: Authorization}
  session: {type: apiKey, in: header, name: Cookie, x-go-cookie: sid}
security:
  - bearer: []
  - session: []
```

See [Read an API key from a cookie](../use-cases/codegen/server/authentication.md#read-an-api-key-from-a-cookie).

Originally from issue [#3111](https://github.com/go-swagger/go-swagger/issues/3111).

## Specs

### How do I declare bearer authentication in Swagger 2.0?
_Use-Case_: the only security scheme types are `basic`, `apiKey` and `oauth2`. How do I declare a bearer scheme with
`bearerFormat: JWT`? Our token server does not use any OAuth2 grant type.

**Answer**: `type: http` and `bearerFormat` come from OpenAPI 3. In Swagger 2.0, pick one of:

- `type: oauth2`. The runtime reads the token from `Authorization: Bearer <token>` (or the `access_token` query
  parameter) and passes it to `api.XxxAuth(token, scopes)`. The `flow` and URLs are documentation only: the
  generated code runs no OAuth2 flow, so any token server works.
- `type: apiKey`, `in: header`, `name: Authorization`. `api.XxxAuth(token)` then gets the whole header value,
  `Bearer ` prefix included.

See the runtime example [Bearer / JWT](https://go-openapi.github.io/runtime/usage/examples/auth/bearer-jwt/).

Originally from issue [#2203](https://github.com/go-swagger/go-swagger/issues/2203).

### How do I declare a bearer token in annotations?
_Use-Case_: I couldn't find how to describe bearer tokens on endpoints in `swagger:route` or `swagger:operation`.

**Answer**: declare the scheme under `SecurityDefinitions:` in `swagger:meta`, and require it with `Security:` in the
route:

```go
// Package api Reports API.
//
//	Version: 1.0.0
//
//	SecurityDefinitions:
//	  bearer:
//	    type: apiKey
//	    in: header
//	    name: Authorization
//
// swagger:meta
package api

// swagger:route GET /reports reports listReports
//
// List the reports.
//
// Security:
//   - bearer: []
//
// responses:
//
//	200: description: the reports
```

Use `type: oauth2` instead if you want scopes (see the previous question).

See [Security](https://go-openapi.github.io/codescan/tutorials/security/) in the codescan docs.

Originally from issue [#2702](https://github.com/go-swagger/go-swagger/issues/2702).

## Generated clients

### How do I send a bearer token or basic auth with the generated client?
_Use-Case_: the client doc shows `client.Operations.All`, which does not exist. My operations take only their params,
for example `GetVehicleStats(params *GetVehicleStatsParams)`. How do I add `Authorization: Bearer <token>`, or a
user and password?

**Answer**: operations that require a scheme in the spec take an extra `authInfo runtime.ClientAuthInfoWriter`
argument, with or without `-P`. Pass a writer from `github.com/go-openapi/runtime/client`:

```go
resp, err := c.Operations.Admin(operations.NewAdminParams(), httptransport.BearerToken(token))
```

If the spec declares no security, there is no `authInfo` argument. Set the credentials once on the transport: the
runtime uses `DefaultAuthentication` for every call whose `authInfo` is `nil`.

```go
rt := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
rt.DefaultAuthentication = httptransport.BasicAuth(user, password) // or httptransport.BearerToken(token)
c := apiclient.New(rt, strfmt.Default)
```

Each operations package also has `NewClientWithBasicAuth(host, basePath, scheme, user, password)` and
`NewClientWithBearerToken(host, basePath, scheme, token)`.

An `http.RoundTripper` is not a client transport: `apiclient.New` takes a `runtime.ContextualTransport`, and does not
compile with a `RoundTripper`. Set it on the runtime instead: `rt.Transport = myRoundTripper`.

See [Authentication](../use-cases/codegen/client/client.md#authentication) and the runtime page
[Client authentication](https://go-openapi.github.io/runtime/usage/client/auth/#where-to-attach-it).

Originally from issues [#2243](https://github.com/go-swagger/go-swagger/issues/2243) and
[#2521](https://github.com/go-swagger/go-swagger/issues/2521).

### How do I send two credentials (an API key and a bearer token) on each call?
_Use-Case_: my spec requires an `Ocp-Apim-Subscription-Key` header and an OAuth2 bearer token. I don't see how to
pass both to the generated client.

**Answer**: combine the writers with `httptransport.Compose`, and pass the result as `authInfo` or set it as
`DefaultAuthentication`:

```go
rt.DefaultAuthentication = httptransport.Compose(
	httptransport.APIKeyAuth("Ocp-Apim-Subscription-Key", "header", key),
	httptransport.BearerToken(token),
)
```

You do not need `-P` for this: the `authInfo` argument comes from the operation's `security`.

See the runtime example
[Composing multiple credentials](https://go-openapi.github.io/runtime/usage/examples/auth/client-side/#composing-multiple-credentials).

Originally from issue [#1433](https://github.com/go-swagger/go-swagger/issues/1433).

### Can I add a header to every request?
_Use-Case_: I need to add an authorization header to each request the client makes. Before I used generated clients, I
had a `BeforeDoRequest` hook. Does go-swagger support something like this?

**Answer**: yes, two ways:

- for credentials, set `rt.DefaultAuthentication` (see above). A `runtime.ClientAuthInfoWriterFunc` that calls
  `r.SetHeaderParam(name, value)` adds any header;
- for anything else, wrap the HTTP transport in your own `http.RoundTripper` and set `rt.Transport` before the first
  call.

See [How do I add a header to every request?](codegen/faq_client.md#how-do-i-add-a-header-user-agent-request-id-to-every-request).

Originally from issue [#1972](https://github.com/go-swagger/go-swagger/issues/1972).

### How do I refresh an OAuth2 token with the generated client?
_Use-Case_: I don't understand how to handle OAuth token expiry with go-swagger generated clients. Where does the
call to the refresh endpoint go?

**Answer**: in the package `github.com/go-openapi/runtime/client/credentials`. It gets the token when a request needs it,
keeps it, and gets a new one before it expires. With a refresh token:

```go
tokens := credentials.New(credentials.RefreshToken(credentials.RefreshTokenConfig{
	TokenURL:     "https://example.com/token",
	ClientID:     clientID,
	ClientSecret: clientSecret,
	RefreshToken: refreshToken,
}))
rt.DefaultAuthentication = credentials.OAuth2(tokens)
```

For the client credentials flow (`flow: application`), use `credentials.ClientCredentials`. If you generate the client with
`--with-auth`, it has a function that fills in the token URL of the spec: see
[Set the credentials once](../use-cases/codegen/client/client.md#set-the-credentials-once).

For another way to get a token, such as `golang.org/x/oauth2`, write your own `credentials.Source`. See
[Credentials that expire](https://go-openapi.github.io/runtime/usage/client/auth/#credentials-that-expire).

Originally from issues [#2175](https://github.com/go-swagger/go-swagger/issues/2175) and [#2891](https://github.com/go-swagger/go-swagger/issues/2891).
