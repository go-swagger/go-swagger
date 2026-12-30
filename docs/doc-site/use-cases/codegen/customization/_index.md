---
title: Customize code generation
weight: 90
description: How to generate code tailored to your needs
---

Try these in order: each step costs more to set up and to maintain than the one before.

| Step | What you change | Where to read |
|---|---|---|
| 1. Flags | packages, names, struct tags, validation, what to generate | [Common options](../../../usage/reference/codegen_options.md), [model options](../../../usage/reference/model_options.md) |
| 2. Configuration file | the same options, kept in a file and passed with `-C`, `--config-file` | [Configuration file](../../../usage/reference/config_file.md) |
| 3. Spec extensions | one type, property or operation: `x-go-name`, `x-go-type`, `x-nullable`, `x-omitempty`, `x-go-custom-tag`... | [Models: extensions](../models/_index.md), [the package of an operation](../../../usage/reference/codegen_options.md#operation-package) |
| 4. Your code in `configure_{name}.go` | handlers, middleware, consumers and producers, authentication | [Configuring a server](../server/server-configuration.md), [middleware](middleware.md) |
| 5. Template overrides | the code of one generated file: put your template in a directory and pass `-T`, `--template-dir` | [Customizing templates](templates/templates.md) |
| 6. Layout | which files are generated, and where: the `layout` section of the configuration file | [Custom generation layout](templates/template_layout.md) |
| 7. Contributed templates | a whole other set of templates: `--template stratoscale` | [Templates customization options](../../../usage/reference/codegen_options.md#templates-customization-options) |
| 8. Your own `swagger` | functions your templates call, or formats validation should check: a Go package that exports `AddFuncs(template.FuncMap)`, `RegisterFormats(strfmt.ExtendedRegistry) error`, or both, added by `swagger build`. A `swagger` built with cgo can load the package as a Go plugin instead, with `-p`, `--template-plugin`, but not on Windows | [swagger build](../../../usage/build.md), [custom formats](../models/custom-formats.md#build-a-swagger-with-your-formats) |

Steps 5 to 8 depend on the shipped templates and on the data go-swagger passes to them, which change between
releases. When you upgrade, read the [migration guide](../../../migrate/_index.md).

{{< pages display="cards" description="true" >}}
