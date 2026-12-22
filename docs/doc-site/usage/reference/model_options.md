---
title: Model generation options
weight: 2
description: Options common to code generation targets (models)
---

## Spec preprocessing options

* `--accept-definitions-only`: accepts a partial swagger spec with only the definitions - so this just generate models from schemas not an API
* `--keep-spec-order`: preprocess the spec to insert `x-order` extensions, so schema properties remain in their original order.

{{% callout style="warning" title="Existing x-order" %}}
`--keep-spec-order` overwrites any `x-order` already set in the spec. It works on JSON and YAML specs, and on every
document a `$ref` loads. It orders the properties of every schema: definitions, `allOf` members, array items, body
parameters and responses.
{{% /callout %}}

### Code generation options

#### Generation paths

* `--model-package`: folder where models are generated (within the top-most `--target` folder).

{{% callout style="info" title="Generating into a new module" %}}
The generated code does not depend on what the go toolchain can find when you generate it. The templates write every
import, and formatting never calls the toolchain. You may generate into a new module, with an empty module cache or
without network access, then run `go mod tidy` to add the go-openapi requirements.

Up to v0.36, go-swagger formatted with `goimports`, which looked packages up in the module cache to add the imports the
templates left out. Without the go-openapi packages in the cache, a response header of `format: date-time` gave a file
that used `strfmt` without importing it, and did not build.
{{% /callout %}}

#### Scope

* `--model`: pick one or several models to generate (all if not specified)

#### Generated content

