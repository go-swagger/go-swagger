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

{{< pages display="cards" description="true" >}}
