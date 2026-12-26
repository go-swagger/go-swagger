---
title: Generating a client
weight: 20
description: Generate a go SDK for your API.
---
## Generate an API SDK client

The toolkit has a command that will let you generate a go client for developers to interact with your API.

### Quick Start Example

Here is a minimal working example to help new users get started quickly.

#### Step 1: Create a Swagger spec

Create a file called `swagger.yaml`:

```yaml
swagger: "2.0"
info:
  title: "Todo API"
  version: "1.0.0"
host: "localhost:8080"
schemes:
  - http
paths:
  /todos:
    get:
      summary: "List all todos"
      operationId: listTodos
      responses:
        200:
          description: "OK"
          schema:
            type: array
            items:
              $ref: "#/definitions/Todo"
definitions:
  Todo:
    type: object
    properties:
      id:
        type: integer
      title:
        type: string
```

#### Step 2: Initialize a Go module

```cmd
go mod init github.com/yourname/todo-client
```

You may skip this step: `swagger generate client ... --module-path github.com/yourname/todo-client` writes the `go.mod` for you.

#### Step 3: Generate the client

```cmd
swagger generate client -f swagger.yaml -A todo
```

This will create the following structure:

```
.
├── client
│   ├── operations # or client/<tag>/ if tags are used
│   │   ├── list_todos_parameters.go
│   │   ├── list_todos_responses.go
│   │   └── operations_client.go
│   └── todo_client.go
├── go.mod
├── models
│   └── todo.go
└── swagger.yaml
```

> **Note:** If you add `tags` to your operations, go-swagger will group them under folders named after each tag. Without tags, all operations go into `client/operations/`.

#### Step 4: Use the client

```go
package main

import (
  "fmt"
  "log"

  httptransport "github.com/go-openapi/runtime/client"
  "github.com/go-openapi/strfmt"
  "github.com/yourname/todo-client/client"
  "github.com/yourname/todo-client/client/operations"
)

func main() {
  transport := httptransport.New("localhost:8080", "", []string{"http"})
  apiClient := client.New(transport, strfmt.Default)

  params := operations.NewListTodosParams()
  resp, err := apiClient.Operations.ListTodos(params)
  if err != nil {
    log.Fatal(err)
  }

  fmt.Printf("Todos: %+v\n", resp.Payload)
}
```

### Build a client

For all options, see [`generate client`](../../../usage/generate_client.md).


There is an example client provided at: <https://github.com/go-swagger/examples/tree/master/todo-list/client>.

To generate a client:

```
swagger generate client -f [http-url|filepath] -A [application-name] [--principal [principal-name]]
```

If you want to debug what the client is sending and receiving you can set the environment value DEBUG to a non-empty
value.

> **Note on folder structure:**
> - If you do **not** use tags, operations will be placed in `client/operations`
> - If you **do** use tags, operations will be grouped under folders named after each tag, e.g., `client/todo`

Use a default client, which has an HTTP transport:

```go
import (
  "fmt"
  "log"

  apiclient "github.com/myproject/client"
  "github.com/myproject/client/todos"
)

func main() {

  // make the request to get all items
  resp, err := apiclient.Default.Todos.Find(todos.NewFindParams(), nil)
  if err != nil {
    log.Fatal(err)
  }
  fmt.Printf("%#v\n", resp.Payload)
}
```

