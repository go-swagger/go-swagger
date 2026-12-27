<script lang="ts">
  import { usePlayground } from '../lib/store.svelte';

  let { onPick }: { onPick: () => void } = $props();

  const playground = usePlayground();

  // Unchanged files are folded behind one row: after flipping one flag, they are most of the list.
  let showSame = $state(false);

  const differing = $derived(playground.changes.filter((c) => c.status !== 'same'));
  const same = $derived(playground.changes.filter((c) => c.status === 'same'));

  function choose(path: string) {
    playground.selected = path;
    onPick();
  }
</script>

<div class="pg-scroll list">
  {#if differing.length === 0}
    <p class="pg-muted empty">No file differs from A.</p>
  {/if}

  <ul>
    {#each differing as c (c.path)}
      <li>
        <button class="row" class:at={c.path === playground.selected} onclick={() => choose(c.path)}>
          <span class="st st-{c.status}">{c.status}</span>
          <span class="pg-mono path" title={c.from ? `moved from ${c.from}` : c.path}>
            {c.path}{#if c.from}<span class="pg-faint from"> ← {c.from.slice(0, c.from.lastIndexOf('/') + 1) || './'}</span>{/if}
          </span>
        </button>
      </li>
    {/each}
  </ul>

  {#if same.length > 0}
    <button class="pg-btn-quiet fold" aria-expanded={showSame} onclick={() => (showSame = !showSame)}>
      <span aria-hidden="true">{showSame ? '▾' : '▸'}</span>
      {same.length} unchanged
    </button>
    {#if showSame}
      <ul>
        {#each same as c (c.path)}
          <li>
            <button class="row" class:at={c.path === playground.selected} onclick={() => choose(c.path)}>
              <span class="st st-same">same</span>
              <span class="pg-mono path pg-faint">{c.path}</span>
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</div>

<style>
  .list {
    flex: 1;
    min-height: 0;
    padding: var(--pg-s2) 0;
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--pg-s2);
    width: 100%;
    height: auto;
    padding: var(--pg-s1) var(--pg-s3);
    border: 0;
    border-radius: 0;
    background: none;
    text-align: left;
    justify-content: flex-start;
  }

  .row:hover,
  .row.at {
    background: var(--pg-accent-soft);
  }

  .st {
    flex: none;
    width: 4.5rem;
    font-size: var(--pg-fs-xs);
    font-weight: 600;
    text-transform: uppercase;
  }

  .st-changed {
    color: var(--pg-warning);
  }

  .st-moved {
    color: var(--pg-accent);
  }

  .from {
    font-size: var(--pg-fs-xs);
  }

  .st-added {
    color: var(--pg-success);
  }

  .st-removed {
    color: var(--pg-error);
  }

  .st-same {
    color: var(--pg-fg-faint, var(--pg-fg-muted));
  }

  .path {
    font-size: var(--pg-fs-sm);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .fold {
    margin: var(--pg-s2) var(--pg-s3) 0;
    gap: var(--pg-s1);
  }

  .empty {
    margin: 0;
    padding: var(--pg-s2) var(--pg-s3);
    font-size: var(--pg-fs-sm);
  }
</style>
