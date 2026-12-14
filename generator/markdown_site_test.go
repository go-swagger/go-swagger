// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/viper"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/funcmaps"
)

const siteFixture = "../testdata/enhancements/markdown-site/swagger.yaml"

const siteSecuritySpec = `
swagger: "2.0"
info: {title: security, version: "1"}
securityDefinitions:
  basic: {type: basic}
  key: {type: apiKey, in: header, name: X-Key}
  oauth: {type: oauth2, flow: application, tokenUrl: "https://example.com/token", scopes: {read: r, write: w}}
security: [{basic: []}]
paths:
  /inherited:
    get: {operationId: inherited, responses: {200: {description: ok}}}
  /public:
    get: {operationId: public, security: [], responses: {200: {description: ok}}}
  /combined:
    get:
      operationId: combined
      security: [{oauth: [write, read], basic: []}, {key: []}, {}]
      responses: {200: {description: ok}}
`

func TestMarkdownSite(t *testing.T) {
	t.Run("should write one page per operation and per model", func(t *testing.T) {
		pages := generateSite(t, siteFixture)

		for _, name := range []string{
			"_index.md",
			"operations/_index.md",
			"operations/pet_store/_index.md",
			"operations/pet_store/list-pets.md",
			"operations/pet-store.md",            // no tag: in no tag folder
			"operations/other_name/_index.md",    // x-go-name of the tag
			"operations/other_name/user-test.md", // first tag of the operation
			"models/_index.md",
			"models/index-2.md", // index.md would hide the other pages
			"models/pet.md",
			"models/pet-2.md",
		} {
			assert.Contains(t, pages, name)
		}
		assert.Len(t, pages, 11)

		assert.Contains(t, pages["operations/pet_store/_index.md"], "title: \"Pet Store\"\n")
		assert.Contains(t, pages["operations/other_name/_index.md"], "title: \"renamed\"\n")
	})

	t.Run("should write no tag folder with SkipTagPackages", func(t *testing.T) {
		pages := generateSite(t, siteFixture, func(g *GenOpts) { g.SkipTagPackages = true })

		assert.Contains(t, pages, "operations/list-pets.md")
		assert.Contains(t, pages, "operations/user-test.md")
		assert.NotContains(t, pages, "operations/pet_store/_index.md")
	})

	t.Run("should write only the selected tags", func(t *testing.T) {
		pages := generateSite(t, siteFixture, func(g *GenOpts) { g.Tags = []string{"renamed"} })

		assert.Contains(t, pages, "operations/other_name/user-test.md")
		assert.NotContains(t, pages, "operations/pet-store.md")
		assert.NotContains(t, pages, "operations/pet_store/_index.md")
	})

	t.Run("should escape the text of the spec for Hugo", func(t *testing.T) {
		pages := generateSite(t, siteFixture)

		index := pages["_index.md"]
		assert.Contains(t, index, `title: "Markdown site: \"hard\" cases"`)
		assert.Contains(t, index, `Hugo must print {{</* shortcode */>}}, {{%/* other "x" */%}} and an opening &#123;{< alone.`)
		assert.Contains(t, index, "```\n{{</* code */>}}\n```")

		operation := pages["operations/pet_store/list-pets.md"]
		assert.Contains(t, operation,
			"| `sort` | query | string |  | `\"asc\"` | two lines a \\| pipe (one of: `\"asc\"`, `\"a\\|b\"`) |")

		shortcode := regexp.MustCompile(`\{\{[<%].*?[>%]\}\}`)
		for name, page := range pages {
			_, body, _ := strings.Cut(strings.TrimPrefix(page, "---\n"), "---\n") // Hugo reads no shortcode in front matter
			for _, found := range shortcode.FindAllString(body, -1) {
				assert.Containsf(t, found, "/*", "%s: unescaped shortcode %s", name, found)
			}
			assert.NotContainsf(t, body, "<br", "%s: Hugo drops HTML", name)
			assert.NotContainsf(t, body, "</br", "%s: Hugo drops HTML", name)
		}
	})

	t.Run("should link a model without a page by name only", func(t *testing.T) {
		pages := generateSite(t, siteFixture)
		assert.Contains(t, pages["models/index-2.md"], "| `pages` | [][]`Time` |")
	})

	t.Run("should link the first page to the operations, the tags and the models", func(t *testing.T) {
		pages := generateSite(t, siteFixture)
		assert.Contains(t, pages["_index.md"], `## Contents

* [Operations](operations/_index.md)
  * [renamed](operations/other_name/_index.md)
  * [Pet Store](operations/pet_store/_index.md)
* [Models](models/_index.md)
`)

		pages = generateSite(t, siteFixture, func(g *GenOpts) { g.SkipTagPackages = true })
		assert.Contains(t, pages["_index.md"], "## Contents\n\n* [Operations](operations/_index.md)\n* [Models](models/_index.md)\n")
	})

	t.Run("should skip the pages that the layout does not have", func(t *testing.T) {
		layout := viper.New()
		layout.Set("layout.application", []map[string]any{
			{"name": "index", "source": "markdownSiteIndex", "target": "{{ .Target }}", "file_name": "_index.md", "skip_format": true},
		})
		pages := generateSite(t, siteFixture, func(g *GenOpts) { g.Viper = layout })
		assert.Contains(t, pages["_index.md"],
			"## Contents\n\n* [renamed](operations/other_name/_index.md)\n* [Pet Store](operations/pet_store/_index.md)\n\n")
	})

	t.Run("should render the security requirements that apply to an operation", func(t *testing.T) {
		doc := filepath.Join(t.TempDir(), "swagger.yaml")
		require.NoError(t, os.WriteFile(doc, []byte(siteSecuritySpec), readableFile))
		pages := generateSite(t, doc)

		assert.Contains(t, pages["operations/inherited.md"], "## Authentication\n\n* basic\n\n## Responses")
		assert.Contains(t, pages["operations/combined.md"],
			"## Authentication\n\nOne of:\n\n* basic and oauth (`read`, `write`)\n* key\n* no authentication\n\n## Responses")
		assert.NotContains(t, pages["operations/public.md"], "## Authentication")
	})

	t.Run("should require ForMarkdownSite", func(t *testing.T) {
		require.ErrorContains(t, GenerateMarkdownSite(nil, nil, markdownOpts(t, siteFixture, t.TempDir(), "")), "ForMarkdownSite")
	})
}

