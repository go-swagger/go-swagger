---
title: "build"
description: "build a swagger with your formats and template functions"
weight: 2
---

## build

```cmd
Usage:
  swagger [OPTIONS] build [build-OPTIONS]

build a new swagger, or a Go plugin, with Go packages that export RegisterFormats or AddFuncs. Run it in the module that has or requires these packages, with the go command
in the PATH

Application Options:
  -q, --quiet                  silence logs
      --log-output=LOG-FILE    redirect logs to file

Help Options:
  -h, --help                   Show this help message

[build command options]
          --with=PACKAGE       a package that exports RegisterFormats, AddFuncs, or both. Repeat it to add several
      -o, --output=            the file to write
          --plugin             build a Go plugin for this swagger, instead of a new swagger. Needs a swagger built with cgo
          --source=            build this go-swagger source directory, instead of the version of this swagger
          --keep               keep the generated module, and print its directory

```

{{% include file="build_include.md" %}}
