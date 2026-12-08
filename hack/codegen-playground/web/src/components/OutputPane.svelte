<script lang="ts">
  import { untrack } from 'svelte';
  import { go } from '@codemirror/lang-go';
  import { usePlayground } from '../lib/store.svelte';
  import type { GutterMark } from '../lib/editor';
  import Booting from './Booting.svelte';
  import Editor from './Editor.svelte';
  import FileTree from './FileTree.svelte';
  import ChangeList from './ChangeList.svelte';
  import { summary } from '../lib/compare';

  const playground = usePlayground();
  const current = $derived(playground.current);

  // The pane shows the tree or a file, not both: a tree beside an editor leaves neither enough width.
  let showing = $state<'file' | 'tree'>('file');

  const language = $derived(playground.selected.endsWith('.go') ? go() : []);

  const change = $derived(playground.currentChange);
  const pinned = $derived(playground.baseline !== null);
  const specEdited = $derived(pinned && playground.baseline!.spec !== playground.spec);

  const marks: GutterMark[] = $derived(
    playground.visibleDiagnostics
      .filter((d) => d.file === playground.selected && d.line)
      .map((d) => ({ line: d.line!, severity: d.severity, title: `${d.severity}: ${d.message}` })),
  );

  const highlight = $derived(
    playground.outReveal ? { from: playground.outReveal.line, to: playground.outReveal.line } : null,
  );

  const typeErrors = $derived(playground.diagnostics.filter((d) => d.code === 'typecheck').length);

  // The build check gets its own line under the code: it is the answer to "can I use this?".
  const check = $derived.by(() => {
    if (!playground.scanned || playground.running || playground.error || !playground.ok || playground.action === 'validate') {
      return null;
    }
    const ms = playground.typecheckMs ? ` in ${Math.round(playground.typecheckMs)} ms` : '';
    const pkgs = `${playground.build.packages} package${playground.build.packages === 1 ? '' : 's'}`;
    switch (playground.buildState) {
      case 'builds':
        return { kind: 'success', text: `✓ Build check passed: ${pkgs} type-check${playground.build.packages === 1 ? 's' : ''}${ms}.` };
      case 'partial':
        return {
          kind: 'warning',
          text: `Build check passed for what could be checked (${pkgs}${ms}). Not checked: files importing ${(playground.build.notChecked ?? []).join(', ')}, which the playground has no types for.`,
        };
      case 'fails':
        return { kind: 'error', text: `✗ Build check failed: ${typeErrors} type error${typeErrors === 1 ? '' : 's'}. See Diagnostics.` };
      default:
        return { kind: 'muted', text: `No build check: ${playground.build.reason ?? 'nothing to check'}.` };
    }
  });

  // In A/B mode, a new result opens the changed file it picked: the reader flipped something to see
  // its effect. The list stays on show when nothing differs.
  $effect(() => {
    void playground.runs;
    if (untrack(() => playground.baseline && playground.changes.some((c) => c.status !== 'same'))) {
      showing = 'file';
    }
  });

  // The first run of a session spends most of its time fetching the module. Say so.
  const booting = $derived(!playground.scanned && playground.running);
</script>

