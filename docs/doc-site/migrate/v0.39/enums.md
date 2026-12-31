---
title: Enums and formats
weight: 30
description: Changes to the code generated for enums and string formats
---
## New dependency versions

Generated models report enum failures with `errors.EnumFailT`, which needs `github.com/go-openapi/errors` v0.23.0 or
later. The formats below need `github.com/go-openapi/strfmt` v0.27.0 or later. Run
`go get github.com/go-openapi/errors@latest github.com/go-openapi/strfmt@latest` if your project requires older
versions.

## New constants and functions

Every enum whose values can be Go constants now has them, and so does every parameter and response header enum:

| Enum | Before | Now |
|---|---|---|
| string definition or property | constants | unchanged |
| integer, number or boolean definition or property | none | `PriorityOne Priority = 1` |
| parameter | none | `ListPetsParamsStatusSold string = "sold"` |
| response header | none | `ListPetsOKXRateLimitOneHundred int64 = 100` |

Parameters and headers also get a function that returns the values, such as `ListPetsParamsStatusEnumValues()`. See
[Enums](../../use-cases/codegen/models/enums.md).

The new names are exported from the models package and from the operations packages. If you wrote code in one of these
packages, a name of yours may clash with a new one, and the package does not compile. Rename yours, or set
`x-go-enum-varnames` to name the constants.

The generator now checks the names it declares in each package. Two enums that declare the same constant get a
`codegen.name-conflict` warning: before, the code failed to compile with no hint. See
[When two names clash](../../use-cases/codegen/models/enums.md#when-two-names-clash).

## String formats with a Go type

`uuid7`, `cidr`, `country`, `currency`, `duration-human` and `duration-iso8601` used to give a plain `string`, with no
format check. They now give a `strfmt` type, checked by `Validate`:

| `format` | Before | Now |
|---|---|---|
| `uuid7` | `string` | `strfmt.UUID7` |
| `cidr` | `string` | `strfmt.CIDR` |
| `country` | `string` | `strfmt.Country` |
| `currency` | `string` | `strfmt.Currency` |
| `duration-human` | `string` | `strfmt.Duration` |
| `duration-iso8601` | `string` | `strfmt.DurationISO8601` |

Code that assigns a `string` to such a field must convert it, as in `strfmt.CIDR("10.0.0.0/8")`. To keep a `string`,
set `x-go-type: {type: string}` on the schema. See [Use your own Go types](../../use-cases/codegen/models/external-types.md).

## Number formats with a Go type

`type: integer, format: bigint` is now a `strfmt.BigInt`, and `type: number, format: bigfloat` a `strfmt.BigFloat`. They
were an `int64` and a `float64`, because go-swagger ignored these formats. The new types keep every digit. The JSON is still a number,
and both types read and write SQL and BSON values.

Code that computes with such a field no longer compiles. Call `Int()` or `Float()` to get a `*big.Int` or a `*big.Float`, and
`strfmt.NewBigInt` or `strfmt.NewBigFloat` to build a value. To keep an `int64`, use `format: int64` in the spec.

Generated code checks `minimum`, `maximum`, `multipleOf`, `enum` and `uniqueItems` on these types without a conversion to
`float64`. The spec itself is read with `float64` numbers, so a bound, a default or a factor with more than 15 digits may be
rounded.

This code needs `github.com/go-openapi/strfmt` v0.29.0 and `github.com/go-openapi/validate` v1.2.0, or later. Run
`go get github.com/go-openapi/strfmt@latest github.com/go-openapi/validate@latest` if your project requires older versions.

## Integer values out of range

An `int64` or `uint64` model enum with a value above the range of its type, such as `9223372036854775808` (2^63) with
`format: int64`, now fails the generation:

```text
could not generate schema for Big: schema "Big": enum value 9223372036854775808 at index 1: overflows format "int64"
```

Before, the model built and its `init` function panicked when the program started. Values below the range, and values
out of range for `int32` and smaller, already failed the generation. In a parameter or a header, such a value gets no
constant, and the enum is still checked.

An integer value of 2^53 or more gets a `codegen.inexact-integer` warning: the spec is read with `float64` numbers, so
the value may have been rounded. See [Large integers](../../use-cases/codegen/models/enums.md#large-integers).

## Enum values that do not match their schema

An enum value, or the default of an enum, that does not validate against its schema now gets a `codegen.invalid-value`
warning. `swagger validate` does not check enum values. Before, an enum of arrays or objects with a value of the wrong
type generated, and the program panicked at start with a bare `json` error. The generation still succeeds, and the panic
now names the enum: `enum values of Arr do not match the schema: ...`. See
[Enums without constants](../../use-cases/codegen/models/enums.md#enums-without-constants).

## Enums of `any` types are checked

Enum validations of `any` types that used to be skipped are now enforced. A schema with an `enum` and no `type` gives
`any`, and before, no code checked its value, except in a map. Now:

* a definition such as `Anything` gets a function `ValidateAnything(path, location string, value any) error`, and
  `AnythingEnumValues()`;
* a property, an array item, a map value or a body parameter of such a type calls it;
* an inline enum without a type, in a property, items or a body parameter, gets a validator method.

A value outside the enum now fails `Validate`, and a server rejects such a body. The values are compared as JSON
values: a `json.Number` from the server consumer matches the same number in the spec. See
[Enums without a type](../../use-cases/codegen/models/enums.md#enums-without-a-type).

## No `init` for scalar enums

A string, integer, number or boolean enum now declares its values as a slice of constants:

```go
var statusEnum = []Status{
	StatusAvailable,
	StatusPending,
	StatusSold,
}
```

Before, an `init` function decoded the values from JSON. Enums without constants, such as dates, keep the `init`
function. `Validate` checks a scalar enum with a `switch` on the constants, and no longer calls `validate.EnumCase`.
The error message does not change.

## Custom templates

The enums of models, parameters and headers are declared by the `enumDeclarations` and `enumConstants` templates, from
the `GenEnum` field of a schema, parameter, header or items. If you override `schemavalidator.gotmpl`,
`server/parameter.gotmpl`, `server/responses.gotmpl`, `client/parameter.gotmpl` or `client/response.gotmpl`, compare
your copy with the new one.

## Constant names from #1672

[#1672](https://github.com/go-swagger/go-swagger/issues/1672) asked for an `x-go-const-names` extension. It ships as
`x-go-enum-varnames`. The generator also reads `x-enum-varnames`. See
[Name the constants](../../use-cases/codegen/models/enums.md#name-the-constants-x-go-enum-varnames).
