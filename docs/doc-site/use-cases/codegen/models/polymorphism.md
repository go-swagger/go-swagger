---
title: Base types and subtypes
weight: 70
description: Polymorphic models with discriminator and allOf.
---

A definition with a [`discriminator`][discriminator] is a base type. The generator turns it into a Go interface, turns
each subtype into a struct that implements it, and adds factory functions that read the discriminator and return the
right struct.

The example [`polymorphism`][example] runs a generated server and client on a hierarchy of three levels, with both
kinds of intermediate types. Its tests send a polymorphic value in each position this page describes.

## Declare a base type and its subtypes

{{< try preset="polymorphism" open="models/pet.go" >}}

<!-- example: models/polymorphism/base -->
```yaml
definitions:
  Pet:
    type: object
    discriminator: petType
    required: [petType, name]
    properties:
      petType:     # the discriminator
        type: string
      name:
        type: string
  Dog:
    allOf:
      - $ref: '#/definitions/Pet'
      - type: object
        properties:
          packSize:
            type: integer
            format: int32
  cat:
    allOf:
      - $ref: '#/definitions/Pet'
      - type: object
        properties:
          huntingSkill:
            type: string
```

`Pet` becomes an interface. It embeds `runtime.Validatable` and `runtime.ContextValidatable`, and has a getter and a
setter for each property: `Name() *string`, `SetName(*string)`, `PetType() string`, `SetPetType(string)`. The
discriminator getter returns a `string`, never a pointer.

A subtype is an `allOf` whose first member is a `$ref` to the base type. `Dog` and `cat` become the structs `Dog` and
`Cat`, and both implement `Pet`:

* Their own properties are exported fields: `PackSize int32`.
* The base type's properties are unexported fields, reached through the accessors.
* `PetType()` returns the discriminator value of the type: here the definition name, `"Dog"` or `"cat"`. The match is
  case-sensitive: `"Cat"` is rejected.
* `SetPetType` does nothing.
* `json.Marshal` always writes `petType`. `json.Unmarshal` into a `Dog` rejects any `petType` other than `"Dog"`.

```go
d := &models.Dog{PackSize: 3}
d.SetName(conv.Pointer("Rex"))
```

The discriminator must be listed in `required`, or `swagger generate` rejects the spec. Declare it `type: string`: an
`integer` discriminator passes the spec check, but the generated code does not compile. Its valid values are the
discriminator values of the base type and of the types below it. The generator ignores `enum`, `maxLength` and any
other validation on it.

## Change the discriminator value: `x-discriminator-value` and `x-class`

The discriminator value of a type is its `x-discriminator-value`, else its `x-class`, else its definition name.
`x-go-name` changes the Go type only.

<!-- example: models/polymorphism/x-class -->
```yaml
definitions:
  Pet:
    type: object
    discriminator: petType
    required: [petType]
    properties:
      petType:
        type: string
  Dog:
    x-class: dog
    allOf:
      - $ref: '#/definitions/Pet'
      - type: object
        properties:
          packSize:
            type: integer
```

`Dog.PetType()` returns `"dog"`. `UnmarshalPet` accepts `"dog"` and rejects `"Dog"`. `x-discriminator-value: dog`
does the same, and works on the base type too.

## Read a base type from JSON

`json.Unmarshal` cannot fill a Go interface: decoding into a `Pet` fails with
`json: cannot unmarshal object into Go value of type models.Pet`. Use the two factories generated in `pet.go`,
`UnmarshalPet` and `UnmarshalPetSlice`. They read `petType` first, then decode into the matching struct:

```go
pets, err := models.UnmarshalPetSlice(r, runtime.JSONConsumer())
// pets[0] is a *models.Dog, pets[1] a *models.Cat
```

With the `base` example:

| JSON | `UnmarshalPet` returns |
|---|---|
| `{"petType":"Dog","name":"Rex","packSize":3}` | `*models.Dog` |
| `{"petType":"cat","name":"Tom"}` | `*models.Cat` |
| `{"petType":"Cat","name":"Tom"}` | error `invalid petType value: "Cat"` (422) |
| `{"name":"Rex"}` or `null` | error `petType in body is required` |
| `{"petType":"Pet","name":"Rex"}` | an unexported `*models.pet`, which implements `Pet` |

The factories do not call `Validate`: `{"petType":"cat"}` decodes even though `name` is required.

To write JSON, call `json.Marshal` on a `Pet` or a `[]Pet`. Each subtype has its own `MarshalJSON`, which writes the
discriminator.

## Use a base type in another object

<!-- example: models/polymorphism/container -->
```yaml
definitions:
  Pet:
    type: object
    discriminator: petType
    required: [petType]
    properties:
      petType:
        type: string
  Dog:
    allOf:
      - $ref: '#/definitions/Pet'
      - type: object
        properties:
          packSize:
            type: integer
  Kennel:
    type: object
    required: [pets]
    properties:
      favorite:    # a base type
        $ref: '#/definitions/Pet'
      pets:        # an array of a base type
        type: array
        items:
          $ref: '#/definitions/Pet'
      guard:       # a subtype
        $ref: '#/definitions/Dog'
```

| Property | Go field | Access |
|---|---|---|
| `favorite` | unexported, `Pet` | `Favorite()`, `SetFavorite(Pet)` |
| `pets` | unexported, `[]Pet` | `Pets()`, `SetPets([]Pet)` |
| `guard` | `Guard *Dog` | a subtype is an ordinary struct |

