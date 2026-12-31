---
title: Specs and commands
weight: 20
description: Changes to the swagger commands
---
## Logs

`swagger flatten`, `swagger mixin`, `swagger diff` and `swagger serve --flatten` log their warnings as diagnostics, in the
format that `swagger generate` uses since v0.38.0. They take the same options: `--quiet`, `--colorized` and `--min-severity`.

  - The codes start with `flatten.`, `mixin.` and `diff.`.
  - `swagger generate` logs the warnings of the flattening as diagnostics, instead of
    `warning: duplicate flattened definition name resolved as …`. `--with-flatten=noverbose` still mutes them.
  - `swagger mixin` logs each value it drops or renames, with its file. Duplicates are hints, hidden by default: use
    `--min-severity=hint`. The command prints the number of collisions. Its exit code is unchanged.
  - `swagger diff` logs breaking changes as warnings when `--dest` writes the report to a file.
  - `swagger serve --flatten` logs the warnings of the flattening each time it loads the spec, also on a reload with `--watch`.

See the codes on the pages of [flatten](../../usage/flatten.md#diagnostics), [mixin](../../usage/mixin.md#diagnostics) and
[diff](../../usage/diff.md#diagnostics).

## Warnings about unknown formats

`swagger validate` warns about a `format` that go-swagger does not know for the declared `type`, such as `datetme`, or `date`
with `type: integer`. The spec is still valid, and the exit code is unchanged. `swagger generate` ignores such a format, and logs an
`info` diagnostic, `codegen.unknown-format`.

## Custom formats

The configuration file takes a `formats` section, to give a Go type to your own formats and to replace the Go type of a known
one. See [Custom formats](../../use-cases/codegen/models/custom-formats.md).

`swagger build` makes a `swagger` that has your own formats and template functions, from a Go package of your module. It then
checks the `default` and `example` values of these formats, and the servers and the clients that it generates run the same
validators. It works on every system, unlike a Go plugin. See [build](../../usage/build.md).

## Response headers with an array of dates

A generated client panicked when it read a response header declared as an array of a `strfmt` type, such as `date` or `uuid`.
It now returns the values.

## Enums of dates and durations in parameters

A generated server compared the text of a `date-time` or `duration` parameter to the values of its `enum`, so `1m` never matched:
the duration is written `1m0s`. It now compares the values.

## Deep copy of models

`--with-deep-copy` adds the methods `DeepCopyInto` and `DeepCopy` to the models. See
[Deep copy](../../usage/reference/model_options.md#deep-copy).

## uniqueItems on scalars

An array with `uniqueItems` checks its elements with `validate.UniqueScalarItems` or `validate.UniqueScalarPointerItems`
when they are strings, numbers or booleans, a strfmt type such as `strfmt.UUID`, or a model that aliases one of these.
These functions use no reflection. Other arrays still call `validate.UniqueItems`, with the same result.
They need `github.com/go-openapi/validate` v1.1.0 or later: run `go get github.com/go-openapi/validate@latest` if your
project requires an older version.

## Nullable response headers

The generator used to ignore `x-nullable` on a response header. A header with `x-nullable: true` is now a pointer, so
that an empty header differs from a missing one. Code that sets such a header must pass a pointer, as in
`WithXTag(conv.Pointer("x"))`, and code that reads it on the client must check for `nil`. Headers without the extension
do not change. See [Response headers](../../use-cases/codegen/models/nullability.md#response-headers).

## allOf with a single $ref

Specs wrap a `$ref` in `allOf` to put a description or `x-nullable` next to it. When the `$ref` names a type that is
not an object, such as a string enum, an integer, an array or a map, a property, an array item or a map value used to
become a struct that embeds the type:

```go
Status struct {
	Status
} `json:"status,omitempty"`
```

This struct does not marshal as the type: an enum is written as `{"Status":"active"}`, and reading `"active"` fails.
The field now has the type, as with a plain `$ref`: `Status Status`. `x-nullable: true`, next to the `allOf` or as a
member of it, makes a property a pointer.

A property `allOf: [$ref]` to an object, or to a base type, now has the type of the `$ref` too. v0.38 gave it a struct
that embeds the type:

```go
// v0.38
Single struct {
	Named
} `json:"single,omitempty"`

// v0.39
Single *Named `json:"single,omitempty"`
```

A property `allOf` with a `$ref` member and other members becomes a named type, such as `BoxTwo` for the property
`two` of `Box`, where v0.38 declared an anonymous struct. Before Go 1.27, `encoding/json` did not call the
`UnmarshalJSON` of the embedded type, so the anonymous struct lost the keys of `additionalProperties` and did not
decode a base type. Code that builds or reads the anonymous struct must use the new type.

A top-level definition keeps its struct.

## Optional properties of a required allOf

A property that is required and declared as an inline `allOf` made all its nested properties required, whether its
members listed them in `required` or not. The nested properties now follow the `required` of their member: an
optional string goes from `*string` with the tag `json:"b"` to `string` with `json:"b,omitempty"`.

## Aliases of definitions

A definition that is a `$ref` to a string, an array or a map is an alias of that type:

```yaml
definitions:
  Name: {type: string, minLength: 3}
  AliasOfName: {$ref: '#/definitions/Name'}
```

A model that refers to `AliasOfName` used to skip `minLength` when the name of the alias sorted before the name of the model. The
alias now gives the same code as a `$ref` to `Name`, whatever its name:

* the property is validated, so `Validate` may reject values that it used to accept;
* a required property is a pointer, as in `*AliasOfName`, when the target is a string, a number or a boolean. This code
  did not build before;
* the payload of a response that refers to an alias of an array is the array, not a pointer to it.

## Aliases of external types

A definition that is only a `$ref` to a definition with `x-go-type` follows the kind of the external type:

| `x-go-type` | The definition is generated as |
|---|---|
| `hints.kind: object` | a struct that embeds the external type |
| any other `hints.kind` | an alias of the external type |
| no `hints.kind`, with `properties` or `allOf` next to `x-go-type` | a struct that embeds the external type |
| no `hints.kind`, with none of these | an alias of the external type |

```yaml
Link:
  type: object
  x-go-type: {type: URL, import: {package: net/url}, hints: {kind: object, noValidation: true}}
Homepage:
  $ref: '#/definitions/Link'
Timeout:
  type: integer
  x-go-type: {type: Duration, import: {package: time}, hints: {kind: primitive, noValidation: true}}
ReadTimeout:
  $ref: '#/definitions/Timeout'
```

```go
type Homepage struct {
	url.URL
}

type ReadTimeout = timeext.Duration // timeext imports "time"
```

Most of these definitions did not build before. Your code changes only when the external definition declares
`properties`, `allOf` or tuple items, and is not an object by the table above, e.g. with `hints.kind: map`. Such a
definition was a struct, and is now an alias: replace `models.MyHeader{Header: h}` with `h`. To keep the struct, set
`hints.kind: object`.

The struct calls the `Validate` method of the external type. Set `hints.noValidation: true` when the type has none: the
struct now honors this hint.

With `--strict-additional-properties`, the struct now returns `json: unknown field` for a key that the external type does
not have, unless the external definition sets `additionalProperties` to `true` or to a schema. An external type with its
own `UnmarshalJSON`, such as `time.Time`, decides for itself.

## YAML and allOf

With `--struct-tags yaml`, the `$ref` member of an `allOf` now has the tag `yaml:",inline"`. `yaml.Marshal` used to write
its properties under a key of their own:

```yaml
# before
named:
  name: box
size: 2
# now
name: box
size: 2
```

The new models do not read the old layout: `yaml.Unmarshal` ignores the key `named`. Convert the YAML files that you
wrote from these models. See [Add more tags](../../use-cases/codegen/models/tags.md#add-more-tags---struct-tags).

## Errors of inline tuples

The validation errors of a tuple declared inline, such as a property `pair`, now have the index of the element:
`pair.0 in body should be at most 3 chars long`, not `pair.P0`. The errors of a tuple definition already did. The index
of an additional item now counts the elements of the tuple before it.

## Objects without properties

`--with-object-as-map` renders an object without properties as `map[string]any` instead of `any`, and `x-go-map` sets
this for one schema. The default does not change. Two cases that did not compile now do:

  - a subtype whose other `allOf` member has no type, such as `{required: [name]}`, is a struct, not an interface;
  - an `allOf` member with `minProperties` or `maxProperties` and no properties.

See [An object with no properties](../../use-cases/codegen/models/mapping.md#object-as-map).

## Set a response payload by value

A server response with a body has two more methods, `WithPayloadValue` and `SetPayloadValue`. They take the payload
by value, whether the `Payload` field is a pointer or not. See
[Set the payload of a response](../../use-cases/codegen/server/handlers.md#set-the-payload-of-a-response). A response
header named `payload-value` now becomes `PayloadValueHeader`, with a `codegen.name-conflict` warning.

## Read the status code of a server response

A server response now has a `Code() int` method, like the client response. See
[Read the status code of a response](../../use-cases/codegen/server/handlers.md#read-the-status-code-of-a-response).
A response header named `code` now becomes `CodeHeader`, with a `codegen.name-conflict` warning.

## Doc UI sends nothing to third parties

go-swagger v0.39.0 uses go-openapi/runtime v0.36.0. The documentation pages of `swagger serve` and of generated
servers change two defaults:

- Swagger UI no longer sends the spec URL to `validator.swagger.io`, so the validation badge is gone.
- Redoc 3 no longer sends usage data to Redocly.

A program that builds its own doc UI handler can turn them back on with
`docui.WithSwaggerUIOptions(docui.SwaggerUIOptions{SpecValidator: true})` and
`docui.WithRedocOptions(docui.RedocOptions{Telemetry: true})`.

## Call a server in the same process

go-openapi/runtime v0.36.0 adds `client.InProcessTransport`. A generated client calls the handler of a generated
server in the same process, with no listener. See
[Can the client call the server in the same process?](../../faq/faq_testing.md#can-the-client-call-the-server-in-the-same-process).

## Update the swagger binary

`swagger version --check` tells if a newer release exists. `swagger self-update` replaces the running binary with the
latest GitHub release, after checking its SHA-256. It leaves alone a binary installed by a package or Homebrew. See [self-update](../../usage/self-update.md).

## Order of properties in flatten and mixin

`swagger flatten` takes `--keep-spec-order`, like `swagger generate model`. `swagger mixin --keep-spec-order` now keeps
the order of the primary spec too, not only that of the mixins. See [flatten](../../usage/flatten.md).

## Vendor extensions in templates

More template data holds the vendor extensions of the spec: models and inline types, operation groups, headers,
the items of a parameter, path items (`.PathExtensions`) and the root of the spec. Custom templates get
`hasExtension` and `extension` to read them. See
[Vendor extensions](../../use-cases/codegen/customization/templates/templates.md#vendor-extensions).

## Names that take a generated method

A property, a parameter or a header named like a method or a field that go-swagger generates on the same type, such as
`validate` or `httpClient`, gave code that did not compile. The generator now adds a suffix to the Go name
(`ValidateField`, `HTTPClientParam`) and writes a `codegen.name-conflict` warning. Code that compiled does not change.
A name from `x-go-name` is kept as written, with the same warning when it conflicts.
Use `--stop-on-name-conflict` to make it an error. See
[Diagnostics](../../usage/reference/codegen_options.md#diagnostics).

## Operations, properties and security schemes with the same name

An operation without an `operationId` is named after its method and path. When another operation had that name, one of
them was missing from the generated code, e.g. `GET /items` next to `operationId: GetItems`, or `GET /users/id` next to
`GET /users/{id}`. The generator now adds a number (`GetItems2`) and writes a `codegen.operation-renamed` warning. The
operation that was missing is a new handler to implement, and may take the name that the other one had: check your
handlers. Set a unique `operationId` to choose the name.

Security schemes with the same Go name, such as `my-key` and `my_key`, gave code that did not compile. The second one is
now `MyKey2`, with a `codegen.name-conflict` warning.

The same goes for properties such as `my-prop` and `my_prop`, the headers of a response, and parameters in different
locations: the second one is now `MyProp2`. Set `x-go-name` to choose the name.

When two parameters in the same location had the same Go name, such as the query parameters `my-key` and `my_key`, one of
them was missing from the generated code, without a warning. The code now has both, as `MyKey` and `MyKey2`: check that
your code uses the right one.

## Duplicate header names

HTTP header names are not case-sensitive. `swagger validate` and `swagger generate` now reject a spec that declares both
`X-Request-Id` and `x-request-id` in the parameters of an operation, in the parameters of a path, or in the headers of a
response. They also reject a path that declares the same parameter twice. Remove one of the two. An operation can still
replace a parameter of its path.
