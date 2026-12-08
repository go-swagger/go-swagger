<script lang="ts">
  // What the playground does, and what the keys do. A native <dialog> with showModal(): focus trap,
  // Escape and backdrop come from the platform.

  let dialog: HTMLDialogElement | null = $state(null);

  export function open() {
    dialog?.showModal();
  }
</script>

<button
  class="cs-btn-quiet mark"
  onclick={() => dialog?.showModal()}
  aria-label="About the playground"
  title="About the playground"
>?</button>

<dialog bind:this={dialog} class="sheet">
  <header>
    <h2>The go-swagger playground</h2>
    <button class="cs-btn-quiet" onclick={() => dialog?.close()} aria-label="Close">×</button>
  </header>

  <div class="cs-scroll body">
    <p class="prose">
      Edit the spec on the left, pick an action and options, and read the generated code on the right.
      Each change runs <code>swagger generate</code> again after a short pause. The options panel shows
      the command that gives the same result on your machine.
    </p>

    <h3>Compare two runs</h3>
    <p class="prose">
      <strong>Pin as A</strong> keeps the current output. Every later run is compared with it: tick an option, edit
      an <code>x-</code> extension, or switch from Models to Server, and the output pane opens the first file that
      changed, as a diff. The crumb lists the changed, added and removed files. <strong>Unpin</strong> ends the
      comparison.
    </p>

    <h3>Share</h3>
    <p class="prose">
      <strong>Share</strong> copies a link holding the spec and the options, and A as well when one is pinned. The
      link keeps everything after the <code>#</code>, which browsers never send to a server. A preset travels as
      its name; an edited spec travels compressed, up to 16 KB.
    </p>

    <h3>Does it build?</h3>
    <p class="prose">
      After each generation, the playground type-checks the generated packages against the real
      go-openapi packages, as <code>go build</code> would. The status bar shows
      <span class="cs-pill cs-pill-success">✓ builds</span> or
      <span class="cs-pill cs-pill-error">✗ does not build</span>, and each type error opens its file at the
      line. When the spec names a Go package through <code>x-go-type</code>, the playground has no types
      for it: files importing it are listed as not checked.
    </p>

    <h3>Limits</h3>
    <ul class="prose">
      <li>One spec document. A <code>$ref</code> to another file or to a URL does not load: go-swagger runs
        here with no network and no other file.</li>
      <li>No custom templates and no config file: <code>--template-dir</code> and <code>--config-file</code> name
        files, and the playground only has your spec. The contributed stratoscale templates work, for the server
        and the client: pick them under Options, API, Templates.</li>
      <li>External types are generated but not checked. An <code>x-go-type</code> may import any package, and the
        generated code refers to it as written. The build check only has the types of the standard library and
        go-openapi: files importing another package are listed as not checked, and an error in them goes
        unseen.</li>
      <li>The playground runs the go-swagger of the doc site build, which may be newer than your release.</li>
      <li><code>--parallel</code> works (type it under More flags) but brings no speedup: Go on WebAssembly runs on a
        single thread.</li>
    </ul>

    <p class="privacy">
      Your spec never leaves your browser. There is no server: go-swagger is compiled to WebAssembly and
      runs in this tab.
    </p>

    <h3>Keys</h3>
    <table>
      <tbody>
        <tr><td><kbd>↑</kbd> <kbd>↓</kbd> <kbd>Home</kbd> <kbd>End</kbd> <kbd>PgUp</kbd> <kbd>PgDn</kbd></td>
          <td>move in the file tree or the diagnostics</td></tr>
        <tr><td><kbd>→</kbd> <kbd>←</kbd></td><td>open / close a directory in the file tree</td></tr>
        <tr><td><kbd>Enter</kbd></td><td>open a file, or go to a diagnostic's line</td></tr>
        <tr><td><kbd>Esc</kbd></td><td>close this</td></tr>
      </tbody>
    </table>
  </div>
</dialog>

<style>
  .mark {
    width: 1.85rem;
    padding: 0;
    justify-content: center;
    font-size: var(--cs-fs-lg);
  }

  /* The dialog is a descendant of the shell, so the tokens inherit and the theme follows. What does
     NOT inherit is anything the host page sets on an element directly: our styles are unlayered and
     win on specificity, but only for properties we actually state. Hence the colours below, which
     look redundant and are the difference between readable and not. */
  .sheet {
    width: min(42rem, 92vw);
    max-height: 85vh;
    padding: 0;
    color: var(--cs-fg);
    background: var(--cs-bg-raised);
    border: 1px solid var(--cs-line-strong);
    border-radius: var(--cs-r3);
    box-shadow: var(--cs-shadow-2);
  }

  .sheet::backdrop {
    background: #0008;
  }

  header {
    display: flex;
    align-items: center;
    padding: var(--cs-s3) var(--cs-s4);
    border-bottom: 1px solid var(--cs-line);
  }

  h2 {
    flex: 1;
    font-size: var(--cs-fs-lg);
    color: var(--cs-fg);
  }

  h3 {
    margin: var(--cs-s5) 0 var(--cs-s2);
    font-size: var(--cs-fs-md);
    color: var(--cs-fg);
  }

  .body {
    padding: var(--cs-s4);
    overflow: auto;
    max-height: calc(85vh - 3.5rem);
  }

  /* Full-strength ink, not muted. This is the explanation somebody opened the panel to read, so it
     is the content rather than an aside, and muting it only made it harder to read. */
  .prose {
    font-size: var(--cs-fs-sm);
    line-height: 1.55;
    color: var(--cs-fg);
  }

  code {
    padding: 0 2px;
    color: var(--cs-fg);
    background: var(--cs-bg-inset);
    border-radius: var(--cs-r1);
  }

  .privacy {
    margin-top: var(--cs-s4);
    padding: var(--cs-s3);
    font-size: var(--cs-fs-sm);
    color: var(--cs-fg);
    background: var(--cs-accent-soft);
    border-radius: var(--cs-r2);
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-size: var(--cs-fs-sm);
  }

  td {
    padding: var(--cs-s1) var(--cs-s2) var(--cs-s1) 0;
    vertical-align: baseline;
    color: var(--cs-fg);
  }

  td:first-child {
    white-space: nowrap;
    width: 1%;
  }

  /* The key caps. Their colour was the one thing left unstated, so a doc-site theme's own kbd rule
     supplied it - a light foreground meant for a dark page, on the light box drawn here. */
  kbd {
    display: inline-block;
    padding: 0 4px;
    font-family: var(--cs-font-mono);
    font-size: var(--cs-fs-xs);
    font-weight: 600;
    color: var(--cs-fg);
    background: var(--cs-bg-inset);
    border: 1px solid var(--cs-line-strong);
    border-bottom-width: 2px;
    border-radius: var(--cs-r1);
    box-shadow: none;
    text-align: center;
    line-height: 1.5;
    top: 0;
  }
</style>