`Kennel` has its own `UnmarshalJSON`, which calls `UnmarshalPet` and `UnmarshalPetSlice`, so `json.Unmarshal` into a
`Kennel` works. Two quirks:

* An empty `pets` array decodes to `nil`. `Validate` then reports the required `pets` as missing, and `json.Marshal`
  writes `"pets":null`. An array of ordinary objects keeps `[]`.
* A `null` element does not decode: `json.Unmarshal` fails with `petType in body is required`. A `nil` element set
  with `SetPets` fails `Validate` with `pets.1 in body is required`, unless the items have `x-nullable: true`.

## Deeper hierarchies: intermediate types

A subtype that another definition extends is an intermediate type. It may repeat the `discriminator` of its base type,
or not: both specs give the same code.

<!-- example: models/polymorphism/intermediate -->
```yaml
definitions:
  Pet:
    type: object
    discriminator: petType
    required: [petType, name]
    properties:
      petType: {type: string}
      name: {type: string}
  Mammal:          # an intermediate type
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
  Cat:
    x-discriminator-value: cat
    allOf:
      - $ref: '#/definitions/Mammal'
```

`Mammal` becomes an interface that embeds `Pet`, with `Legs()` and `SetLegs(int64)`, an unexported struct `mammal`,
and the factories `UnmarshalMammal` and `UnmarshalMammalSlice`. `Dog` and `Cat` implement both `Mammal` and `Pet`.

| JSON | `UnmarshalPet` returns | `UnmarshalMammal` returns |
|---|---|---|
| `{"petType":"Dog","name":"Rex","legs":4,"packSize":3}` | `*models.Dog` | `*models.Dog` |
| `{"petType":"cat","name":"Tom","legs":4}` | `*models.Cat` | `*models.Cat` |
| `{"petType":"Mammal","name":"M","legs":2}` | `*models.mammal` | `*models.mammal` |
| `{"petType":"Pet","name":"Rex"}` | `*models.pet` | error `invalid petType value: "Pet"` |

When the intermediate type does not repeat the discriminator, `swagger generate` logs an `info` diagnostic,
`codegen.polymorphism`:

```
INFO "Mammal" extends "Pet" and is extended in turn: it is an intermediate type, with the discriminator "petType" it inherits
```

## An intermediate type with its own discriminator

An intermediate type may declare a discriminator of its own, for its subtree:

<!-- example: models/polymorphism/switched -->
```yaml
definitions:
  Pet:
    type: object
    discriminator: petType
    required: [petType]
    properties:
      petType: {type: string}
  Bird:
    discriminator: species
    allOf:
      - $ref: '#/definitions/Pet'
      - type: object
        required: [species]
        properties:
          species: {type: string}
  Parrot:
    allOf:
      - $ref: '#/definitions/Bird'
      - type: object
        properties:
          words: {type: integer}
  Canary:
    allOf:
      - $ref: '#/definitions/Bird'
```

A value below `Bird` carries both fields, and both hold the discriminator value of its own type: a `Parrot` is
`{"petType":"Parrot","species":"Parrot"}`. `UnmarshalPet` reads `petType` and passes the values of `Bird`, `Parrot`
and `Canary` to `UnmarshalBird`, which reads `species`. `json.Marshal` writes both fields.

| JSON | `UnmarshalPet` and `UnmarshalBird` return |
|---|---|
| `{"petType":"Parrot","species":"Parrot","words":3}` | `*models.Parrot` |
| `{"petType":"Bird","species":"Bird"}` | `*models.bird` |
| `{"petType":"Parrot"}` | error `species in body is required` |
| `{"petType":"Parrot","species":"Canary"}` | error `invalid petType value: "Parrot"` |

`swagger generate` logs an `info` diagnostic, `codegen.polymorphism`, for each such type:

```
INFO "Bird" declares the discriminator "species" for its subtree, below "petType" of "Pet": its descendants carry petType, species
```

Declare the new discriminator as a property, and list it in `required`. When neither discriminator is a property, as
in a spec read with `--skip-validation`, the factories do not check that the two fields agree.

## Do not expand the spec

`--with-expand` and `swagger expand` replace each `$ref` with a copy of its target, and so drop the link between a
subtype and its base type. On the `base` example, `Dog` and `Cat` become plain structs with exported `Name` and
`PetType` fields, they no longer implement `Pet`, and `UnmarshalPet` knows only `"Pet"`. On the `container` example,
the generated code does not compile.

Keep the default minimal flattening, or use `--with-flatten=full`. See the
[spec preprocessing options](../../../usage/reference/codegen_options.md#spec-preprocessing-options).

## Known limitations

* A definition with two base types, such as `RoboDog`, an `allOf` of `$ref: Pet` and `$ref: Toy`, is left out of the
  hierarchies, with a `codegen.polymorphism` warning. It is a struct that embeds `Pet` and `Toy`, and holds a value of
  each: `{"petType":"Dog","toyType":"Ball"}` decodes into a `*Dog` and a `*Ball`. `RoboDog` is not a valid
  discriminator value.

[discriminator]: https://github.com/OAI/OpenAPI-Specification/blob/main/versions/2.0.md#composition-and-inheritance-polymorphism
[example]: https://github.com/go-swagger/examples/tree/master/polymorphism
