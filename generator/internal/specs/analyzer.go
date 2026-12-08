// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package specs

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-openapi/analysis"
	swaggererrors "github.com/go-openapi/errors"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/validate"
	"github.com/go-swagger/go-swagger/generator/internal/extensions"

	yamlv2 "gopkg.in/yaml.v2"
)

const readableFile fs.FileMode = 0o600 & fs.ModePerm

// Options configure an [Analyzer].
type Options struct {
	// Spec is the path or URL of the source specification.
	Spec string

	// FlattenOpts configure the flattening of the spec. It must not be nil.
	//
	// The [Analyzer] sets BasePath, Spec and PathLoaderWithOptions before it flattens.
	FlattenOpts *analysis.FlattenOpts

	// AcceptDefinitionsOnly adds a minimal swagger header to a spec that only holds definitions.
	AcceptDefinitionsOnly bool

	// ValidateSpec validates the spec before flattening.
	ValidateSpec bool

	// PropertiesSpecOrder adds an x-order extension to every property, in the order of the YAML document.
	PropertiesSpecOrder bool

	// Rooted confines local $ref resolution to this directory, when not empty.
	Rooted string

	// Restricted refuses remote $ref resolution to loopback, private and link-local addresses.
	Restricted bool
}

// Analyzer loads, validates and flattens the source spec into a document ready for code generation.
type Analyzer struct {
	Options

	loader loads.DocLoader
}

// NewAnalyzer builds an [Analyzer] for the spec in opts.
func NewAnalyzer(opts Options) *Analyzer {
	return &Analyzer{
		Options: opts,
	}
}

// ValidateAndFlatten loads the spec, validates it when ValidateSpec is set, and flattens it.
func (g *Analyzer) ValidateAndFlatten() (*loads.Document, error) {
	// Set options for the spec loader.
	//
	// This allows to confine the global loader chain so that validation, flattening and expansion resolve every
	// transitive $ref under the same Restricted/Rooted restrictions, not just the initial load.
	g.setLoaderOptions()

	// Load spec document
	specDoc, err := loads.Spec(g.Spec, loads.WithDocLoader(g.loader))
	if err != nil {
		return nil, err
	}

	// If accepts definitions only, add dummy swagger header to pass validation
	if g.AcceptDefinitionsOnly {
		specDoc, err = applyDefaultSwagger(specDoc)
		if err != nil {
			return nil, err
		}
	}

	// Validate if needed
	//
	// NOTE: since v0.26.4, [validate.Spec] no longer mutates silently the spec.
	if g.ValidateSpec {
		log.Printf("validating spec %v", g.Spec)
		validationErrors := validate.Spec(specDoc, strfmt.Default, validate.WithPathLoader(g.loader))
		if validationErrors != nil {
			var b strings.Builder

			fmt.Fprintf(&b,
				"The swagger spec at %q is invalid against the swagger specification %s. See errors :\n",
				g.Spec, specDoc.Version(),
			)

			if cerr, ok := errors.AsType[*swaggererrors.CompositeError](validationErrors); ok {
				for _, desc := range cerr.Errors {
					fmt.Fprintf(&b, "- %s\n", desc)
				}
			}

			return nil, errors.New(b.String())
		}
	}

	// Flatten spec
	//
	// Some preprocessing is required before codegen.
	//
	// This ensures at least that $ref's in the spec document are canonical,
	// i.e all $ref are local to this file and point to some uniquely named definition.
	//
	// Default option is to ensure minimal flattening of $ref, bundling remote $refs and relocating arbitrary JSON
	// pointers as definitions.
	// This preprocessing may introduce duplicate names (e.g. remote $ref with same name). In this case, a definition
	// suffixed with "OAIGen" is produced.
	//
	// Full flattening option farther transforms the spec by moving every complex object (e.g. with some properties)
	// as a standalone definition.
	//
	// Eventually, an "expand spec" option is available. It is essentially useful for testing purposes.
	//
	// NOTE(fredbi): spec expansion may produce some unsupported constructs and is not yet protected against the
	// following cases:
	//  - polymorphic types generation may fail with expansion (expand destructs the reuse intent of the $ref in allOf)
	//  - name duplicates may occur and result in compilation failures
	//
	// The right place to fix these shortcomings is go-openapi/analysis.

	g.FlattenOpts.BasePath = specDoc.SpecFilePath()
	g.FlattenOpts.Spec = analysis.New(specDoc.Spec())
	g.FlattenOpts.PathLoaderWithOptions = g.loader

	g.printFlattenOpts()

	if err = analysis.Flatten(*g.FlattenOpts); err != nil {
		return nil, err
	}

	if g.FlattenOpts.Expand {
		// for a similar reason as the one mentioned above for validate, schema expansion alters the internal doc cache in the spec.
		// This nasty bug (in spec expander) affects circular references.
		// So we need to reload the spec from a clone.
		//
		// Notice that since the spec inside the document has been modified, we should ensure that Pristine refreshes its row root document.
		specDoc = specDoc.Pristine()
	}

	// yields the preprocessed spec document
	return specDoc, nil
}

