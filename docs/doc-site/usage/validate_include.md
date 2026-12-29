`swagger validate` checks a spec against the [Swagger 2.0 specification][swagger-spec]. It prints the errors and
warnings it finds, and exits with status 1 when the spec has errors. A spec with warnings only is valid: the exit status
is 0.

The `generate` commands run the same validation before they generate code, and stop on errors.
`--skip-validation` turns it off.

### Example

```cmd
swagger validate ./testdata/canary/docker/swagger.json
2026/08/14 14:41:02
The swagger spec at "./testdata/canary/docker/swagger.json" showed up some valid but possibly unwanted constructs.
2026/08/14 14:41:02 See warnings below:
2026/08/14 14:41:02 - WARNING: Content-Type in header has a default value and is required as parameter
2026/08/14 14:41:02 - WARNING: definition "#/definitions/BuildInfo" is not used anywhere
2026/08/14 14:41:02 - WARNING: definition "#/definitions/CreateImageInfo" is not used anywhere
2026/08/14 14:41:02 - WARNING: definition "#/definitions/Event" is not used anywhere
2026/08/14 14:41:02 - WARNING: definition "#/definitions/PushImageInfo" is not used anywhere

The swagger spec at "./testdata/canary/docker/swagger.json" is invalid against swagger specification 2.0.
See errors below:
- definitions.ContainerConfig.properties.Cmd in body must be of type array
- definitions.ContainerConfig.properties.Entrypoint in body must be of type array
- "create" is defined 5 times
- "find" is defined 5 times
- "findAll" is defined 4 times
- "remove" is defined 4 times
- "resize" is defined 2 times
- "start" is defined 2 times
- "paths./commit.post.parameters.containerConfig" must validate one and only one schema (oneOf). Found none valid
- paths./commit.post.parameters.containerConfig.schema.properties.Cmd in body must be of type array
- paths./commit.post.parameters.containerConfig.schema.properties.Entrypoint in body must be of type array
- "paths./containers/create.post.parameters.container" must validate one and only one schema (oneOf). Found none valid
- paths./containers/create.post.parameters.container.schema.properties.Cmd in body must be of type array
- paths./containers/create.post.parameters.container.schema.properties.Entrypoint in body must be of type array
```

`"create" is defined 5 times` means five operations share `operationId: create`.

### What swagger validate checks

The checks come from [`go-openapi/validate`][validate]. They run in this order:

1. **Structure.** The spec is validated against the [Swagger 2.0 JSON schema][meta-schema]: required fields,
   `swagger: "2.0"`, the `basePath` and `host` formats, `schemes`, URL and email formats, paths starting with `/`,
   `x-` extension keys, and unknown keys. Messages look like `basePath in body should match '^/'` or
   `.foo in body is a forbidden property`.
2. **References.** Every `$ref` must resolve: `invalid ref "./nope.yaml#/Pet"`.
3. **Rules the JSON schema cannot express:**
   * path parameters match the `{name}` placeholders of their path, and are `required: true`;
   * no two paths overlap for the same method: `/pets/{id}` and `/pets/{name}` collide;
   * no duplicate parameters, at most one `in: body` parameter, and never both `body` and `formData`;
   * `operationId` is unique;
   * security requirements name a declared scheme, and only `oauth2` requirements list scopes;
   * a `discriminator` is a declared and required property;
   * every property listed in `required` is declared;
   * `allOf` members do not declare the same property twice, and do not loop back to the definition;
   * every `pattern` is a valid Go regular expression.
4. **Default values** must validate against their schema. A bad `default` is an error.
5. **Examples** should validate against their schema. A bad `example` is a **warning**. Response `examples` are
   checked for `application/json` only.

Warnings also flag:

* definitions, parameters and responses that nothing references;
* a required parameter with a `default`, and a required property that is `readOnly`;
* validation keywords that do not match the parameter type, such as `maxLength` on an `integer`;
* `collectionFormat` on a parameter that is not an `array`;
* an `oauth2` requirement asking for a scope its scheme does not declare;
* absolute local `$ref`s outside the spec's directory, and `$ref`s to several remote hosts;
* names that contain a line break (operation ids, paths, properties, tags and others), because generated code
  prints names into comments.

The [list of spec validation checks][rules] gives every message, what triggers it, the Swagger 2.0 rules that are not
checked, and known defects.

### Flags

* `--stop-on-error` stops after the first stage that finds errors: structure, then references, then rules.
  By default all stages run, so you see every problem at once.
* `--skip-warnings` hides the warnings. It does not change the result.
* `--allow-duplicate-keys` and `--yaml11` change how YAML is read: see
  [How does go-swagger read YAML specs?](../faq/faq_swagger.md#how-does-go-swagger-read-yaml-specs)
* `-p`, `--template-plugin` loads a Go plugin that registers formats. Validation then checks the `default` and `example`
  values of those formats. See [Custom formats](../use-cases/codegen/models/custom-formats.md#check-defaults-with-a-plugin).
  Go plugins need cgo, and do not load on Windows. The released binaries and the docker images cannot load a plugin: use
  [swagger build](build.md) to make a `swagger` that has your formats.

### Reading the messages

* Structure errors on a parameter appear twice: once at `parameters.0`, once at `parameters.<name>`.
* `must validate one and only one schema (oneOf)` means the object matched none of the shapes Swagger 2.0 allows.
  The lines that follow it give the reason, and some of them describe a shape you did not try to write, such as
  `in body should be one of [header]`. Look for the line that names a key you wrote.

### What it does not check

* Unique tag names.
* `consumes` and `produces` values, and `consumes` for `type: file` parameters.
* That an `examples` key appears in the operation's `produces`.
* The kind of object a `$ref` points to: a schema `$ref` to `#/info` passes.
* `required` and `discriminator` in inline body and response schemas: only definitions are checked.

[swagger-spec]: https://github.com/OAI/OpenAPI-Specification/blob/main/versions/2.0.md
[meta-schema]: https://github.com/go-openapi/spec/blob/master/schemas/v2/schema.json
[validate]: https://github.com/go-openapi/validate
[rules]: https://github.com/go-openapi/validate/blob/master/docs/SPEC_VALIDATION.md
