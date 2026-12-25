---
title: Custom generation layout
date: 2023-01-01T01:01:01-08:00
weight: 50
description: Replacing the generation layout with a configuration file
---
## Custom generation

{{% callout style="tip" title="Layouts written for v0.36" %}}
v0.37.0 rejects the `asset:` prefix, and reads templates only from `--template-dir`.
See [Migrate to v0.37.0: layout](../../../../migrate/v0.37/options.md#layout).
{{% /callout %}}

To completely customize the templates that are being considered, their file names and paths, go-swagger allows you to pass in a configuration file.
There are basically 4 types of items that are being generated:

* [Models](https://pkg.go.dev/github.com/go-swagger/go-swagger/generator#GenDefinition)
* [Operations](https://pkg.go.dev/github.com/go-swagger/go-swagger/generator#GenOperation)
* [Operation groups](https://pkg.go.dev/github.com/go-swagger/go-swagger/generator#GenOperationGroup) (tagged groups of operations)
* [Application](https://pkg.go.dev/github.com/go-swagger/go-swagger/generator#GenApp)

You provide a configuration that describes the type of template and the `source`: the name of the template that renders it.
You also provide the target directory and the file name. Directory and file names are processed as templates too and allow for a number of filters.

We use the viper library to read config values, this means you can provide the configuration file in whichever format you like: json, yaml, hcl or toml.

## Where a template comes from

A `source` names a template, never a file. Every template a run may render is read and compiled before the run starts,
so nothing is looked for on disk while it goes, and a name that no template declares is reported up front rather than
by the file that would have needed it.

Templates come from two places:

  * the ones shipped with go-swagger, named after their path in the template tree: `server/parameter.gotmpl` is
    `serverParameter`, `model.gotmpl` is `model`
  * the ones you bring with `--template-dir`, named the same way, and replacing a shipped template when they carry the
    same name

That directory is the only way to bring a template in, and it has to be named explicitly: go-swagger does not search
the current directory, or anywhere else, for a file a `source` might match.

A source may still be written with the extension of the file it lives in - `my_template.gotmpl` names the template
`myTemplate` - which is convenient when a configuration is written next to a template directory.

## Where a section writes

`target` and `file_name` are templates too, and a section entry gives each of them in one of two ways.

Written out, they are the template itself, which is what they have always been:

```yaml
    - name: definition
      source: model
      target: "{{ joinFilePath .Target (toPackagePath .ModelPackage) }}"
      file_name: "{{ (snakize (pascalize .Name)) }}.go"
```

Written as a file name ending in `.gotmpl`, they name a file holding the template instead: `target` takes its
`{{ define "target" }}`, and `file_name` its `{{ define "fileName" }}`. Both may name the same file:

```yaml
    - name: definition
      source: model
      target: "mypaths/model.gotmpl"
      file_name: "mypaths/model.gotmpl"
```

```gotmpl
{{ define "target" }}{{ joinFilePath .Target (toPackagePath .ModelPackage) }}{{ end }}
{{ define "fileName" }}{{ (snakize (pascalize .Name)) }}.go{{ end }}
```

That file comes from `--template-dir` like any other, so a path may be written where the rest of your templates
are rather than inside the configuration. Anything that does not end in `.gotmpl` is the template itself, so a
constant such as `file_name: "main.go"` keeps meaning the file called main.go.

Saying neither leaves the one shipped with the generator, and the two are independent: giving a `target` of your own
keeps the shipped `file_name`. The generator ships one file per template it places, under `filepaths/`:
`filepaths/server/urlbuilder.gotmpl` places `server/urlbuilder.gotmpl`. A template directory may replace either define
by mirroring that file: a `filepaths/model.gotmpl` declaring only `{{ define "target" }}` replaces the target of
`model` and keeps the shipped file name.

> Older configurations prefixed a built-in template with `asset:`, as in `source: asset:model`. The prefix no longer
> means anything and is no longer accepted: write `source: model`.

## Where a file may land

Every file a layout places must land under `--target`. A `target` that leads outside it, such as
`{{ joinFilePath .Target ".." "shared" }}` or an absolute path to another folder, fails the run with an error naming
the file. `generate markdown --output` writes the file at the path you give, wherever it is.

## Formatting generated code

go-swagger formats every go file it writes with
[`github.com/go-openapi/codegen/formatting`](https://pkg.go.dev/github.com/go-openapi/codegen/formatting).
The formatter prints the code as `gofmt` does and sorts the imports into four groups: the standard library,
`github.com/go-openapi`, the target module, then the rest.

The formatter never adds an import. A template imports every package its code may use, and the formatter drops the
imports the generated file does not use. It takes a bare import to declare the name its path ends with, so import a
package whose name differs from its path with an alias, as in `jsoniter "github.com/json-iterator/go"`.

> **NOTE**: up to v0.36, go-swagger formatted with `goimports`, which also added the imports a template had left out.
> A custom template that relied on this now fails to build with "undefined: x". Add the missing imports to the template.

A file that binds one name to two packages is not written: generation stops with an "inconsistent imports" error, and
leaves the unformatted source in place for debugging.

The config file may also enable [gofumpt](https://github.com/mvdan/gofumpt), a stricter `gofmt`:

```yaml
formatting:
  gofumpt:
    enabled: true
    lang_version: go1.25         # the go version the generated code targets; default go1
    extra_rules: [group_params]  # rules gofumpt leaves off unless asked, as its -extra flag
```

With `lang_version` empty, gofumpt holds back the rules that need a newer version of go. These options have no command
line flag.

The `--with-custom-formatter` flag is deprecated and ignored.

## Available filters in templates

Templates get the functions of
[`github.com/go-openapi/codegen/funcmaps/golang`](https://pkg.go.dev/github.com/go-openapi/codegen/funcmaps/golang),
plus a few that only go-swagger uses. The functions that build names (`pascalize`, `camelize`, `snakize`,
`humanize`, ...) follow the naming rules of [`github.com/go-openapi/codegen/mangling`](https://pkg.go.dev/github.com/go-openapi/codegen/mangling).

go-swagger adds or replaces these functions:

Function | Description
---|---
`pascalize`, `camelize`, `humanize`, `dasherize`, `snakize` | build names with go-swagger's mangler, so `--legacy-naming` applies to them
`varname` | an unexported variable name; a go keyword gets `Var` appended
`toPackageName`, `toPackagePath` | the name and the path of a generated package
`mediaGoName` | a go name for a media type: `*/*` gives `StarStar`
`imports` | the same as `import`: the lines of an import block, from a map of alias to package path
`cleanupEnumVariant` | spells out the symbols of an enum value before `pascalize`: `2.4Ghz` gives `2-Dot-4Ghz`
`hasSecure`, `hasInsecure` | whether a list of schemes has `https`/`wss`, or `http`/`ws`
`httpStatus` | the text of an HTTP status code: `404` gives `Not Found`
`hasExtension`, `extension` | test for a vendor extension and fetch its value: `{{ extension .Extensions "x-foo" }}`. See [Vendor extensions](templates.md#vendor-extensions)
`assert` | fails the template with a message when its condition is false: `{{ assert "no name" (ne .Name "") }}`
`inspect` | renders a value with its type and fields, to explore the data a template gets

> **NOTE**: up to v0.36, templates also got every [sprig](https://masterminds.github.io/sprig/) function. They no
> longer do. A custom template that calls a sprig function fails with "function not defined". Pass `--with-sprig`, or
> set `templates: {sprig: true}` in the config file, to add them back. A go-swagger or codegen function of the same
> name takes precedence over the sprig one.

In addition to this there are a number of added filters you can use inside a template to manipulate values:

Filter | Type | Description
---|---|---
skip_exists|boolean|Skip generating content for a file if the specified target file already exists. Use this for files the user needs to customise.
skip_format|boolean|Skip formatting code from the template according to the standard golang rules. This may be useful if you have your own coding conventions that custom templates already adhere to, or if you are generating non-golang code.

## Server generation

```
swagger generate server -A TodoList -f ./swagger.json -C default-server.yml
```

For the default server generator this config file would have the following content:

```yaml
layout:
  application:
    - name: configure
      source: serverConfigureapi
      target: "{{ joinFilePath .Target .ServerPackage }}"
      file_name: "configure_{{ .Name }}.go"
      skip_exists: true
    - name: main
      source: serverMain
      target: "{{ joinFilePath .Target \"cmd\" (dasherize (pascalize .Name)) }}-server"
      file_name: "main.go"
    - name: swagger_json
      source: swaggerJson
      target: "{{ joinFilePath .Target .ServerPackage }}"
      file_name: "swagger.json"
      skip_format: true
    - name: embedded_spec
      source: swaggerJsonEmbed
      target: "{{ joinFilePath .Target .ServerPackage }}"
      file_name: "embedded_spec.go"
    - name: server
      source: serverServer
      target: "{{ joinFilePath .Target .ServerPackage }}"
      file_name: "server.go"
    - name: builder
      source: serverBuilder
      target: "{{ joinFilePath .Target .ServerPackage .Package }}"
      file_name: "{{ snakize (pascalize .Name) }}_api.go"
    - name: doc
      source: serverDoc
      target: "{{ joinFilePath .Target .ServerPackage }}"
      file_name: "doc.go"
  models:
    - name: definition
      source: model
      target: "{{ joinFilePath .Target .ModelPackage }}"
      file_name: "{{ (snakize (pascalize .Name)) }}.go"
  operations:
    - name: parameters
      source: serverParameter
      target: "{{ if gt (len .Tags) 0 }}{{ joinFilePath .Target .ServerPackage .APIPackage .Package  }}{{ else }}{{ joinFilePath .Target .ServerPackage .Package  }}{{ end }}"
      file_name: "{{ (snakize (pascalize .Name)) }}_parameters.go"
    - name: responses
      source: serverResponses
      target: "{{ if gt (len .Tags) 0 }}{{ joinFilePath .Target .ServerPackage .APIPackage .Package  }}{{ else }}{{ joinFilePath .Target .ServerPackage .Package  }}{{ end }}"
      file_name: "{{ (snakize (pascalize .Name)) }}_responses.go"
    - name: handler
      source: serverOperation
      target: "{{ if gt (len .Tags) 0 }}{{ joinFilePath .Target .ServerPackage .APIPackage .Package  }}{{ else }}{{ joinFilePath .Target .ServerPackage .Package  }}{{ end }}"
      file_name: "{{ (snakize (pascalize .Name)) }}.go"
  operation_groups:

```

## Client generation

```
swagger generate client -A TodoList -f ./swagger.json -C default-client.yml
```

For the default client generator this config file would have the following content.

```yaml
layout:
  application:
    - name: facade
      source: clientFacade
      target: "{{ joinFilePath .Target .ClientPackage }}"
      file_name: "{{ .Name }}_client.go"
  models:
    - name: definition
      source: model
      target: "{{ joinFilePath .Target .ModelPackage }}"
      file_name: "{{ (snakize (pascalize .Name)) }}.go"
  operations:
    - name: parameters
      source: clientParameter
      target: "{{ joinFilePath .Target .ClientPackage .Package }}"
      file_name: "{{ (snakize (pascalize .Name)) }}_parameters.go"
    - name: responses
      source: clientResponse
      target: "{{ joinFilePath .Target .ClientPackage .Package }}"
      file_name: "{{ (snakize (pascalize .Name)) }}_responses.go"
  operation_groups:
    - name: client
      source: clientClient
      target: "{{ joinFilePath .Target .ClientPackage .Name }}"
      file_name: "{{ (snakize (pascalize .Name)) }}_client.go"
```
