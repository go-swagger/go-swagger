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

## Check defaults with a plugin

The configuration file names a Go type. It does not load that type, so validation cannot use it.

A Go plugin can load the type and register it. The plugin exports:

```go
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("sku", new(custom.SKU), func(text string) bool {
		return len(text) > 0 && text[0] == 'K'
	})

	return registry.AddNumber("number", "decimal", new(custom.Decimal), custom.IsDecimal)
}
```

Build it with `go build -buildmode=plugin`, then pass the file:

```cmd
swagger validate -p formats.so swagger.yaml
swagger generate server -f swagger.yaml -C config.yaml -p formats.so
```

Validation then checks the `default` values and the `example` values of those formats. An alias in the configuration file is
checked with the format it stands for, once the plugin has registered that format. If nothing has registered the target, the
alias keeps its own name, so an alias such as `date` is still validated as `date`.

A format may come from the configuration file, from the plugin, or from both. The configuration file wins. When only the plugin
registers a format, generated code uses its Go type and registers the format in the constructors of the server and the clients.
Generated code must be able to import the Go type. If the plugin declares it in its `main` package, `swagger generate` stops with
an error, unless the configuration file gives another Go type for this format.

If two Go types come from packages with the same name, `swagger generate` stops with an error too: declare one of the formats in
the configuration file, with an `alias` for its package.

The validator of the plugin checks the spec. Generated code uses the `validator` of the configuration file, or accepts any value
the Go type can read.

The plugin and the `swagger` binary must be built with the same Go version, the same build flags, and the same version of every
package they share, not only `go-openapi/strfmt`. Go plugins need cgo. The released binaries and the docker images are built
without cgo, so they cannot load a plugin. Build `swagger` from source to load one. Go plugins do not load on Windows.

## Limits

Without a plugin, the generator does not run your Go code, so it can't check a `default` or an `enum` value of your formats.
`swagger validate` does not read the configuration file, and warns that it does not know them.

If your type can't read one of these values, the generated code panics: at startup for an `enum` in a model, and when it sets the
default values for a parameter. A type with `underlying: string` takes its `default` as is.

Without a plugin, the spec is still validated against `strfmt` for a format that you replace. If a `default` is valid for your
type only, `swagger generate` stops with an error: use `--skip-validation`, or pass a plugin that registers the new type.
