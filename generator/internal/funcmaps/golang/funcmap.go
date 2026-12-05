// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package golang provides the Go-specific template function map used by the
// go-swagger code generator. Functions defined here are pure utilities with
// no dependency on the generator's own types (GenSchema, GenOperation, etc.).
package golang

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/kr/pretty"

	"github.com/go-openapi/codegen/funcmaps"
	codegenfuncs "github.com/go-openapi/codegen/funcmaps/golang"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/swag/stringutils"
	"github.com/go-swagger/go-swagger/generator/internal/naming"
)

// FuncMap returns the template functions of the go generator.
//
// It starts from [codegenfuncs.FuncMap] and adds the functions only go-swagger uses. The functions that mangle names
// (pascalize, camelize, humanize, dasherize) call mangler.
//
// With withSprig, the sprig functions come underneath: a function of the same name above always wins.
//
// Callers typically merge or coalesce additional entries (e.g. LanguageOpts-dependent or type-dependent functions) on
// top. Built-in template functions are never overridden.
func FuncMap(mangler naming.Mangler, withSprig bool) template.FuncMap {
	base := codegenfuncs.FuncMap(naming.GoMangler(mangler))
	f := funcmaps.Merge(base, goswaggerFuncMap(mangler))

	if withSprig {
		f = funcmaps.Coalesce(f, sprig.TxtFuncMap())
	}

	return f
}

func goswaggerFuncMap(mangler naming.Mangler) template.FuncMap {
	return template.FuncMap{
		"pascalize":   mangler.ExportedName,
		"camelize":    mangler.CamelName,
		"humanize":    mangler.HumanName,
		"dasherize":   mangler.CommandName,
		"mediaGoName": mediaGoName(mangler),
		"hasInsecure": func(arg []string) bool {
			return stringutils.ContainsStringsCI(arg, "http") || stringutils.ContainsStringsCI(arg, "ws")
		},
		"hasSecure": func(arg []string) bool {
			return stringutils.ContainsStringsCI(arg, "https") || stringutils.ContainsStringsCI(arg, "wss")
		},
		"dropPackage":        dropPackage,
		"containsPkgStr":     containsPkgStr,
		"padSurround":        padSurround,
		"inspect":            pretty.Sprint,
		"mediaTypeName":      mediaMime,
		"mdBlock":            markdownBlock,
		"httpStatus":         httpStatus,
		"cleanupEnumVariant": cleanupEnumVariant,
		"fold": func(in string) string {
			return foldReplacer.Replace(in)
		},
	}
}

var foldReplacer = strings.NewReplacer("\n", " ", "\r", "")

func replaceSpecialChar(in rune) string {
	switch in {
	case '.':
		return "-Dot-"
	case '+':
		return "-Plus-"
	case '-':
		return "-Dash-"
	case '#':
		return "-Hashtag-"
	case '=':
		return "-Equal-"
	case '!':
		return "-Bang-"
	case '~':
		return "-Tilde-"
	case '>':
		return "-GreaterThan-"
	case '<':
		return "-LessThan-"
	case '*':
		return "-Star-"
	case '/':
		return "-Slash-"
	}

	return string(in)
}

func cleanupEnumVariant(in string) string {
	var replaced strings.Builder

	for _, char := range in {
		replaced.WriteString(replaceSpecialChar(char))
	}

	return replaced.String()
}

// dropPackage returns the last component of a dot-separated name.
func dropPackage(str string) string {
	parts := strings.Split(str, ".")
	return parts[len(parts)-1]
}

// containsPkgStr returns true if str contains a package qualifier (e.g. "model.MyType").
func containsPkgStr(str string) bool {
	dropped := dropPackage(str)
	return dropped != str
}

func padSurround(entry, padWith string, i, ln int) string {
	res := make([]string, 0, i+max(ln-i-1, 0)+1)

	if i > 0 {
		for range i {
			res = append(res, padWith)
		}
	}

	res = append(res, entry)

	if ln > i {
		tot := ln - i - 1
		for range tot {
			res = append(res, padWith)
		}
	}

	return strings.Join(res, ",")
}

func httpStatus(code int) string {
	if name, ok := runtime.Statuses[code]; ok {
		return name
	}

	return fmt.Sprintf("Status %d", code)
}

const (
	mdNewLine      = "</br>"
	mimeParamParts = 2
)

var mdNewLineReplacer = strings.NewReplacer("\r\n", mdNewLine, "\n", mdNewLine, "\r", mdNewLine)

func markdownBlock(in string) string {
	in = strings.TrimSpace(in)

	return mdNewLineReplacer.Replace(in)
}

// mediaMime extracts the MIME type from a media type string, stripping
// any parameters after the first semicolon.
func mediaMime(orig string) string {
	return strings.SplitN(orig, ";", mimeParamParts)[0]
}

// mediaGoName converts a MIME media type string to a Go-style PascalCase name.
func mediaGoName(mangler naming.Mangler) func(string) string {
	return func(media string) string {
		return mangler.ExportedName(strings.ReplaceAll(media, "*", "Star"))
	}
}
