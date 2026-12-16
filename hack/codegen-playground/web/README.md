# go-swagger playground (web)

The browser side of the playground: a Svelte app that runs `swaggerplay.wasm` (see `../cmd/swaggerplay`) in a Web
Worker. Nothing is sent to a server.

The worker plumbing, the run loop, the theme, the styles and most components come from
[`@go-openapi/playground`](https://github.com/go-openapi/playground), shared with the go-yaml and codescan
playgrounds. This app keeps what is go-swagger's own: the actions and options, presets, share links, the A/B
comparison and the build check.

## Run locally

```sh
npm ci
npm run wasm   # export data + public/swaggerplay.wasm
npm run dev    # http://localhost:5175
```

`npm run dist` builds both and copies them, with `playground-pack`, to `../../doc-site/hugo/themes/go-swagger-static/playground`,
where the doc site's `playground` shortcode loads them. The shortcode comes from the library's release: see
`../../doc-site/hugo/fetch-playground.sh`.

## Layout

| Path | What |
|---|---|
| `src/lib/flags.json` | the options panel. `internal/play/flags_test.go` parses each flag with each of its actions |
| `src/lib/presets.ts` | the preset gallery; the specs live in `../presets` and `TestPresetsBuild` builds each |
| `src/lib/store.svelte.ts` | state: spec, action, options, share links, A/B; the runs go through a `WasiSession` |
| `src/worker/play-worker.ts` | runs the module once per request, with the spec in `/work`, and reads `/work/out` back |

## Test

```sh
npm test        # unit tests (vitest)
npm run check   # svelte-check
```
