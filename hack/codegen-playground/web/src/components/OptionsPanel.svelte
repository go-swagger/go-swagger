<script lang="ts">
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

<aside id="generate-options" class="cs-scroll">
  {#if playground.action === 'validate'}
    <p class="cs-muted none">swagger validate takes no option here. Pick an action to generate code.</p>
  {:else}
    <div class="groups">
      {#each visible as group (group.title)}
        <fieldset>
          <legend class="cs-label">{group.title}</legend>
          {#each group.flags as f (f.flag)}
            {#if f.kind === 'bool'}
              <label title="--{f.flag}: {f.help}">
                <input
                  type="checkbox"
                  checked={playground.options[f.flag] === true}
                  onchange={(e) => playground.setOption(f.flag, e.currentTarget.checked)}
                />
                <span>{f.label}</span>
              </label>
            {:else if f.kind === 'choice'}
              <label class="field" title="--{f.flag}: {f.help}">
                <span>{f.label}</span>
                <select
                  value={String(playground.options[f.flag] ?? f.default)}
                  onchange={(e) => playground.setOption(f.flag, e.currentTarget.value)}
                >
                  {#each f.choices ?? [] as c (c)}<option value={c}>{c || 'built-in'}</option>{/each}
                </select>
              </label>
            {:else}
              <label class="field" title="--{f.flag}: {f.help}">
                <span>{f.label}</span>
                <input
                  type="text"
                  value={String(playground.options[f.flag] ?? '')}
                  placeholder={f.placeholder ?? f.default ?? ''}
                  onchange={(e) => playground.setOption(f.flag, e.currentTarget.value)}
                />
              </label>
            {/if}
          {/each}
        </fieldset>
      {/each}
    </div>

    <label class="field extra" title="Any other swagger generate flag, such as --model=Item or --exclude-spec">
      <span>More flags</span>
      <input
        type="text"
        class="cs-mono"
        bind:value={playground.extra}
        onchange={() => playground.run()}
        placeholder="--model=Item --exclude-spec"
      />
    </label>
    {#if needsFiles}
      <p class="hint" role="note">
        <code>--template-dir</code> and <code>--config-file</code> name files the playground does not have: only your
        spec is here. The stratoscale templates work: see Templates, under API.
      </p>
    {/if}
  {/if}

  <div class="command">
    <span class="cs-mono cmd" title="The same run on your machine">$ {playground.command}</span>
    <button class="cs-btn-quiet" onclick={copy}>{copied ? 'Copied' : 'Copy'}</button>
    {#if playground.action !== 'validate'}
      <button class="cs-btn-quiet" onclick={() => playground.resetOptions()}>Reset options</button>
    {/if}
  </div>
</aside>

<style>
  aside {
    flex: none;
    max-height: 32%;
    padding: var(--cs-s2) var(--cs-s3);
    border-bottom: 1px solid var(--cs-line);
    background: var(--cs-bg-sunken);
    font-size: var(--cs-fs-sm);
  }

  .groups {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(13rem, 1fr));
    gap: var(--cs-s2) var(--cs-s4);
  }

  fieldset {
    display: flex;
    flex-direction: column;
    gap: var(--cs-s1);
    margin: 0;
    padding: 0;
    border: 0;
    min-width: 0;
  }

  legend {
    padding: 0;
    margin-bottom: var(--cs-s1);
  }

  label {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
  }

  .field span {
    flex: none;
    min-width: 6.5rem;
  }

  .field input,
  .field select {
    flex: 1;
    min-width: 0;
  }

  .hint {
    margin: 0 0 var(--cs-s2);
    padding: var(--cs-s1) var(--cs-s2);
    font-size: var(--cs-fs-sm);
    color: var(--cs-warning);
    background: var(--cs-warning-soft);
    border-radius: var(--cs-r2);
  }

  .extra {
    margin-top: var(--cs-s2);
  }

  .command {
    display: flex;
    align-items: center;
    gap: var(--cs-s2);
    margin-top: var(--cs-s2);
  }

  /* A span, not <code>: the doc site theme replaces every <code> on the page with a copy once it
     loads, and Svelte would then update a node that is no longer shown. */
  .command .cmd {
    flex: 1;
    min-width: 0;
    overflow-x: auto;
    white-space: nowrap;
    padding: var(--cs-s1) var(--cs-s2);
    background: var(--cs-bg-inset);
    border-radius: var(--cs-r1);
  }

  .none {
    margin: 0;
  }
</style>
