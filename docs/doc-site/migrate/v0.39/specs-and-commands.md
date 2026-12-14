---
title: Specs and commands
weight: 20
description: Changes to the swagger commands
---
## Logs

`swagger flatten` logs its warnings as diagnostics, in the format that `swagger generate` uses since v0.38.0. It takes the
same options: `--quiet`, `--colorized` and `--min-severity`.

  - The codes start with `flatten.`.
  - `swagger generate` logs the warnings of the flattening as diagnostics, instead of
    `warning: duplicate flattened definition name resolved as …`. `--with-flatten=noverbose` still mutes them.

See the codes on the page of [flatten](../../usage/flatten.md#diagnostics).