The client runtime allows for a number of [configuration
options](https://pkg.go.dev/github.com/go-openapi/runtime/client#Runtime) to be set.
To then use the client, and override the host, with a HTTP transport:

```go
import (
  "fmt"
  "log"
  "os"

  "github.com/go-openapi/strfmt"
  apiclient "github.com/myproject/client"
  "github.com/myproject/client/todos"
  httptransport "github.com/go-openapi/runtime/client"
)

func main() {

  // create the transport
  transport := httptransport.New(os.Getenv("TODOLIST_HOST"), "", nil)

  // create the API client, with the transport
  client := apiclient.New(transport, strfmt.Default)

  // to override the host for the default client
  // apiclient.Default.SetTransport(transport)

  // make the request to get all items
  resp, err := client.Todos.Find(todos.NewFindParams(), nil)
  if err != nil {
    log.Fatal(err)
  }
  fmt.Printf("%#v\n", resp.Payload)
}
```

A parameter or a response header with an `enum` has a constant for each value, in the package of the operation, such
as `operations.ListPetsParamsStatusSold`. The server declares the same names. See
[Parameters and headers](../models/enums.md#parameters-and-headers).

### Authentication

See also [About authentication](../../../faq/faq_auth.md).

An operation method takes an `authInfo runtime.ClientAuthInfoWriter` argument when the operation has `security`
requirements, its own or the spec's global `security`. Without them, the method has no such argument.

`github.com/go-openapi/runtime/client` provides the writers:

* [`BasicAuth(user, password)`](https://pkg.go.dev/github.com/go-openapi/runtime/client#BasicAuth)
* [`APIKeyAuth(name, in, value)`](https://pkg.go.dev/github.com/go-openapi/runtime/client#APIKeyAuth), with `in`
  set to `"header"` or `"query"`
* [`BearerToken(token)`](https://pkg.go.dev/github.com/go-openapi/runtime/client#BearerToken)
* [`Compose(auths...)`](https://pkg.go.dev/github.com/go-openapi/runtime/client#Compose) applies several writers

Pass one writer per call:

```go
import (
  "fmt"
  "log"
  "os"

  "github.com/go-openapi/strfmt"
  apiclient "github.com/myproject/client"
  "github.com/myproject/client/todos"
  httptransport "github.com/go-openapi/runtime/client"
)

func main() {

  // create the API client
  client := apiclient.New(httptransport.New("", "", nil), strfmt.Default)

  // make the authenticated request to get all items
  bearerTokenAuth := httptransport.BearerToken(os.Getenv("API_ACCESS_TOKEN"))
  // basicAuth := httptransport.BasicAuth(os.Getenv("API_USER"), os.Getenv("API_PASSWORD"))
  // apiKeyQueryAuth := httptransport.APIKeyAuth("apiKey", "query", os.Getenv("API_KEY"))
  // apiKeyHeaderAuth := httptransport.APIKeyAuth("X-API-TOKEN", "header", os.Getenv("API_KEY"))
  resp, err := client.Todos.Find(todos.NewFindParams(), bearerTokenAuth)
  // resp, err := client.Todos.Find(todos.NewFindParams(), basicAuth)
  // resp, err := client.Todos.Find(todos.NewFindParams(), apiKeyQueryAuth)
  // resp, err := client.Todos.Find(todos.NewFindParams(), apiKeyHeaderAuth)
  if err != nil {
    log.Fatal(err)
  }
  fmt.Printf("%#v\n", resp.Payload)
}
```

Or set it once on the transport, and pass `nil` as `authInfo`. The runtime uses `DefaultAuthentication` when the
call passes no writer. It applies to every operation, public ones included: if your spec has several security schemes,
[set the credentials once](#set-the-credentials-once) instead.

```go
r := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
r.DefaultAuthentication = httptransport.BearerToken(os.Getenv("API_ACCESS_TOKEN"))
client := apiclient.New(r, strfmt.Default)

resp, err := client.Todos.Find(todos.NewFindParams(), nil)
```

Each tag package also has two shortcuts, `NewClientWithBasicAuth(host, basePath, scheme, user, password)` and
`NewClientWithBearerToken(host, basePath, scheme, token)`, which set `DefaultAuthentication` for you.

For tokens that expire, use the package
[`client/credentials`](https://pkg.go.dev/github.com/go-openapi/runtime/client/credentials). It fetches a credential
when a request needs it, and keeps it until it expires. It has the OAuth2 client credentials and refresh token grants,
and session cookies.

See [Client authentication](https://go-openapi.github.io/runtime/usage/client/auth/) in the runtime documentation.

#### Set the credentials once

Generate the client with `--with-auth` to get one more file, `{name}_auth.go`. It declares `Authentication`, with one field
for each security scheme that the operations use. Each operation then sends only the credentials it requires:

```go
import (
  "os"

  apiclient "github.com/myproject/client"
  "github.com/go-openapi/runtime/client/credentials"
)

service := apiclient.ServiceClientCredentials(os.Getenv("CLIENT_ID"), os.Getenv("CLIENT_SECRET"),
  apiclient.WithOAuth2Scopes("read"))

client := apiclient.NewHTTPClientWithAuth(nil, nil, apiclient.Authentication{
  Key:     credentials.Static(os.Getenv("API_KEY")),
  Service: credentials.New(credentials.ClientCredentials(service)),
})

resp, err := client.Todos.Find(todos.NewFindParams(), nil)
```

| Scheme in the spec | Type of the field |
|---|---|
| `basic` | `*credentials.Cache[credentials.UserPassword]` |
| `apiKey` | `*credentials.Cache[string]` |
| `apiKey` with `x-go-client-cert` | `bool` |
| `oauth2` | `*credentials.Cache[credentials.Token]` |

- `credentials.Static` holds a credential that does not change. If it is empty, because an environment variable is not
  set for example, the request fails before it is sent.
- For an `oauth2` scheme with `flow: application`, the file has a function such as `ServiceClientCredentials`. It returns a
  configuration with the `tokenUrl` of the spec: change `TokenURL` if your server uses another one. Without
  `WithOAuth2Scopes`, the server grants the default scopes of your client.
- An API key with [`x-go-cookie`](../server/authentication.md#read-an-api-key-from-a-cookie) is sent in a cookie. To log in and
  get this cookie, use `credentials.New(credentials.SessionCookie("sid", login))`, where `login` is a
  `credentials.SessionConfig` that builds the login request.
- A [client certificate](../server/authentication.md#use-a-client-certificate-as-a-credential) belongs to the connection, not to
  the request. Set it on the transport, and set the field to `true`, so that the operations know they can use it:

  ```go
  tlsClient, err := httptransport.TLSClient(httptransport.TLSClientOptions{Certificate: "client.pem", Key: "client.key"})
  // ...
  transport := httptransport.NewWithClient("api.example.com", "/", []string{"https"}, tlsClient)
  client := apiclient.New(apiclient.NewAuthTransport(transport, apiclient.Authentication{Partner: true}), nil)
  ```

  If the private key is encrypted, set `KeyPassphrase` in `TLSClientOptions`. See
  [the supported encryptions](../server/server-configuration.md#use-an-encrypted-private-key).

- For the other `oauth2` flows, get the token yourself, and pass `credentials.Static(credentials.Token{AccessToken: token})` or
  your own `credentials.Source`.
- If `security` has several alternatives, the operation sends the first one for which all the credentials are set. If
  there is none, the call returns an error and sends nothing, unless the operation accepts anonymous requests.
- An `authInfo` passed to the operation takes precedence.
- If you build the transport yourself, wrap it: `apiclient.New(apiclient.NewAuthTransport(transport, auth), nil)`. Do the
  same when you call `SetTransport`, which replaces the wrapper.
- If your application is named `authentication`, the type is `ClientAuthentication`.

### Handle error responses

An operation method returns the success response, or an `error`. Every response the spec declares has its own
generated type, and the non-2xx ones implement `error`. Take this operation:

```yaml
paths:
  /users/{id}:
    get:
      operationId: getUser
      tags: [users]
      parameters:
        - {name: id, in: path, required: true, type: string}
      responses:
        200:
          description: OK
          schema:
            $ref: "#/definitions/User"
        400:
          description: bad request
          schema:
            $ref: "#/definitions/Error"
        default:
          description: error
          schema:
            $ref: "#/definitions/Error"
```

`GetUser` returns `*users.GetUserOK` on success. On failure, `err` holds one of:

| `err` type | When | What you get |
|---|---|---|
| `*users.GetUserBadRequest` | the server answered 400 | `Payload` (a `*models.Error`) |
| `*users.GetUserDefault` | any other status: `default` catches it | `Payload` and `Code()` |
| `*runtime.APIError` | a status the spec does not declare, and no `default` | `Code` only: see below |
| any other `error` | the call failed before a response: network, timeout, or a body the client could not decode | the message |

Use `errors.As` or a type switch to get the payload back:

```go
resp, err := c.Users.GetUser(users.NewGetUserParams().WithID(id))
if err != nil {
	var badRequest *users.GetUserBadRequest
	var other *users.GetUserDefault
	var apiErr *runtime.APIError

	switch {
	case errors.As(err, &badRequest):
		log.Printf("400: %s", badRequest.Payload.Message)
	case errors.As(err, &other):
		log.Printf("%d: %s", other.Code(), other.Payload.Message)
	case errors.As(err, &apiErr):
		log.Printf("undeclared response %d", apiErr.Code)
	default:
		log.Printf("request failed: %v", err)
	}
	return
}
fmt.Println(resp.Payload.Name)
```

Do not switch on the model type (`*models.Error`): it is the `Payload` of the response type, not the error.

Every response type also has `IsSuccess()`, `IsRedirect()`, `IsClientError()`, `IsServerError()` and `IsCode(int)`.

#### Read the body of an undeclared response

For a status the spec does not declare, the client returns a `*runtime.APIError` whose `Response` field holds the
`runtime.ClientResponse`. Its `Code()`, `Message()` and `GetHeader()` work, but `Body()` returns
`http: read on closed response body`: the runtime closes the body when the operation method returns.

The best fix is in the spec: declare the status, or a `default` response with a schema.

When you cannot, read the body before it is closed. This `ClientOption` wraps the generated response reader and copies
the body into `APIError.Response`:

```go
// keepErrorBody copies the body of a response the spec does not declare
// into the returned *runtime.APIError.
func keepErrorBody(op *runtime.ClientOperation) {
	next := op.Reader
	op.Reader = runtime.ClientResponseReaderFunc(func(resp runtime.ClientResponse, cons runtime.Consumer) (any, error) {
		result, err := next.ReadResponse(resp, cons)
		var apiErr *runtime.APIError
		if errors.As(err, &apiErr) {
			body, readErr := io.ReadAll(resp.Body())
			if readErr != nil {
				return nil, readErr
			}
			apiErr.Response = string(body)
		}
		return result, err
	})
}
```

Pass it to any operation method: `c.Users.NoDefault(users.NewNoDefaultParams(), keepErrorBody)`. The error then
reads `[GET /nodefault] noDefault (status 401): "You are not authorized"`.

### Upload a file

Declare a `formData` parameter of `type: file`, and `multipart/form-data` in `consumes`:

```yaml
paths:
  /upload:
    post:
      operationId: upload
      tags: [files]
      consumes:
        - multipart/form-data
      parameters:
        - name: file
          in: formData
          type: file
          required: true
        - name: comment
          in: formData
          type: string
      responses:
        200:
          description: OK
```

The generated parameter is a `runtime.NamedReadCloser`. An `*os.File` satisfies it. For data in memory, wrap any
`io.Reader` with `runtime.NamedReader(filename, reader)`:

```go
f, err := os.Open("report.pdf")
if err != nil {
	log.Fatal(err)
}
defer f.Close()

_, err = c.Files.Upload(files.NewUploadParams().WithFile(f))

// or, from memory:
comment := "generated report"
_, err = c.Files.Upload(files.NewUploadParams().
	WithFile(runtime.NamedReader("notes.txt", strings.NewReader("in memory"))).
	WithComment(&comment))
```

The client sends a `multipart/form-data` request. The part takes the file name from `Name()`.

### Download a file

Declare the response with `type: file` (or `type: string, format: binary`), and declare the headers you want to read:

```yaml
paths:
  /download:
    get:
      operationId: download
      tags: [files]
      produces:
        - application/octet-stream
      responses:
        200:
          description: OK
          headers:
            Content-Disposition:
              type: string
          schema:
            type: file
```

The operation method then takes an `io.Writer`, and copies the body into it:

```go
out, err := os.Create("download.bin")
if err != nil {
	log.Fatal(err)
}
defer out.Close()

resp, err := c.Files.Download(files.NewDownloadParams(), out)
if err != nil {
	log.Fatal(err)
}
fmt.Println(resp.ContentDisposition) // attachment; filename="report.txt"
```

The client picks the consumer from the `Content-Type` of the response, not from `produces`. The transport has a
consumer for `application/octet-stream`, which copies the body into your writer. Other media types fail:

- `image/png`, `application/zip` and other unknown types fail with `no consumer: "image/png"`;
- `text/plain` goes to the text consumer, which cannot write to an `io.Writer`:
  `cannot decode text into *bytes.Buffer` (older runtimes: `(*bytes.Buffer) is not supported by the TextConsumer`).

Register the byte stream consumer for the media types the server sends, or for all unknown types with `*/*`:

```go
rt := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
rt.Consumers["application/zip"] = runtime.ByteStreamConsumer()
rt.Consumers["text/plain"] = runtime.ByteStreamConsumer()
rt.Consumers["*/*"] = runtime.ByteStreamConsumer() // used when no other entry matches
c := apiclient.New(rt, strfmt.Default)
```

With `NewHTTPClientWithConfig`, set them with `DefaultTransportConfig().WithConsumers(map[string]runtime.Consumer{...})`.

These consumers apply to every operation of the client. The byte stream consumer also fills a `*string`, so
operations that return a plain string still work after you replace the `text/plain` consumer.

### Consuming an XML API

In order to enable XML support, you need to set the command options `--default-consumes` or `--default-produces` to an XML mime type like `application/xml` when generating the client:

```
swagger generate client -f [http-url|filepath] -A [application-name] --default-consumes application/xml
```

This is necessary regardless of whether your swagger specification already specifies XML in the consumes and produces properties.

An example using the generated client:

```go
import (
  "fmt"
  "log"

  "github.com/go-openapi/strfmt"
  "github.com/go-openapi/runtime"

  apiclient "github.com/myproject/client"
  httptransport "github.com/go-openapi/runtime/client"
)

func main() {
  r := httptransport.New(apiclient.DefaultHost, apiclient.DefaultBasePath, apiclient.DefaultSchemes)
  /*
  r.DefaultMediaType = runtime.XMLMime
  r.Consumers = map[string]runtime.Consumer{
    runtime.XMLMime: runtime.XMLConsumer(),
  }
  r.Producers = map[string]runtime.Producer{
    "application/xhtml+xml": runtime.XMLProducer(),
  }
  */
  client := apiclient.New(r, strfmt.Default)

  resp, err := client.Operations.MyGreatEndpoint(nil)
  if err != nil {
    log.Fatal(err)
  }
  fmt.Printf("%#v\n", resp.Payload)
}
```

It can under certain circumstances be necessary to manually set the DefaultMediaType and the Consumers and Producers similar to the commented-out code above, particularly if you're using special mime types like `application/xhtml+xml`.
