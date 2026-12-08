<script lang="ts">
  import { untrack } from 'svelte';
  import { providePlayground } from './lib/store.svelte';
  import { createTheme } from './lib/theme.svelte';
  import Toolbar from './components/Toolbar.svelte';
  import OptionsPanel from './components/OptionsPanel.svelte';
  import SpecPane from './components/SpecPane.svelte';
  import OutputPane from './components/OutputPane.svelte';
  import SplitPane from './components/SplitPane.svelte';
  import DiagnosticsDrawer from './components/DiagnosticsDrawer.svelte';
  import StatusBar from './components/StatusBar.svelte';

  // The host page says where the module is served from; see src/main.ts.
  let { wasmUrl }: { wasmUrl?: string } = $props();

  const playground = providePlayground();
  const theme = createTheme();

  const supplied = untrack(() => wasmUrl);
  if (supplied) {
    playground.wasmUrl = supplied;
  }

  let showOptions = $state(true);

  // Run on arrival, from the link when there is one: the first thing a visitor sees is a spec beside
  // the code it produces. A link pasted into the same tab only changes the fragment, hence hashchange.
  $effect(() => {
    untrack(() => playground.loadFromHash(location.hash));
    const onHash = () => playground.loadFromHash(location.hash);
    window.addEventListener('hashchange', onHash);

    return () => window.removeEventListener('hashchange', onHash);
  });

  // Measured on the shell, not the viewport: embedded in a doc page, the app may be half the window.
  let width = $state(0);
  const stacked = $derived(width > 0 && width < 720);
</script>

<div class="cs-root shell" data-theme={theme.resolved} bind:clientWidth={width}>
  <Toolbar {theme} onToggleOptions={() => (showOptions = !showOptions)} optionsOpen={showOptions} />

  {#if showOptions}
    <OptionsPanel />
  {/if}

  {#if playground.notice}
    <p class="notice">
      {playground.notice}
      <button class="cs-btn-quiet dismiss" onclick={() => (playground.notice = '')} aria-label="Dismiss">×</button>
    </p>
  {/if}

  <SplitPane startLabel="the spec pane" {stacked}>
    {#snippet start()}<SpecPane />{/snippet}
    {#snippet end()}<OutputPane />{/snippet}
  </SplitPane>

  <DiagnosticsDrawer />
  <StatusBar />
</div>

<style>
  .notice {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
    flex: none;
    padding: var(--cs-s2) var(--cs-s3);
    font-size: var(--cs-fs-sm);
    color: var(--cs-fg-muted);
    background: var(--cs-bg-inset);
    border-bottom: 1px solid var(--cs-line);
  }

  .dismiss {
    margin-left: auto;
    width: 1.5rem;
    padding: 0;
    justify-content: center;
    font-size: var(--cs-fs-lg);
    line-height: 1;
  }

  .shell {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    overflow: hidden;
  }
</style>
