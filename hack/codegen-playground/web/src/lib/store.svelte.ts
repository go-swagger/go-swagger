import { getContext, setContext } from 'svelte';
import type {
  Action, Build, Diagnostic, OutFile, Options, Progress, Severity, WorkerMessage, WorkerReply,
} from './types';
import { allFlags, argsFor, commandLine, defaults, optionsFromArgs, splitExtra } from './flags';
import { findSpec, firstPreset, presetById } from './presets';
import { decode, encode, fromLink, maxFragment, type Shared, type SharedRun } from './share';
import { compare, countChanges, type ChangeCounts, type FileChange } from './compare';

// What the status bar shows about the generated code.
//   builds     every package type-checks, and every import was checked
//   partial    the checked packages type-check, but some imports have no export data
//   fails      type errors
//   unchecked  no check ran: validate, markdown, a failed generation, or no export data in this build
export type BuildState = 'builds' | 'partial' | 'fails' | 'unchecked';

// A pinned run, kept as A while later runs (B) are compared with it.
export type Baseline = {
  files: OutFile[];
  /** The command line of the pinned run. */
  command: string;
  spec: string;
  buildState: BuildState;
  /** How to run A again, for a share link. */
  run: SharedRun;
};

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
  /** Counts the finished runs, for components that react to a new result. */
  runs = $state(0);
  /** The command line of the last run, as the reader would type it. */
  lastCommand = $state('');
  /** The run being compared with, or null outside A/B mode. */
  baseline = $state<Baseline | null>(null);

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
  #waiters: Array<() => void> = [];
  #pendingCommand = '';

  /** Every file of A and B with its status, changed files first. Empty outside A/B mode. */
  get changes(): FileChange[] {
    return this.baseline ? compare(this.baseline.files, this.files) : [];
  }

  get changeCounts(): ChangeCounts {
    return countChanges(this.changes);
  }

  /** The selected file in A/B mode. */
  get currentChange(): FileChange | undefined {
    return this.changes.find((c) => c.path === this.selected);
  }

  get canPin(): boolean {
    return this.scanned && !this.running && this.ok && this.files.length > 0;
  }

  // pin keeps the current output as A. Every later run is compared with it until unpin.
  pin() {
    if (!this.canPin) {
      return;
    }
    this.baseline = {
      files: $state.snapshot(this.files) as OutFile[],
      command: this.lastCommand,
      spec: this.spec,
      buildState: this.buildState,
      run: this.#sharedRun(),
    };
  }

  unpin() {
    this.baseline = null;
    this.selected = pick(this.files, this.selected);
  }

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

  // ---- share links ------------------------------------------------------

  #sharedRun(): SharedRun {
    const base = defaults();
    const o: Options = {};
    for (const [flag, value] of Object.entries(this.options)) {
      if (value !== base[flag]) {
        o[flag] = value;
      }
    }
    const run: SharedRun = this.preset ? { p: this.preset, a: this.action } : { s: this.spec, a: this.action };
    if (Object.keys(o).length) {
      run.o = o;
    }
    if (this.extra.trim()) {
      run.x = this.extra.trim();
    }

    return run;
  }

  // share writes the state into the address bar and copies the link. A link past maxFragment is not
  // handed out: chat apps and some servers cut it.
  async share(): Promise<void> {
    const shared: Shared = { v: 1, ...this.#sharedRun() };
    if (this.baseline) {
      // A flag flip keeps the spec: send it once.
      const { p, s, ...rest } = this.baseline.run;
      shared.b = (p ?? s) === (shared.p ?? shared.s) ? rest : this.baseline.run;
    }
    const hash = await encode(shared);
    if (hash.length > maxFragment) {
      this.notice = `This spec is too big for a link: ${Math.ceil(hash.length / 1024)} KB compressed, `
        + `the limit is ${maxFragment / 1024} KB.`;

      return;
    }

    history.replaceState(null, '', hash);
    try {
      await navigator.clipboard.writeText(location.href);
      this.notice = `Link copied (${location.href.length} characters). It holds ${this.baseline ? 'A, B' : 'the spec'} and the options.`;
    } catch {
      this.notice = 'The link is in the address bar: copy it from there.';
    }
  }

  // applyRun sets the spec, action and options of a shared run, without running it.
  // A catalog flag in x sets its option, so the panel shows it ticked.
  #applyRun(r: SharedRun) {
    const known = new Set(allFlags.map((f) => f.flag));
    const { options, extra } = optionsFromArgs(splitExtra(r.x ?? ''));
    for (const [flag, value] of Object.entries(r.o ?? {})) {
      if (known.has(flag)) {
        options[flag] = value;
      }
    }

    const found = r.p !== undefined ? findSpec(r.p) : undefined;
    if (found) {
      this.preset = found.id;
      this.spec = found.spec;
    } else {
      if (r.p !== undefined && r.s === undefined) {
        throw new Error(`no spec named ${r.p}`);
      }
      this.preset = '';
      this.spec = r.s ?? '';
    }
    this.action = r.a;
    this.options = options;
    this.extra = extra;
  }

  // loadShared replays a link: A first when there is one, pinned, then B.
  async loadShared(shared: Shared) {
    this.baseline = null;
    if (shared.b) {
      this.#applyRun(shared.b.p === undefined && shared.b.s === undefined ? { ...shared.b, p: shared.p, s: shared.s } : shared.b);
      await this.runAndWait();
      this.pin();
    }
    this.#applyRun(shared);
    this.selected = shared.f ?? '';
    this.run();
  }

  // loadFromHash opens the state in the address bar, or the first preset when there is none.
  async loadFromHash(hash: string) {
    try {
      const shared = fromLink(hash) ?? (await decode(hash));
      if (shared) {
        await this.loadShared(shared);

        return;
      }
    } catch (err) {
      console.warn('playground link:', err);
      // After openPreset: run() clears the notice when it starts.
      this.openPreset(this.preset || firstPreset);
      this.notice = 'This link could not be read: it may have been cut. Showing a preset instead.';

      return;
    }
    this.openPreset(this.preset || firstPreset);
  }

  runAndWait(): Promise<void> {
    return new Promise((resolve) => {
      this.#waiters.push(resolve);
      this.run();
    });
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

    const command = this.command;
    this.#pendingCommand = command;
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
    queueMicrotask(() => {
      const waiters = this.#waiters;
      this.#waiters = [];
      for (const resolve of waiters) {
        resolve();
      }
    });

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
    this.lastCommand = this.#pendingCommand;
    this.runs++;
    this.selected = this.baseline
      ? pickChanged(compare(this.baseline.files, reply.files), this.selected)
      : pick(reply.files, this.selected);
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

// pickChanged keeps the file on show when it differs from A. Otherwise it shows the first changed
// file, so flipping a flag lands on its effect.
export function pickChanged(changes: FileChange[], wanted: string): string {
  const keep = changes.find((c) => c.path === wanted);
  if (keep && keep.status !== 'same') {
    return wanted;
  }

  return changes.find((c) => c.status !== 'same')?.path ?? keep?.path ?? changes[0]?.path ?? '';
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
