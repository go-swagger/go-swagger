<script lang="ts">
  import { usePlayground } from '../lib/store.svelte';
  import type { ThemeStore } from '../lib/theme.svelte';
  import { actions } from '../lib/types';
  import Examples from './Examples.svelte';
  import Help from './Help.svelte';
  import ThemeToggle from './ThemeToggle.svelte';

  let {
    theme,
    onToggleOptions,
    optionsOpen,
  }: {
    theme: ThemeStore;
    onToggleOptions: () => void;
    optionsOpen: boolean;
  } = $props();

  const playground = usePlayground();
</script>

<header class="bar">
  <hgroup class="title">
    <h1 class="brand">go-swagger playground</h1>
    <p class="cs-faint tag">a WASI build of go-swagger</p>
  </hgroup>

  <!-- One button per action, not a select: switching between server and client is the main gesture. -->
  <div class="actions" role="radiogroup" aria-label="Action">
    {#each actions as a (a.id)}
      <button
        role="radio"
        aria-checked={playground.action === a.id}
        class:on={playground.action === a.id}
        onclick={() => playground.setAction(a.id)}
        title={a.id === 'validate' ? 'swagger validate' : `swagger generate ${a.id}`}
      >{a.label}</button>
    {/each}
  </div>

  <span class="grow"></span>

  <Examples />

  <button
    onclick={() => playground.share()}
    disabled={!playground.scanned}
    title="Copy a link to this spec and these options{playground.baseline ? ', with A' : ''}"
  >Share</button>

  <button aria-expanded={optionsOpen} aria-controls="generate-options" onclick={onToggleOptions}>Options</button>

  <Help />

  <ThemeToggle {theme} />

  <button class="cs-btn-primary" onclick={() => playground.run()} disabled={playground.running}>
    {playground.running ? 'Running…' : 'Run'}
  </button>
</header>

<style>
  .bar {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
    flex: none;
    height: var(--cs-bar-h);
    padding: 0 var(--cs-s3);
    background: var(--cs-bg-sunken);
    border-bottom: 1px solid var(--cs-line);
  }

  .title {
    display: flex;
    flex-direction: column;
    margin: 0;
    line-height: 1.15;
  }

  .brand {
    margin: 0;
    font-size: var(--cs-fs-md, 1rem);
    font-weight: 650;
    letter-spacing: -0.01em;
  }

  .tag {
    margin: 0;
    font-size: var(--cs-fs-xs);
  }

  .actions {
    display: flex;
    margin-left: var(--cs-s3);
  }

  .actions button {
    border-radius: 0;
    margin-left: -1px;
  }

  .actions button:first-child {
    border-radius: var(--cs-r1) 0 0 var(--cs-r1);
  }

  .actions button:last-child {
    border-radius: 0 var(--cs-r1) var(--cs-r1) 0;
  }

  .grow {
    flex: 1;
  }

  .bar button.on {
    position: relative;
    color: var(--cs-accent);
    border-color: var(--cs-accent);
    background: var(--cs-accent-soft);
  }

  @media (width < 40rem) {
    .tag {
      display: none;
    }
  }
</style>
