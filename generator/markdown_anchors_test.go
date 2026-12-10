// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/viper"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/funcmaps"
)

// TestMarkdownAnchors generates markdown in each anchors mode and checks that every internal link points at a
// heading of the document (#2612).
func TestMarkdownAnchors(t *testing.T) {
	defer discardOutput()()

	specs := []string{
		"../testdata/bugs/2612/fixture-2612.yaml",       // names that collide once slugged
		"../testdata/enhancements/184/fixture-184.yaml", // the markdown demo
		"../testdata/bugs/2730/2730.yaml",               // petstore: tags pet and user, models Pet and User
	}

	for _, mode := range []string{MarkdownAnchorsGitHub, MarkdownAnchorsAttributes} {
		for _, spec := range specs {
			t.Run(mode+"/"+filepath.Base(spec), func(t *testing.T) {
				opts := markdownOpts(t, spec, "", filepath.Join(t.TempDir(), "markdown.md"))
				opts.MarkdownAnchors = mode
				require.NoError(t, GenerateMarkdown(nil, nil, opts))

				doc, err := os.ReadFile(opts.MarkdownOutput)
				require.NoError(t, err)

				assert.NotContains(t, string(doc), "<span id=", "anchors are declared in markdown, not in HTML")

				ids, links := markdownTargets(t, string(doc), mode)
				require.NotEmpty(t, links, "the document should hold internal links")

				for _, link := range links {
					assert.Truef(t, ids[link], "link #%s points at no heading", link)
				}
			})
		}
	}

	t.Run("should read the mode from the configuration file unless a flag set it", func(t *testing.T) {
		cfg := viper.New()
		cfg.Set("markdown.anchors", MarkdownAnchorsAttributes)

		for flag, want := range map[string]string{
			"":                    MarkdownAnchorsAttributes,
			MarkdownAnchorsGitHub: MarkdownAnchorsGitHub,
		} {
			opts := markdownOpts(t, specs[0], "", filepath.Join(t.TempDir(), "markdown.md"))
			opts.Viper = cfg
			opts.MarkdownAnchors = flag
			require.NoError(t, GenerateMarkdown(nil, nil, opts))
			assert.Equal(t, want, opts.MarkdownAnchors)

			doc, err := os.ReadFile(opts.MarkdownOutput)
			require.NoError(t, err)
			assert.Equal(t, want == MarkdownAnchorsAttributes, strings.Contains(string(doc), "{#model-pet}"))
		}
	})

	t.Run("should reject an unknown mode", func(t *testing.T) {
		opts := markdownOpts(t, specs[0], "", filepath.Join(t.TempDir(), "markdown.md"))
		opts.MarkdownAnchors = "html"
		require.ErrorContains(t, GenerateMarkdown(nil, nil, opts), `invalid markdown anchors "html"`)
	})
}

var (
	mdHeading       = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*$`)
	mdHeadingAttr   = regexp.MustCompile(`\s*\{#([^}]+)\}$`)
	mdInternalLink  = regexp.MustCompile(`\]\(#([^)\s]+)\)`)
	mdInlineLink    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	mdInlineMarkers = strings.NewReplacer("*", "", "`", "")
)

// markdownTargets returns the ids of the headings of doc, and the targets of its internal links.
//
// In github mode a heading's id is the slug of its text, with "-1", "-2"… on repeats, as GitHub derives it. In
// attributes mode it is the {#id} the heading declares; a heading without one has no id.
func markdownTargets(t *testing.T, doc, mode string) (ids map[string]bool, links []string) {
	t.Helper()

	ids = make(map[string]bool)
	seen := make(map[string]int)
	inFence := false

	scanner := bufio.NewScanner(strings.NewReader(doc))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence

			continue
		}
		if inFence {
			continue
		}

		for _, m := range mdInternalLink.FindAllStringSubmatch(line, -1) {
			links = append(links, m[1])
		}

		m := mdHeading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		text := m[1]

		if mode == MarkdownAnchorsAttributes {
			if a := mdHeadingAttr.FindStringSubmatch(text); a != nil {
				require.Falsef(t, ids[a[1]], "id %q is declared twice", a[1])
				ids[a[1]] = true
			}

			continue
		}

		// the text a renderer slugs: link text instead of links, no emphasis or code markers
		text = mdInlineMarkers.Replace(mdInlineLink.ReplaceAllString(text, "$1"))
		slug := funcmaps.Slugify(text)
		id := slug
		for n := seen[slug]; ids[id]; n++ {
			id = fmt.Sprintf("%s-%d", slug, n+1)
		}
		seen[slug]++
		ids[id] = true
	}
	require.NoError(t, scanner.Err())

	return ids, links
}
