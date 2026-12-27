<script lang="ts">
  import { ChoiceOption, OptionGroup, OptionsPanel, TextOption, Toggle } from '@go-openapi/playground/components';
  import { usePlayground } from '../lib/store.svelte';
  import { groups } from '../lib/flags';

  const playground = usePlayground();

  // Only the flags the current action accepts. A flag of another action would be dropped from the
  // command line anyway, and showing it would suggest it does something.
  const visible = $derived(
    groups
      .map((g) => ({ ...g, flags: g.flags.filter((f) => f.actions.includes(playground.action)) }))
      .filter((g) => g.flags.length > 0),
  );

  let copied = $state(false);

  async function copy() {
    await navigator.clipboard?.writeText(playground.command);
    copied = true;
    setTimeout(() => (copied = false), 1200);
  }

  // Flags naming a file: the run fails with "cannot read templates", so say why before it does.
  const needsFiles = $derived(/(^|\s)(--template-dir|--config-file|-T|-C)(=|\s|$)/.test(playground.extra));
</script>

<OptionsPanel label="Generate options">
  {#each visible as group (group.title)}
    <OptionGroup title={group.title}>
      {#each group.flags as f (f.flag)}
        {#if f.kind === 'bool'}
          <Toggle
            label={f.label}
            title="--{f.flag}: {f.help}"
            checked={playground.options[f.flag] === true}
            onchange={(on) => playground.setOption(f.flag, on)}
          />
        {:else if f.kind === 'choice'}
          <ChoiceOption
            label={f.label}
            title="--{f.flag}: {f.help}"
            choices={(f.choices ?? []).map((c) => ({ value: c, label: c || 'built-in' }))}
            value={String(playground.options[f.flag] ?? f.default)}
            onchange={(v) => playground.setOption(f.flag, v)}
          />
        {:else}
          <TextOption
            label={f.label}
            title="--{f.flag}: {f.help}"
            placeholder={f.placeholder ?? f.default ?? ''}
            value={String(playground.options[f.flag] ?? '')}
            onchange={(v) => playground.setOption(f.flag, v)}
          />
        {/if}
      {/each}
    </OptionGroup>
  {/each}

  {#snippet after()}
    {#if playground.action !== 'validate'}
      <TextOption
        label="More flags"
        title="Any other swagger generate flag, such as --with-sprig"
        placeholder="--with-sprig"
        mono
        bind:value={playground.extra}
        onchange={() => playground.run()}
      />
      {#if needsFiles}
        <p class="hint" role="note">
          <code>--template-dir</code> and <code>--config-file</code> name files the playground does not have: only your
          spec is here. The stratoscale templates work: see Templates, under API.
        </p>
      {/if}
    {/if}

    <div class="command">
      <!-- A span, not <code>: the doc site theme replaces every <code> on the page with a copy once it
           loads, and Svelte would then update a node that is no longer shown. -->
      <span class="pg-mono cmd" title="The same run on your machine">$ {playground.command}</span>
      <button class="pg-btn-quiet" onclick={copy}>{copied ? 'Copied' : 'Copy'}</button>
      <button class="pg-btn-quiet" onclick={() => playground.resetOptions()}>Reset options</button>
    </div>
  {/snippet}
</OptionsPanel>

<style>
  .hint {
    margin: var(--pg-s2) 0 0;
    padding: var(--pg-s1) var(--pg-s2);
    font-size: var(--pg-fs-sm);
    color: var(--pg-warning);
    background: var(--pg-warning-soft);
    border-radius: var(--pg-r2);
  }

  .command {
    display: flex;
    align-items: center;
    gap: var(--pg-s2);
    margin-top: var(--pg-s2);
  }

  .cmd {
    flex: 1;
    min-width: 0;
    overflow-x: auto;
    white-space: nowrap;
    padding: var(--pg-s1) var(--pg-s2);
    background: var(--pg-bg-inset);
    border-radius: var(--pg-r1);
  }
</style>
