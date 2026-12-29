---
title: "validate"
description: "validate the swagger document"
weight: 35
---

## validate

```cmd
Usage:
  swagger [OPTIONS] validate [validate-OPTIONS] {spec}

validate the provided swagger document against a swagger spec

Application Options:
  -q, --quiet                        silence logs
      --log-output=LOG-FILE          redirect logs to file

Help Options:
  -h, --help                         Show this help message

[validate command options]
          --allow-duplicate-keys     accept a YAML mapping that repeats a key, and keep the first value
          --yaml11                   read YAML as version 1.1: yes is true, 010 is 8
      -p, --template-plugin=         a Go plugin that registers formats
          --skip-warnings            when present will not show up warnings upon validation
          --stop-on-error            when present will not continue validation after critical errors are found

```

{{% include file="validate_include.md" %}}
