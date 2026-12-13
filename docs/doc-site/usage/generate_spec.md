---
title: "generate spec"
description: "generate a swagger spec document from a go application"
weight: 19
---

## generate spec

```cmd
Usage:
  swagger [OPTIONS] generate spec [spec-OPTIONS]

generate a swagger spec document from a go application

Application Options:
  -q, --quiet                                         silence logs
      --log-output=LOG-FILE                           redirect logs to file

Help Options:
  -h, --help                                          Show this help message

[spec command options]
          --allow-duplicate-keys                      accept a YAML mapping that repeats a key, and keep the first value
          --yaml11                                    read YAML as version 1.1: yes is true, 010 is 8
      -w, --work-dir=                                 the base path to use (default: .)
      -t, --tags=                                     build tags
      -m, --scan-models                               includes models that were annotated with 'swagger:model'
          --compact                                   when present, doesn't prettify the json
      -o, --output=                                   the file to write to
      -i, --input=                                    an input swagger file with which to merge
      -c, --include=                                  include packages matching pattern
      -x, --exclude=                                  exclude packages matching pattern
          --include-tag=                              include routes having specified tags (can be specified many times)
          --exclude-tag=                              exclude routes having specified tags (can be specified many times)
          --exclude-deps                              exclude all dependencies of project
      -n, --nullable-pointers                         set x-nullable extension to true automatically for fields of pointer types without 'omitempty'
      -r, --ref-aliases                               transform aliased types into $ref rather than expanding their definition
          --transparent-aliases                       treat type aliases as completely transparent, never creating definitions for them
          --skip-extensions                           skip generation of x-go-* go-swagger extensions
          --skip-enum-desc                            controls whether descriptions of enum values in field are preserved in the main description
          --allow-desc-with-ref                       allow descriptions to flow alongside $ref
          --format=[yaml|json]                        the format for the spec document (default: json)
          --emit-x-go-type                            controls whether special extension x-go-type is emitted
          --emit-hierarchical-defs                    controls how name conflicts are handled - this enables the last resort, failsafe method using nested definitions
          --single-line-comment-desc                  controls how single line comments are handled. Default (false): as title. When true, title is skipped and only
                                                      description is hydrated
          --enable-allof-compounding                  controls compounded validations & descriptions with $ref. Default is to drop. When enabled, construct a allOf compound
                                                      that preserves all siblings
          --default-allof-embeds                      render plain (untagged) struct embeds as allOf composition instead of inlining their properties
          --name-from-tag=                            ordered list of struct tag types consulted to derive property names, e.g. 'form' then 'json' (can be specified many
                                                      times); defaults to 'json'
          --skip-jsonify-methods                      emit interface method names verbatim, skipping the auto-jsonify (ToJSONName) mangler
          --name-concat-budget=                       readability cutoff in [0,1] for concatenating package segments when deconflicting colliding definition names; 0
                                                      selects the built-in default (0.65)
          --title-case-caps-runs                      title-case a word in upper case that is not a known initialism in a built name: APIAcmeType, not APIACMEType
          --infer-required                            make a field required unless it is a pointer, has 'omitempty' or 'omitzero', or is annotated as nullable, read-only or
                                                      with a default
          --validation-tags=                          struct tags to read as go-playground/validator rules, e.g. 'binding' for gin or 'validate': a comma-separated list
                                                      (can be specified many times)
          --after-decl-comments                       allow swagger annotations inside a declaration body (leading comment of a struct body) or as a trailing inline comment
          --clean-godoc                               rewrite godoc-specific syntax (doc-link brackets, reference-style link definitions) when carried from a Go doc comment
                                                      into the spec
          --prune                                     with --scan-models, drop discovered definitions not transitively referenced from a path, response, parameter or input
                                                      spec

    Diagnostics:
      -q, --quiet                                     mute diagnostics on stderr
          --colorized                                 enable colorized diagnostics on stderr
          --min-severity=[hint|info|warning|error]    the lowest severity of the diagnostics shown (default: info)

```

{{% include file="generate_spec_include.md" %}}
