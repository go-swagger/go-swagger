<script lang="ts">
  import { yaml } from '@codemirror/lang-yaml';
  import { json } from '@codemirror/lang-json';
  import { usePlayground } from '../lib/store.svelte';
  import { findSpec } from '../lib/presets';
  import Editor from './Editor.svelte';

  const playground = usePlayground();

  // JSON is valid YAML, and swaggerplay reads both from spec.yaml. The language only changes the colors.
  const language = $derived(playground.spec.trimStart().startsWith('{') ? json() : yaml());

  const title = $derived(playground.preset ? (findSpec(playground.preset)?.title ?? playground.preset) : 'your spec');
</script>

<section class="pane">
  <header class="head">
    <span class="cs-label">Spec</span>
    <span class="cs-faint name">{title}</span>
    {#if !playground.preset}
      <span class="cs-pill">edited</span>
    {/if}
  </header>

  <Editor
    text={playground.spec}
    {language}
    label="Swagger 2.0 spec"
    onChange={(text) => playground.editSpec(text)}
  />

  <p class="foot cs-faint">One document. A remote $ref does not load here: the browser runs go-swagger with no network.</p>
</section>

<style>
  .pane {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    flex: 1;
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
    flex: none;
    height: var(--cs-tab-h);
    padding: 0 var(--cs-s3);
    background: var(--cs-bg-sunken);
    border-bottom: 1px solid var(--cs-line);
  }

  .name {
    font-size: var(--cs-fs-sm);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .foot {
    flex: none;
    margin: 0;
    padding: var(--cs-s1) var(--cs-s3);
    font-size: var(--cs-fs-xs);
    border-top: 1px solid var(--cs-line);
    background: var(--cs-bg-sunken);
  }
</style>
