import { getContext, setContext } from 'svelte';
import { WasiSession } from '@go-openapi/playground/svelte';
import type { Shown } from '@go-openapi/playground/components';
import type { Action, Build, Diagnostic, OutFile, Options, RunRequest, RunResult } from './types';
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

  /** The output file on show. */
  selected = $state('');
  /** Counts the finished runs, for components that react to a new result. */
  runs = $state(0);
  /** The run being compared with, or null outside A/B mode. */
  baseline = $state<Baseline | null>(null);

  notice = $state('');

  /** Where the module is served from. Set by whoever mounts the app; see src/main.ts. */
  wasmUrl = $state(new URL(`${import.meta.env.BASE_URL}swaggerplay.wasm`, location.href).href);

  shown = $state<Shown>({});

  /** A request to scroll the output editor to a line. The nonce makes the same line scroll twice. */
  outReveal = $state<{ line: number; nonce: number } | null>(null);
  #nonce = 0;

  /**
   * The runs: one at a time, 700 ms after the last edit, and once more when the input changed during
   * a run. A run that fails (the module did not load, or crashed) keeps the last output on screen.
   */
  readonly session = new WasiSession<RunRequest, RunResult>({
    spawn: () => new Worker(new URL('../worker/play-worker.ts', import.meta.url), { type: 'module' }),
    request: () => ({ wasm: this.wasmUrl, spec: this.spec, action: this.action, args: this.args }),
    keepResultOnError: true,
    onReply: (reply) => {
      if (!reply.ok) {
        return;
      }
      const files = reply.value.files;
      this.runs++;
      this.selected = this.baseline
        ? pickChanged(compare(this.baseline.files, files), this.selected)
        : pick(files, this.selected);
    },
  });

  /** The generated files of the last run. */
  get files(): OutFile[] {
    return this.session.result?.files ?? [];
  }

  get diagnostics(): Diagnostic[] {
    return this.session.result?.diagnostics ?? [];
  }

  get build(): Build {
    return this.session.result?.build ?? { checked: false, ok: false, packages: 0 };
  }

  /** Whether the last run succeeded: the spec is valid, and generation went through. */
  get ok(): boolean {
    return !this.session.error && (this.session.result?.ok ?? false);
  }

  /** A failure of the run itself, not of the spec: the module did not load, or crashed. */
  get error(): string {
    return this.session.error;
  }

  get running(): boolean {
    return this.session.running;
  }

  /** False until a run has finished: "nothing yet" and "nothing generated" look the same otherwise. */
  get scanned(): boolean {
    return this.session.settled;
  }

  /** The type check's share of the last run, in milliseconds. */
  get typecheckMs(): number {
    return this.session.result?.timings?.find((t) => t.name === 'typecheck')?.ms ?? 0;
  }

  /** The command line of the last run, as the reader would type it. */
  get lastCommand(): string {
    const sent = this.session.sent;

    return sent ? commandLine(sent.action, sent.args) : '';
  }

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
    return this.diagnostics.filter((d) => this.shown[d.severity] !== false);
  }

  get warnings(): number {
    return this.diagnostics.filter((d) => d.severity === 'warning').length;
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
    this.notice = '';
    this.session.schedule();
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

  async runAndWait(): Promise<void> {
    this.run();
    await this.session.whenIdle();
  }

  run() {
    this.notice = '';
    this.session.run();
  }

  /** Stops the worker. App.svelte calls it when the playground is unmounted. */
  dispose() {
    this.session.dispose();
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
