import { describe, expect, it } from 'vitest';
import { decode, encode, type Shared } from './share';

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
});
