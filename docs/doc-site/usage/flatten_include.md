### Options

Flattening a specification bundles all remote `$ref`'s in the main spec root document.

Flattening is carried out automatically for code generation targets. So the spec that actually produces the code
has been pre-processed to be self-contained.

Depending on the selected flattening options, additional preprocessing may take place:

- minimal: no extra processing - just hoist remote documents
- full flattening: replacing all inline complex constructs by a named entry in `#/definitions`
- expand: replace all $ref's in the document by their expanded content
- remove-unused: remove unused definitions from the spec
- keep-names: does not attempt to jsonify names in definitions and keep them as-is. Generally not suited to use with "full".

The flatten command (and the code generation commands) use `minimal` by default.

The default behavior of flatten is to bundle remote refs into definitions and normalize JSON pointers to definitions.

{{% callout style="info" %}}
Flattening merges all remote definitions into the root namespace and this operation may discover name conflicts
when remote documents are hoisted in the root spec.

Most conflicts are solved with another name, or by inlining the schema. As a last resort, the definition gets a "fake" name
that ends with `OAIGen`. Add an `x-go-name` extension to the remote schema to choose the name of the generated type.
{{% /callout %}}

### Order of properties

The flattened spec lists the properties of a schema in alphabetical order. With `--keep-spec-order`, it keeps the
order of the spec files, local and remote, and writes an `x-order` extension on each property. A property that the
flattening replaces by a `$ref` loses its `x-order` and moves to the end. Paths and definitions stay in alphabetical
order.

### Diagnostics

The command, like the code generation commands, writes diagnostics about the flattened spec on the standard error:

| Code | Severity | Meaning |
|------|----------|---------|
| `flatten.generated-name` | warning | a definition has an `OAIGen` name. This is a hint when the schema has an `x-go-name` |
| `flatten.ref-not-schema` | warning | a `$ref` to a response or a parameter is used as a schema |
| `flatten.unused-removed` | warning | `remove-unused` deleted a definition |
| `flatten.name-conflict` | hint | a schema was renamed or inlined because its name is taken |

Each message names the conflicting definitions and the remote `$ref`, and gives the JSON pointer of the schema in the
flattened spec. Hints show with `--min-severity=hint`. `--with-flatten=noverbose` mutes these diagnostics.

### Example

```cmd
swagger flatten flatten.yml --format yaml
```

