This is a command to generate a markdown document from a swagger spec.

The generated doc is no substitute for advanced swagger documentation tools such as `swaggerUI` or `redoc`:
it provides a simple static documentation for your API.

The spec is canonicalized just like for code generation: the generated markdown represents
operations and models just like your generated code sees them.

The spec is flattened to be rendered as a self-contained document and all complex inlined models are
defined as standalone models (documented as "inlined schemas").

Known limitations:
* validations are not rendered, for the sake of brevity

### Example

```cmd
swagger generate markdown --output petstore.md testdata/canary/petstore/swagger.json
```

See [the rendered markdown](markdown/petstore.md).

### Anchors

Every model, operation and response gets a heading that links point at. `--markdown-anchors` sets how the heading
declares its id. Choose the mode that suits the renderer of your markdown.

| Mode | Heading | Renderers |
|---|---|---|
| `github` (default) | `### Model: OwnerInfo` | GitHub, GitLab, VS Code, Hugo, and any renderer that derives ids from the heading text like GitHub does |
| `attributes` | `### Owner.Info {#model-ownerinfo}` | Hugo, Pandoc, kramdown (Jekyll), MkDocs with `attr_list`, markdown-it-attrs |

The ids are the same in both modes: `#model-ownerinfo`, `#operation-petslist`, `#petslist-200`,
`#petslist-200-schema`.

- In `github` mode, the heading of a link target holds a label and the go name: `Model: OwnerInfo`,
  `Operation: PetsList`, `PetsList 200`. The renderer derives the id from that text. The spec name, the summary and
  the description follow on the next line.
- In `attributes` mode, headings keep the spec name and the summary, and declare their id explicitly. A renderer that
  does not support heading attributes shows `{#...}` as text: use `github` mode for it.

Hugo reads heading attributes unless `markup.goldmark.parser.attribute.title` is turned off.

You may also set the mode in the [configuration file](init_config.md):

```yaml
markdown:
  anchors: attributes
```

The `--markdown-anchors` flag wins over the configuration file.

{{% callout style="info" title="Changed in v0.38.0" %}}
Before v0.38.0, headings declared their ids with `<span id="...">` HTML tags, which renderers that strip raw HTML
dropped: links pointed at no heading. Ids have changed: `#add-pet` is now `#operation-addpet`, and `#pet` is now
`#model-pet`.
{{% /callout %}}

