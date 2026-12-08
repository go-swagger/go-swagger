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

<div class="cs-scroll list">
  {#if differing.length === 0}
    <p class="cs-muted empty">No file differs from A.</p>
  {/if}

  <ul>
    {#each differing as c (c.path)}
      <li>
        <button class="row" class:at={c.path === playground.selected} onclick={() => choose(c.path)}>
          <span class="st st-{c.status}">{c.status}</span>
          <span class="cs-mono path" title={c.from ? `moved from ${c.from}` : c.path}>
            {c.path}{#if c.from}<span class="cs-faint from"> ← {c.from.slice(0, c.from.lastIndexOf('/') + 1) || './'}</span>{/if}
          </span>
        </button>
      </li>
    {/each}
  </ul>

  {#if same.length > 0}
    <button class="cs-btn-quiet fold" aria-expanded={showSame} onclick={() => (showSame = !showSame)}>
      <span aria-hidden="true">{showSame ? '▾' : '▸'}</span>
      {same.length} unchanged
    </button>
    {#if showSame}
      <ul>
        {#each same as c (c.path)}
          <li>
            <button class="row" class:at={c.path === playground.selected} onclick={() => choose(c.path)}>
              <span class="st st-same">same</span>
              <span class="cs-mono path cs-faint">{c.path}</span>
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
    padding: var(--cs-s2) 0;
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
    width: 100%;
    height: auto;
    padding: var(--cs-s1) var(--cs-s3);
    border: 0;
    border-radius: 0;
    background: none;
    text-align: left;
    justify-content: flex-start;
  }

  .row:hover,
  .row.at {
    background: var(--cs-accent-soft);
  }

  .st {
    flex: none;
    width: 4.5rem;
    font-size: var(--cs-fs-xs);
    font-weight: 600;
    text-transform: uppercase;
  }

  .st-changed {
    color: var(--cs-warning);
  }

  .st-moved {
    color: var(--cs-accent);
  }

  .from {
    font-size: var(--cs-fs-xs);
  }

  .st-added {
    color: var(--cs-success);
  }

  .st-removed {
    color: var(--cs-error);
  }

  .st-same {
    color: var(--cs-fg-faint, var(--cs-fg-muted));
  }

  .path {
    font-size: var(--cs-fs-sm);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .fold {
    margin: var(--cs-s2) var(--cs-s3) 0;
    gap: var(--cs-s1);
  }

  .empty {
    margin: 0;
    padding: var(--cs-s2) var(--cs-s3);
    font-size: var(--cs-fs-sm);
  }
</style>
