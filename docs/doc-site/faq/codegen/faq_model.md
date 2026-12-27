---
title: About generating models
date: 2023-01-01T01:01:01-08:00
weight: 30
description: Questions about generated models
---
<!-- Questions about model generation -->

See also [Pointers and zero values](../../use-cases/codegen/models/nullability.md),
[Use your own Go types](../../use-cases/codegen/models/external-types.md),
[Validation](../../use-cases/codegen/models/validation.md) and
[How schemas map to Go types](../../use-cases/codegen/models/mapping.md).

## Pointers and zero values

### Why is an array of `$ref` objects a slice of pointers?
_Use-Case_: when a response is an array whose items are a `$ref` to a definition, the generated code is a slice of
pointers, `[]*JobInfo`. I must convert my `[]JobInfo` to `[]*JobInfo`. An array of a primitive type, such as
`[]JobID`, is a slice of values. Can I choose?

**Answer**: object elements of a slice are pointers by default; primitive elements are values. Set
`x-nullable: false` on the object definition to make every reference to it a value:

```yaml
definitions:
  JobInfo:
    type: object
    x-nullable: false
    properties:
      name:
        type: string
  JobInfos:
    type: array
    items:
      $ref: '#/definitions/JobInfo'
```

`JobInfos` becomes `[]JobInfo`. `x-nullable: false` next to the `$ref` in `items` has no effect: Swagger 2.0 ignores
keys next to a `$ref`.

