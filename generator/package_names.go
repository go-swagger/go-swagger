// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
)

// packageNames indexes the package-level names of one target package: the types and the enum declarations of the
// models the data model holds. Names that only templates build, such as New{{ .GoName }}, are not indexed.
//
// The index detects two declarations with the same name. It never renames: the spec author picks other names with
// x-go-name or x-go-enum-varnames.
type packageNames struct {
	pkg     string
	byName  map[string]packageName
	clashed map[string]bool // clashed holds the type names already reported: their members are not reported again
	report  func(location, message string) error
}

const kindEnumConst = "enum constant"

// packageName is a declaration in the index.
type packageName struct {
	kind     string // kind is the kind of declaration, e.g. "type" or "enum constant"
	owner    string // owner names the schema that declares it
	location string // location is the JSON pointer of the schema, or empty
	typeName string // typeName is the Go name of the type that declares it
}

func (n packageName) String() string {
	return fmt.Sprintf("%s of %s", n.kind, n.owner)
}

// checkModelNames indexes the package-level names of models, in pkg. It reports each name that two declarations
// share as a [CodeNameConflict] warning, or returns an error wrapping [ErrNameConflict] with stop.
//
// models must be in a stable order, so the diagnostics are.
func checkModelNames(stop bool, d *diagnostics, pkg string, models []*GenDefinition) error {
	index := &packageNames{
		pkg:     pkg,
		byName:  make(map[string]packageName),
		clashed: make(map[string]bool),
		report: func(location, message string) error {
			if stop {
				if location != "" {
					return fmt.Errorf("%s: %s: %w", location, message, ErrNameConflict)
				}

				return fmt.Errorf("%s: %w", message, ErrNameConflict)
			}

			d.reportf(SeverityWarning, CodeNameConflict, location, "%s", message)

			return nil
		},
	}

	for _, model := range models {
		if model.External {
			continue
		}

		if err := index.addSchema(&model.GenSchema, pointerTo("definitions", model.Name)); err != nil {
			return err
		}

		for i := range model.ExtraSchemas {
			if err := index.addSchema(&model.ExtraSchemas[i], ""); err != nil {
				return err
			}
		}
	}

	return nil
}

// addSchema indexes the type of a rendered schema, and its enums.
func (x *packageNames) addSchema(schema *GenSchema, location string) error {
	typeName := schema.GoName
	if schema.IsExported && typeName != "" {
		if err := x.add(typeName, packageName{kind: "type", owner: schema.Name, location: location, typeName: typeName}); err != nil {
			return err
		}
	}

	for _, enum := range schema.enums {
		member := func(kind string) packageName {
			return packageName{kind: kind, owner: enum.owner, location: enum.location, typeName: typeName}
		}

		for _, c := range enum.Consts {
			if err := x.add(c.Name, member(kindEnumConst)); err != nil {
				return err
			}
		}

		if err := x.add(enum.SliceVar, member("enum variable")); err != nil {
			return err
		}

		if err := x.add(enum.ValuesFunc, member("enum values function")); err != nil {
			return err
		}
	}

	return nil
}

// add indexes one name, and reports it if another declaration has it already.
//
// When two types share a name, their members share names too: add reports the types only.
func (x *packageNames) add(name string, decl packageName) error {
	first, taken := x.byName[name]
	if !taken {
		x.byName[name] = decl

		return nil
	}

	if decl.kind == "type" && first.kind == "type" {
		x.clashed[name] = true
	} else if decl.typeName != "" && decl.typeName == first.typeName && x.clashed[decl.typeName] {
		return nil
	}

	hint := "Set x-go-name to choose another name"
	if first.kind == kindEnumConst || decl.kind == kindEnumConst {
		hint = "Set x-go-enum-varnames to choose the names of the constants"
	}

	return x.report(decl.location, fmt.Sprintf("%s and %s are both named %s in package %s: the code does not compile. %s",
		first, decl, name, x.pkg, hint))
}
