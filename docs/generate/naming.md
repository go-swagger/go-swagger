---
title: Naming
date: 2026-12-05T01:01:01-08:00
draft: true
weight: 70
---
# How go-swagger names things

go-swagger turns the names found in a spec (definitions, properties, operations, tags, parameters, enum values) into go
identifiers, file names and package names. After v0.36, it does this with
[`github.com/go-openapi/codegen/mangling`](https://pkg.go.dev/github.com/go-openapi/codegen/mangling).

Many generated names differ from v0.36. Use `--legacy-naming` to keep the names you have.

## Keep the v0.36 names

```
swagger generate server --legacy-naming --with-sprig -f ./swagger.yml
```

Or in the config file passed with `-C`:

```yaml
naming:
  legacy: true
templates:
  sprig: true
```

With both switches on, go-swagger generates the same code as v0.36. `--with-sprig` matters only if your custom
templates use [sprig](https://masterminds.github.io/sprig/) functions: see
[template functions](../reference/templates/template_layout.md#available-filters-in-templates).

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

A run of capitals glued to a lower-case word splits before its last capital, as in `XMLHttp` → `XML` + `Http`. An
operation id like `PATCHahumanProvidedEvent` gives `PatcHahumanProvidedEvent` (v0.36 kept it as is). Rename the
operation id in the spec, or set `x-go-name`, to get a better name.

## Initialisms

go-swagger knows the common initialisms (`ID`, `HTTP`, `URL`, `JSON`, `OK`, ...). Add your own with
`--additional-initialism`:

```
swagger generate model --additional-initialism=ACME --additional-initialism=xy -f ./swagger.yml
```

go-swagger upper-cases them: `xy` gives `XY`, and a property `get xy item` gives `GetXYItem`.
