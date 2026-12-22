---
title: Specs and commands
weight: 20
description: Changes to the swagger commands
---
## Logs

`swagger flatten`, `swagger mixin`, `swagger diff` and `swagger serve --flatten` log their warnings as diagnostics, in the
format that `swagger generate` uses since v0.38.0. They take the same options: `--quiet`, `--colorized` and `--min-severity`.

  - The codes start with `flatten.`, `mixin.` and `diff.`.
  - `swagger generate` logs the warnings of the flattening as diagnostics, instead of
    `warning: duplicate flattened definition name resolved as …`. `--with-flatten=noverbose` still mutes them.
  - `swagger mixin` logs each value it drops or renames, with its file. Duplicates are hints, hidden by default: use
    `--min-severity=hint`. The command prints the number of collisions. Its exit code is unchanged.
  - `swagger diff` logs breaking changes as warnings when `--dest` writes the report to a file.
  - `swagger serve --flatten` logs the warnings of the flattening each time it loads the spec, also on a reload with `--watch`.

See the codes on the pages of [flatten](../../usage/flatten.md#diagnostics), [mixin](../../usage/mixin.md#diagnostics) and
[diff](../../usage/diff.md#diagnostics).
