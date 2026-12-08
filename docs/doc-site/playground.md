---
title: "Playground"
weight: 35
description: |
  Run go-swagger in your browser: validate a spec, generate code, flip a flag and compare.
---

Everything below runs in this tab: go-swagger itself, compiled to WebAssembly (a WASI build).
There is no server, and your spec never leaves your browser.

{{% notice style="note" title="Experimental" %}}
The playground is new. Report problems as [issues](https://github.com/go-swagger/go-swagger/issues).
The first run downloads go-swagger, about 9 MB.
{{% /notice %}}

{{< playground >}}

## What to try

- **Presets** loads an example spec: the extensions tour, polymorphism, a todo list server, the petstore client.
- **Options** sets the flags of `swagger generate`. The command line under the panel is the one to type to get the
  same result.
- **Pin as A** keeps the current output. Every later run is compared with it: tick a flag, edit an `x-go-*`
  extension, or switch from Models to Server, and the output shows the diff.
- **Share** copies a link that holds the spec, the options, and A when one is pinned.

After generating, the playground type-checks the Go code it produced: the line under the output tells you whether
it builds.

Pages of this site that explain a flag or an extension carry a **▶ Try it in the playground** link, which opens the
example here.

## What it cannot do

- **Remote `$ref`.** The browser build has no network: a spec must be one document.
- **Your templates.** Custom templates (`--template-dir`) and config files are not supported.
- **Run the code.** The output is type-checked, not compiled into a program.
- **Packages outside the standard library and go-openapi.** An `x-go-type` that imports another module generates
  fine, but the files that use it are not type-checked.
- **Parallel generation.** `--parallel` works, but brings no speed-up: the browser build runs on one thread.

`swagger` does all of this from a terminal: see [Install]({{< relref "/install" >}}).
