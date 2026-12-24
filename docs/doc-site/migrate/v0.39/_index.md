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

{{< pages display="cards" description="true" >}}
