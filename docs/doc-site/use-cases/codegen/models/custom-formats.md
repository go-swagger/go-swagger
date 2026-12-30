---
title: Custom formats
weight: 25
description: Give a Go type to your own formats, or replace the Go type of a known format, with the configuration file.
---

The generator knows the formats of [`go-openapi/strfmt`](https://github.com/go-openapi/strfmt#supported-formats). Add your
own in the `formats` section of the [configuration file](../../../usage/reference/config_file.md):

```yaml
# config.yaml
formats:
  - format: decimal
    aliases: [money]
    type: number
    go_type: Decimal
    package: example.com/shop/custom
    ordered: cmp
    validator: IsDecimal
```

```cmd
swagger generate server -f swagger.yaml -C config.yaml
```

A property with `type: number, format: decimal`, or `format: money`, is then a `custom.Decimal`. This also works for
parameters, headers, array items and whole bodies.

Pass the same file to `generate client` and `generate model`.

## Write the Go type

The Go type must exist: the generated code imports its package. The generator does not read it, so a wrong name or a
missing method is an error of the Go compiler.

| `type` | Interface | Methods |
|---|---|---|
| `string` | `strfmt.Format` | `String`, `MarshalText`, `UnmarshalText` |
| `number`, `integer` | `strfmt.NumberFormat` | `String`, `MarshalJSON`, `UnmarshalJSON`, which write and read a JSON number, without quotes |

A type from another package works as is when it has these methods, such as `netip.Addr`:

```yaml
formats:
  - format: ip-addr
    type: string
    go_type: Addr
    package: net/netip
```

Wrap any other type in one of yours. `int` has no methods, so it can't be a format. `github.com/shopspring/decimal` writes
quoted strings, and its `Cmp` method takes a `decimal.Decimal`, so a wrapper needs both methods:

```go
package custom

import "github.com/shopspring/decimal"

type Decimal struct{ decimal.Decimal }

func (d Decimal) MarshalJSON() ([]byte, error) { return []byte(d.String()), nil }

func (d Decimal) Cmp(other Decimal) int { return d.Decimal.Cmp(other.Decimal) }

// IsDecimal accepts 2 decimals at most.
func IsDecimal(text string) bool {
	value, err := decimal.NewFromString(text)

	return err == nil && value.Exponent() >= -2
}
```

## Validate the values

`validator` names a `func(string) bool` of the same package. The generated code calls it with the text of the value.
Without a `validator`, any value that the Go type can read is valid.

## Keys

| Key | Value |
|---|---|
| `format` | the name of the format in the spec. Required |
| `aliases` | other names of the format in the spec |
| `type` | `string`, `number` or `integer`. Required with `go_type` |
| `go_type` | the exported Go type, without its package |
| `package` | the import path of its package. Required with `go_type` |
| `alias` | the import name of the package. By default, the last element of the path, with `ext` at the end if the generated code uses this name already |
| `validator` | an exported function of the package |
| `underlying` | what the Go type is declared from: `string`, `integer`, `float`, `bool` or `other` (default) |
| `zero` | the Go expression of the initial value, without the package. The default is `Decimal{}`, or `SKU("")` with `underlying: string` |
| `ordered` | how to check `minimum` and `maximum`: `native` (`<`), `cmp` (`a.Cmp(b)`), `cmp_pointer` (`a.Cmp(&b)`) or `none` |
| `multiple_of` | how to check `multipleOf`: `native`, `method` (`a.IsMultipleOf(b)`), `method_pointer` (`a.IsMultipleOf(&b)`) or `none` |

`ordered` and `multiple_of` apply to numbers and integers. They default to `native` when `underlying` is `integer` or `float`,
and to `none` otherwise. With `none`, the generator skips these validations, with a warning.

With `cmp` or `cmp_pointer`, `enum` and `uniqueItems` also call `Cmp`. Otherwise they compare the Go values with
`reflect.DeepEqual`, so set `ordered` for a type that has several representations of one number, such as `1.5` and `1.50` in
`shopspring/decimal`.

Set `underlying` when the Go type is not a struct, as in `type SKU string`.

Names are compared as `strfmt` does, without dashes: `date-time` and `datetime` are the same format. The generator stops with an
error when two entries use the same name or the same Go type.

## Replace a known format

An entry takes precedence over the format of the same name in `strfmt`:

```yaml
formats:
  - format: date-time
    type: string
    go_type: Timestamp
    package: example.com/shop/custom
```

The format keeps its swagger type: `date-time` can't become a number. `binary` can't be replaced, and takes no
alias: it is a stream in a body or in a response.

## Add an alias to a known format

Without `go_type`, an entry only adds names:

```yaml
formats:
  - format: duration
    aliases: [timeout]
```

`format: timeout` is then a `strfmt.Duration`.

## Registration

The generated server and client add the formats to the registry they use, which is `strfmt.Default` unless you give another
one to the client. This happens in `New{Name}API` and in the `New` functions of the client.

If you only use the models, register the formats before you call `Validate`:

```go
strfmt.Default.Add("sku", new(custom.SKU), custom.IsSKU) // a string format

numbers := strfmt.Default.(strfmt.ExtendedRegistry)
err := numbers.AddNumber("number", "decimal", new(custom.Decimal), custom.IsDecimal)
```

### Replace a validator

In a server, call `api.RegisterFormat`, or `api.RegisterNumberFormat` for a number or an integer, in `configure_{name}.go`.

For a client, register the format in the registry that you give it, before or after you create the client:

```go
formats := strfmt.NewFormats()
formats.Add("sku", new(custom.SKU), isKnownSKU)

api := client.NewHTTPClient(formats)
```

The generated code keeps a format that the registry has already with the same Go type, so another server or client of the same
program does not undo your validator.

`strfmt.Default` is shared by the whole program: two APIs can't use one format name with two Go types.

## Build a swagger with your formats

The configuration file names a Go type. It does not load that type, so validation cannot use it. Build a `swagger` that has your
types, with [swagger build](../../../usage/build.md). Export this function in the package of the types, or in another one:

```go
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("sku", new(SKU), IsSKU)

	return registry.AddNumber("number", "decimal", new(Decimal), IsDecimal)
}
```

```cmd
swagger build --with ./custom -o ./swagger-shop
./swagger-shop validate swagger.yaml
./swagger-shop generate server -f swagger.yaml
```

Validation then checks the `default` values and the `example` values of those formats. An alias in the configuration file is
checked with the format it stands for, once that format is registered. If nothing has registered the target, the alias keeps
its own name, so an alias such as `date` is still validated as `date`.

The [custom-formats example](https://goswagger.io/examples/guides/customizing-codegen/custom-formats/) does this for a string format and
a number format, with a server and a client.

You don't need the configuration file for a registered format: generated code uses its Go type and its validator. The constructors of
the server and the clients register both, so they accept the same values as `swagger validate`:

```go
registry.Add("sku", new(custom.SKU), custom.IsSKU)
```

Generated code must be able to name what you register:

  - the Go type is exported, and not generic;
  - the validator is an exported function, not a closure, a method or a generic function. It may be in another package than the Go type;
  - neither is in a `main` package.

Otherwise `swagger build` stops with an error, and does not write the new `swagger`.

### With a configuration file

An entry of the configuration file for the same format wins over the registered one. Write one to set `alias` for a package, when
`swagger generate` stops because two packages have the same name.

If the entry has the registered Go type, `swagger generate` compares the two:

  - `type`, `underlying`, `ordered` and `multiple_of` must match the Go type. Otherwise it stops, with the value to write;
  - you can omit `underlying`, `ordered`, `multiple_of`, `zero` and `validator`: they come from the registered format. A message lists
    the ones that it sets.

An official `swagger` can't see the Go type, and uses the defaults of the [keys](#keys). With the same file, it skips `minimum` for a
number whose `ordered: cmp` you omitted. Write these keys if you also use the file with an official `swagger`.

If the entry has another Go type, the generated code uses this one, and the spec is validated with the registered one, with a warning.

## Check defaults with a plugin

A Go plugin can register the formats of a `swagger` that you built with cgo. The released binaries and the docker images are built
without cgo, so they cannot load a plugin. Go plugins do not load on Windows.

The package is the same as above, and `swagger build --plugin` builds it for the `swagger` that runs the command:

```cmd
swagger build --with ./custom --plugin -o formats.so
swagger validate -p formats.so swagger.yaml
swagger generate server -f swagger.yaml -C config.yaml -p formats.so
```

You can also write a `main` package that exports `RegisterFormats`, and build it with `go build -buildmode=plugin`. The plugin
and the `swagger` binary must then be built with the same Go version, the same build flags, and the same version of every
package they share, not only `go-openapi/strfmt`. Declare the Go types and the validators in another package, which generated code can
import: with any of them in its `main` package, the plugin does not load.

## Limits

An official `swagger`, without a plugin, does not run your Go code, so it can't check a `default` or an `enum` value of your formats.
`swagger validate` does not read the configuration file, and warns that it does not know them.

If your type can't read one of these values, the generated code panics: at startup for an `enum` in a model, and when it sets the
default values for a parameter. A type with `underlying: string` takes its `default` as is.

It also validates the spec against `strfmt` for a format that you replace. If a `default` is valid for your type only,
`swagger generate` stops with an error: use `--skip-validation`, or [build a swagger](#build-a-swagger-with-your-formats) that
has the new type.