// Analyze runs [Analyzer.ValidateAndFlatten] and analyzes the resulting spec.
func (g *Analyzer) Analyze() (*loads.Document, *analysis.Spec, error) {
	// load, validate and flatten
	specDoc, err := g.ValidateAndFlatten()
	if err != nil {
		return nil, nil, err
	}

	// analyze the spec
	analyzed := analysis.New(specDoc.Spec())

	return specDoc, analyzed, nil
}

func (g *Analyzer) printFlattenOpts() {
	var preprocessingOption string
	switch {
	case g.FlattenOpts.Expand:
		preprocessingOption = "expand"
	case g.FlattenOpts.Minimal:
		preprocessingOption = "minimal flattening"
	default:
		preprocessingOption = "full flattening"
	}
	log.Printf("preprocessing spec with option:  %s", preprocessingOption)
}

// setLoaderOptions builds the document loader used for spec loading, validation and flattening.
// The default (no Restricted/Rooted flags) is an unrestricted YAML/JSON loader.
//
// With PropertiesSpecOrder, the loader adds x-order extensions to every document it loads: the root spec and every
// document reached by a $ref, local or remote.
//
// With the Restricted/Rooted flags, the loader confines every load — the initial root document and
// every transitive $ref resolved afterwards — to the same restrictions. The confined loader is
// threaded explicitly into each stage that resolves references:
//
//   - loads.Spec via [loads.WithDocLoader];
//   - go-openapi/validate via validate.WithPathLoader;
//   - go-openapi/analysis (flatten/expand) via FlattenOpts.PathLoaderWithOptions.
//
// NOTE(maintainers): this replaces the earlier approach of mutating the package-global spec loader chain (loads.SetLoaders):
// threading the loader per call is explicit, has no global side effects and is safe for concurrent code generation.
// The security options are baked into the loader (appended last so they win over any call-time options),
// so confinement holds even when a downstream stage invokes the loader with no options of its own.
func (g *Analyzer) setLoaderOptions() {
	loadOptions := g.securityOptions()

	// wrap a base loader so the security options are always applied, appended after any call-time
	// options so they take precedence (loading options are last-wins).
	yamlDoc, jsonDoc := loading.YAMLDoc, loading.JSONDoc
	if g.PropertiesSpecOrder {
		yamlDoc, jsonDoc = orderedDoc, orderedDoc
	}
	yamlLoader := loads.NewDocLoaderWithMatch(loads.LoaderWithOptions(yamlDoc, loadOptions...), loading.YAMLMatcher)
	jsonLoader := loads.NewDocLoaderWithMatch(loads.LoaderWithOptions(jsonDoc, loadOptions...), nil) // JSON catch-all fallback

	g.loader = loads.LoaderChain(yamlLoader, jsonLoader)
}

// inject secure options for spec loading.
func (g *Analyzer) securityOptions() []loading.Option {
	const securityOptions = 2
	loadingOptions := make([]loading.Option, 0, securityOptions)
	if g.Rooted != "" {
		// local $ref contained within "Rooted"
		loadingOptions = append(loadingOptions, loading.WithRoot(g.Rooted))
	}

	if g.Restricted {
		// remote $ref pass the default restricted client in swag/loadin
		loadingOptions = append(loadingOptions, loading.WithHTTPClient(loads.RestrictedHTTPClient()))
	}

	return loadingOptions
}

// orderedDoc loads a YAML or JSON document like [loading.YAMLDoc], and adds x-order extensions to its properties.
//
// It parses JSON as YAML, which keeps the order of keys.
func orderedDoc(path string, opts ...loading.Option) (json.RawMessage, error) {
	data, err := loading.LoadFromFileOrHTTP(path, opts...)
	if err != nil {
		return nil, err
	}

	ordered, err := addXOrder(data)
	if err != nil {
		return nil, fmt.Errorf("could not add x-order to %q: %w", path, err)
	}

	yamlDoc, err := yamlutils.BytesToYAMLDoc(ordered)
	if err != nil {
		return nil, err
	}

	return yamlutils.YAMLToJSON(yamlDoc)
}

