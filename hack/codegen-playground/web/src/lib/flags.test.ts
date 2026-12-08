import { describe, expect, it } from 'vitest';
import { allFlags, argsFor, commandLine, defaults, groups, splitExtra } from './flags';

describe('flags', () => {
  it('starts from defaults that add no flag', () => {
    for (const action of ['model', 'server', 'client', 'cli'] as const) {
      expect(argsFor(action, defaults())).toEqual([]);
    }
  });

  it('lists each flag once', () => {
    const names = allFlags.map((f) => f.flag);
    expect(new Set(names).size).toBe(names.length);
    expect(groups.length).toBeGreaterThan(0);
  });

  it('passes only the flags an action accepts', () => {
    const options = { ...defaults(), 'keep-spec-order': true, 'strict-responders': true, 'cli-app-name': 'pets' };
    expect(argsFor('model', options)).toEqual(['--keep-spec-order']);
    expect(argsFor('server', options)).toEqual(['--keep-spec-order', '--strict-responders']);
    expect(argsFor('cli', options)).toEqual(['--keep-spec-order', '--cli-app-name=pets']);
    expect(argsFor('validate', options)).toEqual([]);
  });

  it('repeats a list flag and drops a value equal to its default', () => {
    const options = { ...defaults(), 'struct-tags': 'json, yaml', 'model-package': 'models', 'with-flatten': 'full' };
    expect(argsFor('model', options)).toEqual(['--struct-tags=json', '--struct-tags=yaml', '--with-flatten=full']);
  });

  it('appends the extra flags, honouring quotes', () => {
    expect(splitExtra(`--a "b c" 'd' e`)).toEqual(['--a', 'b c', 'd', 'e']);
    expect(argsFor('model', defaults(), '--model=Item')).toEqual(['--model=Item']);
  });

  it('renders the equivalent command line', () => {
    expect(commandLine('server', ['--keep-spec-order', '--principal=a b'])).toBe(
      "swagger generate server --spec=spec.yaml --keep-spec-order '--principal=a b'",
    );
    expect(commandLine('validate', [])).toBe('swagger validate spec.yaml');
  });
});
