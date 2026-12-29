---
title: "generate markdown site"
description: "generate a folder of markdown pages for Hugo from the swagger spec"
weight: 14
---

## generate markdown site

```cmd
Usage:
  swagger [OPTIONS] generate markdown [markdown-OPTIONS] [spec] site [spec]

generate a folder of markdown pages for Hugo from the swagger spec

Application Options:
  -q, --quiet                                                                                silence logs
      --log-output=LOG-FILE                                                                  redirect logs to file

Help Options:
  -h, --help                                                                                 Show this help message

[markdown command options]

    generate a markdown representation from the swagger spec:
          --output=                                                                          the file to write the generated markdown. (default: markdown.md)
          --markdown-anchors=[github|attributes]                                             how headings declare link targets: github (ids from the heading text) or
                                                                                             attributes ({#id}). Defaults to github, and to attributes for site

    Options for reading the spec and writing the documentation:
          --with-expand                                                                      expands all $ref's in the spec (shorthand to --with-flatten=expand)
          --with-flatten=[minimal|full|expand|verbose|noverbose|remove-unused|keep-names]    flattens all $ref's in the spec (default: minimal, verbose)
          --allow-duplicate-keys                                                             accept a YAML mapping that repeats a key, and keep the first value
          --yaml11                                                                           read YAML as version 1.1: yes is true, 010 is 8
      -f, --spec=                                                                            the spec file to use (default swagger.{json,yml,yaml})
          --skip-validation                                                                  skips validation of spec prior to generation
          --restricted                                                                       Use restricted http client for remote $ref
          --rooted=                                                                          Local $ref resolution contained relative to root FS
      -t, --target=                                                                          the base directory for generating the files (default: ./)
      -T, --template-dir=                                                                    alternative template override directory
      -C, --config-file=                                                                     configuration file to use for overriding template options
          --additional-initialism=                                                           consecutive capitals that should be considered initialisms
          --allow-template-override                                                          allows overriding protected templates (deprecated)
          --dump-data                                                                        when present dumps the json for the template generator instead of generating
                                                                                             files
          --ensure-target                                                                    Create the target directory if it does not already exist
          --legacy-naming                                                                    name things as go-swagger did up to v0.36
          --title-case-caps-runs                                                             title-case upper-case words that are not known initialisms: AcmeType, not
                                                                                             ACMEType
          --with-sprig                                                                       add the sprig functions to the templates
          --parallel=                                                                        number of parallel generation routines (1 is sequential) (default: 1)
      -p, --template-plugin=                                                                 a Go plugin that adds template functions or registers formats

    Diagnostics:
      -q, --quiet                                                                            mute diagnostics on stderr
          --colorized                                                                        enable colorized diagnostics on stderr
          --min-severity=[hint|info|warning|error]                                           the lowest severity of the diagnostics shown (default: info)

    Options for selecting the documented models:
      -M, --model=                                                                           specify a model to include in generation, repeat for multiple (defaults to all)
          --keep-spec-order                                                                  keep schema properties order identical to spec file

    Options for selecting the documented operations:
      -O, --operation=                                                                       specify an operation to include, repeat for multiple (defaults to all)
          --tags=                                                                            the tags to include, if not specified defaults to all
          --skip-tag-packages                                                                skips the generation of tag-based operation packages, resulting in a flat
                                                                                             generation

```

{{% include file="generate_markdown_site_include.md" %}}
