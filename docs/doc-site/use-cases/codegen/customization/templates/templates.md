---
title: Customizing templates
date: 2023-01-01T01:01:01-08:00
weight: 60
description: Overriding the built-in code generation templates
---
## Use custom templates

{{% callout style="tip" title="Templates written for v0.36" %}}
v0.37.0 matches an override by its path, and renamed some templates and functions.
See [Migrate to v0.37.0: custom templates](../../../../migrate/v0.37/templates.md).
{{% /callout %}}

When generating a server or client you can specify a directory to load custom templates from
with `--template-dir`. It will recursively read all the `.gotmpl` files in the directory and
load them as templates.

<!--more-->

Each file will be loaded and define a template named the same as the file without the suffix. If
the file is in a subdirectory the directory name will be included in the template name and the
first character of the next path segment will be uppercased. e.g.

- `template.gotmpl` -> `template`
- `server/test.gotmpl` -> `serverTest`

You can override the following templates. Check
[`generator/templates`](https://github.com/go-swagger/go-swagger/tree/master/generator/templates)
for the default definitions.

## Override a single template

A `{{ define "name" }}` block inside a file is addressed under that file's path. To replace one block without copying
the whole file, put the body of the block, with no `define` line, in a file named `<file>/<name>.gotmpl`. Write `<name>` with the
same case as in the `define`: `schematype/schemaType.gotmpl` replaces `{{ define "schemaType" }}`, and
`schematype/schematype.gotmpl` replaces nothing.

For example, `templates/schemavalidator/primitivefieldvalidator.gotmpl` replaces the `primitivefieldvalidator` block of
`schemavalidator.gotmpl`, which writes the checks on a primitive field of a model. Copy the original body and add a
check driven by your own extension, `x-max-bytes`:

```gotmpl
  {{- with extension .Extensions "x-max-bytes" }}
  if len({{ $.ToString }}) > {{ . }} {
    return errors.TooLong({{ $.ErrPath }}, {{ printf "%q" $.Location }}, {{ . }}, {{ $.ToString }})
  }
  {{- end }}
```

```yaml
definitions:
  Echo:
    type: object
    properties:
      message:
        type: string
        maxLength: 30
        x-max-bytes: 40
```

```cmd
swagger generate model -f swagger.yaml --template-dir templates
```

`Echo.Validate` then rejects a `message` longer than 40 bytes, with `message in body should be at most 40 chars long`.

A file named `schemavalidator.gotmpl` in your template directory replaces the whole file, including its top-level
body: it must then hold a full copy. `--allow-template-override` is deprecated and ignored: every template can be
overridden.

From [#2567](https://github.com/go-swagger/go-swagger/issues/2567).

## Vendor extensions

The data of a template holds the `x-*` extensions of its spec object in `.Extensions`: a model, a property, the items
of an array, the members of an `allOf`, an operation, a parameter, a response, a header and a security scheme.
More objects hold them too:

| Data | Extensions of |
|---|---|
| an operation group (the package of a tag) | the tag, unless `x-go-operation-tag` names the package |
| `.PathExtensions` of an operation | the path item |
| the app (`.Extensions`) | the root of the spec |
| `.Info.Extensions` of the app | the `info` object |

A `$ref` does not bring the extensions of the definition it points to: they are on the model. An inline object becomes
a type of its own, which holds its extensions.

Use `hasExtension` to test for an extension, and `extension` to get its value, or nothing:

```gotmpl
{{- if hasExtension .Extensions "x-audit" }}
// Audit: {{ extension .Extensions "x-audit" }}
{{- end }}
```

The key matches as written in the spec: `x-Audit` does not match `x-audit`. A value comes from JSON: a string, a bool,
a `float64`, a list or a map.

## Available templates

### Client templates

#### clientFacade

Defined in `client/facade.gotmpl`.

#### clientResponse

Defined in `client/response.gotmpl`.

**Requires:**

- `clientresponse`
- `schema`
- `docstring`

#### clientClient

Defined in `client/client.gotmpl`.

### Server templates

#### serverParameter

Defined in `server/parameter.gotmpl`.

**Requires:**

- `propertyparamvalidator`
- `sliceparambinder`

#### serverResponses

Defined in `server/responses.gotmpl`.

**Requires:**

- `serverresponse`

#### serverresponse

Defined in `server/responses.gotmpl`.

#### propertyparamvalidator

Defined in `server/parameter.gotmpl`.

**Requires:**

- `validationPrimitive`
- `sliceparamvalidator`

#### serverBuilder

Defined in `server/builder.gotmpl`.
