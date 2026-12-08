import { describe, expect, it } from 'vitest';
import { compare, countChanges, summary } from './compare';

const f = (path: string, text: string) => ({ path, text });

describe('compare', () => {
  const a = [f('models/pet.go', 'v1'), f('models/old.go', 'x'), f('models/same.go', 's')];
  const b = [f('models/pet.go', 'v2'), f('models/new.go', 'y'), f('models/same.go', 's'), f('models/aaa.go', 'z')];

  it('classifies and orders the files', () => {
    expect(compare(a, b).map((c) => `${c.status} ${c.path}`)).toEqual([
      'changed models/pet.go',
      'added models/aaa.go',
      'added models/new.go',
      'removed models/old.go',
      'same models/same.go',
    ]);
  });

  it('keeps both texts of a changed file', () => {
    const pet = compare(a, b).find((c) => c.path === 'models/pet.go');
    expect(pet).toMatchObject({ before: 'v1', after: 'v2' });
  });

  it('summarizes the counts', () => {
    expect(summary(countChanges(compare(a, b)))).toBe('1 changed, 2 added, 1 removed');
    expect(summary(countChanges(compare(a, a)))).toBe('no change');
  });

  it('pairs a file moved to another directory', () => {
    const a = [f('restapi/operations/tasks/get_tasks.go', 'package tasks'), f('restapi/operations/tasks/doc.go', 'x')];
    const b = [f('restapi/operations/get_tasks.go', 'package operations'), f('restapi/doc.go', 'x'), f('restapi/other/doc.go', 'y')];
    expect(compare(a, b).map((c) => `${c.status} ${c.path}${c.from ? ' <- ' + c.from : ''}`)).toEqual([
      'moved restapi/operations/get_tasks.go <- restapi/operations/tasks/get_tasks.go',
      'added restapi/doc.go',
      'added restapi/other/doc.go',
      'removed restapi/operations/tasks/doc.go',
    ]);
    expect(summary(countChanges(compare(a, b)))).toBe('1 moved, 2 added, 1 removed');
  });
});
