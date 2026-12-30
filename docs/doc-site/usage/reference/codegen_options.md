---
title: Common codegen options
weight: 1
description: Options common to code generation targets
---

### Spec loading options

* `--spec`: the file or URL of your input spec
* `--restricted`: use a restricted http client for remote $ref (prevent localhost, check DNS, etc. See [how this works](https://pkg.go.dev/github.com/go-openapi/loads#readme-security)
* `--rooted`: local $ref resolution is contained relative to root FS that you provide. This prevents the load to explore your local drive if some $ref is not trusted.

* `--allow-duplicate-keys`: accept a YAML mapping that repeats a key, and keep the first value
* `--yaml11`: read YAML documents as YAML 1.1 instead of YAML 1.2

See [How does go-swagger read YAML specs?](../../faq/faq_swagger.md#how-does-go-swagger-read-yaml-specs)

### Spec preprocessing options

* `--with-expand` (shorthand to `--with-flatten=expand`): expand the spec prior to generation (most users won't want that)
* `--with-flatten=[minimal|full|expand|verbose|noverbose|remove-unused|keep-names]`: flattens all $ref's in the spec (default: minimal, verbose)

> Some variant of spec flattening (bundling) is required prior to code generation. The default tries to alter the spec the least.
>
> `full` will also rewrite complex inlined objects as `$ref` (this will generate proper go types, no inlined `struct{}`.
>
> `remove-unused` trims away all declarations that do not get referenced by an operation (caveat: when using polymorphic
> subtypes, these might get removed because of that).
>
> `keep-names` does not attempt to jsonify the names in the newly formed $ref, and remain verbatim.

* `--skip-validation` skips the swagger spec validation step. This allows go swagger to tolerate schemas that are not supported
  by the swagger 2.0 spec (e.g. `additionalItems`). You may this way force the generator to apply your spec - use it with care,
  as the generated code may thus become invalid.

### Code generation options

#### Generation paths

* `--target`: the base directory for generating the files (default: ./). This folder must be created beforehand, unless you specify `--ensure-target`
* `--init-module`: writes a `go.mod` in the target when the target is in no module yet. The `go.mod` declares the module
  path and a `go` directive, and requires nothing: run `go mod tidy` after generation, or pass `--tidy`. No Go toolchain
  is needed to write it. When the target is already in a module, go-swagger logs it and writes nothing.
* `--module-path`: the module path declared by `--init-module` (default: the name of the target directory, with `_`, `:`
  and spaces turned into `-`). It implies `--init-module`. When the target is already in a module, generation fails.
* `--tidy`: runs `go mod tidy` once the files are written, in the module that holds the target: the target itself with
  `--init-module`, else the folder of the nearest `go.mod` above it. It adds what the generated code imports to that
  `go.mod`, and drops what no package imports any more. It needs a Go toolchain, and the network for any module missing
  from the module cache. It ignores any `go.work`. `--init-module` does not imply it, and `verify` and `--dump-data`
  skip it.
* `--api-package`: the package to save the operations (default: operations)
* `--skip-tag-packages`: skips the generation of tag-based operation packages, resulting in a flat generation
* `--server-package`: (for server only) the package for the http server
* `--main-package`: (for server only) the location of the generated main (if not skipped with `--exclude-main`)
* `--client-package`: (for client only) the location of the client SDK
* `--model-package`: (for model-only, client, CLI and server) the location of the data model
* `--cli-app-name`: (for CLI only) the cli command package
* `--cli-package`: (for CLI only) the location of the cli

The generated code lives only under one tree, which looks like:

```
  {target:="."}/
    {server-package:="restapi"}/              # API interface
      {api-package:="operations"}/
        {tag-packages:=operation tag}/        # may be skipped
    {model-package:="models"}                 # data types from #/definitions
    {client-package:="client"}/               # when generating a client
      {tag-packages:=operation tag}/          # may be skipped
    cmd/
      {main-package:=server-name}/main.go
      {cli-app-name:=api-name}/main.go        # when generating CLI
    {cli-package}/                            # when generating CLI
```

##### The package of an operation{#operation-package}

An operation goes in the package of its first tag (after `--tags` filtering). Three extensions change the package name,
for the server and the client alike:

| Extension | Where | Effect |
|---|---|---|
| `x-go-operation-tag` | on the operation | the package of this operation, whatever its tags; ignored on an operation with no tags |
| `x-go-name` | on a tag in the root `tags` list | the package of the operations with this tag |
| `x-go-operation-tag` | on a tag in the root `tags` list | the same, when the tag has no `x-go-name` |

```yaml
tags:
  - name: pets
    x-go-operation-tag: animals   # listPets goes in package animals
paths:
  /pets:
    get:
      operationId: listPets
      tags: [pets]
  /orders:
    get:
      operationId: listOrders
      tags: [pets]
      x-go-operation-tag: billing # listOrders goes in package billing
```

The name goes through the same mangling as a tag name. With `--skip-tag-packages`, all three are ignored and every
operation goes in `{api-package}`.

#### Scope

* `--operation`: specify one or several operations to include
* `--tags`: the operation tags to include
* `--skip-models`: no models will be generated (i.e. they already exist in the tree)
* `--skip-operations`: no operations will be generated
* `--existing-models`: do not generate models and reuse existing models (possibly generated from a previous run)

#### Generator general behavior

* `-A`, `--name` (`generate server`, `client`, `cli`, `support`): the name of the application. It names the API type
  (`PetshopAPI`), the client type (`Petshop`), `configure_petshop.go`, `petshop_api.go`, `petshop_client.go` and the
  `cmd/petshop-server` directory. It defaults to the `info.title` of the spec. `generate model` and
  `generate operation` use `-n`, `--name` for something else: the models or operations to generate.
* `--parallel`: the number of files rendered at the same time (default: 1, one after the other). go-swagger builds the
  data for every file first, one at a time, then renders the files concurrently: the generated code is the same
  whatever the value. Use it to speed up large specs.
* `--log-output`: write the logs and the diagnostics to this file instead of the standard error. The file is
  overwritten. This option applies to every `swagger` command.

* `--additional-initialism`: drives the name mangler - consecutive capitals that should be considered initialisms, 

> The name mangler works with a list of default initialisms (e.g. same as `revive`) that known that strings like
> `JSON`, `YAML`, `ID` etc remain all-caps. All other parts in a name get "Pascalized" (i.e. camel-case with the first letter being upper-cased).
> This option allow to add more such strings.

* `--legacy-naming`: name things as go-swagger did up to v0.36 (see [Naming](../../migrate/v0.37/naming.md))
* `--title-case-caps-runs`: title-case a word written in upper case that is not a known initialism: a definition
  `ACMEChallengeType` gives the type `AcmeChallengeType` instead of `ACMEChallengeType`. No effect with `--legacy-naming`
  (see [Naming](../../migrate/v0.37/naming.md#words-in-upper-case))
* `--with-custom-formatter`: deprecated and ignored. go-swagger always formats with `codegen/formatting`
  (see [Formatting generated code](../../use-cases/codegen/customization/templates/template_layout.md#formatting-generated-code))

#### Diagnostics

The generator writes diagnostics on the standard error: warnings about the parts of the spec it skipped or worked
around, then one line with the number of files, models, operations and operation packages written, and one with the
packages from other modules that the generated code imports, which your `go.mod` needs (not with `--tidy`). An error
that stops the generation is an `error` diagnostic, with the code `cmd.failed`. A file that a template writes only
once (`skip_exists`, such as `configure_{name}.go`) and that exists already gets an `info` diagnostic,
`codegen.skipped-file`. A `format` that go-swagger does not know gets an `info` diagnostic too, `codegen.unknown-format`:
the Go type is then the one of the swagger type, such as `string` or `int64`. A format of the configuration file that the
spec does not use gets `codegen.unused-format`, at the same level.
`codegen.registered-format` lists the keys that the configuration file omits, for a format that
[you also register](../../use-cases/codegen/models/custom-formats.md#with-a-configuration-file).
Each diagnostic has a severity, a code such as `codegen.undecodable-media` and, when it is about an operation, the JSON
pointer of that operation in the spec.

The flattening of the spec reports its name conflicts there too: see [flatten](../flatten.md#diagnostics).

A property, a parameter or a response header may take the name of a method or a field that go-swagger generates on
the same type: a property `validate` and the method `Validate`, a parameter `httpClient` and the field `HTTPClient`.
The generator then adds a suffix to the Go name (`ValidateField`, `HTTPClientParam`, `PayloadHeader`, then a number if
the name is still taken), and writes a warning with the code `codegen.name-conflict`. Set `x-go-name` to choose the
name. A name set with `x-go-name` is kept as written: if it conflicts, the warning says so, and the code does not
compile. Some methods depend on options, such as `Get<Name>` with `--generate-getters`: the same spec may then give other
field names with other options.

Two properties of a model such as `my-prop` and `my_prop` have the same Go name. The first one in sorted order keeps it,
and the other gets a number, `MyProp2`, with the same warning. A property with `x-go-name` always keeps its name, and so
does a discriminator. The same goes for the headers of a response and for the parameters of an operation.

Two security schemes such as `my-key` and `my_key` also have the same Go name. The first one in sorted order keeps it,
the other becomes `MyKey2`, with the same warning. Rename one of the schemes in the spec to choose the names.

* `--stop-on-name-conflict`: stop with an error at the first name conflict, instead of renaming the field or the scheme.

* `--min-severity`: the lowest severity shown, from lowest to highest `hint`, `info`, `warning`, `error`. The default,
  `info`, shows everything but the hints. A hint records a choice the generator made: the spec type it infers for an
  external type, the name it gives an operation whose `operationId` is taken, or the names it gives parameters that
  share a name across locations, such as `PathID` and `QueryID`.
* `--colorized`: color the diagnostics.
* `-q`, `--quiet`: write no diagnostics. An error that stops the command is still printed, without the diagnostic
  format. `swagger -q` does the same for every command.

#### Consumers & Producers

* `--default-scheme` the default scheme for this API (default: http)
* `--default-produces` the default mime type that API operations produce (default: application/json)
* `--default-consumes` the default mime type that API operations consume

These defaults are normally provided by the spec: so the flags only provide failsafe defaults when the spec doesn't provide any explicit
scheme and produces/consumes.

See the [API configuration](../../use-cases/codegen/server/server-configuration) section to inject custom producers and consumers.

#### Generated content

* `--copyright-file`: insert a copyright header from a file into the generated code.
  The same file can add a build tag to every generated file: see [the FAQ](../../faq/faq_setup.md#how-do-i-add-a-build-tag-to-the-generated-files).
* `--return-errors`: handlers explicitly return an error as the second value(see the [example snippet](#error-responder) below)
* `--strict-responders`: use a strict type for the handler return value (see the [example snippet](#strict-responder) below)


#### Authentication

Options to injecct a custom principal type to the authorizer.

* `--principal`: fully qualified type to use as the injected security principal (see the [example snippet](#security-principal) below)
* `--principal-is-interface`: instruct the generator that the provided principal is an interface, not a concrete type

### Templates customization options

* `--allow-template-override`: deprecated and ignored. Every template may be overridden
* `--config-file`: configuration file to use for overriding template options
* `--dump-data`: the json data model consumed by templates (for debugging or authoring templates)
* `--template-dir`: alternative template override directory
* `--template-plugin`: a Go plugin that adds template functions or registers formats
* `--template=[stratoscale]`: load contributed templates
* `--with-sprig`: add the [sprig](https://masterminds.github.io/sprig/) functions to the templates

See [Migrate to v0.37.0](../../migrate/v0.37/templates.md) if your templates were written for v0.36.

Compare the built-in server with the contributed one:

{{< try preset="todo-list" action="server" flip="--template=stratoscale" open="restapi/configure_private_to_do_list.go" >}}

## Examples

### Responder with error{#error-responder}

{{< try preset="todo-list" action="server" flip="--return-errors" open="restapi/operations/tasks/get_tasks.go" >}}

**With default handler returning responder**:

```go
// FindHandler interface for that can handle valid find params
type FindHandler interface {
	Handle(FindParams, any) middleware.Responder
}

// Handle executing the request and returning a response
func (fn FindHandlerFunc) Handle(params FindParams, principal any) middleware.Responder {
	return fn(params, principal)
}

// FindHandler interface for that can handle valid find params
type FindHandler interface {
	Handle(FindParams, any) middleware.Responder
}
```

**With handler returning error explicitly**:

```go
// FindHandler interface for that can handle valid find params
type FindHandler interface {
	Handle(FindParams) (middleware.Responder, error)
}

// FindHandlerFunc turns a function with the right signature into a find handler
type FindHandlerFunc func(FindParams) (middleware.Responder, error)

// Handle executing the request and returning a response
func (fn FindHandlerFunc) Handle(params FindParams) (middleware.Responder, error) {
	return fn(params)
}
```

See the full example [here](https://goswagger.io/examples/guides/servers/error-handling)/

### Responder vs strict responder{#strict-responder}

{{< try preset="todo-list" action="server" flip="--strict-responders" open="restapi/operations/tasks/get_tasks_responses.go" >}}

```go
import "github.com/go-openapi/runtime/middleware"
// Responder is an interface for types to implement
// when they want to be considered for writing HTTP responses.
type Responder interface {
	WriteResponse(http.ResponseWriter, runtime.Producer)
}
```

**Handler with default responder**:
```go
// FindHandler interface for that can handle valid find params
type FindHandler interface {
	Handle(FindParams, any) middleware.Responder
}

// FindHandler interface for that can handle valid find params
type FindHandler interface {
	Handle(FindParams, any) middleware.Responder
}

type Find struct {
	Context *middleware.Context
	Handler FindHandler
}

// FindOK OK
//
// swagger:response findOK
type FindOK struct {
	// In: Body
	Payload []*models.Item `json:"body,omitempty"`
}
```

**Handler with strict responder**:

The strict responder enforce that only a specific handler responds.

```go
type FindResponder interface {
	middleware.Responder
	FindResponder()
}

// FindHandler interface for that can handle valid find params
type FindHandler interface {
	Handle(FindParams, any) FindResponder

type Find struct {
	Context *middleware.Context
	Handler FindHandler
}

// swagger:response findOK
type FindOK struct {
	// In: Body
	Payload []*models.Item `json:"body,omitempty"`
}
...
func (o *FindOK) FindResponder() {} // implements FindResponder
```

See the full example [here](https://goswagger.io/examples/guides/servers/strict-server).

### Security principal

By default the security principal is untyped.

**Default security principal**:
```go
// CreateHandlerFunc turns a function with the right signature into a create handler
type CreateHandlerFunc func(CreateParams, any) middleware.Responder
```

**Custom security principal**:

Here we generated with `--with-principal models.Principal`. By default, code generation assumes this is a
concrete type:

`models/principal.go`:
```go
type Principal string
```

```go
import (
        "net/http"

        "github.com/go-openapi/runtime/middleware"
        "github.com/go-swagger/examples/authentication/models"
)

// CreateHandlerFunc turns a function with the right signature into a create handler
type CreateHandlerFunc func(CreateParams, *models.Principal) middleware.Responder

// Handle executing the request and returning a response
func (fn CreateHandlerFunc) Handle(params CreateParams, principal *models.Principal) middleware.Responder {
        return fn(params, principal)
}

// CreateHandler interface for that can handle valid create params
type CreateHandler interface {
        Handle(CreateParams, *models.Principal) middleware.Responder
}
```

How the principal is resolved before calling the handler:
```go
func (o *Create) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
        route, rCtx, _ := o.Context.RouteInfo(r)
        if rCtx != nil {
                *r = *rCtx
        }
        params := NewCreateParams()
        uprinc, aCtx, err := o.Context.Authorize(r, route) // the authorizer's promise is to return a *model.Principal
        if err != nil {
                o.Context.Respond(rw, r, route.Produces, route, err) // authorizer failed, e.g. unauthenticated, etc.
                return
        }
        if aCtx != nil {
                *r = *aCtx
        }
        var principal *models.Principal
        if uprinc != nil {
                principal = uprinc.(*models.Principal) // this is really a models.Principal, I promise
        }

        if err := o.Context.BindValidRequest(r, route, &params); err != nil { // bind params
                o.Context.Respond(rw, r, route.Produces, route, err)
                return
        }

        res := o.Handler.Handle(params, principal) // actually handle the request

        o.Context.Respond(rw, r, route.Produces, route, res)

}
```

**Custom security principal (interface)**:

Here we generated with `--with-principal github.com/myplace/custom.Principal --principal-is-interface`. This prevents
the code generator from passing a pointer.

```go
type Principal interface {
  Name() string
}
```

```go
import "github.com/myplace/custom"

// CreateHandlerFunc turns a function with the right signature into a create handler
type CreateHandlerFunc func(CreateParams, custom.Principal) middleware.Responder // no pointer to the interface

// Handle executing the request and returning a response
func (fn CreateHandlerFunc) Handle(params CreateParams, principal custom.Principal) middleware.Responder {
        return fn(params, principal)
}

// CreateHandler interface for that can handle valid create params
type CreateHandler interface {
        Handle(CreateParams, custom.Principal) middleware.Responder
}
```

See full examples [here](https://goswagger.io/examples/guides/authentication).
