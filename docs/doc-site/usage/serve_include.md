This command serves one or several swagger specifications as JSON documents, and optionally a UI to render them.

This server publishes UI widgets `redoc` or `swaggerUI`.

These assets are downloaded from public js repos, so you need an internet connection to use them.

### Options

To serve a documentation site:

```cmd
          --base-path=                the base path to serve the spec and UI at
      -F, --flavor=[redoc|swagger]    the flavor of docs, can be swagger or redoc (default: redoc)
          --doc-url=                  override the url which takes a url query param to render the doc ui (deprecated)
          --assets-url=               override the js assets url for the given doc flavor
          --no-open                   when present won't open the browser to show the url
          --no-ui                     when present, only the swagger spec will be served
          --flatten                   when present, flatten the swagger spec before serving it
      -p, --port=                     the port to serve this site [$PORT]
          --host=                     the interface to serve this site, defaults to 0.0.0.0 (default: 0.0.0.0) [$HOST]
          --path=                     the uri path at which the docs will be served (default: docs)
          --watch                     reload the spec when its file, or with --flatten a file it references, changes
```

The command opens the docs page in your browser. If it cannot, for example in a container, it logs a warning and keeps
serving. Pass `--no-open` to skip this step.

The title of the page is the `title` in the `info` section of your spec, or of the first one if you serve several.

This will start a server with CORS enabled so that sites on other domains can load your specification document.

> **Attention**: the server only serves the main document. If your spec has `$ref`s to other files, pass `--flatten`:
> it copies the schemas they point to into `definitions`, as [`swagger flatten`](./flatten.md) does.
>
> With `--flatten`, the command logs the [diagnostics of the flattening](./flatten.md#diagnostics), at startup and on each
> reload.

#### Several specs

Pass several specs to browse them in the same page:

```cmd
swagger serve ./pets.yaml ./orders.yaml https://example.com/users.json
```

A selector at the top of the page switches from one spec to another. It works with the `redoc` and `swagger` flavors. The
name of a spec in the selector is its title and version, with the file name if several specs have the same.

The first spec is served at `/swagger.json`, and the others at `/specs/{file name}.json`: here `/specs/orders.json` and
`/specs/users.json`. If several files have the same name, the next ones get a number, such as `/specs/orders-2.json`.

To link to a spec, pass its name in the query: `/docs?urls.primaryName=Orders+1.0`.

All the options apply to all the specs: `--flavor`, `--flatten`, `--base-path`, `--watch`.

#### Reload on change

With `--watch`, the server reloads the spec when you save it. Refresh the page in the browser to see the change.

```cmd
swagger serve --watch --flatten ./api/swagger.yml
```

The server watches the files it read to build the spec: the spec file, and with `--flatten` every local file that a
`$ref` points to. Each reload reads the files again, so a `$ref` added to the spec is watched from the next save.
A reload runs `--flatten` again on the whole spec.

If the new spec does not load (for example while a file is half-edited), the server logs the error and keeps serving
the previous spec. With several specs, an error in one of them keeps the previous version of all.

`--watch` needs a local spec file: it does not work with a spec served over `http://` or `https://`. Remote files that a
`$ref` points to are not watched.

#### Flavors

##### Redoc

The swagger source code has a middleware for embedding Redoc.
So for the redoc flavor we make use of that and use it with the spec you have on disk.

We use the Redoc 3 JS bundle hosted at https://cdn.jsdelivr.net/npm/redoc@3/bundles/redoc.standalone.js

The page loads this bundle as an ES module (`<script type="module">`).
If you change it with `--assets-url`, point to a Redoc 3 bundle: with a Redoc 2 bundle, the page stays blank.

##### Swagger UI

For the swagger flavor we use the UI bundle hosted at <https://unpkg.com/swagger-ui-dist/swagger-ui-bundle.js>.

#### Your own UI

You can use your own UI by pointing it to the spec served by this command.

With `--no-ui`, the spec is served at `/swagger.json` (under `--base-path`, if set), and the command prints its URL.
With several specs, it prints the URL of each.

`--doc-url` is deprecated and ignored. To open the spec in a UI hosted elsewhere, serve it with `--no-ui` and
pass the printed URL to that UI, for example as its `?url=` query parameter.

### Example 

```cmd
swagger serve ./testdata/canary/petstore/swagger.json
```

![Screenshot](images/serve_ui.png "Redoc UI petstore")
