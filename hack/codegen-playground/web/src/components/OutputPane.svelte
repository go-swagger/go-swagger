<script lang="ts">
  import { go } from '@codemirror/lang-go';
  import { usePlayground } from '../lib/store.svelte';
  import type { GutterMark } from '../lib/editor';
  import Booting from './Booting.svelte';
  import Editor from './Editor.svelte';
  import FileTree from './FileTree.svelte';

  const playground = usePlayground();
  const current = $derived(playground.current);

  // The pane shows the tree or a file, not both: a tree beside an editor leaves neither enough width.
  let showing = $state<'file' | 'tree'>('file');

  const language = $derived(current?.path.endsWith('.go') ? go() : []);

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
          text: `Build check passed for what could be checked (${pkgs}${ms}). Not checked: files importing ${(playground.build.notChecked ?? []).join(', ')}.`,
        };
      case 'fails':
        return { kind: 'error', text: `✗ Build check failed: ${typeErrors} type error${typeErrors === 1 ? '' : 's'}. See Diagnostics.` };
      default:
        return { kind: 'muted', text: `No build check: ${playground.build.reason ?? 'nothing to check'}.` };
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
        title="Browse the {playground.files.length} generated files"
      >
        <span aria-hidden="true">{showing === 'tree' ? '▾' : '▸'}</span>
        <span class="path">{playground.selected || 'no file'}</span>
      </button>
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
