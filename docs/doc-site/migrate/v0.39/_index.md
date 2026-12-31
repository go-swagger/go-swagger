---
title: Migrate to v0.39.0
weight: 5
description: What changes when you upgrade from v0.38
---
## What changes in v0.39.0

Some changes can break your scripts:

| Change | Who must act | Page |
|---|---|---|
| `flatten`, `mixin`, `diff` and `serve --flatten` log diagnostics | a script reads the logs of these commands, or of `generate` | [Specs and commands](specs-and-commands.md#logs) |
| Generated code calls `validate.UniqueScalarItems` | your project requires `github.com/go-openapi/validate` older than v1.1.0 | [Specs and commands](specs-and-commands.md#uniqueitems-on-scalars) |
| A response header with `x-nullable: true` is a pointer | your spec already sets `x-nullable` on a response header | [Specs and commands](specs-and-commands.md#nullable-response-headers) |
| A property `allOf: [$ref]` to a type that is not an object is that type, not a struct | your code reads the embedded field, such as `h.Status.Status` | [Specs and commands](specs-and-commands.md#allof-with-a-single-ref) |
| A property `allOf: [$ref]` to an object is a pointer to that type, and an `allOf` property with other members is a named type | your code builds or reads the anonymous struct of such a property | [Specs and commands](specs-and-commands.md#allof-with-a-single-ref) |
| The optional properties of a required inline `allOf` are no longer pointers | your code sets or reads them | [Specs and commands](specs-and-commands.md#optional-properties-of-a-required-allof) |
| A subtype that another definition extends is an interface, not a struct | your spec has a subtype that is extended without repeating the `discriminator` | [Base types and subtypes](polymorphism.md#an-intermediate-type-is-an-interface) |
| With `--strict-additional-properties`, polymorphic types reject unknown keys | clients send keys that no type of the hierarchy declares | [Base types and subtypes](polymorphism.md#strict-additional-properties) |
| A subtype writes the keys of its `additionalProperties` | you compare the JSON that a subtype writes | [Base types and subtypes](polymorphism.md#subtypes-keep-their-additional-properties) |
| A property of a polymorphic type renamed with `x-go-name` is written under its JSON name | you stored JSON written from such a type | [Base types and subtypes](polymorphism.md#properties-renamed-with-x-go-name) |
| With `--struct-tags yaml`, YAML writes the `$ref` members of an `allOf` inline | you store YAML written from these models | [Specs and commands](specs-and-commands.md#yaml-and-allof) |
| Validation errors of an inline tuple name the element `pair.0`, not `pair.P0` | a program or a test reads the text of these errors | [Specs and commands](specs-and-commands.md#errors-of-inline-tuples) |
| A property that refers to an alias (a definition that is itself a `$ref`) has the validations of its target | your spec has such definitions | [Specs and commands](specs-and-commands.md#aliases-of-definitions) |
| A definition that is a `$ref` to an external type (`x-go-type`) is an alias of that type, unless the type is an object | your code builds or reads the struct of such a definition | [Specs and commands](specs-and-commands.md#aliases-of-external-types) |
| A layout `target` outside `--target` fails the run | your config layout writes files outside `--target` | [Generated files](generated-files.md#files-stay-under-the-target) |
| A symbolic link that leads out of `--target` fails the run | you generate into a folder that is a link to another place | [Generated files](generated-files.md#symbolic-links) |
| A regenerated file gets mode `0644` minus the umask | you set another mode on generated files | [Generated files](generated-files.md#how-a-file-is-written) |
| `cmd.imports` lists the packages the code imports, and a kept file logs `codegen.skipped-file` | a script reads the logs of `generate` | [Generated files](generated-files.md#packages-your-gomod-needs) |
| A `go.mod` with no `module` line is an error | the target sits under such a `go.mod` | [Generated files](generated-files.md#the-import-path-of-the-target) |
| Generated models call `errors.EnumFailT` | your project requires `github.com/go-openapi/errors` older than v0.23.0 | [Enums and formats](enums.md#new-dependency-versions) |
| Integer, number, boolean, parameter and header enums declare exported constants and functions | you wrote code in a models or operations package, with names that may clash | [Enums and formats](enums.md#new-constants-and-functions) |
| `uuid7`, `cidr`, `country`, `currency`, `duration-human` and `duration-iso8601` give a `strfmt` type, not a `string` | your code sets or reads fields with these formats | [Enums and formats](enums.md#string-formats-with-a-go-type) |
| `bigint` (type `integer`) and `bigfloat` (type `number`) give a `strfmt` type, not an `int64` or a `float64` | your spec uses these formats | [Enums and formats](enums.md#number-formats-with-a-go-type) |
| `swagger validate` warns about unknown formats | a script reads the output of `swagger validate` | [Specs and commands](specs-and-commands.md#warnings-about-unknown-formats) |
| Enum validations of `any` types that used to be skipped are now enforced | your spec has an `enum` with no `type`, and clients send other values | [Enums and formats](enums.md#enums-of-any-types-are-checked) |
| An `int64` or `uint64` enum value above the range of its type fails the generation | your spec has such a value | [Enums and formats](enums.md#integer-values-out-of-range) |
| Enums are declared by the `enumDeclarations` and `enumConstants` templates | you override a model, parameter or response template | [Enums and formats](enums.md#custom-templates) |

{{< pages display="cards" description="true" >}}
