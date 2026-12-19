---
title: Options and configuration
weight: 20
description: Deprecated flags, new flags, and changes to the configuration file
---
## Deprecated flags

These flags are still accepted, so your scripts keep working. They have no effect, and go-swagger logs a warning such
as `warning: deprecated option --with-custom-formatter is ignored`. Remove them from your scripts.

| Flag | Command | Why |
|---|---|---|
| `--allow-template-override` | `generate *` | every template may be overridden: see [Custom templates](templates.md) |
| `--with-custom-formatter` | `generate *` | go-swagger always formats with `codegen/formatting`: see [Generated code](generated-code.md#formatting) |
| `--with-context` | `generate server` | already deprecated in v0.36; a handler reads the context from its request |
| `--doc-url` | `serve` | no effect since `serve` embeds its documentation UI |

The configuration key `allowtemplateoverride` is ignored too.

## New flags and configuration keys

| Flag | Configuration key | Effect |
|---|---|---|
| `--legacy-naming` | `naming.legacy` | name things as v0.36 did: see [Naming](naming.md) |
| `--title-case-caps-runs` | `naming.title_case_caps_runs` | title-case a word in upper case that is not a known initialism: see [Naming](naming.md#words-in-upper-case) |
| `--with-sprig` | `templates.sprig` | add the [sprig](https://masterminds.github.io/sprig/) functions to the templates |
| | `formatting.gofumpt` | format the generated code with [gofumpt](https://github.com/mvdan/gofumpt) |

```yaml
naming:
  legacy: true
templates:
  sprig: true
formatting:
  gofumpt:
    enabled: true
    lang_version: go1.25         # the go version the generated code targets; default go1
    extra_rules: [group_params]  # rules gofumpt leaves off unless asked, as its -extra flag
```

Either the flag or the configuration key turns an option on. `formatting` has no command line flag.

## Layout

A configuration file may replace the generation layout: the templates go-swagger renders, and where it writes them.
See [Custom generation layout](../../use-cases/codegen/customization/templates/template_layout.md).

Two kinds of `source` written for v0.36 now fail before anything is generated.

**The `asset:` prefix.** v0.36 wrote the shipped templates as `source: asset:model`. The prefix is no longer
accepted:

```
could not prepare templates: no source declares the root template "assetModel"
```

Drop the prefix: write `source: model`.

**A file outside `--template-dir`.** v0.36 read a `source` that matched no template as a file path, relative to the
current directory. v0.37 reads templates only from the shipped set and from `--template-dir`:

```yaml
# v0.36: read ./tpl/extra.gotmpl
layout:
  application:
    - name: extra
      source: tpl/extra.gotmpl
```

```
could not prepare templates: no source declares the root template "tplExtra"
```

Pass the directory with `--template-dir tpl`, and name the file relative to it: `source: extra.gotmpl`, or
`source: extra`.

`target` and `file_name` work as before. They may also name a `.gotmpl` file, which then holds the path template.
