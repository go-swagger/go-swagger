import { describe, expect, it } from 'vitest';
import { pick, pickChanged } from './store.svelte';
import { compare } from './compare';

const f = (path: string, text = '') => ({ path, text });

describe('pick', () => {
  it('keeps the file on show, else the first Go file outside cmd/', () => {
    const files = [f('cmd/x/main.go'), f('models/a.go'), f('API.md')];
    expect(pick(files, 'API.md')).toBe('API.md');
    expect(pick(files, 'gone.go')).toBe('models/a.go');
    expect(pick([], 'x')).toBe('');
  });
});

describe('pickChanged', () => {
  const changes = compare([f('a.go', '1'), f('b.go', '1')], [f('a.go', '1'), f('b.go', '2')]);

  it('moves off an unchanged file to the first changed one', () => {
    expect(pickChanged(changes, 'a.go')).toBe('b.go');
  });

  it('keeps a changed file', () => {
    expect(pickChanged(changes, 'b.go')).toBe('b.go');
  });

  it('keeps the file when nothing changed', () => {
    expect(pickChanged(compare([f('a.go')], [f('a.go')]), 'a.go')).toBe('a.go');
  });
});
