---
title: Enums
weight: 45
description: The constants, values and validation of an enum, how to name and document them, and how to give an inline enum its own type.
---

A schema with an `enum` gets a Go constant for each value, a function that returns the values, and a check in
`Validate`. This page shows what is generated, and the extensions and flags that change it. The same rules apply to the
enums of parameters and response headers: see [Parameters and headers](#parameters-and-headers).

## What an enum becomes

{{< try preset="enums" open="models/status.go" >}}

<!-- example: models/enums/status -->
```yaml
definitions:
  Status:
    type: string
    enum: [available, pending, sold]
```

```go
type Status string

const (

	// StatusAvailable captures enum value "available".
	StatusAvailable Status = "available"

	// StatusPending captures enum value "pending".
	StatusPending Status = "pending"

	// StatusSold captures enum value "sold".
	StatusSold Status = "sold"
)

var statusEnum = []Status{
	StatusAvailable,
	StatusPending,
	StatusSold,
}

func (m Status) validateStatusEnum(path, location string, value Status) error {
	switch value {
	case StatusAvailable, StatusPending, StatusSold:
		return nil
	default:
		return errors.EnumFailT(path, location, value, statusEnum)
	}
}

// StatusEnumValues returns the allowed values for [Status].
//
// The returned slice is a shallow copy.
func StatusEnumValues() []Status {
	return slices.Clone(statusEnum)
}
```

* **Constants.** Each value gets a constant named after the type and the value: `StatusAvailable`. Integers, numbers
  and booleans get constants too, such as `PriorityOne Priority = 1`, and so do the string formats whose Go type is a
  string, such as `uuid` or `email`.
* **Values.** `StatusEnumValues()` returns the values in the order of the spec. It returns a copy: changing it does not
  change validation.
* **Validation.** `Validate` checks the value with a `switch` on the constants. A value outside the enum returns an
  error such as `mood in body should be one of [happy grumpy]`, for the property `mood` of a `Pet`.

A property enum is named after the model and the property: `PetMoodHappy` and `PetMoodEnumValues()` for the property
`mood` of `Pet`. Array items add `Items`: `PetTagsItemsRed`.

### Enums without constants

Some values cannot be Go constants. A `date`, `date-time`, `duration` or `ulid` enum, an enum of arrays or objects, and
an enum whose type comes from `x-go-type` get no constants. Their values are decoded from JSON in an `init` function,
and `Validate` checks them with `validate.EnumCase`:

```go
var dayEnum []Day

func init() {
	if err := json.Unmarshal([]byte(`["2026-12-25","2027-01-01"]`), &dayEnum); err != nil {
		panic(err)
	}
}
```

These enums still have a `...EnumValues()` function, except an enum with `x-go-type`.

The generator validates each enum value, and the default of an enum, against the schema. A value that does not match
gets a `codegen.invalid-value` warning, and the generation goes on:

```text
WARN enum value ["a"] at index 0 of "Arr" does not match the schema: Arr.enum.0.0 in body must be of type integer:
"string". The generated code might fail to initialize it
```

JSON Schema allows such a value, but no value can match it. When `init` cannot decode it, the program panics as it
starts, and the message names the enum:

```text
panic: enum values of Arr do not match the schema: json: cannot unmarshal string into .0.0 of type int64
```

The check uses JSON Schema rules, so it misses an integer out of the range of its format inside an array or an object,
such as `3000000000` for `format: int32`: that value still panics. An enum with `x-go-type` is not checked.

### Enums without a type

An enum with no `type` gives `any`. Its values are compared as JSON values, with `validate.EnumCase`, and nothing else
is checked: other validations, such as `maxLength` or `minimum`, depend on the type of the value, and the generator
ignores them.

```yaml
definitions:
  Anything:
    enum:
      - {a: 1, b: x}
      - [1.1, z]
```

An interface type cannot have methods, so a definition gets a function instead of `Validate`:

```go
type Anything any

func ValidateAnything(path, location string, value any) error

func AnythingEnumValues() []any
```

A property, an array item, a map value or a body parameter that uses `Anything` calls `ValidateAnything`. An inline
enum without a type, as in a property, gets a method of the model, like the other enums without constants.

The JSON consumer of a server decodes numbers as `json.Number`. The validator decodes the value again before it
compares it, so `1` and `1.0` both match `1`.

Give the schema a `type` to get constants, a `switch` and the other validations.

## Name the constants: `x-go-enum-varnames`

{{< try preset="enums" open="models/level.go" >}}

<!-- example: models/enums/varnames -->
```yaml
definitions:
  Level:
    type: integer
    enum: [1, 2, 3]
    x-go-enum-varnames: [LevelLow, LevelMedium, LevelHigh]
```

```go
const (

	// LevelLow captures enum value 1.
	LevelLow Level = 1

	// LevelMedium captures enum value 2.
	LevelMedium Level = 2

	// LevelHigh captures enum value 3.
	LevelHigh Level = 3
)
```

`x-go-enum-varnames` lists one name per value, in the order of `enum`. Without it, the names would be `LevelOne`,
`LevelTwo` and `LevelThree`. The generator also reads `x-enum-varnames`, which other generators use for the same
purpose. When both are set, `x-go-enum-varnames` wins.

Each name goes through the same rules as other Go names: `low` becomes `Low`. The names do not get the type as a
prefix, so pick names that do not clash with other names in the package.

The generator warns, with the diagnostic `codegen.invalid-extension`, when the list does not match the values:

| The list | Result |
|---|---|
| has fewer names than values | the values without a name get no constant |
| has more names than values | the extra names are skipped |
| has an entry that is not a string | that value gets no constant |
| is not a list | the extension is skipped: every value gets its default name |

An empty name also leaves its value without a constant, with no warning. A value without a constant is still
validated, and still listed by `...EnumValues()`.

### When two names clash

Two declarations with the same name in one package do not compile. The generator checks the names of the types,
constants, slices and functions it declares in each package, and warns with the diagnostic `codegen.name-conflict`:

```text
WARN enum constant of Color and enum constant of Paint are both named Red in package models: the code does not
compile. Set x-go-enum-varnames to choose the names of the constants
```

The generator does not rename anything. Use `x-go-enum-varnames` to choose other names, or `x-go-name` on a property to
change the prefix. With `--stop-on-name-conflict`, the clash fails the generation instead.

## Document the values: `x-enum-descriptions`

{{< try preset="enums" open="models/size.go" >}}

<!-- example: models/enums/descriptions -->
```yaml
definitions:
  Size:
    type: string
    enum: [S, M, L]
    x-enum-descriptions:
      - Fits a cat
      - Fits a dog
      - Fits a horse
```

```go
const (

	// SizeS captures enum value "S".
	//
	// Fits a cat
	SizeS Size = "S"

	// SizeM captures enum value "M".
	//
	// Fits a dog
	SizeM Size = "M"
	...
)
```

`x-enum-descriptions` lists one description per value, in the order of `enum`. Each description becomes the doc
comment of the constant.

`x-go-enum-desc` does the same. It takes either a list like `x-enum-descriptions`, or the string that
`swagger generate spec` writes from Go code: one line per value, starting with the value. When both are set,
`x-enum-descriptions` wins.

```yaml
    x-go-enum-desc: |-
      S SizeS Fits a cat
      M SizeM Fits a dog
      L SizeL Fits a horse
```

Each line goes to the value it starts with, wherever the line sits. The name after the value is the name of the Go
constant that the spec came from. The generator skips it, because the generated constant may have another name. A line
that starts with no value is skipped, with a warning.

## Accept any case: `x-go-enum-ci`

{{< try preset="model-options" flip="--with-model-enum-ci" open="models/brand.go" >}}

<!-- example: models/enums/enum-ci -->
```yaml
definitions:
  Color:
    type: string
    enum: [red, blue]
  Soda:
    type: string
    enum: [cola, lemon]
    x-go-enum-ci: true
  Paint:
    type: string
    enum: [matt, gloss]
    x-go-enum-ci: false
```

| Value | Default | `--with-model-enum-ci` |
|---|---|---|
| `Color("RED")` | rejected | accepted |
| `Soda("COLA")` | accepted | accepted |
| `Paint("MATT")` | rejected | accepted |

`x-go-enum-ci: true` makes one string enum case-insensitive. `--with-model-enum-ci` makes every string enum
case-insensitive, and `x-go-enum-ci: false` does not opt out of it. Both apply to parameters too.

`Validate` lowers the value and compares it with the lowered values of the spec:

```go
	switch strings.ToLower(string(value)) {
	case "cola", "lemon":
		return nil
	default:
		return errors.EnumFailT(path, location, value, sodaEnum)
	}
```

`Validate` does not change the value: `Soda("COLA")` stays `"COLA"`. Only string enums can be case-insensitive: the
extension has no effect on an integer, a number, a boolean or a `date`.

## A type for inline enums: `--with-enum-types` {#enum-types}

A definition with an enum, such as `Status` above, is a Go type: its constants have that type, and the compiler
rejects a plain string where a `Status` is expected. An enum declared inline, on a property, has the type of its values
instead:

{{< try preset="enums" flip="--with-enum-types" open="models/pet.go" >}}

<!-- example: models/enums/enum-types -->
```yaml
definitions:
  Pet:
    type: object
    properties:
      mood:
        type: string
        enum: [happy, grumpy]
```

| | Default | `--with-enum-types` |
|---|---|---|
| field | `Mood string` | `Mood PetMood` |
| type | none | `type PetMood string` |
| constants | `PetMoodHappy string = "happy"` | `PetMoodHappy PetMood = "happy"` |
| values | `PetMoodEnumValues() []string` | `PetMoodEnumValues() []PetMood` |

`--with-enum-types` gives every inline enum a type, as if the enum were a definition and the property a `$ref` to it.
The type takes the prefix of the constants as its name, so the constants keep their names. It has the methods of a
definition: `Validate`, `ContextValidate` and `Pointer`. The field follows the pointer rules of a `$ref`: see
[Pointers and zero values](nullability.md).

The flag works with `generate model`, `server` and `client`. It also covers array items (`PetTagsItems`), the
properties of inline objects, and the inline body of an operation.

### Choose per enum: `x-go-enum-type`

```yaml
      kind:
        type: string
        enum: [cat, dog]
        x-go-enum-type: Species    # a type named Species
      tag:
        type: string
        enum: [red, blue]
        x-go-enum-type: false      # no type, even with --with-enum-types
```

| `x-go-enum-type` | Without the flag | With `--with-enum-types` |
|---|---|---|
| not set | no type | a type with the inferred name |
| `true` | a type with the inferred name | a type with the inferred name |
| a name, such as `Species` | a type with that name | a type with that name |
| `false` | no type | no type |

An explicit name changes the type only. The constants keep their names: `PetKindCat Species = "cat"`.

These enums get no type, and `x-go-enum-type` on them is skipped with a warning:

* an enum that cannot have constants: see [Enums without constants](#enums-without-constants);
* an enum with `x-go-type`, which already sets the Go type.

When the name of the type is taken by a definition, the enum keeps the type of its values, and the generator warns with
`codegen.name-conflict`. Set `x-go-enum-type` to another name.

## Parameters and headers

{{< try preset="enums" action="server" open="restapi/operations/list_pets_parameters.go" >}}

<!-- example: models/enums/parameters -->
```yaml
paths:
  /pets:
    get:
      operationId: listPets
      parameters:
        - name: status
          in: query
          type: string
          enum: [available, sold]
      responses:
        200:
          description: the pets
          headers:
            X-Rate-Limit:
              type: integer
              enum: [100, 1000]
```

The enum of a parameter or a response header gets constants and a `...EnumValues()` function, in the package of the
operation. The constants are named after the `Params` or the response type and the name of the parameter or header:

```go
const (

	// ListPetsParamsStatusAvailable captures enum value "available".
	ListPetsParamsStatusAvailable string = "available"

	// ListPetsParamsStatusSold captures enum value "sold".
	ListPetsParamsStatusSold string = "sold"
)

// ListPetsParamsStatusEnumValues returns the allowed values of the listPets parameter status.
//
// The returned slice is a shallow copy.
func ListPetsParamsStatusEnumValues() []string {
	return slices.Clone(listPetsParamsStatusEnum)
}
```

The server and the client declare the same names, so code that sets a parameter on the client reads the same as code
that checks it on the server: `params.Status = conv.Pointer(operations.ListPetsParamsStatusAvailable)`.

The generated server checks the enum of each parameter when it binds the request, with a `switch` like a model. It does
not check response headers: the server writes what you set, and the client reads what it receives.

`x-go-enum-varnames`, `x-enum-descriptions`, `x-go-enum-desc` and `x-go-enum-ci` work on parameters, headers and their
items, as they do on schemas.

### A type for parameter and header enums

`--with-enum-types` and `x-go-enum-type` give parameter and header enums a type too:

| | Default | `--with-enum-types` |
|---|---|---|
| parameter field | `Status *string` | `Status *ListPetsParamsStatus` |
| header field | `XRateLimit int64` | `XRateLimit ListPetsOKXRateLimit` |
| constants | `ListPetsParamsStatusSold string = "sold"` | `ListPetsParamsStatusSold ListPetsParamsStatus = "sold"` |

The type is declared next to its constants, in the package of the operation. The generated code converts between the
type and the type of its values when it reads or writes the request and the response, so the wire format does not
change. An array of an enum becomes an array of the type: `[]ListPetsParamsTagsItems`.

A parameter or header type has no `Validate` method: the server checks the value as it binds the parameter.

## Large integers

The spec is read with `float64` numbers, which hold every integer up to 2^53 exactly. For an integer enum value of 2^53
or more, the generator warns with `codegen.inexact-integer`: the value may have been rounded before the generator saw
it.

```yaml
definitions:
  Big:
    type: integer
    enum: [9007199254740993]
```

```text
WARN enum value 9007199254740992 of Big is 2^53 or more: the spec is read with float64 numbers, so the value may be
rounded
```

The warning prints the value the generator read: `9007199254740993` became `9007199254740992`, and so does the
constant.

A value outside the range of its Go type, such as `-1` for `format: uint64` or `3000000000` for `format: int32`, fails
the generation of a model. In a parameter or a header, such a value gets no constant.
