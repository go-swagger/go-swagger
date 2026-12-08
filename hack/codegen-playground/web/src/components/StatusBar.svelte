<script lang="ts">
  import { usePlayground } from '../lib/store.svelte';
  import { humanBytes, humanDuration } from '../lib/format';

  const playground = usePlayground();

  function plural(n: number, one: string, many = one + 's'): string {
    return `${n} ${n === 1 ? one : many}`;
  }

  const typeErrors = $derived(playground.diagnostics.filter((d) => d.code === 'typecheck').length);
  const notChecked = $derived(playground.build.notChecked ?? []);

  const timing = $derived(
    [
      playground.compileMs > 0
        ? `fetch and compile ${humanDuration(playground.compileMs)} (once per session)`
        : 'compile: already done this session',
      `${playground.action === 'validate' ? 'validate' : 'generate'} ${humanDuration(playground.runMs - playground.typecheckMs)}`,
      playground.typecheckMs > 0 ? `type check ${humanDuration(playground.typecheckMs)}` : '',
      `wasm memory ${humanBytes(playground.memoryBytes)}`,
    ].filter(Boolean).join('\n'),
  );
</script>

<footer class="status">
  {#if playground.running}
    <span class="live" aria-live="polite">
      {playground.progress?.phase === 'fetching'
        ? 'fetching go-swagger…'
        : playground.progress?.phase === 'compiling'
          ? 'compiling…'
          : playground.action === 'validate' ? 'validating…' : 'generating…'}
    </span>
  {:else if playground.scanned && playground.ok && playground.action !== 'validate'}
    <!-- The build verdict comes first: it answers the question a reader has about generated code. -->
    <span aria-live="polite">
      {#if playground.buildState === 'builds'}
        <span class="cs-pill cs-pill-success" title="Every generated package type-checks against the real go-openapi packages">
          ✓ builds
        </span>
        <span>{plural(playground.build.packages, 'package')} checked</span>
      {:else if playground.buildState === 'partial'}
        <span
          class="cs-pill cs-pill-warning"
          title="Files importing these packages were not checked: {notChecked.join(', ')}"
        >builds, partly checked</span>
        <span>{plural(notChecked.length, 'import')} not checked: {notChecked.join(', ')}</span>
      {:else if playground.buildState === 'fails'}
        <span class="cs-pill cs-pill-error" title="Type errors in the generated code: see Diagnostics">
          ✗ does not build
        </span>
        <span>{plural(typeErrors, 'type error')}</span>
      {:else}
        <span class="cs-faint" title="The generated code was not type-checked">not checked: {playground.build.reason}</span>
      {/if}
    </span>

    <span class="sep" aria-hidden="true"></span>
    <span>{plural(playground.files.length, 'file')}</span>
  {/if}

  <span class="grow"></span>

  {#if playground.scanned && !playground.running}
    <span class="cs-faint" title={timing}>{humanDuration(playground.wallMs)}</span>
    <span class="sep" aria-hidden="true"></span>
  {/if}

  <span class="cs-faint privacy" title="go-swagger runs in this tab as WebAssembly">
    Runs in your browser: your spec is not sent anywhere.
  </span>
</footer>

<style>
  .status {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
    flex: none;
    height: 1.75rem;
    padding: 0 var(--cs-s3);
    font-size: var(--cs-fs-xs);
    color: var(--cs-fg-muted);
    background: var(--cs-bg-sunken);
    border-top: 1px solid var(--cs-line);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
    overflow: hidden;
  }

  .status > span:first-child {
    display: inline-flex;
    align-items: center;
    gap: var(--cs-s2);
  }

  .sep {
    width: 1px;
    height: 0.9rem;
    background: var(--cs-line);
  }

  .grow {
    flex: 1;
  }

  .privacy {
    white-space: nowrap;
  }

  @media (width < 52rem) {
    .privacy {
      display: none;
    }
  }
</style>
