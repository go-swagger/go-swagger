// Share links: the playground state in the URL fragment, which the browser never sends to a server.
//
// The fragment is #s=<payload>, where payload is base64url(gzip(JSON of a Shared)). A preset spec
// travels as its id; an edited spec travels in full.

import type { Action, Options } from './types';

export type SharedRun = {
  /** Preset id, when the spec is that preset's, unedited. */
  p?: string;
  /** The spec, when it is not an unedited preset. */
  s?: string;
  a: Action;
  /** Options that differ from their default. */
  o?: Options;
  /** The free-form flags. */
  x?: string;
};

export type Shared = SharedRun & {
  v: 1;
  /** The file to open. */
  f?: string;
  /** The pinned run A, in A/B mode. With neither p nor s, A uses B's spec. */
  b?: SharedRun;
};

/** Longest fragment we hand out: chat apps and some servers cut longer URLs. */
export const maxFragment = 16 * 1024;

const prefix = '#s=';

export async function encode(shared: Shared): Promise<string> {
  const json = new TextEncoder().encode(JSON.stringify(shared));
  const gz = await new Response(new Blob([json]).stream().pipeThrough(new CompressionStream('gzip'))).arrayBuffer();

  return prefix + toBase64url(new Uint8Array(gz));
}

// decode returns the state in a fragment, null when the fragment holds none, and throws when it holds
// one that cannot be read.
export async function decode(hash: string): Promise<Shared | null> {
  if (!hash.startsWith(prefix)) {
    return null;
  }

  const bytes = fromBase64url(hash.slice(prefix.length));
  const json = await new Response(new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))).text();
  const value = JSON.parse(json) as Shared;
  if (value?.v !== 1 || !isRun(value) || (value.b !== undefined && typeof value.b.a !== 'string')) {
    throw new Error('not a playground link');
  }

  return value;
}

// fromLink reads the hand-written link format of the doc site:
//
//   #preset=model-options&action=model&args=--keep-spec-order&flip=--generate-getters&open=models/triangle.go
//
// preset names a preset or a doc spec; action defaults to model; args are the flags of the run. With
// flip, the link compares two runs: A runs args, B runs args and flip. With from, A runs the spec
// named by from. open names the file to show.
export function fromLink(hash: string): Shared | null {
  const q = new URLSearchParams(hash.replace(/^#/, ''));
  const preset = q.get('preset');
  if (!preset) {
    return null;
  }
  const a = (q.get('action') ?? 'model') as Action;
  const args = q.get('args') ?? '';
  const flip = q.get('flip') ?? '';
  const from = q.get('from');

  const shared: Shared = { v: 1, p: preset, a, x: [args, flip].filter(Boolean).join(' ') };
  if (flip || from) {
    shared.b = { p: from ?? preset, a, x: args };
  }
  const open = q.get('open');
  if (open) {
    shared.f = open;
  }

  return shared;
}

function isRun(r: SharedRun): boolean {
  return typeof r?.a === 'string' && (typeof r.p === 'string' || typeof r.s === 'string');
}

function toBase64url(bytes: Uint8Array): string {
  let bin = '';
  for (const b of bytes) {
    bin += String.fromCharCode(b);
  }

  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function fromBase64url(text: string): Uint8Array<ArrayBuffer> {
  const bin = atob(text.replace(/-/g, '+').replace(/_/g, '/'));

  return Uint8Array.from(bin, (c) => c.charCodeAt(0));
}
