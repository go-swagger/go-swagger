---
title: Troubleshooting
weight: 2000
description: Known issues
---

## Verifying generated server files

`swagger verify server` compares the files `swagger generate server` would produce with their current contents on disk.
It reports missing or out-of-date files and exits with a nonzero status without writing generated files.

Supply exactly one spec, either as a positional argument or with `--spec` (`-f`).

```sh
swagger verify server ./api/swagger.yaml
swagger verify server --spec ./api/swagger.yaml
```

Run verification from the same directory and use the same generation options you used to create the files,
including `--target` if you generated into a different directory. Verification skips an existing `configure_*.go`
file by default, following server generation's rule for preserving it. Use `--regenerate-configureapi` to include
it in the comparison.

## Troubleshooting generate and validate

Use this checklist when `swagger validate` succeeds locally but generation fails, or when a spec path works in one shell and not another.

| Symptom | What to check | Suggested command or fix |
| --- | --- | --- |
| `swagger validate` reports that the spec cannot be loaded | Confirm the spec path is relative to the directory where you run `swagger` | Run `pwd` and then use an explicit path, for example `swagger validate ./api/swagger.yml` |
| `$ref` targets cannot be resolved | Check whether each local or remote `$ref` is a valid absolute reference, or is relative to the containing spec file | Validate the same file you pass to generation: `swagger validate ./api/swagger.yml` |
| Generation writes files in an unexpected location | Check `--target`; generated packages are created under that directory, and the target directory must exist before generation | Create the target first: `mkdir -p gen`, then run `swagger generate server -f ./api/swagger.yml --target ./gen` |
| Generated code does not compile after a successful run | Ensure the generated target is a Go module that can resolve the generated dependencies | In a new target, generate with `--init-module` (or run `go mod init`), then run `go mod tidy`, or generate with `--tidy` |
| Generation stops with "source formatting on generated source ... failed" | A template produced invalid go code, or bound one import name to two packages; with custom templates, check the file the log names | See [formatting generated code](https://github.com/go-swagger/go-swagger/blob/master/docs/reference/templates/template_layout.md#formatting-generated-code) |
| Operations or models are missing | Check that the spec validates and that flags such as `--operation`, `--model`, `--include-tag`, or `--exclude-tag` match the spec exactly | Start without selection flags, then add them back one at a time |
| The shell prints only `zsh: killed` or `Killed` after generation starts | The OS terminated the process; two common causes are (1) CGO is enabled in a source build but not in the release binary, or (2) the process was killed by the OOM killer or a resource limit | See the section below |

### `zsh: killed` or `Killed` during generation

The official release binaries are built with `CGO_ENABLED=0`.
When you build from source the Go toolchain enables CGO by default, even though go-swagger does not use any CGO code.
The resulting dynamically-linked binary can fail to run on some macOS versions and configurations where the statically-linked release binary works correctly.
Rebuild with CGO disabled to match the release behaviour:

```cmd
CGO_ENABLED=0 go build -o swagger ./cmd/swagger
```

If the `SIGKILL` occurs on Linux or inside a container it is more likely a kernel OOM event or a configured resource limit (`ulimit`, container memory cap).
Check `dmesg` for OOM evidence and compare `ulimit -a` with the memory available during the run.

When reporting this problem, include the exact `swagger generate` command, `swagger version`, operating system, whether the binary was installed from a release or built from source, and any relevant evidence from the system logs.

A minimal validation-first flow is:

```cmd
swagger validate ./api/swagger.yml
swagger generate server -f ./api/swagger.yml --target ./gen --ensure-target --module-path example.com/generated-api
cd ./gen
go mod tidy
go test ./...
```

When reporting an issue, include the exact `swagger` command, the path to the spec as passed with `-f`, the current working directory, and the validation output. Those details usually determine whether the failure is a spec problem, a path problem, or a generated-code setup problem.
