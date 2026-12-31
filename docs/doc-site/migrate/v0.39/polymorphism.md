---
title: Base types and subtypes
weight: 40
description: Changes to the code generated for polymorphic models
---
v0.39.0 fixes many hierarchies that did not build or did not decode: maps, arrays of arrays and tuples of a base type,
values that name the base type, intermediate types with or without their own discriminator, and `--with-deep-copy`.
Code that did not build has nothing to migrate. This page lists the changes to code that built with v0.38.

See [Base types and subtypes](../../use-cases/codegen/models/polymorphism.md) for the rules.

## An intermediate type is an interface

A subtype that another definition extends is an intermediate type, whether or not it repeats the `discriminator` of
its base type. v0.38 handled only the intermediate type that repeats it. With this spec:

```yaml
definitions:
  Pet:
    type: object
    discriminator: petType
    required: [petType, name]
    properties:
      petType: {type: string}
      name: {type: string}
  Mammal:          # no discriminator of its own
    allOf:
      - $ref: '#/definitions/Pet'
      - type: object
        properties:
          legs: {type: integer}
  Dog:
    allOf:
      - $ref: '#/definitions/Mammal'
      - type: object
        properties:
          packSize: {type: integer}
```

| | v0.38 | v0.39 |
|---|---|---|
| `Mammal` | a struct, with a field `Legs` | an interface that embeds `Pet`, with `Legs()` and `SetLegs(int64)` |
| `Dog` | a struct that embeds `Mammal` | a struct that implements `Mammal` and `Pet`; `legs` is a private field |
| `json.Marshal` of a `Dog` | writes `"petType":"Mammal"` | writes `"petType":"Dog"` |
| `UnmarshalPet` of `{"petType":"Dog"}` | error `invalid petType value: "Dog"` | a `*models.Dog` |
| `UnmarshalPet` of `{"petType":"Mammal"}` | a `*models.Mammal` | an unexported `*models.mammal`, which implements `Mammal` |

v0.39 adds the factories `UnmarshalMammal` and `UnmarshalMammalSlice`.

Code that builds a `Mammal{}` literal, reads the field `Legs` or the embedded `Dog.Mammal` no longer compiles. Build
the subtype instead, and use the accessors:

```go
// v0.38
d := &models.Dog{Mammal: models.Mammal{Legs: 4}, PackSize: 3}

// v0.39
d := &models.Dog{PackSize: 3}
d.SetLegs(4)
```

Data written by v0.38 with `"petType":"Mammal"` for a `Dog` decodes as a `Mammal` and loses `packSize`.

`swagger generate` logs an `info` diagnostic, `codegen.polymorphism`, for each intermediate type that does not repeat
the discriminator:

```
INFO "Mammal" extends "Pet" and is extended in turn: it is an intermediate type, with the discriminator "petType" it inherits
```

## Strict additional properties

With `--strict-additional-properties`, a base type, an intermediate type, a subtype and a type with a polymorphic
property accepted any unknown key. They now return `json: unknown field` for a key that no type of the hierarchy
declares. Payloads that relied on this now fail to decode. A map of `additionalProperties` still keeps unknown keys.

## Subtypes keep their additional properties

A subtype dropped the keys of `additionalProperties`, whichever type of its hierarchy allowed them. It now decodes
them into a map and writes them back. `json.Marshal` of such a value may write more keys than with v0.38.

The same goes for a base or an intermediate type whose `additionalProperties` sits in an inline `allOf` member. When
that `additionalProperties` has a schema, such as `{type: string}`, v0.38 lost the whole member: the interface now has
a getter and a setter for each of its properties, and the values of the map are validated.

## Properties renamed with x-go-name

A property of a base type or an intermediate type with `x-go-name` was written under its Go name, and could not be
read back. It is now written under its JSON name. The same goes for the discriminator, and for an object that holds a
polymorphic property. Convert the JSON you stored with v0.38.
