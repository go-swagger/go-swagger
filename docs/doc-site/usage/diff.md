---
title: "diff"
description: "diff swagger documents"
weight: 3
---

## diff

```cmd
Usage:
  swagger [OPTIONS] diff [diff-OPTIONS] {old spec} {new spec}

diff specs showing which changes will break existing clients

Application Options:
  -q, --quiet                                         silence logs
      --log-output=LOG-FILE                           redirect logs to file

Help Options:
  -h, --help                                          Show this help message

[diff command options]
          --allow-duplicate-keys                      accept a YAML mapping that repeats a key, and keep the first value
          --yaml11                                    read YAML as version 1.1: yes is true, 010 is 8
      -b, --break                                     When present, only shows incompatible changes
      -f, --format=[txt|json]                         When present, writes output as json (default: txt)
      -i, --ignore=                                   Exception file of diffs to ignore (copy output from json diff format) (default: none specified)
      -d, --dest=                                     Output destination file or stdout (default: stdout)

    Diagnostics:
      -q, --quiet                                     mute diagnostics on stderr
          --colorized                                 enable colorized diagnostics on stderr
          --min-severity=[hint|info|warning|error]    the lowest severity of the diagnostics shown (default: info)

```

{{% include file="diff_include.md" %}}
