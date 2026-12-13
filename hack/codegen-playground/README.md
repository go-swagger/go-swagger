# codegen-playground

The Go side of the go-swagger playground on the doc site: a WASI command that validates a spec, or generates code from
it and type-checks the result. The browser runs it in a Web Worker.

This module is not released. It builds against the go-swagger tree it sits in, through a `go.work` the doc build
creates at the repository root:

```sh
go work init . ./hack/codegen-playground
```

## Build

```sh
cd hack/codegen-playground

# 1. Export data of the packages generated code imports (native run)
go run ./cmd/genexports

# 2. The WASI module, with the export data embedded
GOOS=wasip1 GOARCH=wasm go build -tags exportdata -trimpath -ldflags="-s -w" -o swaggerplay.wasm ./cmd/swaggerplay
```

Without the `exportdata` tag the module still generates code, but reports it as not checked.

## Run

```sh
wasmtime run --dir ./work::/work swaggerplay.wasm -action server -spec /work/spec.yaml -out /work/out -- --keep-spec-order
```

Flags after `--` go to `swagger generate <action>` unchanged. `-action validate` accepts the flags of
`swagger validate`. A generate action always gets `--restricted` and `--rooted` with the spec directory. It writes one JSON envelope on stdout (see `play.Envelope`).

## Test

```sh
go test ./...          # includes a wazero run of the wasm build, about 20 s
go test -short ./...   # skips it
```
