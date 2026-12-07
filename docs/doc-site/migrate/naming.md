---
title: Naming
weight: 10
description: How generated names change, and how to keep the v0.36 names
---
## How go-swagger names things

go-swagger turns the names found in a spec (definitions, properties, operations, tags, parameters, enum values) into go
identifiers, file names and package names. From v0.37, it does this with
[`github.com/go-openapi/codegen/mangling`](https://pkg.go.dev/github.com/go-openapi/codegen/mangling).

Many generated names differ from v0.36. Use `--legacy-naming` to keep the names you have:

```sh
swagger generate server --legacy-naming -f ./swagger.yml
```

or, in the configuration file passed with `-C`:

```yaml
naming:
  legacy: true
```

`--legacy-naming` also applies to the name functions your templates call: `pascalize`, `camelize`, `humanize`,
`dasherize`, `snakize`.

## What changes

| Name in the spec | v0.36 and `--legacy-naming` | Default | Rule |
|---|---|---|---|
| `get pet by id` (local variable) | `getPetById` | `getPetByID` | initialisms apply in every name |
| `ids` | `Ids` | `IDs` | plural initialisms |
| `GONE`, `JWK` | `GONE`, `JWK` | `Gone`, `Jwk` | a run of capitals that is not a known initialism is a word |
| `GONE`, `JWK` (file names) | `g_o_n_e.go`, `j_w_k.go` | `gone.go`, `jwk.go` | the same rule in file names |
| `404` | `Nr404` | `FourHundredAndFour` | a leading number is spelled out |
| `+1`, `-1` | `Plus1`, `Minus1` | `PlusOne`, `MinusOne` | a sign is spelled out with the number |
| `#donuts` (tag) | `Donuts`, package `hash_tag_donuts` | `HashDonuts`, package `hash_donuts` | a leading symbol is spelled out |
| `123abc` (tag) | `Nr123abc`, package `nr123abc` | `OneHundredAndTwentyThreeAbc`, package `one_hundred_and_twenty_three_abc` | the same in package names |
| `rate%` | `Rate` | `RatePercent` | a trailing symbol is spelled out |
| `get /pets/{id}` | `GetPetsID` | `GetPetsID` | a symbol between words separates them (no change) |
| `Les Misérables` | `LesMisérables` | `LesMiserables` | names are folded to ASCII |
| `field's` (file name) | `field_s.go` | `fields.go` | an apostrophe inside a word is dropped |
| `select` (tag) | package `select_default` | package `select_swagger` | a package named like a go keyword gets `_swagger` |
| `main`, `v2` (tag) | package `main`, `v2` | package `main_swagger`, `version2` | names the go tool treats in a special way are repaired |
| `type` (property) | local `typeField` | local `typeVarField` | a go keyword is repaired in local variable names |

Two names that differ only by a symbol now get different identifiers. In v0.36, the enum values `rate` and `rate%`
both gave the constant `RateRate`, and the generated code did not build.

A run of capitals glued to a lower-case word splits before its last capital, as in `XMLHttp` -> `XML` + `Http`. An
operation id like `PATCHahumanProvidedEvent` gives `PatcHahumanProvidedEvent` (v0.36 kept it as is). Rename the
operation id in the spec, or set `x-go-name`, to get a better name.

## Keep one name

To keep a single name and adopt the new rules for the rest, set `x-go-name` on the definition, property, parameter or
operation in the spec:

```yaml
definitions:
  JWK:
    type: object
    x-go-name: JWK
```

## Initialisms

go-swagger knows the common initialisms (`ID`, `HTTP`, `URL`, `JSON`, `OK`, ...). Add your own with
`--additional-initialism`:

```sh
swagger generate model --additional-initialism=ACME --additional-initialism=xy -f ./swagger.yml
```

go-swagger upper-cases them: `xy` gives `XY`, and a property `get xy item` gives `GetXYItem`.
