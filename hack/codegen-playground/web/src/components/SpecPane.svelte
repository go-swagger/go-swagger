<script lang="ts">
  import { yaml } from '@codemirror/lang-yaml';
  import { json } from '@codemirror/lang-json';
  import { Editor } from '@go-openapi/playground/components';
  import { usePlayground } from '../lib/store.svelte';
  import { findSpec } from '../lib/presets';

  const playground = usePlayground();

  // JSON is valid YAML, and swaggerplay reads both from spec.yaml. The language only changes the colors.
  const language = $derived(playground.spec.trimStart().startsWith('{') ? json() : yaml());

  const title = $derived(playground.preset ? (findSpec(playground.preset)?.title ?? playground.preset) : 'your spec');
  const limits = 'One document. A remote $ref does not load here: the browser runs go-swagger with no network.';
</script>

<section class="pg-pane">
  <header class="pg-pane-head">
    <span class="pg-label">Spec</span>
    <span class="pg-faint name">{title}</span>
    {#if !playground.preset}
      <span class="pg-pill">edited</span>
    {/if}
  </header>

  <Editor
    text={playground.spec}
    {language}
    label="Swagger 2.0 spec"
    onChange={(text) => playground.editSpec(text)}
  />

  <p class="pg-pane-foot" title={limits}>{limits}</p>
</section>

<style>
  .name {
    font-size: var(--pg-fs-sm);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