<section class="pane">
  <header class="head">
    <span class="cs-label">Output</span>

    {#if playground.files.length > 0}
      <button
        class="cs-btn-quiet crumb"
        aria-pressed={showing === 'tree'}
        onclick={() => (showing = showing === 'tree' ? 'file' : 'tree')}
        title={pinned ? 'List the files that differ from A' : `Browse the ${playground.files.length} generated files`}
      >
        <span aria-hidden="true">{showing === 'tree' ? '▾' : '▸'}</span>
        {#if pinned && change}<span class="st st-{change.status}">{change.status}</span>{/if}
        <span class="path">{playground.selected || 'no file'}</span>
      </button>
    {/if}

    {#if pinned}
      <span class="cs-pill vs" title="Compared with the pinned run A">vs A: {summary(playground.changeCounts)}</span>
      <button class="cs-btn-quiet" onclick={() => playground.unpin()} title="Stop comparing">Unpin</button>
    {:else}
      <button
        class="cs-btn-quiet"
        onclick={() => { playground.pin(); showing = 'tree'; }}
        disabled={!playground.canPin}
        title="Keep this output as A, then compare every later run with it: flip a flag, edit an extension, see what changes"
      >Pin as A</button>
    {/if}
  </header>

  {#if booting}
    <Booting />
  {:else if playground.error}
    <div class="message failed">
      <p><strong>go-swagger did not run.</strong></p>
      <pre class="cs-mono">{playground.error}</pre>
    </div>
  {:else if playground.action === 'validate' && playground.scanned}
    <div class="message">
      {#if playground.ok}
        <p class="valid"><span class="cs-pill cs-pill-success">valid</span> The spec is valid Swagger 2.0.</p>
        {#if playground.counts.warnings > 0}
          <p class="cs-muted">With {playground.counts.warnings} warnings: see Diagnostics below.</p>
        {/if}
      {:else}
        <p><span class="cs-pill cs-pill-error">invalid</span> See the errors under Diagnostics below.</p>
      {/if}
      <p class="cs-faint">Pick Models, Server, Client or CLI above to generate code.</p>
    </div>
  {:else if playground.scanned && !playground.ok}
    <div class="message">
      <p><span class="cs-pill cs-pill-error">no output</span> Generation failed. See Diagnostics below.</p>
    </div>
  {:else if pinned && showing === 'tree'}
    <ChangeList onPick={() => (showing = 'file')} />
  {:else if pinned && change}
    {#key `${change.path}|${change.status}|${change.before?.length}|${change.after?.length}`}
      {#if change.status === 'moved'}
        <p class="banner banner-moved">
          Moved from <span class="cs-mono">{change.from}</span>{change.before === change.after ? ', content unchanged.' : ', with changes:'}
        </p>
        {#if change.before === change.after}
          <Editor text={change.after ?? ''} {language} readonly label="{change.path} in B" {marks} />
        {:else}
          <Editor text={change.after ?? ''} original={change.before} {language} readonly label="Diff of {change.path}, moved from {change.from}" {marks} />
        {/if}
      {:else if change.status === 'changed'}
        <Editor text={change.after ?? ''} original={change.before} {language} readonly label="Diff of {change.path}, A to B" {marks} />
      {:else if change.status === 'removed'}
        <p class="banner banner-removed">Removed: A generated this file, B does not. Showing A.</p>
        <Editor text={change.before ?? ''} {language} readonly label="{change.path} in A" />
      {:else}
        {#if change.status === 'added'}
          <p class="banner banner-added">Added: B generates this file, A did not.</p>
        {:else}
          <p class="banner">Unchanged from A.</p>
        {/if}
        <Editor text={change.after ?? ''} {language} readonly label="{change.path} in B" {marks} {highlight} revealLine={playground.outReveal} />
      {/if}
    {/key}
  {:else if showing === 'tree'}
    <FileTree onPick={() => (showing = 'file')} />
  {:else if current}
    <Editor
      text={current.text}
      {language}
      readonly
      label="Generated {current.path}"
      {marks}
      {highlight}
      revealLine={playground.outReveal}
    />
  {:else if playground.scanned}
    <p class="message cs-muted">No file generated.</p>
  {/if}

  {#if pinned}
    <p class="abline cs-faint" title="The pinned run">
      A: <span class="cs-mono">{playground.baseline!.command}</span>
      {#if specEdited}<span class="cs-pill">spec edited since</span>{/if}
    </p>
  {/if}

  {#if check}
    <p class="check check-{check.kind}" role="status">{check.text}</p>
  {/if}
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
    padding: 0 var(--cs-s2) 0 var(--cs-s3);
    background: var(--cs-bg-sunken);
    border-bottom: 1px solid var(--cs-line);
  }

  .crumb {
    min-width: 0;
    flex: 1;
    justify-content: flex-start;
    font-family: var(--cs-font-mono);
    font-size: var(--cs-fs-sm);
  }

  .path {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .message {
    padding: var(--cs-s4);
    font-size: var(--cs-fs-sm);
  }

  .message p {
    margin: 0 0 var(--cs-s2);
  }

  .vs {
    flex: none;
  }

  .st {
    font-size: var(--cs-fs-xs);
    font-weight: 600;
    text-transform: uppercase;
  }

  .st-changed { color: var(--cs-warning); }
  .st-moved { color: var(--cs-accent); }
  .st-added { color: var(--cs-success); }
  .st-removed { color: var(--cs-error); }
  .st-same { color: var(--cs-fg-faint); }

  .banner {
    flex: none;
    margin: 0;
    padding: var(--cs-s1) var(--cs-s3);
    font-size: var(--cs-fs-sm);
    color: var(--cs-fg-muted);
    background: var(--cs-bg-inset);
  }

  .banner-moved {
    color: var(--cs-fg);
    background: var(--cs-accent-soft);
  }

  .banner-added {
    color: var(--cs-success);
    background: var(--cs-success-soft);
  }

  .banner-removed {
    color: var(--cs-error);
    background: var(--cs-error-soft);
  }

  .abline {
    flex: none;
    margin: 0;
    padding: var(--cs-s1) var(--cs-s3);
    font-size: var(--cs-fs-xs);
    border-top: 1px solid var(--cs-line);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .check {
    flex: none;
    margin: 0;
    padding: var(--cs-s1) var(--cs-s3);
    font-size: var(--cs-fs-sm);
    border-top: 1px solid var(--cs-line);
  }

  .check-success {
    color: var(--cs-success);
    background: var(--cs-success-soft);
  }

  .check-warning {
    color: var(--cs-warning);
    background: var(--cs-warning-soft);
  }

  .check-error {
    color: var(--cs-error);
    background: var(--cs-error-soft);
  }

  .check-muted {
    color: var(--cs-fg-muted);
    background: var(--cs-bg-sunken);
  }

  .failed pre {
    white-space: pre-wrap;
    color: var(--cs-error);
  }
</style>
