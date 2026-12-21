---
title: Specs and commands
weight: 20
description: Specs that are now rejected, and changes to the swagger commands
---
## YAML specs

Every command that reads a YAML spec now fails when a mapping repeats a key
([#1464](https://github.com/go-swagger/go-swagger/issues/1464)). The error gives both positions:

```
cannot load spec: [9:7] mapping key "a" already defined at [8:7]
```

v0.37 kept the last value and dropped the others without a word. Remove one of the two keys. If you cannot change the spec, use
`--allow-duplicate-keys`.

{{% callout style="warning" %}}
`--allow-duplicate-keys` keeps the **first** value, where v0.37 kept the last one. Compare the generated code.
{{% /callout %}}

JSON specs are not checked for repeated keys.

go-swagger now accepts some YAML that v0.37 could not load: merge keys (`<<`), and numbers such as `0x1F` and `0o10`.

Other values are read as before: `yes` is the string `"yes"`, and `010` is 10. To read them as YAML 1.1 does (`true` and 8), use
`--yaml11`. This flag also applies to keys: an unquoted property named `y` becomes `true`.

`expand`, `flatten` and `mixin` write YAML with another quoting style: `$ref: "#/definitions/Item"`, in double quotes. They no longer
cut the decimals of large numbers.

## Paths that differ by a trailing slash

`generate server` and `generate support` fail when a spec has the same method on two paths such as `/items` and `/items/`
([#1858](https://github.com/go-swagger/go-swagger/issues/1858)):

```
operations with the same method get the same server route: "listItems" (GET /items) and "itemsSlash" (GET /items/)
```

The server routes both paths as one. v0.37 generated the server, which never ran one of the two operations. Merge them under
one path. Different methods on the two paths are fine, and so are clients.

## Logs

`swagger generate` no longer logs each step. It logs its warnings, then one summary:

```
INFO wrote 20 files in "./": 1 model, 3 operations in 1 package severity=info diagnostic=codegen.summary
```

A warning has a code (`diagnostic=codegen.…`), and the location in the spec when there is one. If a script reads the logs, update it.

  - `--min-severity=hint|info|warning|error` selects what is shown. The default is `info`.
  - `-q` mutes everything, except the error that stops the command.
  - `generate spec` no longer reads `DEBUG` and `SWAGGER_DEBUG`: use `--min-severity=hint`.

See [Diagnostics](../../usage/reference/codegen_options.md#diagnostics).

## Removed flags

These flags had no effect on some commands. They now give an `unknown flag` error when used by an inappropriate command:

| Flag | Command |
|---|---|
| `--implementation-package` | `generate operation` |
| `--main-package` | `generate operation`, `generate support` |

`generate support` had `--implementation-package` too, and ignored it. It now applies it, and writes `auto_configure_{name}.go` instead of `configure_{name}.go`.

## Markdown

`generate markdown` no longer puts `<span id="…">` tags in headings, because many renderers drop them and the links then fail
([#2612](https://github.com/go-swagger/go-swagger/issues/2612)). The headings and the anchors change. If you link to a section of a generated
document, update the link:

| Section | v0.37 | v0.38 |
|---|---|---|
| operation `addItem` | `#add-item` | `#operation-additem` |
| its response 201 | `#add-item-201` | `#additem-201` |
| the schema of this response | `#add-item-201-schema` | `#additem-201-schema` |
| model `Item` | `#item` | `#model-item` |

By default, a heading is a label and a Go name, such as `Operation: AddItem`, and the renderer makes the anchor from it. GitHub, GitLab and
Hugo do this. With `--markdown-anchors=attributes`, the headings keep the summary of the operation and declare the same anchors as `{#operation-additem}`:
use it for Hugo, Pandoc, kramdown or MkDocs. See [generate markdown](../../usage/generate_markdown.md).

## Other commands

  - The scripts `swagger.bash-completion` and `swagger.zsh-completion` are removed. Use [`swagger completion`](../../usage/completion.md).
  - `validate` no longer warns that a definition "is not used anywhere" when it extends a type with a discriminator
    ([#2304](https://github.com/go-swagger/go-swagger/issues/2304)).
