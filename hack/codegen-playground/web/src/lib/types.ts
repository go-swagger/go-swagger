// The actions swaggerplay accepts. validate checks the spec; the others run `swagger generate <action>`.
export type Action = 'validate' | 'model' | 'server' | 'client' | 'cli' | 'markdown';

export const actions: { id: Action; label: string }[] = [
  { id: 'validate', label: 'Validate' },
  { id: 'model', label: 'Models' },
  { id: 'server', label: 'Server' },
  { id: 'client', label: 'Client' },
  { id: 'cli', label: 'CLI' },
  { id: 'markdown', label: 'Markdown' },
];

// A generated file. Paths are relative to the output directory, with forward slashes.
export type OutFile = {
  path: string;
  text: string;
};

// The option values, keyed by flag name (without the leading dashes). See flags.json.
export type Options = Record<string, boolean | string>;

// hint is never sent by swaggerplay; it stays so the drawer and the gutter keep one severity scale.
export type Severity = 'error' | 'warning' | 'hint';

// One diagnostic. code holds where it came from: args, validate, generate or typecheck. file and line
// are set on type errors, and point into the generated files.
export type Diagnostic = {
  severity: Severity;
  code: string;
  message: string;
  file?: string;
  line?: number;
  col?: number;
};

// The type check of the generated code.
export type Build = {
  /** False when no check ran: validate, markdown, a failed generation, or no export data. */
  checked: boolean;
  /** True when every checked package type-checks. */
  ok: boolean;
  packages: number;
  /** Imports the embedded export data does not cover, such as an x-go-type package. */
  notChecked?: string[];
  /** Why checked is false. */
  reason?: string;
};

// What swaggerplay writes on stdout. See internal/play/play.go.
export type Envelope = {
  action: Action;
  args: string[];
  ok: boolean;
  files: string[];
  diagnostics: { severity: Severity; source: string; message: string; file?: string; line?: number; col?: number }[];
  build: Build;
  log: string[];
  timings: { runMs: number; typecheckMs?: number };
};

export type RunResult = {
  ok: boolean;
  args: string[];
  files: OutFile[];
  diagnostics: Diagnostic[];
  build: Build;
  log: string[];
  /** Generation and type check, measured inside the guest. */
  runMs: number;
  typecheckMs: number;
  /** Compiling the module: zero after the first run of a session. */
  compileMs: number;
  /** The whole run, seen from the worker. */
  wallMs: number;
  /** The guest's linear memory after the run: a peak, since wasm memory never shrinks. */
  memoryBytes: number;
};

export type RunRequest = {
  wasmUrl: string;
  spec: string;
  action: Action;
  args: string[];
};

export type Progress = {
  phase: 'fetching' | 'compiling' | 'running';
  received?: number;
  total?: number;
};

export type WorkerReply = ({ ok: true } & RunResult) | { ok: false; error: string };

export type WorkerMessage = ({ kind: 'done' } & WorkerReply) | ({ kind: 'progress' } & Progress);