{{< cards groupid="bundled spec" >}}
{{% card title="Original" %}}
```yaml
---
swagger: "2.0"
info:
  version: "0.1.0"
  title: reference analysis

parameters:
  someParam:
    name: some
    in: query
    type: string
responses:
  notFound:
    description: "Not Found"
    schema:
      $ref: "external/errors.yml#/error"

paths:
  "/some/where/{id}":
    parameters:
      - $ref: "external/parameters.yml#/parameters/idParam"

    get:
      parameters:
      - $ref: "external/parameters.yml#/parameters/limitParam"
      - $ref: "#/parameters/someParam" 
      - name: other
        in: query
        type: string
      - $ref: "external/nestedParams.yml#/bodyParam"

      responses:
        default:
          $ref: "external/nestedResponses.yml#/genericResponse"
        404:
          $ref: "#/responses/notFound"
        200:
          description: "RecordHolder"
          schema:
            type: object
            properties:
              record:
                $ref: "external/definitions.yml#/definitions/nestedThing"
  "/other/place":
    $ref: "external/pathItem.yml"

definitions:
  namedAgain:
    $ref: "external/definitions.yml#/definitions/named"

  datedTag:
    allOf:
      - type: string
        format: date
      - $ref: "external/definitions.yml#/definitions/tag"
  
  records:
    type: array
    items:
      - $ref: "external/definitions.yml#/definitions/record"

  datedRecords:
    type: array
    items:
      - type: string
        format: date-time
      - $ref: "external/definitions.yml#/definitions/record"
    
  otherRecords:
    type: array
    items:
      $ref: "external/definitions.yml#/definitions/record"
  
  tags:
    type: object
    additionalProperties:
      $ref: "external/definitions.yml#/definitions/tag"

  namedThing:
    type: object
    properties:
      name:
        $ref: "external/definitions.yml#/definitions/named"
      namedAgain:
        $ref: "#/definitions/namedAgain"
```
{{% /card %}}
{{% card title="Flattened" %}}
```yaml
swagger: "2.0"
info:
    title: reference analysis
    version: 0.1.0
paths:
    /other/place:
        get:
            description: Used to see if a codegen can render all the possible parameter variations for a header param
            tags:
                - testcgen
            summary: many model variations
            operationId: modelOp
            responses:
                default:
                    description: Generic Out
    /some/where/{id}:
        get:
            parameters:
                - type: integer
                  format: int32
                  name: limit
                  in: query
                - type: string
                  name: some
                  in: query
                - type: string
                  name: other
                  in: query
                - name: body
                  in: body
                  schema:
                    type: object
                    properties:
                        record:
                            type: array
                            items:
                                - type: string
                                  format: date-time
                                - type: object
                                  properties:
                                    createdAt:
                                        type: string
                                        format: date-time
                                - allOf:
                                    - type: string
                                      format: date
                                    - type: object
                                  properties:
                                    id:
                                        type: integer
                                        format: int64
                                    name:
                                        type: object
                                        properties:
                                            createdAt:
                                                type: string
                                                format: date-time
                                            id:
                                                type: integer
                                                format: int64
                                    value:
                                        type: string
            responses:
                "200":
                    description: RecordHolder
                    schema:
                        type: object
                        properties:
                            record:
                                $ref: '#/definitions/nestedThing'
                "404":
                    description: Not Found
                    schema:
                        $ref: '#/definitions/error'
                default:
                    description: ""
        parameters:
            - type: integer
              format: int32
              name: id
              in: path
definitions:
    coordinate:
        type: object
        properties:
            createdAt:
                type: string
                format: date-time
            id:
                type: integer
                format: int64
    datedRecords:
        type: array
        items:
            - type: string
              format: date-time
            - $ref: '#/definitions/record'
    datedTag:
        allOf:
            - type: string
              format: date
            - $ref: '#/definitions/tag'
    error:
        type: object
        required:
            - id
            - message
        properties:
            id:
                type: integer
                format: int64
                readOnly: true
            message:
                type: string
                readOnly: true
    named:
        type: string
    namedAgain:
        $ref: '#/definitions/named'
    namedThing:
        type: object
        properties:
            name:
                $ref: '#/definitions/named'
            namedAgain:
                $ref: '#/definitions/namedAgain'
    nestedThing:
        type: object
        properties:
            record:
                type: array
                items:
                    - type: string
                      format: date-time
                    - type: object
                      properties:
                        createdAt:
                            type: string
                            format: date-time
                    - allOf:
                        - type: string
                          format: date
                        - type: object
                          additionalProperties:
                            type: object
                            properties:
                                id:
                                    type: integer
                                    format: int64
                                value:
                                    type: string
                      properties:
                        name:
                            $ref: '#/definitions/coordinate'
                        value:
                            type: string
    otherRecords:
        type: array
        items:
            $ref: '#/definitions/record'
    record:
        type: object
        properties:
            createdAt:
                type: string
                format: date-time
    records:
        type: array
        items:
            - $ref: '#/definitions/record'
    tag:
        type: object
        properties:
            audit:
                $ref: '#/definitions/record'
            id:
                type: integer
                format: int64
            value:
                type: string
    tags:
        type: object
        additionalProperties:
            $ref: '#/definitions/tag'
parameters:
    someParam:
        type: string
        name: some
        in: query
responses:
    notFound:
        description: Not Found
        schema:
            $ref: '#/definitions/error'
```
{{% /card %}}
{{% /cards %}}