* `--strict-additional-properties`: by default, generated models keep additional properties only when `additionalProperties` is `true`
  or a schema, and drop them otherwise. With this flag, `json.Unmarshal` rejects unknown properties when `additionalProperties` is `false`
  or absent. `Validate` does not change.
  See the [example snippet](#strict-additional-properties) below.
* `--struct-tags` allows for custom struct tags to be added to the generated struct fields.
  See the [example snippet](#custom-struct-tags) below.
* `--rooted-error-path` puts the type name in the error path instead of an empty path, for checks on a top-level array definition
  (e.g. `maxItems`). Element paths and maps do not change.
  See the [example snippet](#error-path) below.
* `--with-stringer`: adds a `String() string` method on generated models, that renders as JSON.
  See the [example snippet](#stringer-models) below.
* `--with-deep-copy`: adds `DeepCopyInto(out *T)` and `DeepCopy() *T` methods on generated models.
  See the [example snippet](#deep-copy) below.
* `--generate-getters`: generate a Get<Field> method for each field on models
  See the [example snippet](#models-with-getters) below.
* `--no-default-omit-empty`: do not default to omitempty struct tags unless `x-omitempty` is explicitly set on a property
* `--with-model-enum-ci`: string enums become case-insensitive in every generated model, parameter and response header.
* `--with-object-as-map`: an object without properties becomes `map[string]any` instead of `any`. The `x-go-map`
  extension sets this for one schema. See [An object with no properties](../../use-cases/codegen/models/mapping.md#object-as-map).

> `--with-enum-ci` and `--with-model-enum-ci` set the same option. `generate model` takes `--with-model-enum-ci`,
> `generate operation` takes `--with-enum-ci`, and `generate server`, `client`, `support` and `markdown` take both:
> either one is enough.

## Examples

### Strict additional properties

{{< try preset="model-options" flip="--strict-additional-properties" open="models/triangle.go" >}}

```yaml
definitions:
  triangle:
    type: object
    required: [a]
    properties:
      a:
        type: integer
      b:
        type: integer
      c:
        type: integer
    additionalProperties: false  # this is ignored by default
```

**Default**:

Additional properties are ignored: any extra property is dropped and the validation does not fail.

**With strict mode**:

```go
// UnmarshalJSON unmarshals this object while disallowing additional properties from JSON
func (m *Triangle) UnmarshalJSON(data []byte) error {
        var props struct {

                // a
                // Required: true
                A *int64 `json:"a"`

                // b
                B int64 `json:"b,omitempty"`

                // c
                C int64 `json:"c,omitempty"`
        }

        dec := json.NewDecoder(bytes.NewReader(data))
        dec.DisallowUnknownFields() // rejects the properties the schema does not declare
        if err := dec.Decode(&props); err != nil {
                return err
        }

        m.A = props.A
        m.B = props.B
        m.C = props.C
        return nil
}
```

### Custom struct tags

{{< try preset="model-options" flip="--struct-tags=db --struct-tags=faker" open="models/triangle.go" >}}

The default is to generate `json` tags only.

**Default**:
```go
type Triangle struct {

        // a
        // Required: true
        A *int64 `json:"a"`

        // b
        B int64 `json:"b,omitempty"`

        // c
        C int64 `json:"c,omitempty"`
}
```

**With custom tags**:

```cmd
swagger generate model --struct-tags=db --struct-tags=faker
```

```go
type Triangle struct {
        // a
        // Required: true
        A *int64 `json:"a" db:"a" faker:"a"`

        // b
        B int64 `json:"b,omitempty" db:"b,omitempty" faker:"b,omitempty"`

        // c
        C int64 `json:"c,omitempty" db:"c,omitempty" faker:"c,omitempty"`
}
```

{{% callout style="warning" title="Partial implementation" %}}
At this moment, it is not possible to customize the content of the tag. You'd need to use a custom template or
a custom funcmap to achieve this.
{{% /callout %}}

### Error path

{{< try preset="model-options" flip="--rooted-error-path" open="models/deep.go" >}}

This is about how validation errors return their location, when nested within arrays or maps.

```yaml
definitions:
  deep:
    type: array
    maxItems: 10
    items:
      type: object
      additionalProperties:
        type: integer
        minimum: 0
```

**Default**:

```go
// Validate validates this deep
func (m Deep) Validate(formats strfmt.Registry) error {
	var res []error

	iDeepSize := int64(len(m))

	if err := validate.MaxItems("", "body", iDeepSize, 10); err != nil {
		return err
	}

	for i := 0; i < len(m); i++ {

		for k := range m[i] {

			if typeutils.IsZero(m[i][k]) { // not required
				continue
			}

			if err := validate.MinimumInt(strconv.Itoa(i)+"."+k, "body", *m[i][k], 0, false); err != nil {
				return err
			}

		}

	}

	if len(res) > 0 {
		return errors.CompositeValidationError(res...)
	}
	return nil
}
```

**With `--rooted-error-path`**:

```go
	if err := validate.MaxItems("[deep]", "body", iDeepSize, 10); err != nil { // adds the schema name the items belongs to, for context
		return err
	}
```


### Stringer models

{{< try preset="model-options" flip="--with-stringer" open="models/triangle.go" >}}

This option adds a `String() string` method to the generated models.
```go
```

### Deep copy

{{< try preset="model-options" flip="--with-deep-copy" open="models/triangle.go" >}}

This option adds the methods `DeepCopyInto` and `DeepCopy` to the generated models, on the model of
[Kubernetes](https://github.com/kubernetes/code-generator). A named slice or map gets them with a value receiver:
`DeepCopy` returns the slice or the map.

`DeepCopyInto` copies each field that holds a reference:

* a pointer, a slice or a map: a new one, with each element copied;
* another model, `strfmt.Binary`, or a pointer to a `strfmt` type: its own `DeepCopyInto` or `DeepCopy`;
* a polymorphic field: a type switch over the subtypes known to the spec;
* an external type (`x-go-type`): its `DeepCopyInto` or `DeepCopy` method, if it has one, else an assignment;
* an untyped value (`any`): a JSON round trip with `jsonutils.FromDynamicJSON`. If it fails, the copy shares the value;
* a stream (`io.ReadCloser`) is shared.

```yaml
definitions:
  order:
    type: object
    properties:
      id:
        type: integer
      tags:
        type: array
        items:
          type: string
      customer:
        $ref: '#/definitions/customer'
```

```go
// DeepCopyInto copies the receiver into out. The receiver must not be nil.
func (m *Order) DeepCopyInto(out *Order) {
	*out = *m
	out.Customer = m.Customer.DeepCopy()
	if m.Tags != nil {
		out.Tags = make([]string, len(m.Tags))
		copy(out.Tags, m.Tags)
	}
}

// DeepCopy returns a deep copy of the receiver, or nil.
func (m *Order) DeepCopy() *Order {
	if m == nil {
		return nil
	}
	out := new(Order)
	m.DeepCopyInto(out)
	return out
}
```

A property named `deepCopy` gets the Go name `DeepCopyField` with this option: see
[Diagnostics](codegen_options.md#diagnostics).

### Models with getters

{{< try preset="model-options" flip="--generate-getters" open="models/triangle.go" >}}

This option adds `Get{field}() {field type}` methods to the generated models.

```yaml
definitions:
  triangle:
    type: object
    required: [a]
    properties:
      a:               # required
        type: integer
      b:               # not required: may be omitted
        type: integer
      c:               # not required: may be omitted
        type: integer
        x-omitempty: true
```

```go
// GetA gets the a of this Triangle
func (m *Triangle) GetA() *int64 {
        return m.A
}

// GetB gets the b of this Triangle
func (m *Triangle) GetB() int64 {
        return m.B
}

// GetC gets the c of this Triangle
func (m *Triangle) GetC() int64 {
        return m.C
}
```

### Omit-empty fields

{{< try preset="model-options" flip="--no-default-omit-empty" open="models/triangle.go" >}}

```yaml
definitions:
  triangle:
    type: object
    required: [a]
    properties:
      a:               # required
        type: integer
      b:               # not required: may be omitted
        type: integer
      c:               # not required: may be omitted
        type: integer
        x-omitempty: true
```

**Default**:
```go
type Triangle struct {

        // a
        // Required: true
        A *int64 `json:"a"`

        // b
        B int64 `json:"b,omitempty"`

        // c
        C int64 `json:"c,omitempty"`
}
```

**No default omit-empty**:
```go
type Triangle struct {

        // a
        // Required: true
        A *int64 `json:"a"`

        // b
        B int64 `json:"b"`

        // c
        C int64 `json:"c,omitempty"`
}
```

### Case-insensitive enum

{{< try preset="model-options" flip="--with-model-enum-ci" open="models/brand.go" >}}

This option makes all string enumeration types to validate with a case-insensitive match.
This has no effect on non-string enums.
Use the `x-go-enum-ci` extension to apply this change selectively to one definition.

```yaml
definitions:
  brand:
    type: string
    enum: [a,b,c]       # by default case-sensitive
  soda:
    type: string
    enum: [a,b,c]
    x-go-enum-ci: true  # forced to be case-insensitive
```

```go
type Brand string

const (
        // BrandA captures enum value "a"
        BrandA Brand = "a"

        // BrandB captures enum value "b"
        BrandB Brand = "b"

        // BrandC captures enum value "c"
        BrandC Brand = "c"
)
```

**Default**:
```go
func (m Brand) validateBrandEnum(path, location string, value Brand) error {
        if err := validate.EnumCase(path, location, value, brandEnum, true); err != nil { // case-sensitive: true
                return err
        }
        return nil
}

// Validate validates this brand
func (m Brand) Validate(formats strfmt.Registry) error {
        var res []error

        // value enum
        if err := m.validateBrandEnum("", "body", m); err != nil {
                return err
        }

        if len(res) > 0 {
                return errors.CompositeValidationError(res...)
        }
        return nil
}

type Soda string

const (

        // SodaA captures enum value "a"
        SodaA Soda = "a"

        // SodaB captures enum value "b"
        SodaB Soda = "b"

        // SodaC captures enum value "c"
        SodaC Soda = "c"
)

func (m Soda) validateSodaEnum(path, location string, value Soda) error {
        if err := validate.EnumCase(path, location, value, sodaEnum, false); err != nil { // case insensitive: false (forced by extension)
                return err
        }
        return nil
}

// Validate validates this soda
func (m Soda) Validate(formats strfmt.Registry) error {
        var res []error

        // value enum
        if err := m.validateSodaEnum("", "body", m); err != nil {
                return err
        }

        if len(res) > 0 {
                return errors.CompositeValidationError(res...)
        }
        return nil
}
```

**With CI string enum**:

```go
func (m Brand) validateBrandEnum(path, location string, value Brand) error {
        if err := validate.EnumCase(path, location, value, brandEnum, false); err != nil { // case insensitive: false (forced by flag)
                return err
        }
        return nil
}
```
