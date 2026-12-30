---
title: Custom templates
weight: 30
description: What to change in templates passed with --template-dir
---
## Who should read this

Read this page if you pass your own templates with `--template-dir`, or with `--template-plugin`.

v0.37 loads templates with
[`github.com/go-openapi/codegen/templates-repo`](https://pkg.go.dev/github.com/go-openapi/codegen/templates-repo).
Three changes break custom templates:

  - an override must sit at the path of the file it replaces: v0.36 matched it by the name of its `define`;
  - some shipped templates have new names, so a custom template that calls them by the old name fails;
  - every call to a template is checked before the run starts, including calls the run never executes.

The template functions changed too, but `--with-sprig` brings most of them back.

## Checks before the run

v0.37 resolves the templates a run renders, and every template they call, before it writes anything. A call to a
template that does not exist fails, even in a branch the run never takes:

```gotmpl
{{ if false }}{{ template "noSuchTemplate" . }}{{ end }}
```

```
could not prepare templates: unresolved template references: "serverParameterBodyvalidator" refers to "noSuchTemplate", which it cannot reach
```

v0.36 failed only when it executed the call. Remove the call, or fix
the name: see [Calling a shipped template](#calling-a-shipped-template).

The check covers only the templates the run renders, and the templates they call:

| A custom template that | v0.36 | v0.37 |
|---|---|---|
| the run renders, and calls a missing template in a branch never taken | passes | fails |
| the run renders, and calls a missing function | fails | fails |
| the run does not render, and calls a missing template | passes | passes |
| the run does not render, and calls a missing function | fails | passes |

So a template set that holds client templates calling functions you have not defined still works with
`generate server`.

## Overriding a shipped template

A file in `--template-dir` overrides the shipped file at the same path, relative to
[`generator/templates`](https://github.com/go-swagger/go-swagger/tree/master/generator/templates).
`server/parameter.gotmpl` in your directory replaces `server/parameter.gotmpl`, with every `define` it holds.

v0.36 also matched an override by the name of its `define`, wherever the file was: a `custom/mytype.gotmpl` holding
`{{ define "schemaType" }}` replaced the shipped `schemaType`. v0.37 ignores such a file, and logs:

```
warning: template "custom/mytype.gotmpl" in --template-dir doesn't override anything
```

`-q` hides this warning. To fix it, do one of these:

  - put the body of your `define`, without the `define` line, in `schematype/schemaType.gotmpl`: the directory is the
    shipped file without its extension, and the file name is the `define` name, with the same case. This replaces
    `schemaType` alone. See [Override a single template](../../use-cases/codegen/customization/templates/templates.md#override-a-single-template);
  - or move the file to the path of the shipped file, `schematype.gotmpl`, and copy into it every `define` of the
    shipped file, changed or not.

Keep the `define` names as they are in the shipped file. A `define` renamed after its long name (see below) declares
a new template, and the override is ignored.

All templates may be overridden: v0.37 has no protected templates, and `--allow-template-override` is ignored.

### Moved files

The serializer templates moved. An override of one of them must move too:

| v0.36 | v0.37 |
|---|---|
| `serializers/additionalpropertiesserializer.gotmpl` | `serializers/additionalproperties.gotmpl` |
| `serializers/aliasedserializer.gotmpl` | `serializers/aliased.gotmpl` |
| `serializers/allofserializer.gotmpl` | `serializers/all-of.gotmpl` |
| `serializers/basetypeserializer.gotmpl` | `serializers/base-type.gotmpl` and `serializers/polymorphic.gotmpl` |
| `serializers/marshalbinaryserializer.gotmpl` | `serializers/marshal-binary.gotmpl` |
| `serializers/schemaserializer.gotmpl` | `serializers/schema.gotmpl` |
| `serializers/stringerserializer.gotmpl` | `serializers/stringer.gotmpl` |
| `serializers/subtypeserializer.gotmpl` | `serializers/sub-type.gotmpl` |
| `serializers/tupleserializer.gotmpl` | `serializers/tuple.gotmpl` |

Their content changed with the move. Start again from the v0.37 file, and apply your changes to it.

No other file moved.

### Where a section writes

The target directory and the file name of each generated file are templates too. They live in
[`generator/templates/filepaths`](https://github.com/go-swagger/go-swagger/tree/master/generator/templates/filepaths),
one file per template, which you may override like any other: see
[Custom generation layout](../../use-cases/codegen/customization/templates/template_layout.md#where-a-section-writes).

## Calling a shipped template

v0.37 names a template after its path: `define "schemaType"` in `schematype.gotmpl` is `schematypeSchemaType`.

A call by the short name still works: `{{ template "schemaType" . }}` finds `schematypeSchemaType`. Keep the short
names in your templates.

These 21 names no longer resolve:

| v0.36 name | v0.37 |
|---|---|
| `additionalPropertiesSerializer` | `serializers/additionalproperties.gotmpl`, `define "additionalProperties"` |
| `noAdditionalPropertiesSerializer` | `serializers/additionalproperties.gotmpl`, `define "noAdditionalProperties"` |
| `aliasedSerializer` | `serializers/aliased.gotmpl` |
| `allOfSerializer` | `serializers/all-of.gotmpl` |
| `baseTypeSerializer` | `serializers/base-type.gotmpl` |
| `polymorphicSerializer` | `serializers/polymorphic.gotmpl` |
| `hasDiscriminatedSerializer` | `serializers/sub-type.gotmpl` |
| `marshalBinarySerializer` | `serializers/marshal-binary.gotmpl` |
| `schemaSerializer` | `serializers/schema.gotmpl` |
| `stringerSerializer` | `serializers/stringer.gotmpl` |
| `tupleSerializer` | `serializers/tuple.gotmpl` |
| `JustBaseTypeBody` | renamed `justBaseTypeBody`, in `schemabody.gotmpl` |
| `bindprimitiveparam` | merged into `server/parameter.gotmpl` |
| `propertyValidationDocString` | merged into `validation/structfield.gotmpl` |
| `docHeaders`, `docModel`, `docModelBodyParam`, `docModelSchema`, `docParam`, `docSchemaSimple`, `externalDoc` | merged into `markdown/docs.gotmpl` |

A template that calls one of them fails:

```
could not prepare templates: unresolved template references: "schema" refers to "baseTypeSerializer", which it cannot reach
```

Call the file instead, by its long name: `{{ template "serializersBaseType" . }}`. For a `define`, add its name:
`{{ template "serializersAdditionalpropertiesNoAdditionalProperties" . }}`.

## Template functions

### Sprig

v0.36 gave every template the functions of [sprig](https://masterminds.github.io/sprig/). v0.37 does not, unless you
pass `--with-sprig` or set `templates.sprig` in the configuration file. A template that calls a sprig function fails:

```
could not prepare templates: asset "docstring.gotmpl" holds a template this repository keeps, and calls a function no func map binds: template: docstring:1: function "trimSuffix" not defined
```

Pass `--with-sprig`, or replace the function.

When a go-swagger function and a sprig function have the same name, the go-swagger one wins. This was already true
of `contains`, `dict` and `hasPrefix` in v0.36. `split` and `upper` now come from go-swagger too, and behave as the
sprig ones.

### Removed functions

These functions are gone, with or without `--with-sprig`. Most were used by the CLI templates:

| v0.36 | v0.37 |
|---|---|
| `path` | the `.ErrPath` field |
| `cmdName` | the `.CmdName` field of an operation |
| `cmdGroupName` | the `.CmdGroupName` field of an operation group |
| `toPackage` | `toPackagePath` (with the separator of your OS) or `toPackageName` |
| `mediaTypeName` | `(split ";" .)._0`: the media type without its parameters |

### New functions

`asFile`, `asModule`, `asPackageName`, `asPackagePath`, `enumName`, `import`, `sentence`, `varName`.
See [Available filters in templates](../../use-cases/codegen/customization/templates/template_layout.md#available-filters-in-templates).

### Template plugins

A `--template-plugin` adds its functions to the same map, and wins over a shipped function of the same name. Go
plugins do not load on Windows: v0.36 ignored the plugin there, and v0.37 returns an error.

The same plugin may also export `RegisterFormats`, which registers the Go types of formats so that validation can check
their default values. See [Custom formats](../../use-cases/codegen/models/custom-formats.md#check-defaults-with-a-plugin).
The released binaries and the docker images are built without cgo, so they cannot load a plugin. Since v0.39,
[swagger build](../../usage/build.md) adds the same functions to a new `swagger`, on every system.

## Imports

v0.36 formatted the generated code with `goimports`, which added the imports a template had left out. v0.37 does not:
a custom template that relied on it fails to build with `undefined: x`. Add the missing imports to the template.
See [Generated code](generated-code.md#formatting).
