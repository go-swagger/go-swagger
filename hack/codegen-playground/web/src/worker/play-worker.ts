// Runs swaggerplay, the WASI build of go-swagger, off the main thread.
//
// A run is up to a second of solid CPU, and the WASI shim implements poll_oneoff by spinning: either
// would freeze the page on the main thread.

import { WASI, File, Directory, OpenFile, ConsoleStdout, PreopenDirectory } from '@bjorn3/browser_wasi_shim';
import type { Diagnostic, Envelope, Progress, RunRequest, WorkerMessage, WorkerReply } from '../lib/types';
import { expectedBytes } from '../lib/format';
import { readFiles, type Node } from '../lib/outfiles';

const encoder = new TextEncoder();

// swaggerplay is a WASI command: it runs to completion and ends at proc_exit. Each run needs its own
// instance, but the compiled module is kept for the session.
let compiled: WebAssembly.Module | null = null;
let compiledFrom = '';

async function moduleOnce(
  url: string,
  report: (p: Progress) => void,
): Promise<{ module: WebAssembly.Module; compileMs: number }> {
  if (compiled && compiledFrom === url) {
    return { module: compiled, compileMs: 0 };
  }

  const started = performance.now();
  const response = await fetch(url);
  if (!response.ok || !response.body) {
    throw new Error(`go-swagger could not be fetched from ${url} (${response.status} ${response.statusText})`);
  }

  // Count the bytes as they stream in, so the page can show a progress bar while the module compiles.
  const total = expectedBytes(response.headers);
  let received = 0;
  let announced = 0;
  const counting = new TransformStream<Uint8Array, Uint8Array>({
    transform(chunk, controller) {
      received += chunk.byteLength;
      if (received - announced >= 256 * 1024) {
        announced = received;
        report({ phase: 'fetching', received, total });
      }
      controller.enqueue(chunk);
    },
  });

  report({ phase: 'fetching', received: 0, total });
  const counted = new Response(response.body.pipeThrough(counting), {
    headers: { 'content-type': 'application/wasm' },
  });

  compiled = await WebAssembly.compileStreaming(counted);
  compiledFrom = url;
  report({ phase: 'compiling' });

  return { module: compiled, compileMs: performance.now() - started };
}

async function run(request: RunRequest, report: (p: Progress) => void): Promise<WorkerReply> {
  const started = performance.now();
  const { module, compileMs } = await moduleOnce(request.wasmUrl, report);

  // /work holds the spec; swaggerplay writes the generated files to /work/out.
  const work = new PreopenDirectory('/work', new Map([['spec.yaml', new File(encoder.encode(request.spec))]]));

  let out = '';
  let errs = '';
  const fds = [
    new OpenFile(new File([])),
    ConsoleStdout.lineBuffered((line) => { out += line + '\n'; }),
    ConsoleStdout.lineBuffered((line) => { errs += line + '\n'; }),
    work,
  ];

  const argv = ['swaggerplay', '-action', request.action, '-spec', '/work/spec.yaml', '-out', '/work/out', '--', ...request.args];
  // debug defaults to on in the shim, which logs every path call to the console.
  const wasi = new WASI(argv, [], fds, { debug: false });

  const instance = await WebAssembly.instantiate(module, {
    wasi_snapshot_preview1: wasi.wasiImport as unknown as WebAssembly.ModuleImports,
  });

  report({ phase: 'running' });
  const exitCode = wasi.start(
    instance as unknown as { exports: { memory: WebAssembly.Memory; _start: () => unknown } },
  );
  const memoryBytes = (instance.exports.memory as WebAssembly.Memory | undefined)?.buffer.byteLength ?? 0;

  const envelope = parse(out);
  if (!envelope) {
    // swaggerplay writes an envelope whenever it can, so a missing one means the guest crashed:
    // out of memory, or a panic. Its stderr has the reason.
    return { ok: false, error: errs.trim() || `go-swagger exited with code ${exitCode} and no result` };
  }

  const outDir = (work.dir.contents.get('out') ?? {}) as Node;
  const diagnostics: Diagnostic[] = envelope.diagnostics.map(({ source, code, ...d }) => ({ ...d, code: code || source }));

  return {
    ok: true,
    args: envelope.args,
    files: readFiles(outDir, envelope.files),
    diagnostics,
    build: envelope.build,
    runMs: (envelope.timings ?? []).reduce((sum, t) => sum + t.ms, 0),
    typecheckMs: envelope.timings?.find((t) => t.name === 'typecheck')?.ms ?? 0,
    compileMs,
    wallMs: performance.now() - started,
    memoryBytes,
  };
}

function parse(out: string): Envelope | null {
  if (!out.trim()) {
    return null;
  }
  try {
    const value = JSON.parse(out) as Envelope;

    return value && typeof value === 'object' && Array.isArray(value.files) ? value : null;
  } catch {
    return null;
  }
}

self.onmessage = async (event: MessageEvent<RunRequest>) => {
  const report = (p: Progress) => self.postMessage({ kind: 'progress', ...p } as WorkerMessage);

  try {
    self.postMessage({ kind: 'done', ...(await run(event.data, report)) } as WorkerMessage);
  } catch (err) {
    self.postMessage({ kind: 'done', ok: false, error: err instanceof Error ? err.message : String(err) } as WorkerMessage);
  }
};
