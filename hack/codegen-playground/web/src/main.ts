import '@go-openapi/playground/styles/tokens.css';
import '@go-openapi/playground/styles/base.css';
import { mountAll } from '@go-openapi/playground/svelte';
import App from './App.svelte';

// Mounts into every element that asks for a playground. The page owns the container, its size and
// its position, and may name the module:
//
//   <div data-swagger-playground data-wasm="/playground/swaggerplay.wasm"></div>
//
// Without data-wasm the store looks for the module beside index.html, as on the standalone page.
mountAll(App, { selector: '[data-swagger-playground]' });
