import { describe, expect, it } from 'vitest';
import { presetById, presets } from './presets';
import { allFlags } from './flags';

describe('presets', () => {
  it('carry a swagger 2.0 spec each', () => {
    for (const p of presets) {
      expect(p.spec, p.id).toMatch(/^swagger: ["']2\.0["']/m);
    }
  });

  it('have unique ids, and fall back to the first', () => {
    expect(new Set(presets.map((p) => p.id)).size).toBe(presets.length);
    expect(presetById('nope').id).toBe(presets[0].id);
  });

  it('only set known flags', () => {
    const known = new Set(allFlags.map((f) => f.flag));
    for (const p of presets) {
      for (const flag of Object.keys(p.options ?? {})) {
        expect(known.has(flag), `${p.id}: ${flag}`).toBe(true);
      }
    }
  });
});
