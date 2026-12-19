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
- **Options** sets the flags of `swagger generate` or `swagger validate`. The command line under the panel is the one to type to get the
  same result.
- **Pin as A** keeps the current output. Every later run is compared with it: tick a flag, edit an `x-go-*`
  extension, or switch from Models to Server, and the output shows the diff.
- **Share** copies a link that holds the spec, the options, and A when one is pinned.

After generating, the playground type-checks the Go code it produced: the line under the output tells you whether
it builds.

Pages of this site that explain a flag or an extension carry a **▶ Try it in the playground** link, which opens the
example here.

## What it cannot do

- **Load a remote `$ref`.** The browser build has no network: a spec must be one document.
- **Use your templates.** `--template-dir` and `--config-file` name files, and the playground only has your spec. The
  contributed stratoscale templates work for the server and the client: pick them under Options, API, Templates.
- **Run the code.** The output is type-checked, not compiled into a program.
- **Check external types.** An `x-go-type` may import any package, and the code generates as usual. The build
  check only has the types of the standard library and go-openapi: files importing another package are listed as
  not checked, and an error in them goes unseen.
- **Speed up with `--parallel`.** The flag works, but the browser build runs on one thread.

`swagger` does all of this from a terminal: see [Install]({{< relref "/install" >}}).