// WithAutoXOrder amends the spec to specify property order as they appear
// in the spec. It writes the amended spec as YAML, also for a JSON spec.
//
// It writes the amended spec to a temporary file and returns its path.
func WithAutoXOrder(specPath string) string {
	data, err := loading.LoadFromFileOrHTTP(specPath)
	if err != nil {
		panic(fmt.Errorf("could not load YAML doc for %q: %w", specPath, err))
	}

	out, err := addXOrder(data)
	if err != nil {
		panic(err)
	}

	tmpDir, err := os.MkdirTemp("", "go-swagger-")
	if err != nil {
		panic(fmt.Errorf("could not create temporary directory: %w", err))
	}

	tmpFile := filepath.Join(tmpDir, filepath.Base(specPath))
	if err := os.WriteFile(tmpFile, out, readableFile); err != nil {
		panic(fmt.Errorf("could not write temporary file %q: %w", tmpFile, err))
	}

	return tmpFile
}

// addXOrder sets an x-order extension on every property of the YAML or JSON document in data, to its position in the
// document, and returns the amended document.
//
// It walks the properties at the root of the document and in definitions, and recurses into properties of type
// object.
//
//nolint:gocognit // TODO(fredbi): refactor
func addXOrder(data []byte) ([]byte, error) {
	lookFor := func(ele any, key string) (yamlv2.MapSlice, bool) {
		if slice, ok := ele.(yamlv2.MapSlice); ok {
			for _, v := range slice {
				if v.Key == key {
					if slice, ok := v.Value.(yamlv2.MapSlice); ok {
						return slice, ok
					}
				}
			}
		}
		return nil, false
	}

	var walk func(any)
	walk = func(element any) {
		if props, ok := lookFor(element, "properties"); ok {
			for i, prop := range props {
				if pSlice, ok := prop.Value.(yamlv2.MapSlice); ok {
					isObject := false
					xOrderIndex := -1 // find if x-order already exists

					for i, v := range pSlice {
						if v.Key == "type" && v.Value == "object" {
							isObject = true
						}
						if v.Key == extensions.Order {
							xOrderIndex = i
							break
						}
					}

					if xOrderIndex > -1 { // override existing x-order
						pSlice[xOrderIndex] = yamlv2.MapItem{Key: extensions.Order, Value: i}
					} else { // append new x-order
						pSlice = append(pSlice, yamlv2.MapItem{Key: extensions.Order, Value: i})
					}
					prop.Value = pSlice
					props[i] = prop

					if isObject {
						walk(pSlice)
					}
				}
			}
		}
	}

	yamlDoc, err := bytesToYAMLv2Doc(data)
	if err != nil {
		return nil, fmt.Errorf("could not convert YAML doc: %w", err)
	}

	if defs, ok := lookFor(yamlDoc, "definitions"); ok {
		for _, def := range defs {
			walk(def.Value)
		}
	}

	walk(yamlDoc)

	out, err := yamlv2.Marshal(yamlDoc)
	if err != nil {
		return nil, fmt.Errorf("could not marshal yaml doc: %w", err)
	}

	return out, nil
}

func bytesToYAMLv2Doc(data []byte) (any, error) {
	var canary map[any]any // validate this is an object and not a different type
	if err := yamlv2.Unmarshal(data, &canary); err != nil {
		return nil, err
	}

	var document yamlv2.MapSlice // preserve order that is present in the document
	if err := yamlv2.Unmarshal(data, &document); err != nil {
		return nil, err
	}

	return document, nil
}

func applyDefaultSwagger(doc *loads.Document) (*loads.Document, error) {
	// bake a minimal swagger spec to pass validation
	swspec := doc.Spec()
	if swspec.Swagger == "" {
		swspec.Swagger = "2.0"
	}
	if swspec.Info == nil {
		info := new(spec.Info)
		info.Version = "0.0.0"
		info.Title = "minimal"
		swspec.Info = info
	}
	if swspec.Paths == nil {
		swspec.Paths = &spec.Paths{}
	}
	// rewrite the document with the new addition
	jazon, err := json.Marshal(swspec)
	if err != nil {
		return nil, err
	}

	return loads.Analyzed(jazon, swspec.Swagger)
}
