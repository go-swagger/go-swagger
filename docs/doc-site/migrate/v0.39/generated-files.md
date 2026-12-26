---
title: Generated files
weight: 10
description: How swagger generate writes files, and what your go.mod needs
---
go-swagger v0.39.0 writes the generated files with
[`github.com/go-openapi/codegen/genapp`](https://pkg.go.dev/github.com/go-openapi/codegen/genapp). The generated code
does not change. This page lists what changes in the way go-swagger writes it, and in what it logs.

## Files stay under the target

Every file lands under `--target`. A layout whose `target` leads out of it, such as
`{{ joinFilePath .Target ".." "shared" }}` or an absolute path to another folder, now fails the run with an error
naming the file. v0.38 wrote the file there.

If your config layout writes outside `--target`, generate that part in a second run, with its own `--target`. See
[Where a file may land](../../use-cases/codegen/customization/templates/template_layout.md#where-a-file-may-land).

`generate markdown --output` still writes the file at the path you give, wherever it is.

## Symbolic links

`--target` may be a symbolic link. Inside the target, go-swagger follows a link to a folder only when the folder is
under the target too. A link that leads out of it fails the run:

```
ERROR failed to generate "gen/models/foo.go" from template definition: cannot create the directory for
"models/foo.go": mkdirat models: statat models: path escapes from parent: code generation error
```

Make `--target` the real folder, or replace the link with the folder.

A symbolic link in place of a generated file is replaced by a regular file. The file the link pointed to keeps its old
content. v0.38 wrote the new code through the link.

## A file that does not format

When a custom template produces code that does not parse, the run fails, as before. v0.38 then overwrote the file with
the code it could not format. Now the file keeps its old content, and the code goes beside it: `foo.go.unformatted`
for `foo.go`. The error names this file. Fix the template, regenerate, and delete the `.unformatted` file.

## How a file is written

go-swagger writes each file under a temporary name, `.<file>.<random>`, then renames it. A run stopped halfway leaves
every file whole, either old or new. It may leave temporary files behind: delete them. `go build` ignores them, since
their names start with a dot.

A generated file gets mode `0644`, and a folder `0755`, minus your umask. v0.38 kept the mode of a file it overwrote:
a file you set to `0664` or `0600` comes back at `0644`. Set the mode again after generation if you need another one.

A hard link to a generated file keeps the old content: the rename gives the file a new inode.

## Files written once

A template with `skip_exists`, such as the one for `configure_{name}.go`, writes its file only when the file does not
exist. go-swagger now logs the files it leaves in place, as an info diagnostic:

```
INFO skipped "restapi/configure_todo_list.go": the file exists, and template configure writes it only once
severity=info diagnostic=codegen.skipped-file
```

`--min-severity=warning` hides it.

## Packages your go.mod needs

At the end of a run, the `cmd.imports` diagnostic lists the packages that the generated code imports from other modules.
v0.38 printed a fixed list of 11 go-openapi packages, plus a flags package for a server. The list now comes from the
imports of the generated files:

- a models-only run lists fewer packages;
- the packages of your `x-go-type` extensions are in it, and so are the packages the old list missed, such as
  `github.com/go-openapi/validate` and `golang.org/x/net/netutil`;
- it lists packages, not modules: `github.com/go-openapi/runtime/middleware` comes from the module
  `github.com/go-openapi/runtime`;
- it leaves out the packages of your own module, and the imports of files that go-swagger left unformatted
  (`skip_format`) or in place (`skip_exists`).

When the generated code imports no other module, go-swagger prints no list. See
[About dependencies](../../use-cases/codegen/requirements.md#about-dependencies).

## Run go mod tidy with --tidy

`--tidy` runs `go mod tidy` in the module that holds the target, once the files are written. It needs a Go toolchain.
With `--tidy`, go-swagger prints no `cmd.imports` list. See
[Generation paths](../../usage/reference/codegen_options.md#generation-paths).

## The import path of the target

go-swagger works out the import path of `--target` from the `go.mod` above it, or from `GOPATH`. Two cases change:

- a `go.mod` with no `module` line is an error. v0.38 ignored it and looked for the target under `GOPATH`. The go
  command fails on such a `go.mod` too;
- when the module path ended with the path from the `go.mod` down to the target, v0.38 dropped that part. With
  `module example.com/petstore` and `--target ./petstore` beside the `go.mod`, it imported
  `example.com/petstore/models` instead of `example.com/petstore/petstore/models`, and the code did not build. v0.39
  joins the two paths.
