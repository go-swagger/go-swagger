import { getContext, setContext } from 'svelte';
import type {
  Action, Build, Diagnostic, OutFile, Options, Progress, Severity, WorkerMessage, WorkerReply,
} from './types';
import { argsFor, commandLine, defaults } from './flags';
import { firstPreset, presetById } from './presets';

// What the status bar shows about the generated code.
//   builds     every package type-checks, and every import was checked
//   partial    the checked packages type-check, but some imports have no export data
//   fails      type errors
//   unchecked  no check ran: validate, markdown, a failed generation, or no export data in this build
export type BuildState = 'builds' | 'partial' | 'fails' | 'unchecked';

// The playground's state: one instance per mounted app, handed down through context.
export class Playground {
  preset = $state<string>(firstPreset);
  spec = $state<string>(presetById(firstPreset).spec);
  action = $state<Action>(presetById(firstPreset).action);
  options = $state<Options>(defaults());
  /** Free-form flags appended to the command line. */
  extra = $state('');

  /** The generated files of the last run. */
  files = $state<OutFile[]>([]);
  /** The output file on show. */
  selected = $state('');

  diagnostics = $state<Diagnostic[]>([]);
  build = $state<Build>({ checked: false, ok: false, packages: 0 });
  log = $state<string[]>([]);
  /** The generate arguments of the last run, as swaggerplay received them. */
  ranArgs = $state<string[]>([]);
  /** Whether the last run succeeded: the spec is valid, and generation went through. */
  ok = $state(false);
  /** A failure of the run itself, not of the spec: the module did not load, or crashed. */
  error = $state('');
  notice = $state('');

  running = $state(false);
  progress = $state<Progress | null>(null);
  /** False until a run has finished: "nothing yet" and "nothing generated" look the same otherwise. */
  scanned = $state(false);

  runMs = $state(0);
  typecheckMs = $state(0);
  compileMs = $state(0);
  wallMs = $state(0);
  memoryBytes = $state(0);

  /** Where the module is served from. Set by whoever mounts the app; see src/main.ts. */
  wasmUrl = $state(new URL(`${import.meta.env.BASE_URL}swaggerplay.wasm`, location.href).href);

  shown = $state<Record<Severity, boolean>>({ error: true, warning: true, hint: true });

  /** Following a diagnostic opens its file. Always on here; the drawer reads it. */
  tracking = true;

  /** A request to scroll the output editor to a line. The nonce makes the same line scroll twice. */
  outReveal = $state<{ line: number; nonce: number } | null>(null);
  #nonce = 0;

  #worker: Worker | null = null;
  #timer: ReturnType<typeof setTimeout> | null = null;
  #stale = false;

  get current(): OutFile | undefined {
    return this.files.find((f) => f.path === this.selected);
  }

  get args(): string[] {
    return argsFor(this.action, this.options, this.extra);
  }

  get command(): string {
    return commandLine(this.action, this.args);
  }

  get visibleDiagnostics(): Diagnostic[] {
    return this.diagnostics.filter((d) => this.shown[d.severity]);
  }

  get counts(): { errors: number; warnings: number; hints: number } {
    const by = (s: Severity) => this.diagnostics.filter((d) => d.severity === s).length;

    return { errors: by('error'), warnings: by('warning'), hints: by('hint') };
  }

  get buildState(): BuildState {
    if (!this.build.checked) {
      return 'unchecked';
    }
    if (!this.build.ok) {
      return 'fails';
    }

    return this.build.notChecked?.length ? 'partial' : 'builds';
  }

  // editSpec reruns after a pause in typing: 700 ms, as in the go-yaml playground.
  editSpec(text: string) {
    if (text === this.spec) {
      return;
    }
    this.spec = text;
    this.preset = '';
    if (this.#timer !== null) {
      clearTimeout(this.#timer);
    }
    this.#timer = setTimeout(() => {
      this.#timer = null;
      this.run();
    }, 700);
  }

  setAction(action: Action) {
    this.action = action;
    this.run();
  }

  setOption(flag: string, value: boolean | string) {
    this.options = { ...this.options, [flag]: value };
    this.run();
  }

  resetOptions() {
    this.options = defaults();
    this.extra = '';
    this.run();
  }

  openPreset(id: string) {
    const p = presetById(id);
    this.preset = p.id;
    this.spec = p.spec;
    this.action = p.action;
    this.options = { ...defaults(), ...(p.options ?? {}) };
    this.extra = '';
    this.selected = p.open ?? '';
    this.run();
  }

  // reveal opens a generated file at a line, for a diagnostic.
  reveal(file: string, line: number) {
    if (!this.files.some((f) => f.path === file)) {
      this.notice = `${file} is not among the generated files.`;

      return;
    }
    this.selected = file;
    this.outReveal = { line, nonce: ++this.#nonce };
  }

  run() {
    if (this.#timer !== null) {
      clearTimeout(this.#timer);
      this.#timer = null;
    }
    if (this.running) {
      this.#stale = true;

      return;
    }
    this.running = true;
    this.error = '';
    this.notice = '';
    this.progress = { phase: 'running' };

    this.#worker ??= new Worker(new URL('../worker/play-worker.ts', import.meta.url), { type: 'module' });
    this.#worker.onmessage = (event: MessageEvent<WorkerMessage>) => {
      const message = event.data;
      if (message.kind === 'progress') {
        this.progress = message;

        return;
      }
      this.progress = null;
      this.#accept(message);
    };

    this.#worker.postMessage({
      wasmUrl: this.wasmUrl,
      spec: this.spec,
      action: this.action,
      args: $state.snapshot(this.args),
    });
  }

  #accept(reply: WorkerReply) {
    this.running = false;
    this.scanned = true;

    // The spec or an option changed during the run: this result is already out of date.
    if (this.#stale) {
      this.#stale = false;
      queueMicrotask(() => this.run());
    }

    if (!reply.ok) {
      this.error = reply.error;
      this.ok = false;

      return;
    }

    this.ok = reply.ok;
    this.files = reply.files;
    this.diagnostics = reply.diagnostics;
    this.build = reply.build;
    this.log = reply.log;
    this.ranArgs = reply.args;
    this.runMs = reply.runMs;
    this.typecheckMs = reply.typecheckMs;
    this.compileMs = reply.compileMs;
    this.wallMs = reply.wallMs;
    this.memoryBytes = reply.memoryBytes;
    this.selected = pick(reply.files, this.selected);
  }
}

// pick keeps the file on show when it still exists, so a rerun after an edit stays on the same file.
// Otherwise it shows the first Go file outside cmd/, which is where the reader's types are.
export function pick(files: OutFile[], wanted: string): string {
  if (files.some((f) => f.path === wanted)) {
    return wanted;
  }
  const go = files.filter((f) => f.path.endsWith('.go'));

  return (go.find((f) => !f.path.startsWith('cmd/')) ?? go[0] ?? files[0])?.path ?? '';
}

const key = Symbol('codegen-playground');

export function providePlayground(): Playground {
  const instance = new Playground();
  setContext(key, instance);

  return instance;
}

export function usePlayground(): Playground {
  const instance = getContext<Playground | undefined>(key);
  if (!instance) {
    throw new Error('usePlayground() outside a playground: call providePlayground() in the root component');
  }

  return instance;
}
