import { describe, expect, it } from 'vitest';
import { readFiles, type Node } from './outfiles';

const file = (text: string): Node => ({ data: new TextEncoder().encode(text) });
const dir = (entries: [string, Node][]): Node => ({ contents: new Map(entries) });

describe('readFiles', () => {
  it('reads nested files and skips missing ones', () => {
    const root = dir([['models', dir([['pet.go', file('package models')]])], ['API.md', file('# API')]]);
    expect(readFiles(root, ['models/pet.go', 'API.md', 'nope/x.go'])).toEqual([
      { path: 'models/pet.go', text: 'package models' },
      { path: 'API.md', text: '# API' },
    ]);
  });
});
