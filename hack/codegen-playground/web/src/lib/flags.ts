import catalog from './flags.json';
import type { Action, Options } from './types';

export type FlagKind = 'bool' | 'string' | 'list' | 'choice';

export type Flag = {
  flag: string;
  kind: FlagKind;
  label: string;
  help: string;
  actions: Action[];
  choices?: string[];
  default?: string;
  placeholder?: string;
};

export type FlagGroup = { title: string; flags: Flag[] };

// The options panel. A Go test (internal/play/flags_test.go) parses every flag here with each of its
// actions, so a flag the swagger command does not know fails the Go tests, not the page.
export const groups: FlagGroup[] = catalog.groups as FlagGroup[];

export const allFlags: Flag[] = groups.flatMap((g) => g.flags);

// defaults returns the options as the generate command would set them with no flag.
export function defaults(): Options {
  const options: Options = {};
  for (const f of allFlags) {
    options[f.flag] = f.kind === 'bool' ? false : (f.default ?? '');
  }

  return options;
}

// argsFor returns the command line flags for action: only the flags the action accepts, and only those
// that differ from their default, so the command line shown to the reader stays short.
export function argsFor(action: Action, options: Options, extra = ''): string[] {
  const args: string[] = [];
  for (const f of allFlags) {
    if (!f.actions.includes(action)) {
      continue;
    }
    const value = options[f.flag];
    switch (f.kind) {
      case 'bool':
        if (value === true) {
          args.push(`--${f.flag}`);
        }
        break;
      case 'list':
        for (const item of String(value ?? '').split(/[\s,]+/).filter(Boolean)) {
          args.push(`--${f.flag}=${item}`);
        }
        break;
      default: {
        const text = String(value ?? '').trim();
        if (text && text !== (f.default ?? '')) {
          args.push(`--${f.flag}=${text}`);
        }
      }
    }
  }

  // the free-form flags are for swagger generate
  return action === 'validate' ? args : [...args, ...splitExtra(extra)];
}

// splitExtra splits the free-form flags field on spaces. Quotes group words: --principal "a b".
export function splitExtra(extra: string): string[] {
  const out: string[] = [];
  for (const m of extra.matchAll(/"([^"]*)"|'([^']*)'|(\S+)/g)) {
    out.push(m[1] ?? m[2] ?? m[3]);
  }

  return out;
}

// modulePath is the flag that names the module of the go.mod the playground always writes.
const modulePath = allFlags.find((f) => f.flag === 'module-path');

// commandLine renders what the reader would type to get the same output.
//
// The playground always writes a go.mod, so the command line of an action producing Go code names the module, even
// when the option keeps its default.
export function commandLine(action: Action, args: string[]): string {
  if (action === 'validate') {
    return ['swagger validate', ...args, 'spec.yaml'].join(' ');
  }

  const shown = [...args];
  if (modulePath?.actions.includes(action) && !args.some((a) => a === '--module-path' || a.startsWith('--module-path='))) {
    shown.unshift(`--module-path=${modulePath.default}`);
  }
  const quoted = shown.map((a) => (/[\s"']/.test(a) ? `'${a}'` : a));

  return ['swagger generate', action, '--spec=spec.yaml', ...quoted].join(' ');
}

// optionsFromArgs sorts command-line flags into the options panel and the free-form field: a catalog
// flag sets its option, anything else stays in extra. --flag=value and --flag value both work, and a
// list flag may repeat.
export function optionsFromArgs(args: string[]): { options: Options; extra: string } {
  const options = defaults();
  const rest: string[] = [];
  const byName = new Map(allFlags.map((f) => [f.flag, f]));
  for (let i = 0; i < args.length; i++) {
    const m = /^--([a-z0-9-]+)(?:=(.*))?$/.exec(args[i]);
    const f = m ? byName.get(m[1]) : undefined;
    if (!m || !f) {
      rest.push(args[i]);
      continue;
    }
    if (f.kind === 'bool') {
      options[f.flag] = m[2] === undefined || m[2] === 'true';
      continue;
    }
    let value = m[2];
    if (value === undefined && i + 1 < args.length && !args[i + 1].startsWith('--')) {
      value = args[++i];
    }
    if (f.kind === 'list' && options[f.flag]) {
      options[f.flag] = `${options[f.flag]},${value ?? ''}`;
    } else {
      options[f.flag] = value ?? '';
    }
  }

  return { options, extra: rest.map((a) => (/[\s"]/.test(a) ? `'${a}'` : a)).join(' ') };
}
