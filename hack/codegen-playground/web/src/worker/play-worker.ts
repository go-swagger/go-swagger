// Runs swaggerplay, the WASI build of go-swagger, off the main thread.
//
// A run is up to a second of solid CPU, and the WASI shim implements poll_oneoff by spinning: either
// would freeze the page on the main thread. The library compiles the .wasm once per worker, reports
// the fetch and compile, and measures each run.
import { dir, failure, readBack, serve } from '@go-openapi/playground/worker';
import { isEnvelope, type RunRequest, type RunResult } from '../lib/types';

serve<RunRequest, RunResult>(async (request, ctx) => {
  // /work holds the spec; swaggerplay writes the generated files to /work/out.
  const work = dir('/work', [['spec.yaml', request.spec]]);
  const argv = ['swaggerplay', '-action', request.action, '-spec', '/work/spec.yaml', '-out', '/work/out', '--', ...request.args];
  const r = await ctx.exec({ wasm: request.wasm, args: argv, preopens: [work] });

  // swaggerplay writes an envelope whenever it can, so a missing one means the guest crashed: out of
  // memory, or a panic. Its stderr has the reason.
  const envelope = r.json(isEnvelope);
  if (!envelope) {
    throw failure('go-swagger', r);
  }

  return {
    ...envelope,
    files: readBack(work, { under: 'out', paths: envelope.files }),
    diagnostics: envelope.diagnostics.map(({ source, code, ...d }) => ({ ...d, code: code || source })),
  };
});
