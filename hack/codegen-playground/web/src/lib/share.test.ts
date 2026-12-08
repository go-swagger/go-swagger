import { describe, expect, it } from 'vitest';
import { decode, encode, fromLink, type Shared } from './share';

describe('share', () => {
  it('round-trips a run with an A/B baseline', async () => {
    const shared: Shared = {
      v: 1,
      s: 'swagger: "2.0"\ninfo: {title: é, version: "1"}\n',
      a: 'server',
      o: { 'skip-tag-packages': true, 'model-package': 'entities' },
      x: '--principal "a b"',
      b: { p: 'todo-list', a: 'server' },
    };
    const hash = await encode(shared);
    expect(hash).toMatch(/^#s=[A-Za-z0-9_-]+$/);
    expect(await decode(hash)).toEqual(shared);
  });

  it('accepts an A that shares the spec of B', async () => {
    const shared: Shared = { v: 1, s: 'swagger: "2.0"', a: 'model', o: { 'generate-getters': true }, b: { a: 'model' } };
    expect(await decode(await encode(shared))).toEqual(shared);
  });

  it('keeps a preset link short', async () => {
    expect((await encode({ v: 1, p: 'extensions', a: 'model' })).length).toBeLessThan(80);
  });

  it('ignores another fragment, and rejects a damaged one', async () => {
    expect(await decode('')).toBeNull();
    expect(await decode('#section')).toBeNull();
    await expect(decode('#s=AAAA')).rejects.toThrow();
  });

  it('rejects a payload that is not a playground state', async () => {
    const hash = await encode({ v: 1, a: 'model' } as Shared);
    await expect(decode(hash)).rejects.toThrow('not a playground link');
  });

  it('reads a doc link with a flipped flag', () => {
    expect(fromLink('#preset=model-options&args=--keep-spec-order&flip=--generate-getters&open=models/triangle.go')).toEqual({
      v: 1,
      p: 'model-options',
      a: 'model',
      x: '--keep-spec-order --generate-getters',
      b: { p: 'model-options', a: 'model', x: '--keep-spec-order' },
      f: 'models/triangle.go',
    });
  });

  it('reads a doc link comparing two specs, and a plain one', () => {
    expect(fromLink('#preset=b&from=a&action=server')?.b).toEqual({ p: 'a', a: 'server', x: '' });
    expect(fromLink('#preset=todo-list&action=server')).toEqual({ v: 1, p: 'todo-list', a: 'server', x: '' });
    expect(fromLink('#s=abc')).toBeNull();
  });
});
