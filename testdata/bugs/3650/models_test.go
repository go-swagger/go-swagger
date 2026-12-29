// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/strfmt"
)

type validatable struct{ err error }

func (v validatable) Validate(strfmt.Registry) error { return v.err }

func TestValidate(t *testing.T) {
	r := func() io.Reader { return strings.NewReader("x") }
	sub := func(reader io.Reader) *Sub {
		s := new(Sub)
		s.SetReader(reader)
		return s
	}

	for _, tt := range []struct {
		name  string
		value runtime.Validatable
		want  string // empty when valid
	}{
		{"properties", &Holder{Reader: r(), Stream: r(), Readers: []io.Reader{r()}, ByName: map[string]io.Reader{"a": r()}}, ""},
		{"nil interface", &Holder{Stream: r()}, "reader in body is required"},
		{"nil stream", &Holder{Reader: r()}, "stream in body is required"},
		{"allOf", &Composed{Reader: r(), Stream: r()}, ""},
		{"allOf, nil interface", &Composed{Stream: r()}, "reader in body is required"},
		{"allOf, nil stream", &Composed{Reader: r()}, "stream in body is required"},
		{"tuple", &Pair{P0: r(), P1: r()}, ""},
		{"tuple, nil interface", &Pair{P1: r()}, "0 in body is required"},
		{"tuple, nil stream", &Pair{P0: r()}, "1 in body is required"},
		{"subtype", sub(r()), ""},
		{"subtype, nil interface", sub(nil), "reader in body is required"},
		{"noValidation false", &WithValidation{Value: validatable{}}, ""},
		{"noValidation false, nil", &WithValidation{}, "value in body is required"},
		{"noValidation false, invalid", &WithValidation{Value: validatable{errors.New("not valid")}}, "not valid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.value.Validate(strfmt.Default)
			switch {
			case tt.want == "" && err != nil:
				t.Errorf("got %v, want no error", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Errorf("got %v, want %q", err, tt.want)
			}
		})
	}
}
