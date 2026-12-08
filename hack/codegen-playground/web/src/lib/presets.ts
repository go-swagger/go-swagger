import todoList from '../../../presets/todo-list.yaml?raw';
import extensions from '../../../presets/extensions.yaml?raw';
import polymorphism from '../../../presets/polymorphism.yaml?raw';
import petstore from '../../../presets/petstore.yaml?raw';
import type { Action, Options } from './types';

// A spec to start from, with the action and options that show it best.
//
// The specs live in ../presets, where TestPresetsBuild generates each with every Go action and
// requires the output to type-check.
export type Preset = {
  id: string;
  title: string;
  blurb: string;
  spec: string;
  action: Action;
  /** Options set on top of the defaults. */
  options?: Options;
  /** Which file to open first, when it exists. */
  open?: string;
};

export const presets: Preset[] = [
  {
    id: 'extensions',
    title: 'Extensions tour',
    blurb: 'x-go-name, x-nullable, x-omitempty, x-go-type, x-go-custom-tag, x-go-enum-desc',
    spec: extensions,
    action: 'model',
    open: 'models/item.go',
  },
  {
    id: 'polymorphism',
    title: 'Polymorphism',
    blurb: 'A discriminator: Pet is an interface, Cat and Dog implement it',
    spec: polymorphism,
    action: 'model',
    open: 'models/pet.go',
  },
  {
    id: 'todo-list',
    title: 'Todo list server',
    blurb: 'A small server with tags, security and a principal',
    spec: todoList,
    action: 'server',
    open: 'restapi/configure_private_to_do_list.go',
  },
  {
    id: 'petstore',
    title: 'Petstore client',
    blurb: 'The classic petstore, as a client',
    spec: petstore,
    action: 'client',
    open: 'client/pets/pets_client.go',
  },
];

// Specs the doc site links to, one per topic. They do not show in the Presets menu: a page opens one
// with a link such as #preset=model-options. TestDocLinks runs every link of the doc site.
const docFiles = import.meta.glob('../../../presets/doc/*.yaml', { query: '?raw', import: 'default', eager: true }) as Record<string, string>;

export const docSpecs: Preset[] = Object.entries(docFiles).map(([path, spec]) => {
  const id = path.slice(path.lastIndexOf('/') + 1).replace(/\.yaml$/, '');
  const title = /^\s*title:\s*(.+)$/m.exec(spec)?.[1].replace(/^["']|["']$/g, '') ?? id;

  return { id, title, blurb: '', spec, action: 'model' };
});

export const firstPreset = presets[0].id;

// findSpec returns the preset or doc spec named id, if there is one.
export function findSpec(id: string): Preset | undefined {
  return presets.find((p) => p.id === id) ?? docSpecs.find((p) => p.id === id);
}

export function presetById(id: string): Preset {
  return presets.find((p) => p.id === id) ?? presets[0];
}