// TestMarkdownSiteLinks checks that every link between pages finds its page and its heading.
func TestMarkdownSiteLinks(t *testing.T) {
	layout := viper.New()
	layout.Set("layout.models", []map[string]any{
		{"name": "model", "source": "markdownSiteModel", "target": "{{ .Target }}/a/b/schemas", "file_name": "{{ .Name }} (model).md", "skip_format": true},
	})

	for name, configure := range map[string]func(*GenOpts){
		"attributes":  func(*GenOpts) {},
		"github":      func(g *GenOpts) { g.MarkdownAnchors = MarkdownAnchorsGitHub },
		"flat":        func(g *GenOpts) { g.SkipTagPackages = true },
		"with layout": func(g *GenOpts) { g.Viper = layout },
	} {
		for _, doc := range []string{
			siteFixture,
			"../testdata/bugs/2612/fixture-2612.yaml",
			"../testdata/enhancements/184/fixture-184.yaml",
			"../testdata/bugs/2730/2730.yaml",
		} {
			t.Run(name+"/"+filepath.Base(doc), func(t *testing.T) {
				pages := generateSite(t, doc, configure)
				headings := make(map[string]map[string]bool, len(pages))
				for page, content := range pages {
					headings[page] = siteHeadings(content)
				}

				links := 0
				for page, content := range pages {
					for _, ref := range siteRefs(content) {
						links++
						pth, anchor, _ := strings.Cut(ref, "#")
						target := page
						if pth != "" {
							file, err := url.PathUnescape(pth)
							require.NoError(t, err)
							target = path.Join(path.Dir(page), file)
						}

						if assert.Containsf(t, pages, target, "%s links to a missing page: %s", page, ref) && anchor != "" {
							assert.Truef(t, headings[target][anchor], "%s links to a missing heading: %s", page, ref)
						}
					}
				}
				assert.Greater(t, links, len(pages)/2)
			})
		}
	}
}

