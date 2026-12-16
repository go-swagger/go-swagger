<script lang="ts">
  import { Help } from '@go-openapi/playground/components';

  // What the playground does, and what the keys do. The library's Help draws the button and the
  // dialog; the text is go-swagger's own.
</script>

<Help title="The go-swagger playground">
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
    <span class="pg-pill pg-pill-success">✓ builds</span> or
    <span class="pg-pill pg-pill-error">✗ does not build</span>, and each type error opens its file at the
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
</Help>

<style>
  ul.prose {
    margin: 0;
    padding-left: var(--pg-s5);
    font-size: var(--pg-fs-sm);
    line-height: 1.55;
  }

  ul.prose li + li {
    margin-top: var(--pg-s1);
  }
</style>
