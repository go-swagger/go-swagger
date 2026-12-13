### Options

`generate spec` scans Go packages with [codescan](https://go-openapi.github.io/codescan/). Each flag below sets one codescan option,
named at the end of the entry; follow the link for details and examples.
See also the [spec generation use case](../use-cases/specgen/_index.md).

The positional arguments are package patterns, as for `go build` (default: `./...`).

#### Input and output

* `-w`, `--work-dir`: the directory the package patterns and the Go module are resolved from (default: `.`).
  <br>codescan: [`WorkDir`](https://go-openapi.github.io/codescan/usage/options-reference/)
* `-t`, `--tags`: Go build tags to enable while loading packages, so that files guarded by these tags are scanned.
  <br>codescan: [`BuildTags`](https://go-openapi.github.io/codescan/shaping-the-output/scope-and-discovery/build-tags/)
* `-i`, `--input`: a spec file to merge the scan into. Its definitions are kept as they are, even with `--prune`.
  <br>codescan: [`InputSpec`](https://go-openapi.github.io/codescan/shaping-the-output/scope-and-discovery/overlaying-a-spec/)
* `-o`, `--output`: the file to write (default: the standard output).
* `--format=[json|yaml]`: the format of the output (default: `json`).
* `--compact`: write JSON on a single line, without indentation.

#### What gets scanned

* `-c`, `--include`: scan only the packages that match this pattern (repeat for several).
  <br>codescan: [`Include`](https://go-openapi.github.io/codescan/shaping-the-output/scope-and-discovery/scoping-the-scan/)
* `-x`, `--exclude`: skip the packages that match this pattern (repeat for several). Applied after `--include`.
  <br>codescan: [`Exclude`](https://go-openapi.github.io/codescan/shaping-the-output/scope-and-discovery/scoping-the-scan/)
* `--include-tag`: keep only the routes that carry this swagger tag (repeat for several).
  <br>codescan: [`IncludeTags`](https://go-openapi.github.io/codescan/usage/options-reference/)
* `--exclude-tag`: drop the routes that carry this swagger tag (repeat for several).
  <br>codescan: [`ExcludeTags`](https://go-openapi.github.io/codescan/usage/options-reference/)
* `--exclude-deps`: skip the types that come from other modules, and scan only the packages of your own module.
  <br>codescan: [`ExcludeDeps`](https://go-openapi.github.io/codescan/usage/options-reference/)
* `-m`, `--scan-models`: add a definition for every type annotated with `swagger:model`, even when no route uses it.
  Without this flag, only the types reached from a route, parameter or response are emitted.
  <br>codescan: [`ScanModels`](https://go-openapi.github.io/codescan/shaping-the-output/scope-and-discovery/type-discovery/)
* `--prune`: with `--scan-models`, drop the definitions that no path, shared parameter, shared response or `--input`
  definition refers to, directly or not. It has no effect without `--scan-models`.
  <br>codescan: [`PruneUnusedModels`](https://go-openapi.github.io/codescan/shaping-the-output/scope-and-discovery/pruning-unused-models/)

#### Names and references

* `--name-from-tag`: the struct tag that names a property, parameter or header (repeat for several, in order of
  preference; default: `json`). The first tag that gives a name wins, for instance `--name-from-tag form --name-from-tag json`.
  The `json` tag still decides `omitempty`, `string` and `-`.
  <br>codescan: [`NameFromTags`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/naming-from-tags/)
* `--skip-jsonify-methods`: name the properties built from interface methods exactly as the methods (`CreatedAt`).
  By default they are converted to JSON names (`createdAt`). Struct fields are not affected.
  <br>codescan: [`SkipJSONifyInterfaceMethods`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/interface-method-names/)
* `-r`, `--ref-aliases`: render a Go type alias as a `$ref` to its own definition, instead of copying the aliased type inline.
  <br>codescan: [`RefAliases`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/alias-rendering/)
* `--transparent-aliases`: never create a definition for a type alias: the alias is replaced by the aliased type everywhere.
  <br>codescan: [`TransparentAliases`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/alias-rendering/)
* `--default-allof-embeds`: render a plain embedded struct (no `json` tag, no `swagger:allOf`) as a member of an `allOf`,
  with the fields of the embedding struct in a second member. By default, the embedded fields are copied into the
  embedding struct.
  <br>codescan: [`DefaultAllOfForEmbeds`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/composing-embeds-with-allof/)
* `--name-concat-budget`: a score between 0 and 1 that caps the length of the names codescan builds when two types of
  different packages have the same name (0 selects the default, 0.65). codescan prefixes the colliding names with package
  path segments; a lower value accepts shorter, more readable names only.
  <br>codescan: [`NameConcatBudget`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/resolving-name-conflicts/)
* `--emit-hierarchical-defs`: when the prefixed name scores above `--name-concat-budget`, nest the definition under its
  package (`#/definitions/<pkg>/<Name>`) instead of using the long flat name.
  <br>codescan: [`EmitHierarchicalNames`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/resolving-name-conflicts/)
* `--title-case-caps-runs`: title-case a word written in upper case that is not a known initialism, where codescan
  builds a name: a definition prefixed with its package (`APIAcmeChallengeType` instead of `APIACMEChallengeType`) and
  the JSON name of an interface method (`getAcme` instead of `getACME`). Type names with no collision, JSON tags and
  `swagger:name` never change. `swagger generate model` and the other code generators take the same flag.
  <br>codescan: [`TitleCaseCapsRuns`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/resolving-name-conflicts/#words-in-upper-case)
* `--allow-desc-with-ref`: write the description and the `x-*` extensions of a field next to its `$ref`
  (`{$ref, description}`), instead of wrapping the `$ref` in an `allOf`.
  <br>codescan: [`EmitRefSiblings`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/descriptions-beside-a-ref/)
* `--enable-allof-compounding`: when a field with a `$ref` also has validations or a description, wrap the `$ref` in an
  `allOf` that keeps them. By default, `generate spec` drops them and emits a diagnostic for each one. This is the
  opposite of the codescan default.
  <br>codescan: [`SkipAllOfCompounding`](https://go-openapi.github.io/codescan/shaping-the-output/names-and-refs/descriptions-beside-a-ref/) (set to the negation of this flag)

#### Titles and descriptions

* `--single-line-comment-desc`: put a one-line doc comment in `description`. By default it goes to `title`
  (or `summary` for an operation). Comments of several lines keep the title and description split.
  <br>codescan: [`SingleLineCommentAsDescription`](https://go-openapi.github.io/codescan/shaping-the-output/titles-and-descriptions/single-line-comments/)
* `--after-decl-comments`: also read swagger annotations inside a struct body and in the trailing comment of an alias,
  so they stay out of the godoc.
  <br>codescan: [`AfterDeclComments`](https://go-openapi.github.io/codescan/shaping-the-output/titles-and-descriptions/keeping-annotations-out-of-the-godoc/)
* `--clean-godoc`: remove the godoc link syntax (`[Name]`, `[text]: url` lines) from the titles and descriptions taken
  from Go doc comments.
  <br>codescan: [`CleanGoDoc`](https://go-openapi.github.io/codescan/shaping-the-output/titles-and-descriptions/cleaning-godoc-doc-links/)

#### Types and extensions

* `-n`, `--nullable-pointers`: add `x-nullable: true` to fields of pointer type that have no `omitempty`.
  <br>codescan: [`SetXNullableForPointers`](https://go-openapi.github.io/codescan/shaping-the-output/field-types-and-formats/nullable-pointers/)
* `--skip-extensions`: write no `x-go-*` extension. Setting `SWAGGER_GENERATE_EXTENSION=false` in the environment does the same.
  <br>codescan: [`SkipExtensions`](https://go-openapi.github.io/codescan/shaping-the-output/field-types-and-formats/vendor-extensions/)
* `--emit-x-go-type`: add an `x-go-type` extension to every definition, with the full path of the Go type it comes
  from. go-swagger uses it to generate code that reuses your types. Ignored with `--skip-extensions`.
  <br>codescan: [`EmitXGoType`](https://go-openapi.github.io/codescan/shaping-the-output/field-types-and-formats/vendor-extensions/)
* `--skip-enum-desc`: keep the list of enum constant names out of the `description`. The list is still written in
  the `x-go-enum-desc` extension, unless `--skip-extensions` is set.
  <br>codescan: [`SkipEnumDescriptions`](https://go-openapi.github.io/codescan/usage/options-reference/)

#### Required fields and validations

* `--infer-required`: make a struct field required when nothing lets its key be missing. A field stays optional if it is
  a pointer, if its `json` tag has `omitempty` or `omitzero`, or if its comment sets `x-nullable: true`, `readOnly: true` or a
  `default:`. A `required:` line in the comment always wins. By default, only that line makes a field required.
  <br>codescan: [`InferRequired`](https://go-openapi.github.io/codescan/shaping-the-output/field-types-and-formats/inferring-required-fields/)
* `--validation-tags`: the struct tags to read as [go-playground/validator](https://github.com/go-playground/validator)
  rules: `binding` for gin, `validate`, or both (`--validation-tags binding,validate`, or repeat the flag).
  For instance, `validate:"required,min=3"` on a string field makes it required, with `minLength: 3`. An annotation in the comment wins over a
  tag. Rules with no Swagger 2.0 equivalent are skipped.
  <br>codescan: [`ValidationTags`](https://go-openapi.github.io/codescan/shaping-the-output/field-types-and-formats/validations-from-struct-tags/)

#### Diagnostics

codescan reports errors, warnings and hints about your annotations on the standard error.

* `--min-severity`: the lowest severity shown, from lowest to highest `hint`, `info`, `warning`, `error`. The default,
  `info`, shows warnings and errors: codescan reports no info. Use `--min-severity=hint` to see the hints.
* `--colorized`: color the diagnostics.
* `-q`, `--quiet`: write no diagnostics. An error that stops the scan is still printed. The global `-q` and
  `--log-output` apply to the diagnostics too.

### Example

```
swagger generate spec --work-dir=./testdata/goparsing/spec .
```

```json
{
  "consumes": [
    "application/json"
  ],
  "produces": [
    "application/json"
  ],
  "schemes": [
    "https"
  ],
  "swagger": "2.0",
  "info": {
    "description": "the purpose of this application is to provide an application\nthat is using plain go code to define an API",
    "title": "API.",
    "version": "0.0.1"
  },
  "host": "localhost",
  "paths": {
    "/admin/bookings/": {
      "get": {
        "consumes": [
          "application/json"
        ],
        "produces": [
          "application/json"
        ],
        "schemes": [
          "http",
          "https"
        ],
        "tags": [
          "booking"
        ],
        "summary": "Bookings lists all the appointments that have been made on the site.",
        "operationId": "Bookings",
        "deprecated": true,
        "responses": {
          "200": {
            "$ref": "#/responses/BookingResponse"
          }
        }
      }
    }
  },
  "definitions": {
    "Booking": {
      "description": "A Booking in the system",
      "type": "object",
      "required": [
        "id",
        "Subject"
      ],
      "properties": {
        "Subject": {
          "description": "Subject the subject of this booking",
          "type": "string"
        },
        "id": {
          "description": "ID the id of the booking",
          "type": "integer",
          "format": "int64",
          "x-go-name": "ID",
          "readOnly": true
        }
      },
      "x-go-package": "github.com/go-swagger/scan-repo-boundary/makeplans"
    },
    "Customer": {
      "type": "object",
      "title": "Customer of the site.",
      "properties": {
        "name": {
          "type": "string",
          "x-go-name": "Name"
        }
      },
      "x-go-package": "github.com/go-swagger/go-swagger/testdata/goparsing/spec"
    },
    "DateRange": {
      "description": "DateRange represents a scheduled appointments time\nDateRange should be in definitions since it's being used in a response",
      "type": "object",
      "properties": {
        "end": {
          "type": "string",
          "x-go-name": "End"
        },
        "start": {
          "type": "string",
          "x-go-name": "Start"
        }
      },
      "x-go-package": "github.com/go-swagger/go-swagger/testdata/goparsing/spec"
    }
  },
  "responses": {
    "BookingResponse": {
      "description": "BookingResponse represents a scheduled appointment",
      "schema": {
        "type": "object",
        "properties": {
          "booking": {
            "$ref": "#/definitions/Booking"
          },
          "customer": {
            "$ref": "#/definitions/Customer"
          },
          "dates": {
            "$ref": "#/definitions/DateRange"
          },
          "map": {
            "type": "object",
            "additionalProperties": {
              "type": "string"
            },
            "x-go-name": "Map",
            "example": {
              "key": "value"
            }
          },
          "slice": {
            "type": "array",
            "items": {
              "type": "integer",
              "format": "int64"
            },
            "x-go-name": "Slice",
            "example": [
              1,
              2
            ]
          }
        }
      }
    }
  }
}
```
