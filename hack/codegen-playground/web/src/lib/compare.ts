import type { OutFile } from './types';

export type ChangeStatus = 'changed' | 'moved' | 'added' | 'removed' | 'same';

export type FileChange = {
  path: string;
  status: ChangeStatus;
  /** The text in the baseline (A). Absent when the file was added. */
  before?: string;
  /** The text in the current run (B). Absent when the file was removed. */
  after?: string;
  /** The path in A of a moved file. */
  from?: string;
};

const order: Record<ChangeStatus, number> = { changed: 0, moved: 1, added: 2, removed: 3, same: 4 };

// compare classifies every path of the baseline a and the current run b: changed, moved, added,
// removed and unchanged, in that order, each group sorted by path.
//
// A file removed from one directory and added to another with the same base name is moved, such as
// restapi/operations/tasks/get_tasks.go becoming restapi/operations/get_tasks.go under
// --skip-tag-packages. The pair is made only when that base name is unique among the removed files
// and among the added ones: no pairing is guessed.
export function compare(a: OutFile[], b: OutFile[]): FileChange[] {
  const before = new Map(a.map((f) => [f.path, f.text]));
  const after = new Map(b.map((f) => [f.path, f.text]));
  const changes: FileChange[] = [];

  for (const [path, text] of after) {
    const old = before.get(path);
    if (old === undefined) {
      changes.push({ path, status: 'added', after: text });
    } else {
      changes.push({ path, status: old === text ? 'same' : 'changed', before: old, after: text });
    }
  }
  for (const [path, text] of before) {
    if (!after.has(path)) {
      changes.push({ path, status: 'removed', before: text });
    }
  }

  return pairMoves(changes).sort((x, y) => order[x.status] - order[y.status] || x.path.localeCompare(y.path));
}

function base(path: string): string {
  return path.slice(path.lastIndexOf('/') + 1);
}

function pairMoves(changes: FileChange[]): FileChange[] {
  const unique = (status: ChangeStatus) => {
    const byName = new Map<string, FileChange | null>();
    for (const c of changes.filter((c) => c.status === status)) {
      const name = base(c.path);
      byName.set(name, byName.has(name) ? null : c);
    }

    return byName;
  };
  const removed = unique('removed');
  const added = unique('added');

  const paired = new Set<FileChange>();
  const moves: FileChange[] = [];
  for (const [name, b] of added) {
    const a = removed.get(name);
    if (!a || !b) {
      continue;
    }
    paired.add(a);
    paired.add(b);
    moves.push({ path: b.path, status: 'moved', from: a.path, before: a.before, after: b.after });
  }

  return [...changes.filter((c) => !paired.has(c)), ...moves];
}

export type ChangeCounts = Record<ChangeStatus, number>;

export function countChanges(changes: FileChange[]): ChangeCounts {
  const counts: ChangeCounts = { changed: 0, moved: 0, added: 0, removed: 0, same: 0 };
  for (const c of changes) {
    counts[c.status]++;
  }

  return counts;
}

// summary renders the counts as "3 changed, 1 added", or "no change".
export function summary(counts: ChangeCounts): string {
  const parts = (['changed', 'moved', 'added', 'removed'] as const).filter((s) => counts[s] > 0).map((s) => `${counts[s]} ${s}`);

  return parts.length ? parts.join(', ') : 'no change';
}