func TestMarkdownSiteTemplateDir(t *testing.T) {
	dir := t.TempDir()
	override := filepath.Join(dir, "markdown", "site", "link.gotmpl")
	require.NoError(t, os.MkdirAll(filepath.Dir(override), readAllDir))
	require.NoError(t, os.WriteFile(override, []byte(`[{{ .Text }}]({{ "{{%" }} relref "{{ .Ref }}" {{ "%}}" }})`), readableFile))

	pages := generateSite(t, siteFixture, func(g *GenOpts) { g.TemplateDir = dir })

	assert.Contains(t, pages["operations/pet_store/list-pets.md"], `Body: [][pet]({{% relref "../../models/pet-2.md" %}})`)
}

func TestMarkdownSiteSameURL(t *testing.T) {
	cfg := viper.New()
	cfg.Set("layout.operation_groups", []map[string]any{
		{"name": "group", "source": "markdownSiteGroup", "target": "{{ .Target }}", "file_name": "_index.md", "skip_format": true},
	})

	opts := siteOpts(t, siteFixture)
	opts.Viper = cfg
	require.ErrorContains(t, GenerateMarkdownSite(nil, nil, opts), "have the same URL")
}

func TestHugoText(t *testing.T) {
	for in, want := range map[string]string{
		"":                      "",
		"plain {{ .Template }}": "plain {{ .Template }}",
		"{{< a >}} b {{% c %}}": "{{</* a */>}} b {{%/* c */%}}",
		"{{< a\nb >}}":          "{{</* a\nb */>}}",
		"{{< alone":             "&#123;{< alone",
		"{{< a {{< b >}}":       "&#123;{< a {{</* b */>}}",
		"{{</* a */>}}":         "&#123;{</* a */>}}",
		"text\n\n":              "text",
		"{{< a %}}":             "&#123;{< a %}}",
	} {
		assert.Equalf(t, want, hugoText(in), "escaping %q", in)
	}

	assert.Equal(t, `a \| b \| c`, hugoCell("a | b\n\\| c "))
}

func siteOpts(t *testing.T, doc string) *GenOpts {
	t.Helper()

	opts := NewGenOpts(ForMarkdownSite())
	opts.Spec = doc
	opts.Target = t.TempDir()

	return opts
}

// generateSite returns the generated pages, by path relative to the target.
func generateSite(t *testing.T, doc string, configure ...func(*GenOpts)) map[string]string {
	t.Helper()

	opts := siteOpts(t, doc)
	for _, apply := range configure {
		apply(opts)
	}
	require.NoError(t, GenerateMarkdownSite(nil, nil, opts))

	pages := make(map[string]string)
	root := os.DirFS(opts.Target)
	require.NoError(t, fs.WalkDir(root, ".", func(pth string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(root, pth)
		pages[pth] = string(content)

		return err
	}))

	return pages
}

// siteRefs returns the targets of the links between pages and inside a page.
func siteRefs(content string) []string {
	links := regexp.MustCompile(`\]\(((?:[^():#\s]+\.md)?(?:#[^)]+)?)\)`)

	matches := links.FindAllStringSubmatch(content, -1)
	refs := make([]string, 0, len(matches))
	for _, match := range matches {
		if match[1] != "" {
			refs = append(refs, match[1])
		}
	}

	return refs
}

// siteHeadings returns the ids of the headings of a page, declared or taken from the text.
func siteHeadings(content string) map[string]bool {
	ids := make(map[string]bool)
	for line := range strings.Lines(content) {
		hashes, text, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok || strings.Trim(hashes, "#") != "" {
			continue
		}
		if _, id, declared := strings.Cut(text, "{#"); declared {
			ids[strings.TrimSuffix(id, "}")] = true
		} else {
			ids[funcmaps.Slugify(text)] = true
		}
	}

	return ids
}
