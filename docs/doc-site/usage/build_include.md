### How it works

`swagger build` adds your formats and your template functions to `swagger`. It works with every install, including the
released binaries and Windows, and needs the `go` command.

Write a package, in your module, that exports one of these functions, or both:

```go
package custom

// RegisterFormats adds string formats with Add, and number or integer formats with AddNumber.
func RegisterFormats(registry strfmt.ExtendedRegistry) error {
	registry.Add("sku", new(SKU), IsSKU)

	return registry.AddNumber("number", "decimal", new(Decimal), IsDecimal)
}

// AddFuncs adds functions for your templates. A function replaces the one of go-swagger with the same name.
func AddFuncs(funcs template.FuncMap) {
	funcs["shout"] = strings.ToUpper
}
```

Generated code calls the validators by name: `IsSKU` must be an exported function. See
[the rules](../use-cases/codegen/models/custom-formats.md#build-a-swagger-with-your-formats).

Then build a `swagger` in the directory of the module, and use it instead of the original:

```cmd
swagger build --with ./custom -o ./swagger-shop
./swagger-shop validate swagger.yaml
./swagger-shop generate server -f swagger.yaml
```

`--with` takes a path in your module, or the import path of a package in a module that yours requires. Repeat it to add
several packages: the last one wins when two of them add the same name. A package named `main`, or in an `internal`
directory, can't be used.

See [Custom formats](../use-cases/codegen/models/custom-formats.md#build-a-swagger-with-your-formats) for what changes in the generated
code.

Before it writes the output, `swagger build` runs the new binary, or loads the plugin, and stops if a format does not follow the rules. It
can't run a binary built for another system, with `GOOS` or `GOARCH`: that one shows the error when you first run it.

### Versions

The new binary has the go-swagger version of the `swagger` that builds it. It uses the dependencies of your module, with its `replace`
directives, so a package may get a newer version than in the released binary. Your `go.mod` does not change.

`swagger version` lists the packages. `swagger self-update` does not replace such a binary, since that would remove them: install the
new release, then run `swagger build` with it.

A `swagger` built from a checkout with local changes has no version to build again. Give it the directory of the source:

```cmd
swagger build --with ./custom -o ./swagger-shop --source ../go-swagger
```

### Build a plugin

`--plugin` builds the same package as a Go plugin, for the option `--template-plugin` of the `swagger` that builds it:

```cmd
swagger build --with ./custom --plugin -o custom.so
swagger generate server -f swagger.yaml -p custom.so
```

This `swagger` must be built with cgo: the released binaries and the docker images are not. The plugin gets the Go version, the build
flags and the dependencies of this `swagger`, and does not load in another one. Build it again after each update of `swagger`, on the machine
that runs it. Go plugins do not load on Windows.