See [Which fields become pointers](../../use-cases/codegen/models/nullability.md#which-fields-become-pointers) and
[Force a value](../../use-cases/codegen/models/nullability.md#force-a-value-x-nullable-false).

Originally from issue [#1211](https://github.com/go-swagger/go-swagger/issues/1211).

### How do I send `0` or `false` in a PATCH request?
_Use-Case_: an optional number or boolean gets `omitempty` in its JSON tag, so `encoding/json` drops `0` and `false`.
My PATCH request cannot set an attribute back to its default, because the server updates only the attributes it
receives. Should I add `x-nullable` to every attribute? Does go-swagger support JSON Patch or JSON Merge Patch?

**Answer**: yes, set `x-nullable: true` on each property that a PATCH may set to its zero value. The field becomes a
pointer: `nil` is left out of the request, `false` and `0` are sent.

```yaml
definitions:
  QueueUpdate:
    type: object
    properties:
      enabled:
        type: boolean
        x-nullable: true
```

`Enabled` becomes `*bool`. Use `conv.Pointer(false)` from `github.com/go-openapi/swag/conv` to set it.

Swagger 2.0 has no support for JSON Patch (RFC 6902). A merge-patch body is an ordinary object schema, so the same
`x-nullable: true` applies. The model still cannot send an explicit `null`, as merge patch uses to delete a key: `nil`
is omitted.

See [Zero values and `omitempty`](../../use-cases/codegen/models/nullability.md#zero-values-and-omitempty).

Originally from issues [#959](https://github.com/go-swagger/go-swagger/issues/959),
[#1830](https://github.com/go-swagger/go-swagger/issues/1830) and
[#1834](https://github.com/go-swagger/go-swagger/issues/1834).

### Why is an unset `date-time` sent as `0001-01-01T00:00:00.000Z`?
_Use-Case_: an optional `type: string, format: date-time` property is serialized as `0001-01-01T00:00:00.000Z` when
I leave it unset. I do not want any value sent.

**Answer**: the field is a `strfmt.DateTime`, a struct. `encoding/json` never omits a struct, whatever the tag, so the
zero value is written. Set `x-nullable: true` on the property: the field becomes `*strfmt.DateTime`, and `nil` is
omitted. `x-go-nullable` is not an extension go-swagger reads.

See [Zero values and `omitempty`](../../use-cases/codegen/models/nullability.md#zero-values-and-omitempty).

Originally from issue [#2518](https://github.com/go-swagger/go-swagger/issues/2518).

## Types and names

### Why is my property `Guid` renamed `GUID`?
_Use-Case_: a property named `Guid` becomes the Go field `GUID`. Is "GUID" a special keyword?

**Answer**: `GUID` is one of the default initialisms of the name mangler in `go-openapi/swag/mangling`, like `ID` and
`HTTP`. Set `x-go-name: Guid` on the property to choose the Go name. The JSON tag keeps the spec name.

`--additional-initialism` adds initialisms. No option removes one.

See [Rename a type or a field](../../use-cases/codegen/models/mapping.md#rename-a-type-or-a-field-x-go-name).

Originally from issue [#1864](https://github.com/go-swagger/go-swagger/issues/1864).

### Why is my property `validate` named `ValidateField`?
_Use-Case_: a model has a property `validate`, and its Go field is `ValidateField`.

**Answer**: every model has a method `Validate`. A struct cannot have a field and a method with the same name, so the
generator adds a suffix to the field and writes a `codegen.name-conflict` warning. The same goes for the other generated
methods and fields: `MarshalBinary`, `HTTPClient` on client parameters, `Payload` on responses, and so on. Set
`x-go-name` on the property to choose the Go name. The JSON tag keeps the spec name. The generator keeps a name from
`x-go-name` as written, even when it conflicts.

Use `--stop-on-name-conflict` to make such a conflict an error instead.

See [Diagnostics](../../usage/reference/codegen_options.md#diagnostics).

Originally from issue [#1857](https://github.com/go-swagger/go-swagger/issues/1857).

### How do I get `time.Time` instead of `strfmt.DateTime`?
_Use-Case_: I want a `time.Time` field, for example so that GORM handles `CreatedAt` for me. `strfmt.DateTime`
marshals as `2006-01-02T15:04:05.000Z07:00`, which I did not expect.

**Answer**: put `x-go-type` on the property, with `hints.noValidation: true`, because `time.Time` has no `Validate`
method:

```yaml
definitions:
  Job:
    type: object
    properties:
      finishedTime:
        type: string
        x-go-type:
          type: Time
          import:
            package: time
          hints:
            noValidation: true
```

`FinishedTime` becomes `timeext.Time`, an import of `time` under another name.

You can keep `format: date-time` on that property: `noValidation` skips the format check too.

Or keep `strfmt.DateTime` and change its output format once, for the whole program:

```go
strfmt.MarshalFormat = strfmt.RFC3339Micro
```

See [Replace a property or an array item](../../use-cases/codegen/models/external-types.md#replace-a-property-or-an-array-item)
and [Give the type `Validate` and `ContextValidate`](../../use-cases/codegen/models/external-types.md#give-the-type-validate-and-contextvalidate).

Originally from issue [#2121](https://github.com/go-swagger/go-swagger/issues/2121).

### How do I get `uuid.UUID` instead of `strfmt.UUID`?
_Use-Case_: my code uses `uuid.UUID` from `github.com/google/uuid`. `format: uuid` gives `strfmt.UUID`, a string I
must parse each time. Can the models use `uuid.UUID` directly?

**Answer**: put `x-go-type` on the property, or on an array's `items`:

```yaml
definitions:
  Device:
    type: object
    properties:
      id:
        type: string
        format: uuid
        x-go-type:
          type: UUID
          import:
            package: github.com/google/uuid
          hints:
            noValidation: true
      peers:
        type: array
        items:
          type: string
          format: uuid
          x-go-type:
            type: UUID
            import:
              package: github.com/google/uuid
            hints:
              noValidation: true
```

`ID` becomes `uuid.UUID` and `Peers` becomes `[]uuid.UUID`. `uuid.UUID` has `MarshalText` and `UnmarshalText`, so it
reads and writes the JSON string. Without `hints.noValidation: true`, the models do not compile:
`m.ID.Validate undefined`. `hints.kind` is not needed.

See [Replace a property or an array item](../../use-cases/codegen/models/external-types.md#replace-a-property-or-an-array-item).

Originally from issue [#2721](https://github.com/go-swagger/go-swagger/issues/2721).

### Can I add my own `format` and check it with `RegisterFormat`?
_Use-Case_: I call `api.RegisterFormat("custom", customFormatter, customValidator)` and use `format: custom` in my
spec, but the generated model ignores it. Is `RegisterFormat` only useful with `x-go-type`?

**Answer**: declare the format in the `formats` section of the configuration file, with its Go type. The generated code then
uses this type, and registers the format with your validator. See
[Custom formats](../../use-cases/codegen/models/custom-formats.md).

Without it, the generator maps only the formats it knows from `go-openapi/strfmt`. A `format` it does not know gives a
plain `string`, and `Validate` does not check it, so a validator registered for that name never runs.

`RegisterFormat` adds the format to `strfmt.Default`, the registry the generated server passes to `Validate`. It works
for a format the generator knows: registering `uuid` again replaces the `uuid` check for every `strfmt.UUID` field.

See also [Dates, UUIDs and other formats](../../use-cases/codegen/models/mapping.md#formatted-types).

Originally from issue [#2321](https://github.com/go-swagger/go-swagger/issues/2321).

### How to validate dates and times?
_Use-Case_: how do I check that a string is a date, or a date and time?

**Answer**: use `format: date` for an RFC 3339 full date (`2006-01-02`), and `format: date-time` for an RFC 3339
timestamp. The fields become `strfmt.Date` and `strfmt.DateTime`, and `json.Unmarshal` rejects a malformed value.
[`go-openapi/strfmt`](https://github.com/go-openapi/strfmt) supports many more formats.

See [How do I validate dates and times?](../../use-cases/codegen/models/mapping.md#how-do-i-validate-dates-and-times).

Originally from issue [#643](https://github.com/go-swagger/go-swagger/issues/643).

## allOf and polymorphism

### How do I get rid of the `AllOf0` type with `allOf`?
_Use-Case_: `productV1` is an `allOf` with a single `$ref` to `product`. The generated `ProductV1` embeds a
`ProductV1AllOf0` type. I want the fields of `product` in `ProductV1`.

**Answer**: current versions do not generate `ProductV1AllOf0` here. An `allOf` member that is a `$ref` to a
definition in the same spec gives an embedded type:

```go
type ProductV1 struct {
	Product
}
```

When the `$ref` points to another file, as in `./models.yaml#/definitions/product`, the fields of `product` are copied
into `ProductV1`. A type named `...AllOfN` appears only for an inline member that needs its own type.

See [Schemas that become structs](../../use-cases/codegen/models/mapping.md#schemas-that-become-structs).

Originally from issue [#1941](https://github.com/go-swagger/go-swagger/issues/1941).

### How do I declare an array whose items have different shapes?
_Use-Case_: my `actions` array mixes objects with different properties: one has `minimumMargin`, another
`priceTiers`, another `ruleName`. Each has an `action` field. Can go-swagger generate that?

**Answer**: Swagger 2.0 has no `oneOf`. Two ways:

- declare a base type with `discriminator: action`, and one subtype per kind of action with `allOf`. The array items
  are a `$ref` to the base type. The generator writes a Go interface and reads each item into the right struct;
- declare `items: {type: object}` with no properties. The items become `any`, and the generated code does not check
  them.

See [Base types and subtypes](../../use-cases/codegen/models/polymorphism.md) and
[Schemas that become `any`](../../use-cases/codegen/models/json-schema-support.md#schemas-that-become-any).

Originally from issue [#2568](https://github.com/go-swagger/go-swagger/issues/2568).

### Can an operation return different models depending on a query parameter?
_Use-Case_: I have a POST request that returns different object models based on the query parameters. Can I declare
several schemas for the same status code? Can the request body also take different models?

**Answer**: no. OpenAPI 2.0 allows one schema per status code, and one body parameter. Declare a base type with a
`discriminator`, and one subtype per model. Use the base type in the response, or in the body: the generated code
reads the discriminator and returns the right struct.

See [Base types and subtypes](../../use-cases/codegen/models/polymorphism.md).

Originally from issue [#932](https://github.com/go-swagger/go-swagger/issues/932).

## Reusing types and packages

### How do I use models from another package?
_Use-Case_: my server is a proxy to another API, and the client for that API, with its models, lives in another
repository. I want the server to return the client's models without copying them.

**Answer**: generate the server with `--existing-models` and `--skip-models`. The operations then import that package
as `models`, and expect a type named after each definition:

```cmd
swagger generate server -f swagger.yaml --existing-models github.com/me/my-client/pkg/models --skip-models
```

To replace only some definitions, put `x-go-type` on each of them instead.

See [Reuse a whole models package](../../use-cases/codegen/models/external-types.md#reuse-a-whole-models-package---existing-models)
and [Replace a definition](../../use-cases/codegen/models/external-types.md#replace-a-definition).

Originally from issue [#1702](https://github.com/go-swagger/go-swagger/issues/1702).

### How do I use different model packages for different operations?
_Use-Case_: the models of my `task` operations are in `my/task/models`, and those of my `file` operations in
`my/file/models`. `--existing-models` takes only one package.

**Answer**: `--existing-models` takes one package for the whole generation. Put `x-go-type` on each definition to
point it at its own package:

```yaml
definitions:
  Task:
    type: object
    x-go-type:
      type: Task
      import:
        package: my/task/models
  File:
    type: object
    x-go-type:
      type: File
      import:
        package: my/file/models
```

The generator does not write `Task` and `File`: every reference to them uses the type from its own package. Both
packages are named `models`, and the generator does not tell them apart: set `import.alias` on one of them, or the
code does not compile. Each type needs `Validate` and `ContextValidate` methods.

See [Replace a definition](../../use-cases/codegen/models/external-types.md#replace-a-definition) and
[Choose the import name](../../use-cases/codegen/models/external-types.md#choose-the-import-name).

Originally from issue [#2954](https://github.com/go-swagger/go-swagger/issues/2954).

### How to avoid deep copies of complex data structures that need to be marshalled across the API?
_Use-Case_:
>An API that provides access to a complex data structure, defined and governed by a subsystem, should not have to spec the
>same data model to be marshalled, as this would require a deep copy of the data structure from the subsystem to the API layer's
>model universe.
>
>Further, a subsystem that builds a complex hierarchical data structure to support its own requirements for efficiency,
>access, and serialization does not want the types of the API data model to be injected into its namespace.

**Answer**: three ways, depending on what you want:

- use the subsystem's types in the API models: point each definition to them with `x-go-type`. The subsystem does not
  import anything from the API. Its types need `Validate` and `ContextValidate`, or `hints.noValidation: true`;
- write the body yourself: return your own `middleware.Responder` from the handler. Its `WriteResponse` gets the
  `http.ResponseWriter`, and may marshal the subsystem's structs directly;
- start from the Go code: annotate the subsystem's structs and run `swagger generate spec`.

See [Use your own Go types](../../use-cases/codegen/models/external-types.md).

## Validation

### Can I write my own validation code?
_Use-Case_: is it possible to write my own validation code for custom types? For example, a book by "Some author" must
not cost more than 1000.

**Answer**: the generated `Validate` has no hook. Three ways:

- call your check after `Validate`, in your own code;
- replace the type with `x-go-type`, and write `Validate` and `ContextValidate` on it yourself. The generated models
  call them;
- override a template with `--template-dir`, for a check you need on many types. See the next question.

See [Custom validation](../../use-cases/codegen/models/validation.md#custom-validation).

Originally from issues [#997](https://github.com/go-swagger/go-swagger/issues/997) and
[#1334](https://github.com/go-swagger/go-swagger/issues/1334).

### Can I add a new validation keyword, such as `maxBytes`?
_Use-Case_: I want to check that a string is at most N bytes long. `maxLength` counts characters. Can I add the check
without overriding the whole `schemavalidator.gotmpl`, and can I turn it on with a new keyword?

**Answer**: go-swagger will not add a `maxBytes` keyword. Put your own extension, such as `x-max-bytes`, on the
property, and override the `primitivefieldvalidator` template to read it. You need not copy the whole
`schemavalidator.gotmpl`: a file `schemavalidator/primitivefieldvalidator.gotmpl` in your template directory replaces
that one template.

See [Override a single template](../../use-cases/codegen/customization/templates/templates.md#override-a-single-template).

Originally from issue [#2567](https://github.com/go-swagger/go-swagger/issues/2567).

### Can I use go-playground/validator instead?
_Use-Case_: Gin uses [go-playground/validator](https://github.com/go-playground/validator). I would like one validator
for both Gin and go-swagger.

**Answer**: the generated `Validate` methods are plain Go code, written for each type from the spec. They use no
reflection and read no struct tags, so go-swagger cannot use go-playground/validator. To run go-playground checks too,
add `validate:"..."` tags with `x-go-custom-tag`:

```yaml
email:
  type: string
  format: email
  x-go-custom-tag: 'validate:"required,email"'
```

See [Write a tag by hand](../../use-cases/codegen/models/tags.md#write-a-tag-by-hand-x-go-custom-tag).

Originally from issue [#2793](https://github.com/go-swagger/go-swagger/issues/2793).

### What is `ContextValidate`, and how do I accept `readOnly` fields?
_Use-Case_: after upgrading to v0.26, every model has a new `ContextValidate` method. Can I ignore it? Separately: my
POST body has `readOnly` fields such as `id`. How does `readOnly` relate to my Gin and GORM tags?

**Answer**: `ContextValidate` checks `readOnly` properties, and nothing else. Ignore it if your spec has no `readOnly`.

`ContextValidate` rejects a non-zero `readOnly` field when the context comes from `validate.WithOperationRequest`.
The generated server does this for request bodies: a POST body with an `id` set fails with `id in body is readOnly`.
With `context.Background()`, or in a response, `ContextValidate` returns `nil`.

`readOnly` in the spec adds no Gin or GORM tag. Add those with `x-go-custom-tag`, for example
`x-go-custom-tag: 'binding:"-" gorm:"primaryKey"'`.

See [Check `readOnly`](../../use-cases/codegen/models/validation.md#check-readonly-contextvalidate).

Originally from issues [#2378](https://github.com/go-swagger/go-swagger/issues/2378) and
[#2524](https://github.com/go-swagger/go-swagger/issues/2524).

## Databases

### Can I use the generated models with GORM?
_Use-Case_: how do I connect the generated models to a database with GORM? Can a generated struct embed `gorm.Model`?

**Answer**: go-swagger generates the API contract. It has no support for persistence. Three ways to use GORM:

- add GORM tags to the generated fields with `x-go-custom-tag`:

  ```yaml
  isActive:
    type: boolean
    x-go-custom-tag: 'gorm:"column:isactive;default:true"'
  ```

- embed the generated model in your own database struct:

  ```go
  type DBUser struct {
  	gorm.Model
  	models.User
  }
  ```

  If `User` has an `ID` field, it clashes with `gorm.Model.ID`: leave out `gorm.Model` or rename the property with
  `x-go-name`;

- write your own types and point the definitions to them with `x-go-type`.

The maintainers advise keeping the API models and the database models apart: they tend to drift over time.

Open the database in your own `main` and give it to the handlers: see
[How do I pass dependencies to my handlers?](faq_server.md#how-do-i-pass-dependencies-a-database-a-logger-to-my-handlers).

Originally from issues [#1814](https://github.com/go-swagger/go-swagger/issues/1814) and
[#2255](https://github.com/go-swagger/go-swagger/issues/2255).

## Operations

### String parameter in body and query
_Use-case_: I want to create an operation with string parameter in body, but go-swagger fails while generating.
When I change body to query, it works. How can I send my parameter in body with type string?

```yaml
post:
  operationId: postfunc
  parameters:
    - name: myparam
      in: body
      type: string
```

**Answer**: a body parameter takes a `schema`, not a `type`:

```yaml
post:
  operationId: postfunc
  parameters:
    - name: myparam
      in: body
      required: true
      schema:
        type: string
```

Run `swagger validate` on your spec before generating: it reports this error.

Originally from issue [#990](https://github.com/go-swagger/go-swagger/issues/990).

### How do I read the `default` response from the client?
_Use-Case_: my operation declares a `200` and a `default` response. The generated client returns `*GetDeployOK`. If I
get a non-2xx response, should I check that the error is a `GetDeployDefault`?

**Answer**: yes. The client returns every non-2xx response as the `error`. Use `errors.As` with a pointer to the
generated type:

```go
_, err := c.GetDeploy(operations.NewGetDeployParams().WithDeployID("x"))
var def *operations.GetDeployDefault
if errors.As(err, &def) {
	fmt.Println(def.Code(), def.Payload.Message)
}
```

Originally from issue [#616](https://github.com/go-swagger/go-swagger/issues/616).

Back to [all contributions](/faq)
