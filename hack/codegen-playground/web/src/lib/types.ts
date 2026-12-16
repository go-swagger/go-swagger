import type { BaseEnvelope, Severity } from '@go-openapi/playground/core';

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

// The generator sends info (the summary of a run) and hints (choices it made).
export type { Severity };

// One diagnostic. code is the code of a generator diagnostic, such as codegen.undecodable-media, or else
// where it came from: args, validate, generate or typecheck. location is the JSON pointer of a generator
// diagnostic into the spec. file and line are set on type errors, and point into the generated files.
export type Diagnostic = {
  severity: Severity;
  code: string;
  message: string;
  location?: string;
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

// What swaggerplay writes on stdout. See internal/play/play.go. BaseEnvelope carries the steps it
// timed (validate, or generate then typecheck) and its memory figures.
export type Envelope = BaseEnvelope & {
  action: Action;
  args: string[];
  ok: boolean;
  files: string[];
  diagnostics: {
    severity: Severity;
    source: string;
    message: string;
    code?: string;
    location?: string;
    file?: string;
    line?: number;
    col?: number;
  }[];
  build: Build;
};

export function isEnvelope(v: unknown): v is Envelope {
  const e = v as Envelope | null;

  return typeof e === 'object' && e !== null && Array.isArray(e.files) && Array.isArray(e.diagnostics);
}

// The worker's answer: the envelope, with the generated files read back and each diagnostic's code
// set to its source when the generator gave none.
export type RunResult = Omit<Envelope, 'files' | 'diagnostics'> & {
  files: OutFile[];
  diagnostics: Diagnostic[];
};

export type RunRequest = {
  wasm: string;
  spec: string;
  action: Action;
  args: string[];
};
