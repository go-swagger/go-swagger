<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import { createTheme, type MountProps } from '@go-openapi/playground/svelte';
  import {
    DiagnosticsDrawer, Examples, Notice, SplitPane, StatusBar, ThemeToggle, Toolbar,
    type DiagnosticRow,
  } from '@go-openapi/playground/components';
  import { providePlayground } from './lib/store.svelte';
  import { presets } from './lib/presets';
  import { actions, type Diagnostic } from './lib/types';
  import GenerateOptions from './components/GenerateOptions.svelte';
  import PlayHelp from './components/PlayHelp.svelte';
  import SpecPane from './components/SpecPane.svelte';
  import OutputPane from './components/OutputPane.svelte';

  // The host page says where the module is served from; see src/main.ts.
  let { wasmUrl }: MountProps = $props();

  const playground = providePlayground();
  const theme = createTheme({ storageKey: 'swagger-playground-theme' });

  const supplied = untrack(() => wasmUrl);
  if (supplied) {
    playground.wasmUrl = supplied;
  }
  onDestroy(() => playground.dispose());

  let showOptions = $state(true);

  // Run on arrival, from the link when there is one: the first thing a visitor sees is a spec beside
  // the code it produces. A link pasted into the same tab only changes the fragment, hence hashchange.
  $effect(() => {
    untrack(() => playground.loadFromHash(location.hash));
    const onHash = () => playground.loadFromHash(location.hash);
    window.addEventListener('hashchange', onHash);

    return () => window.removeEventListener('hashchange', onHash);
  });

  const entries = presets.map((p) => ({ id: p.id, label: p.title, description: p.blurb }));

  // A type error names a generated file and line; a generator diagnostic names a JSON pointer into
  // the spec. The row shows both when there are both.
  const rows = $derived(playground.diagnostics.map((d, i): DiagnosticRow => ({
    severity: d.severity,
    message: d.message,
    code: d.code,
    location: [d.file ? (d.line ? `${d.file}:${d.line}` : d.file) : '', d.location ?? ''].filter(Boolean).join(' ') || undefined,
    key: `${d.code} ${i}`,
    data: d,
  })));

  function pick(row: DiagnosticRow) {
    const d = row.data as Diagnostic;
    if (d.file && d.line) {
      playground.reveal(d.file, d.line);
    }
  }

  const plural = (n: number, one: string) => `${n} ${one}${n === 1 ? '' : 's'}`;
  const typeErrors = $derived(playground.diagnostics.filter((d) => d.code === 'typecheck').length);
  const notChecked = $derived(playground.build.notChecked ?? []);
  // The build verdict shows once code was generated, and not while the next run is on its way.
  const verdict = $derived(playground.scanned && !playground.running && playground.ok && playground.action !== 'validate');
</script>

{#snippet build()}
  <!-- The build verdict comes first: it answers the question a reader has about generated code. -->
  {#if playground.buildState === 'builds'}
    <span class="pg-pill pg-pill-success" title="Every generated package type-checks against the real go-openapi packages">
      ✓ builds
    </span>
    <span>{plural(playground.build.packages, 'package')} checked</span>
  {:else if playground.buildState === 'partial'}
    <span class="pg-pill pg-pill-warning" title="Files importing these packages were not checked: {notChecked.join(', ')}">
      builds, partly checked
    </span>
    <span>{plural(notChecked.length, 'import')} not checked: {notChecked.join(', ')}</span>
  {:else if playground.buildState === 'fails'}
    <span class="pg-pill pg-pill-error" title="Type errors in the generated code: see Diagnostics">✗ does not build</span>
    <span>{plural(typeErrors, 'type error')}</span>
  {:else}
    <span class="pg-faint" title="The generated code was not type-checked">not checked: {playground.build.reason}</span>
  {/if}
  <span>{plural(playground.files.length, 'file')}</span>
{/snippet}

<div class="pg-root shell" data-theme={theme.resolved}>
  <Toolbar brand="go-swagger playground" tag="a WASI build of go-swagger">
    {#snippet start()}
      <!-- One button per action, not a select: switching between server and client is the main gesture. -->
      <div class="pg-segmented" role="radiogroup" aria-label="Action">
        {#each actions as a (a.id)}
          <button
            class="pg-btn"
            class:pg-on={playground.action === a.id}
            role="radio"
            aria-checked={playground.action === a.id}
            onclick={() => playground.setAction(a.id)}
            title={a.id === 'validate' ? 'swagger validate' : `swagger generate ${a.id}`}
          >{a.label}</button>
        {/each}
      </div>
    {/snippet}
    {#snippet end()}
      <Examples
        {entries}
        current={playground.preset || null}
        onOpen={(id) => playground.openPreset(id)}
        button="Presets"
        title="Load one of the preset specs"
      />
      <button
        class="pg-btn"
        onclick={() => playground.share()}
        disabled={!playground.scanned}
        title="Copy a link to this spec and these options{playground.baseline ? ', with A' : ''}"
      >Share</button>
      <button
        class="pg-btn"
        class:pg-on={showOptions}
        aria-expanded={showOptions}
        onclick={() => (showOptions = !showOptions)}
      >Options</button>
      <PlayHelp />
      <ThemeToggle {theme} />
      <button class="pg-btn-primary" onclick={() => playground.run()} disabled={playground.running}>
        {playground.running ? 'Running…' : 'Run'}
      </button>
    {/snippet}
  </Toolbar>

  {#if showOptions}
    <GenerateOptions />
  {/if}

  {#if playground.notice}
    <Notice ondismiss={() => (playground.notice = '')}>{playground.notice}</Notice>
  {/if}

  <SplitPane startLabel="the spec pane" stackBelow={720}>
    {#snippet start()}<SpecPane />{/snippet}
    {#snippet end()}<OutputPane />{/snippet}
  </SplitPane>

  <DiagnosticsDrawer
    {rows}
    settled={playground.scanned}
    bind:shown={playground.shown}
    onPick={pick}
    onBrowse={pick}
  />

  <StatusBar
    session={playground.session}
    guest={playground.session.result}
    program="go-swagger"
    labels={{ running: playground.action === 'validate' ? 'Validating' : 'Generating' }}
    privacy="Runs in your browser: your spec is not sent anywhere."
    start={verdict ? build : undefined}
  />
</div>

<style>
  .shell {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    overflow: hidden;
  }
</style>
