# go-swagger playground (web)

The browser side of the playground: a Svelte app that runs `swaggerplay.wasm` (see `../cmd/swaggerplay`) in a Web
Worker, through `@bjorn3/browser_wasi_shim`. Nothing is sent to a server.

The app started as a copy of the codescan playground (`go-openapi/codescan`, `hack/doc-site/genspec-wasi`).

## Run locally

```sh
npm ci
npm run wasm   # export data + public/swaggerplay.wasm (needs the go.work described in ../README.md)
npm run dev    # http://localhost:5175
```

## Layout

| Path | What |
|---|---|
| `src/lib/flags.json` | the options panel. `internal/play/flags_test.go` parses each flag with each of its actions |
| `src/lib/presets.ts` | the preset gallery; the specs live in `../presets` and `TestPresetsBuild` builds each |
| `src/lib/store.svelte.ts` | state: spec, action, options, generated files, diagnostics, build result |
| `src/worker/play-worker.ts` | fetches and compiles the module once, runs it once per request |

## Test

```sh
npm test        # unit tests (vitest)
npm run check   # svelte-check
```
