// Copies the built app and the wasm module into the static tree of the Hugo site, where the
// playground shortcode loads them: playground/assets/playground.{js,css} and
// playground/swaggerplay.wasm.
//
// Run after `npm run wasm` and `npm run build`; `npm run dist` runs all three.

import { cp, mkdir, readdir, rm, stat } from 'node:fs/promises';
import { join } from 'node:path';

const app = 'dist';
const wasm = 'dist/swaggerplay.wasm';
const target = '../../doc-site/hugo/themes/go-swagger-static/playground';

for (const path of [join(app, 'assets', 'playground.js'), wasm]) {
  try {
    await stat(path);
  } catch {
    console.error(`missing ${path}: run \`npm run dist\`, which builds both`);
    process.exit(1);
  }
}

// Replace the generated files, and only those: README.txt stays. Old hashed chunks go.
await rm(join(target, 'assets'), { recursive: true, force: true });
await rm(join(target, 'swaggerplay.wasm'), { force: true });
await mkdir(target, { recursive: true });
await cp(join(app, 'assets'), join(target, 'assets'), { recursive: true });
await cp(wasm, join(target, 'swaggerplay.wasm'));

const mb = async (path) => `${((await stat(path)).size / 1024 / 1024).toFixed(1)} MB`;
console.log(`playground pack -> ${target}`);
for (const name of (await readdir(join(target, 'assets'))).sort()) {
  console.log(`  assets/${name}  ${await mb(join(target, 'assets', name))}`);
}
console.log(`  swaggerplay.wasm  ${await mb(join(target, 'swaggerplay.wasm'))}`);
