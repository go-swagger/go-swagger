---
title: Migrate to v0.37.0
weight: 20
description: What changes when you upgrade from v0.36, and how to upgrade step by step
---
## What changes in v0.37.0

v0.37.0 replaces three parts of the code generator with the packages of
[`github.com/go-openapi/codegen`](https://pkg.go.dev/github.com/go-openapi/codegen):

| Part | v0.36 | v0.37 | Page |
|---|---|---|---|
| names of identifiers, files and packages | `go-openapi/swag` mangler | `codegen/mangling` | [Naming](naming.md) |
| templates | go-swagger's own loader | `codegen/templates-repo` | [Custom templates](templates.md) |
| formatting | `goimports` | `codegen/formatting` | [Generated code](generated-code.md) |

The template functions no longer include [sprig](https://masterminds.github.io/sprig/) by default.

Two switches bring back the v0.36 behaviour:

  - `--legacy-naming` names things as v0.36 did;
  - `--with-sprig` adds the sprig functions to the templates.

With both switches on, go-swagger generates code that builds and behaves as v0.36 code did. The output is not
byte-identical: [Generated code](generated-code.md) lists every difference.

If you use the generator with its shipped templates, nothing breaks. You may need to act if you:

  - [write your own templates](templates.md) and pass them with `--template-dir`;
  - [replace the generation layout](options.md#layout) with a configuration file;
  - use one of the [deprecated options](options.md).

## Upgrade step by step

1. Regenerate with both switches, and commit the result:

    ```sh
    swagger generate server --legacy-naming --with-sprig -f ./swagger.yml
    ```

    or, in the configuration file passed with `-C`:

    ```yaml
    naming:
      legacy: true
    templates:
      sprig: true
    ```

    Check the diff: only imports grouping and the changes listed in [Generated code](generated-code.md) should show.
    If generation fails, fix your configuration or your templates first: see [Options](options.md) and
    [Custom templates](templates.md).

2. Drop `--with-sprig`. If a custom template fails with `function "x" not defined`, either keep the switch or replace
    the function: see [Template functions](templates.md#template-functions).

3. Drop `--legacy-naming`. Some generated names change: see [Naming](naming.md). Fix the code that uses them, or set
    `x-go-name` in the spec to keep a name.

Each step leaves you with a working build, so you may stop at any of them.

{{< pages display="cards" description="true" >}}
