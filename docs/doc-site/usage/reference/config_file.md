---
title: "Configuration file"
description: "Use a configuration file for go-swagger"
weight: 10
---

The `swagger generate` commands read a configuration file passed with `-C` (`--config-file`). The file may hold four
sections:

| Section | Effect |
|---|---|
| `formatting` | format the generated code with gofumpt: see [Formatting generated code](../../use-cases/codegen/customization/templates/template_layout.md#formatting-generated-code) |
| `naming` | `legacy: true` names things as v0.36 did, as `--legacy-naming` does. `title_case_caps_runs: true` title-cases a word in upper case, as `--title-case-caps-runs` does |
| `templates` | `sprig: true` adds the sprig functions to the templates, as `--with-sprig` does |
| `formats` | map a swagger `format` to a Go type: see [Custom formats](../../use-cases/codegen/models/mapping.md#custom-formats) |
| `layout` | replace the templates a command renders, and where it writes them: see [Custom generation layout](../../use-cases/codegen/customization/templates/template_layout.md) |

Other options are set with command line flags only.

Run `swagger init config` to write a file with the first three sections at their default values. It writes no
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
