This command writes a folder of markdown pages that [Hugo](https://gohugo.io) can build. To get a single document, use
[generate markdown](generate_markdown.md).

### Example

```cmd
swagger generate markdown site --target ./content/api --ensure-target testdata/canary/petstore/swagger.json
```

```
content/api/
  _index.md                  the API: description, base URL, media types, authentication
  operations/
    _index.md                all operations
    pet/
      _index.md              the operations with the tag "pet"
      add-pet.md             one page per operation
  models/
    _index.md                all models
    pet.md                   one page per model
```

The pages hold plain markdown and front matter. They need no theme in particular, and you may add them to an existing site: the
command writes no layout and no Hugo configuration.

An operation goes in the folder of its first tag, or directly in `operations` when it has no tag. The options that select operations
and models work as they do for code: `--tags`, `--skip-tag-packages` (no tag folders), `--operation` and `--model`.

{{% callout style="note" %}}
The command does not delete pages. When you remove an operation or a model from your spec, empty the folder before you generate.
{{% /callout %}}

{{% callout style="note" %}}
Hugo drops the HTML tags that your descriptions may hold. To keep them, set `markup.goldmark.renderer.unsafe: true`
in the configuration of your site.
{{% /callout %}}

### Links between pages

Pages link to each other by file, such as `[Pet](../../models/pet.md)`. These links also work on GitHub and in editors.

Hugo v0.171 and later turns them into the URLs of the pages. So do some themes with older versions, such as
[Relearn](https://mcshelby.github.io/hugo-theme-relearn/). With Hugo v0.148 to v0.170 and a theme that does not handle links, they are
dead in the built site, without a warning. Add this to `hugo.yaml`:

```yaml
markup:
  goldmark:
    renderHooks:
      link:
        useEmbedded: fallback
```

With `fallback`, Hugo resolves the links only when the theme does not. Before v0.148, set `enableDefault: true` instead.

### Use your own templates

Each page comes from a template of
[`markdown/site`](https://github.com/go-swagger/go-swagger/blob/master/generator/templates/markdown/site). To change one, copy it to the
same path in a directory of your own, edit it, and pass the directory with `--template-dir`.

| Template | Renders |
|---|---|
| `index`, `operations`, `models` | the index pages |
| `group`, `operation`, `model` | the page of a tag, of an operation, of a model |
| `frontmatter` | the front matter of every page |
| `contents` | the links of the first page to the operations, the tags and the models |
| `link` | every link between pages |
| `heading` | the headings that links point at |
| `parameters`, `response`, `schema`, `type` | parts of the pages |

Page templates receive a [`GenPage`](https://pkg.go.dev/github.com/go-swagger/go-swagger/generator#GenPage). These functions help:

| Function | Returns |
|---|---|
| `pageRef "model" "Pet"` | the target of a link from the current page, or nothing when the model has no page. Takes a Go type name |
| `pageRef "operation" "addPet"` | the same for an operation |
| `pageRef "tag" "pet"` | the same for the page of a tag. Takes the name of an operation group |
| `pageRef "page" "models"` | the same for an index page: `index`, `operations`, `models`, or the name of an `application` entry of your layout |
| `hugoText` | a text of the spec, with Hugo shortcodes escaped |
| `hugoCell` | the same for the cell of a table: on one line, with pipes escaped |

For example, this `markdown/site/link.gotmpl` uses the `relref` shortcode. Hugo then resolves the links without any setting, and
the build fails on a dead link:

```
[{{ hugoCell .Text }}]({{ "{{%/*" }} relref "{{ .Ref }}" {{ "*/%}}" }})
```

To change the folders and the file names, use the `layout` of a [configuration file](init_config.md). Links follow.
