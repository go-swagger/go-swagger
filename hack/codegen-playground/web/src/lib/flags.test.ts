import { describe, expect, it } from 'vitest';
import { allFlags, argsFor, commandLine, defaults, groups, optionsFromArgs, splitExtra } from './flags';

describe('flags', () => {
  it('starts from defaults that add no flag', () => {
    for (const action of ['validate', 'markdown', 'model', 'server', 'client', 'cli'] as const) {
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

  it('passes the YAML flags to every action, and the free-form flags to generate only', () => {
    const options = { ...defaults(), 'allow-duplicate-keys': true, yaml11: true };
    const yaml = ['--allow-duplicate-keys', '--yaml11'];
    for (const action of ['model', 'server', 'client', 'cli', 'markdown'] as const) {
      expect(argsFor(action, options, '--tags=a')).toEqual([...yaml, '--tags=a']);
    }
    expect(argsFor('validate', options, '--tags=a')).toEqual(yaml);
    expect(commandLine('validate', yaml)).toBe('swagger validate --allow-duplicate-keys --yaml11 spec.yaml');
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
      "swagger generate server --spec=spec.yaml --module-path=example.com/play --keep-spec-order '--principal=a b'",
    );
    expect(commandLine('validate', [])).toBe('swagger validate spec.yaml');
    expect(commandLine('markdown', [])).toBe('swagger generate markdown --spec=spec.yaml');
  });

  it('names the module of the go.mod the playground writes', () => {
    const options = { ...defaults(), 'module-path': 'example.com/todo' };
    expect(argsFor('model', options)).toEqual(['--module-path=example.com/todo']);
    expect(commandLine('model', argsFor('model', options))).toBe(
      'swagger generate model --spec=spec.yaml --module-path=example.com/todo',
    );
    expect(commandLine('model', ['--module-path', 'x'])).toBe('swagger generate model --spec=spec.yaml --module-path x');
  });

  it('sorts command-line flags into options and extra', () => {
    const { options, extra } = optionsFromArgs(
      splitExtra('--generate-getters --struct-tags=db --struct-tags yaml --with-flatten full --rooted-error-path --principal "a b"'),
    );
    expect(options['generate-getters']).toBe(true);
    expect(options['struct-tags']).toBe('db,yaml');
    expect(options['with-flatten']).toBe('full');
    expect(options['principal']).toBe('a b');
    expect(extra).toBe('--rooted-error-path');
    expect(argsFor('model', options, extra)).toContain('--struct-tags=yaml');
  });
});
