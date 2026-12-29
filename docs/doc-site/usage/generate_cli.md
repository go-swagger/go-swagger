---
title: "generate cli"
description: "generate a command line client tool from the swagger spec"
weight: 9
---

## generate cli

```cmd
Usage:
  swagger [OPTIONS] generate cli [cli-OPTIONS] [spec]

generate a command line client tool from the swagger spec

Application Options:
  -q, --quiet                                                                                silence logs
      --log-output=LOG-FILE                                                                  redirect logs to file

Help Options:
  -h, --help                                                                                 Show this help message

[cli command options]
      -c, --client-package=                                                                  the package to save the client specific code (default: client)
      -P, --principal=                                                                       the model to use for the security principal
          --default-scheme=                                                                  the default scheme for this API (default: http)
          --principal-is-interface                                                           the security principal provided is an interface, not a struct
          --default-produces=                                                                the default mime type that API operations produce (default: application/json)
          --default-consumes=                                                                the default mime type that API operations consume (default: application/json)
          --skip-models                                                                      no models will be generated when this flag is specified
          --skip-operations                                                                  no operations will be generated when this flag is specified
          --with-auth                                                                        generate {name}_auth.go: each operation sends the credentials it requires
      -A, --name=                                                                            the name of the application, defaults to a mangled value of info.title
          --cli-app-name=                                                                    the app name for the cli executable. useful for go install. (default: cli)
          --cli-package=                                                                     the package to save the cli specific code (default: cli)

    Options common to all code generation commands:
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
          --template=[stratoscale]                                                           load contributed templates
      -r, --copyright-file=                                                                  copyright file used to add copyright header
          --strict-responders                                                                Use strict type for the handler return value
      -e, --return-errors                                                                    handlers explicitly return an error as the second value
          --with-custom-formatter                                                            use faster custom contributed go import processing (deprecated)
          --init-module                                                                      write a go.mod in the target when it is in no module
          --module-path=                                                                     module path for --init-module (default: target dir name)
          --tidy                                                                             run go mod tidy in the module of the target after generation (needs go)
          --stop-on-name-conflict                                                            fail on a name that takes a generated method or field, instead of renaming it
      -p, --template-plugin=                                                                 a Go plugin that adds template functions or registers formats

    Diagnostics:
      -q, --quiet                                                                            mute diagnostics on stderr
          --colorized                                                                        enable colorized diagnostics on stderr
          --min-severity=[hint|info|warning|error]                                           the lowest severity of the diagnostics shown (default: info)

    Options for model generation:
      -M, --model=                                                                           specify a model to include in generation, repeat for multiple (defaults to all)
          --keep-spec-order                                                                  keep schema properties order identical to spec file
      -m, --model-package=                                                                   the package to save the models (default: models)
          --existing-models=                                                                 use pre-generated models e.g. github.com/foobar/model
          --strict-additional-properties                                                     disallow extra properties when additionalProperties is set to false
          --struct-tags=                                                                     the struct tags to generate, repeat for multiple (defaults to json)
          --rooted-error-path                                                                extends validation errors with the type name instead of an empty path, in the
                                                                                             case of arrays and maps
          --with-stringer                                                                    generate a fmt.Stringer String() method on models, rendering field values as
                                                                                             JSON (see issue #872)
          --with-deep-copy                                                                   generate DeepCopy and DeepCopyInto methods on models
          --generate-getters                                                                 generate a Get<Field> method for each field on models and each parameter on
                                                                                             operations
          --validation-constants                                                             generate unexported constants for validation parameters such as minLength and
                                                                                             maximum
          --no-default-omit-empty                                                            do not default to omitempty struct tags unless x-omitempty is explicitly set on
                                                                                             a property (see issue #2386)
          --with-model-enum-ci                                                               allow case-insensitive enumerations
          --with-object-as-map                                                               render an object without properties as map[string]any instead of any
          --with-enum-types                                                                  give every inline enum a defined type, as if it were a $ref (see x-go-enum-type)

    Options for operation generation:
      -O, --operation=                                                                       specify an operation to include, repeat for multiple (defaults to all)
          --tags=                                                                            the tags to include, if not specified defaults to all
          --skip-tag-packages                                                                skips the generation of tag-based operation packages, resulting in a flat
                                                                                             generation
      -a, --api-package=                                                                     the package to save the operations (default: operations)
          --with-enum-ci                                                                     allow case-insensitive enumerations

```

{{% include file="generate_cli_include.md" %}}
