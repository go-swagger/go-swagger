---
title: Swagger & OpenAPI
weight: 1
description: Questions about the swagger specification itself
---
<!-- Questions about swagger specs -->

See also [`swagger validate`](../usage/validate.md), [`swagger mixin`](../usage/mixin.md) and the
[Swagger 2.0 specification](https://github.com/OAI/OpenAPI-Specification/blob/main/versions/2.0.md).

## Swagger specification

### Default vs required
_Use-Case_:  spec validation rejects default object without required properties

> If we have the default for the firstName and lastName but didn't set the username, which is required,
> we will have an error message showing that we have to put the default for the required field "username" as well.
>
> The "default" section must contain any "required" properties, which is counterintuitive because the "required" properties
> should always be provided explicitly and shouldn’t have defaults.

Example:

```yaml
paths:
  /person/{id}:
    put:
      summary: Put a person
      description: Put a person.
      consumes:
        - application/json
      parameters:
        - name: id
          in: path
          description: ID of person
          required: true
          type: integer
        - in: body
          name: body
          description: Person
          schema:
            type: object
            required:
              - username
            default:
              firstName: John
              lastName: Smith
            properties:
              firstName:
                type: string
              lastName:
                type: string
              username:
                type: string
      responses:
        200:
          description: successful
```

`swagger generate model -f person.yaml`

I notice that the error message could be prevented if I use `swagger generate model --skip-validation`.
But I think the error message should not show even I just use `swagger generate model -f person.yaml` because
"required" properties should always be provided explicitly and shouldn’t have defaults.

**Answer:** Those defaults need to be put on the individual members.

> The default where you put it is a default for the entire object if it is not provided at all.
> Thus it must pass validation of the object schema.
> As per swagger, defaults MUST validate their schema. This differs from json-Schema spec.

Originally from issue [#1552](https://github.com/go-swagger/go-swagger/issues/1552).

_Use-Case_: `go-swagger` rejects default object that misses required properties.

> My understanding is that properties in default and those listed as required are mutually exclusive, because one is supposed
> to explicitly provide required properties, while properties in default can be filled in.
> See https://swagger.io/blog/unlocking-the-spec-the-default-keyword

Example:

```yaml
paths:
  /person/{id}:
    put:
      summary: Put a person
      description: Put a person.
      consumes:
        - application/json
      parameters:
        - name: id
          in: path
          description: ID of person
          required: true
          type: integer
        - in: body
          name: body
          description: Person
          schema:
            type: object
            required:
              - username
            default:
              firstName: John
              lastName: Smith
            properties:
              firstName:
                type: string
              lastName:
                type: string
              username:
                type: string
      responses:
        200:
          description: successful
```

**Answer:** the spec validation warns you about mixing up default with required.

> If you override this validation (with `swagger generate model --skip-validation`), the model generator would override the
> required clause, and use the default.

**Would --skip-validation skip any other validations?**

**Answer:** Yes. `--skip-validation` skips the call to `swagger validate {spec}`, which is normally carried on before generation.

For some use cases, we have to, since `go-swagger` supports constructs that are not stricly swagger-compliant.
This one is an example: some override silently take place here at generation time.

Originally from issue [#1501](https://github.com/go-swagger/go-swagger/issues/1501).

See also [Default vs required](../use-cases/codegen/models/validation.md#default-vs-required) in the model pages.

### type string, format int64 not respected in generator
_Use-Case_:  when generating parameters or models from a swagger file with a definition that specifies type: string and format: int64,
 the **generation fails**.

Example:

```json
{
    "consumes": [
        "application/json"
    ],
    "definitions": {
        "Test": {
            "properties": {
                "id": {
                    "format": "int64",
                    "type": "string"
                }
            },
            "type": "object"
        }
    },
...
```

**Answer**: that's an invalid type. The openapi 2.0 spec says the type should be
```
type: integer
format: int64
```


Originally from issue [#1381](https://github.com/go-swagger/go-swagger/issues/1381).

See also [Why does `type: string, format: int64` give a `string`?](../use-cases/codegen/models/mapping.md#why-does-type-string-format-int64-give-a-string) in the model pages.

### Duplicate operationId error
_Use-Case_:  my spec indicates duplicate operationIds but for separate endpoints.
When generating a server and there are multiple endpoints, the `operations` directory in `restapi`
contains subdirectories for each of those endpoints.

Example:

```yaml
paths:
  '/users/{id}':
    parameters:
      - name: id
        in: path
        required: true
        type: string
    get:
      operationId: getById
      summary: Get User By ID
      tags:
        - Users
      responses:
        '200':
          description: ''
          schema:
            $ref: '#/definitions/user-output'
  '/pets/{id}':
    parameters:
      - name: id
        in: path
        required: true
        type: string
    get:
      operationId: getById
      summary: Get Pet By ID
      tags:
        - Pets
      responses:
        '200':
          description: ''
          schema:
            $ref: '#/definitions/pet-output'
```

I am expecting a generated structure like so:
```
└── restapi
    ...
    ├── operations
    │   ├── pets
    │   │   ├── ...
    │   ├── users
    │   │   ├── ...
    │   └── ...
```

However, instead of generating the server I get this error: `"getById" is defined 2 times`

Is it possible to bypass this validation error IF the operation ids will go into separate directories?

**Answer:** operationId is always globally unique per swagger 2.0 specification. The id MUST be unique among all operations described in the API.

https://github.com/OAI/OpenAPI-Specification/blob/old-v3.2.0-dev/versions/2.0.md#operationObject

> Unique string used to identify the operation. The id MUST be unique among all operations described in the API.
> Tools and libraries MAY use the operationId to uniquely identify an operation,
> therefore, it is recommended to follow common programming naming conventions.

Originally from issue [#1143](https://github.com/go-swagger/go-swagger/issues/1143).

### How does go-swagger read YAML specs?
_Use-Case_: since v0.38, go-swagger rejects my YAML spec with `mapping key "label" already defined`.

**Answer:** a YAML mapping must not repeat a key. Up to v0.37, go-swagger accepted such a mapping and kept the last
value. It now returns an error with the line and column of both keys:

```
[22:7] mapping key "label" already defined at [20:7]
```

Remove one of the two keys. If you cannot change the spec, use `--allow-duplicate-keys`. **It keeps the first value**,
where v0.37 kept the last one, and drops the others: when a spec has two `definitions` sections, the second one is lost.

go-swagger reads YAML 1.2, and also accepts merge keys (`<<: *base`). Under YAML 1.2, `yes`, `no`, `on` and `off` are
strings, and `010` is 10. v0.37 read them the same way.

To read a spec as YAML 1.1, start it with `%YAML 1.1` and a `---` line, or use `--yaml11`:

| In the spec | YAML 1.2 (default) | YAML 1.1 |
|---|---|---|
| `yes`, `on`, `y` | `"yes"`, `"on"`, `"y"` | `true` |
| `no`, `off`, `n` | `"no"`, `"off"`, `"n"` | `false` |
| `010` | 10 | 8 |
| `1:30` | `"1:30"` | 90 |

YAML 1.1 applies to keys too: a property named `y` becomes `true`, unless you quote it.

Every command that loads a spec accepts both flags. They apply to the spec and to the YAML documents that it
references with `$ref`.

Originally from issues [#1193](https://github.com/go-swagger/go-swagger/issues/1193) and
[#1464](https://github.com/go-swagger/go-swagger/issues/1464).

### Does swagger mixin preserve YAML anchors?
_Use-Case_: I have YAML anchors in multiple files and I want the merged output to keep them, or I
want anchors to be resolvable across files passed to `swagger mixin`.

**Answer:** no. YAML anchors (`&name` and `*name`) are resolved by the YAML parser into a fully
expanded object tree **before** `swagger mixin` ever sees the document, so the merged spec has no
anchor information left to preserve. Cross-file anchors are not legal YAML in the first place: an
anchor declared in `file1.yaml` cannot be referenced from `file2.yaml`.

For type re-use, use `$ref` (JSON Reference) instead, also across files:

```yaml
# common.yaml
definitions:
  Severity:
    type: string
    enum: [low, medium, high]
```

```yaml
# main.yaml
definitions:
  Issue:
    type: object
    properties:
      severity:
        $ref: "./common.yaml#/definitions/Severity"
```

If you only want to literally concatenate files (no semantic merge, no conflict handling),
`cat file1.yaml file2.yaml > merged.yaml` is the simpler tool.

See also [swagger mixin](../usage/mixin.md) for the full list of merge rules and limitations.

Originally from issue [#1928](https://github.com/go-swagger/go-swagger/issues/1928).

### Can I control the path or operation order in swagger mixin output?
_Use-Case_: I'd like the merged spec to keep the source-file order, or to be sorted by tag.

**Answer:** no. The merged spec stores paths and definitions in Go maps, which serialize with
alphabetically sorted keys. Source-file order is not preserved, and there is no command-line option
to reorder by tag or by source priority. This is an architectural constraint inherited from the
underlying spec model (`spec.Paths.Paths` is a map keyed by path string).

The `--keep-spec-order` flag applies only to **schema properties** order, not to paths or
definitions.

If you specifically need a non-alphabetical order, the only workaround today is a post-processing
step on the YAML or JSON output.

Originally from issue [#2130](https://github.com/go-swagger/go-swagger/issues/2130).

### My query parameter is bound under the wrong name
_Use-Case_: I declare shared parameters under `parameters:` with keys `page` and `size`, and `$ref` them from the
operation. The generated `BindRequest` reads the query keys `Page number` and `Page size` instead of `page` and `size`.

**Answer**: the `name` of the parameter is its key on the wire. The key under `parameters:` only names the
definition for `$ref`. Set `name` to the query key, and put the human-readable text in `description`:

```yaml
parameters:
  page:
    name: page          # the query key: ?page=2
    in: query
    type: integer
    description: Page number for queries
```

Originally from issue [#1782](https://github.com/go-swagger/go-swagger/issues/1782).

### How do I `$ref` a definition from the parameters of an operation?
_Use-Case_: I write `parameters: [{$ref: "#/definitions/UserRegisterData"}]` and generation fails with
`some references could not be resolved in spec. First found: json: cannot unmarshal array into Go struct field
ParamProps.required of type bool`.

**Answer**: a `$ref` in `parameters` must point to a parameter (`#/parameters/...`), not to a schema. The resolver
reads the schema as a parameter, and fails on its `required` list: `required` is a boolean on a parameter. To send a
schema in the request body, declare a body parameter:

```yaml
paths:
  /register:
    post:
      parameters:
        - name: body
          in: body
          required: true
          schema:
            $ref: "#/definitions/UserRegisterData"
```

Originally from issue [#2868](https://github.com/go-swagger/go-swagger/issues/2868).

### How do I describe filters with operators (`>`, `<`, `contains`) in a query?
_Use-Case_: my GET handler filters the list by any field of the model, with `>`, `<`, `>=`, `<=`, `=`, `between`
and `contains`. OpenAPI 3 allows an object in a query parameter, Swagger 2.0 does not. Should I declare every
combination of field and operator?

**Answer**: no. Declare one array parameter, and encode the field, the operator and the value in each item. A
`pattern` on the items rejects malformed filters before your handler runs:

```yaml
parameters:
  - name: filter
    in: query
    type: array
    collectionFormat: multi          # ?filter=age:gt:3&filter=name:contains:re
    items:
      type: string
      pattern: '^[a-z_]+:(eq|lt|le|gt|ge|contains):.+$'
```

The handler receives `[]string{"age:gt:3", "name:contains:re"}` and splits each item. `filter=age>3` fails
validation with `filter.0 in query should match ...`.

If only a few fields take filters, declare one parameter per field and operator (`age_gt`, `age_lt`): the values are
then typed, and the docs list them.

Originally from issue [#2026](https://github.com/go-swagger/go-swagger/issues/2026).

### Can I group definitions into namespaces?
_Use-Case_: I want two definition blocks in one spec, such as `#/definitions/PetDefinitions/HeHeObject`. Validation
fails with `definitions.PetDefinitions.HeHeObject in body is a forbidden property`.

**Answer**: no. In Swagger 2.0, `definitions` is a flat map from a name to a schema. The `components` page you found
describes OpenAPI 3. Two options:

- split the definitions across files, and `$ref` them by file: `$ref: "./pets.yaml#/definitions/HeHeObject"`.
  The generator still puts all models in one package;
- to get one Go package per group, generate the models of each file into their own package with
  `swagger generate model --model-package`, then reuse them from the other spec with `x-go-type`.

See [Use your own Go types](../use-cases/codegen/models/external-types.md#replace-a-definition).

Originally from issue [#2268](https://github.com/go-swagger/go-swagger/issues/2268).

## Validation

### Can I tell the validator to ignore one error?
_Use-Case_: my spec fails validation with `operation "operation_name" has both formData and body parameters`. I know,
and want the validator to ignore this error for this operation. Is there a markup for that?

**Answer**: no. No extension or markup turns off a single check. `swagger generate` accepts `--skip-validation`,
which skips the whole validation step before generation. `swagger validate` has no such flag.

Originally from issue [#2827](https://github.com/go-swagger/go-swagger/issues/2827).

### Can I add my own rules to `swagger validate`?
_Use-Case_: I want `swagger validate` to check more than the specification, for example that `maximum` is greater
than `minimum`, that `maximum` is at most 20, and that definition names are plural.

**Answer**: `swagger validate` has no hook for extra rules. Write a small Go program: load the spec with
`go-openapi/loads`, run the standard checks with `validate.Spec`, then run your own checks on the `spec.Swagger`
document:

```go
doc, err := loads.Spec(os.Args[1])
if err != nil {
	log.Fatal(err)
}

// the checks swagger validate runs
if err := validate.Spec(doc, strfmt.Default); err != nil {
	log.Fatal(err)
}

// your own checks
for name, schema := range doc.Spec().Definitions {
	if !strings.HasSuffix(name, "s") {
		fmt.Printf("%s: name must be plural\n", name)
	}
	if schema.Maximum != nil && schema.Minimum != nil && *schema.Maximum <= *schema.Minimum {
		fmt.Printf("%s: maximum must be greater than minimum\n", name)
	}
}
```

Rules on single values, such as "`maximum` is at most 20", also fit in a JSON schema. Unmarshal that schema into a
`spec.Schema`, unmarshal `doc.Raw()` into an `any`, and call `validate.AgainstSchema(&rules, data, strfmt.Default)`.
JSON schema cannot compare two values: keep rules such as "`maximum` greater than `minimum`" in Go.

Originally from issue [#1862](https://github.com/go-swagger/go-swagger/issues/1862).

## Using a spec without generating code

### Can I serve an API from a spec without generating a server?
_Use-Case_: document the usage of the untyped server.

**Answer**: yes. The package `github.com/go-openapi/runtime/middleware/untyped` builds the API at run time from the
spec. Register a handler per operation with `api.RegisterOperation(method, path, handler)`, then serve it with
`middleware.Serve(doc, api)`. The runtime routes, binds and validates each request, as a generated server does.
Handlers receive the parameters as a `map[string]any` instead of a typed struct.

See [Untyped server](https://go-openapi.github.io/runtime/usage/server/pipeline/#untyped--middlewareserve--servewithbuilder)
on the runtime doc site. Every [runtime example](https://go-openapi.github.io/runtime/usage/examples/) uses
`untyped.NewAPI`. To check requests and responses against a spec in tests, see
[About testing](faq_testing.md#how-do-i-check-a-request-and-a-response-against-the-spec).

Originally from issue [#129](https://github.com/go-swagger/go-swagger/issues/129).

