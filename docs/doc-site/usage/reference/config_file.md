---
title: "Configuration file"
description: "Use a configuration file for go-swagger"
weight: 10
---

The `swagger generate` commands read a configuration file passed with `-C` (`--config-file`). The file may hold these
sections:

| Section | Effect |
|---|---|
| `formats` | add your own formats, or change the Go type of a known one: see [Custom formats](../../use-cases/codegen/models/custom-formats.md) |
| `formatting` | format the generated code with gofumpt: see [Formatting generated code](../../use-cases/codegen/customization/templates/template_layout.md#formatting-generated-code) |
| `markdown` | `anchors: attributes` changes how `generate markdown` declares link targets, as `--markdown-anchors` does |
| `naming` | `legacy: true` names things as v0.36 did, as `--legacy-naming` does. `title_case_caps_runs: true` title-cases a word in upper case, as `--title-case-caps-runs` does |
| `templates` | `sprig: true` adds the sprig functions to the templates, as `--with-sprig` does |
| `layout` | replace the templates a command renders, and where it writes them: see [Custom generation layout](../../use-cases/codegen/customization/templates/template_layout.md) |

Other options are set with command line flags only.

Run `swagger init config` to write a file with every section but `layout` at its default values. It leaves out
`layout`, because a layout section replaces that section for every generate command: a layout written for
`generate server` breaks `generate client`. Write a layout for the command you run it with.

The supported formats are json, yaml and toml.


{{< tabs groupid="config-files" >}}
{{% tab title="YAML" %}}
{{% include file="config_yaml.md" %}}
{{% /tab %}}

{{% tab title="TOML" %}}
{{% include file="config_toml.md" %}}
{{% /tab %}}

{{% tab title="JSON" %}}
{{% include file="config_json.md" %}}
{{% /tab %}}
{{< /tabs >}}
