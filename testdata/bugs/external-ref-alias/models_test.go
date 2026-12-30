// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package models

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/strfmt"
)

// The aliases are the external types themselves: these assignments do not build with defined types.
var (
	_ *time.Time       = new(TimeAlias)
	_ *time.Time       = new(TimeAliasAlias)
	_ *url.URL         = new(TupleURLAlias)
	_ *http.Header     = new(HeaderAlias)
	_ *strfmt.DateTime = new(DateTimeAlias)
	_ *[]byte          = new(BytesAlias)
	_ *io.Reader       = new(ReaderAlias)
	_ *io.Reader       = new(StreamAlias)
	_ *OtherName       = new(RenamedAlias)
)

// An external object is embedded in a struct, like a generated object.
var (
	_ = StampRef{Time: time.Time{}}
	_ = StampRefRef{StampRef: StampRef{}}
	_ = URLRef{URL: url.URL{}}
	_ = URLRefRef{URLRef: URLRef{}}
	_ = ComposedURLRef{URL: url.URL{}}
)

func TestJSON(t *testing.T) {
	const input = `{"time":"2020-01-02T03:04:05Z","times":["2021-01-02T03:04:05Z"],"headers":{"a":{"X-A":["1"]}}}`

	var holder Holder
	if err := json.Unmarshal([]byte(input), &holder); err != nil {
		t.Fatal(err)
	}
	if err := holder.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}
	if holder.Time.Year() != 2020 || holder.Times[0].Year() != 2021 || holder.Headers["a"].Get("X-A") != "1" {
		t.Errorf("unexpected values: %+v", holder)
	}
}

func TestJSONStruct(t *testing.T) {
	const input = `{"optStamp":"2021-01-02T03:04:05Z","stamp":"2020-01-02T03:04:05Z",` +
		`"stamps":["2022-01-02T03:04:05Z"],"time":"2020-01-02T03:04:05Z"}`

	var holder Holder
	if err := json.Unmarshal([]byte(input), &holder); err != nil {
		t.Fatal(err)
	}
	if err := holder.Validate(strfmt.Default); err != nil {
		t.Fatal(err)
	}
	if holder.Stamp.Year() != 2020 || holder.OptStamp.Year() != 2021 || holder.Stamps[0].Year() != 2022 {
		t.Errorf("unexpected values: %+v", holder)
	}

	var u, back URLRefRef
	if err := json.Unmarshal([]byte(`{"Scheme":"https","Host":"example.com"}`), &u); err != nil {
		t.Fatal(err)
	}
	if u.String() != "https://example.com" {
		t.Errorf("unexpected url: %q", u.String())
	}
	buf, err := json.Marshal(u)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(buf, &back); err != nil || back != u {
		t.Errorf("got %+v, %v, want %+v", back, err, u)
	}
	if err := u.Validate(strfmt.Default); err != nil {
		t.Error(err)
	}
}

func TestValidate(t *testing.T) {
	if err := new(Holder).Validate(strfmt.Default); err == nil || !strings.Contains(err.Error(), "time in body is required") {
		t.Errorf("got %v, want an error on time", err)
	}
	if err := (&Readers{Reader: strings.NewReader("x")}).Validate(strfmt.Default); err == nil || !strings.Contains(err.Error(), "stream in body is required") {
		t.Errorf("got %v, want an error on stream", err)
	}
}

func TestDeepCopy(t *testing.T) {
	now := time.Now()
	in := &Holder{Time: &now, Bytes: []byte("abc"), Times: []TimeAlias{now}, Renamed: []string{"a"}}
	out := in.DeepCopy()

	in.Bytes[0], in.Times[0], in.Renamed[0] = 'z', time.Time{}, "z"
	*in.Time = time.Time{}

	if string(out.Bytes) != "abc" || out.Times[0].IsZero() || out.Renamed[0] != "a" || out.Time.IsZero() {
		t.Errorf("the copy shares values with its source: %+v", out)
	}

	now = time.Now()
	withStamp := &Holder{Stamp: StampRef{Time: now}, OptStamp: StampRefRef{StampRef: StampRef{Time: now}}}
	stamps := withStamp.DeepCopy()
	withStamp.Stamp.Time, withStamp.OptStamp.Time = time.Time{}, time.Time{}
	if stamps.Stamp.IsZero() || stamps.OptStamp.IsZero() {
		t.Errorf("the copy shares values with its source: %+v", stamps)
	}
}
