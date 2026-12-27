// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package enumtest checks the enums and the default values of each format, in models, parameters and headers.
package enumtest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/strfmt"

	clientops "example.com/custom-formats/client/operations"
	"example.com/custom-formats/models"
	"example.com/custom-formats/restapi/operations"
)

type binder interface {
	BindRequest(r *http.Request, route *middleware.MatchedRoute) error
}

type model interface {
	Validate(formats strfmt.Registry) error
}

// formatCase holds the 3 values of the enum in JSON, the first one being the default too, and a valid value out of the enum.
type formatCase struct {
	name   string
	values [3]string
	other  string

	model        func() model
	enum         func() model
	params       func() binder
	clientParams func() any
	response     func() any
}

func pointer[T any](value T) *T { return &value }

var formatCases = []formatCase{
	{
		name: "decimal", values: [3]string{`1.5`, `2`, `2.5`}, other: `3`,
		model:        func() model { return new(models.MDecimal) },
		enum:         func() model { return new(models.EDecimal) },
		params:       func() binder { return pointer(operations.NewPostDecimalParams()) },
		clientParams: func() any { return clientops.NewPostDecimalParams().WithDefaults() },
		response:     func() any { return operations.NewPostDecimalOK() },
	},
	{
		name: "money", values: [3]string{`1.5`, `2`, `2.5`}, other: `3`,
		model:        func() model { return new(models.MMoney) },
		enum:         func() model { return new(models.EMoney) },
		params:       func() binder { return pointer(operations.NewPostMoneyParams()) },
		clientParams: func() any { return clientops.NewPostMoneyParams().WithDefaults() },
		response:     func() any { return operations.NewPostMoneyOK() },
	},
	{
		name: "cents", values: [3]string{`5`, `10`, `15`}, other: `20`,
		model:        func() model { return new(models.MCents) },
		enum:         func() model { return new(models.ECents) },
		params:       func() binder { return pointer(operations.NewPostCentsParams()) },
		clientParams: func() any { return clientops.NewPostCentsParams().WithDefaults() },
		response:     func() any { return operations.NewPostCentsOK() },
	},
	{
		name: "short", values: [3]string{`1`, `2`, `3`}, other: `4`,
		model:        func() model { return new(models.MShort) },
		enum:         func() model { return new(models.EShort) },
		params:       func() binder { return pointer(operations.NewPostShortParams()) },
		clientParams: func() any { return clientops.NewPostShortParams().WithDefaults() },
		response:     func() any { return operations.NewPostShortOK() },
	},
	{
		name: "sku", values: [3]string{`"K1"`, `"K2"`, `"K3"`}, other: `"K4"`,
		model:        func() model { return new(models.MSku) },
		enum:         func() model { return new(models.ESku) },
		params:       func() binder { return pointer(operations.NewPostSkuParams()) },
		clientParams: func() any { return clientops.NewPostSkuParams().WithDefaults() },
		response:     func() any { return operations.NewPostSkuOK() },
	},
	{
		name: "host", values: [3]string{`"10.0.0.1"`, `"10.0.0.2"`, `"::1"`}, other: `"10.0.0.9"`,
		model:        func() model { return new(models.MHost) },
		enum:         func() model { return new(models.EHost) },
		params:       func() binder { return pointer(operations.NewPostHostParams()) },
		clientParams: func() any { return clientops.NewPostHostParams().WithDefaults() },
		response:     func() any { return operations.NewPostHostOK() },
	},
	{
		name: "at", values: [3]string{`"27 Dec 26 10:00 UTC"`, `"28 Dec 26 10:00 UTC"`, `"29 Dec 26 10:00 UTC"`}, other: `"30 Dec 26 10:00 UTC"`,
		model:        func() model { return new(models.MAt) },
		enum:         func() model { return new(models.EAt) },
		params:       func() binder { return pointer(operations.NewPostAtParams()) },
		clientParams: func() any { return clientops.NewPostAtParams().WithDefaults() },
		response:     func() any { return operations.NewPostAtOK() },
	},
	{
		name: "wait", values: [3]string{`"3s"`, `"1m0s"`, `"2m0s"`}, other: `"5s"`,
		model:        func() model { return new(models.MWait) },
		enum:         func() model { return new(models.EWait) },
		params:       func() binder { return pointer(operations.NewPostWaitParams()) },
		clientParams: func() any { return clientops.NewPostWaitParams().WithDefaults() },
		response:     func() any { return operations.NewPostWaitOK() },
	},
}

func TestMain(m *testing.M) {
	operations.NewFormatsAPI(nil) // registers the formats
	m.Run()
}

func TestModelEnums(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			for _, value := range tc.values {
				checkModel(t, tc.model(), `{"re":`+value+`}`, "")
				for _, body := range []string{
					`"e":V`, `"ne":V`, `"ed":V`, `"l":[V]`, `"m":{"k":V}`, `"ref":V`, `"lref":[V]`, `"d":V`, `"nd":V`, `"ld":[V]`, `"dref":V`,
				} {
					body = `{` + strings.ReplaceAll(body, "V", value) + `,"re":` + value + `}`
					checkModel(t, tc.model(), body, "")
				}
				checkModel(t, tc.enum(), value, "")
			}

			for body, want := range map[string]string{
				`{"re":V}`:              "re in body should be one of",
				`{"re":R,"e":V}`:        "e in body should be one of",
				`{"re":R,"ne":V}`:       "ne in body should be one of",
				`{"re":R,"ed":V}`:       "ed in body should be one of",
				`{"re":R,"l":[R,V]}`:    "l.1 in body should be one of",
				`{"re":R,"m":{"k":V}}`:  "m.k in body should be one of",
				`{"re":R,"ref":V}`:      "ref in body should be one of",
				`{"re":R,"lref":[R,V]}`: "1 in body should be one of",
			} {
				checkModel(t, tc.model(), strings.NewReplacer("V", tc.other, "R", tc.values[0]).Replace(body), want)
			}
			checkModel(t, tc.enum(), tc.other, "should be one of")
		})
	}
}

func checkModel(t *testing.T, value model, body, want string) {
	t.Helper()

	if err := json.Unmarshal([]byte(body), value); err != nil {
		t.Errorf("%s: %v", body, err)

		return
	}
	err := value.Validate(strfmt.Default)
	if want == "" && err != nil {
		t.Errorf("%s: %v", body, err)
	}
	if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
		t.Errorf("%s: want %q, but got %v", body, want, err)
	}
	if want == "" {
		written, err := json.Marshal(value)
		if err != nil {
			t.Errorf("%s: %v", body, err)
		}
		if strings.HasPrefix(body, "{") {
			var before, after map[string]any
			if json.Unmarshal([]byte(body), &before) != nil || json.Unmarshal(written, &after) != nil {
				t.Fatalf("invalid JSON: %s", written)
			}
			for key := range before {
				if !reflect.DeepEqual(before[key], after[key]) {
					t.Errorf("%s: wrote %s", body, written)
				}
			}
		} else if string(written) != body {
			t.Errorf("%s: wrote %s", body, written)
		}
	}
}

func TestParamEnumsAndDefaults(t *testing.T) {
	for _, tc := range formatCases {
		t.Run(tc.name, func(t *testing.T) {
			first, second, third, other := raw(tc.values[0]), raw(tc.values[1]), raw(tc.values[2]), raw(tc.other)

			params := tc.params()
			if err := bind(params, url.Values{"r": {first}}); err != nil {
				t.Fatal(err)
			}
			checkDefaults(t, params, tc, "D", "XD", "Ed", "Ad")

			params = tc.params()
			if err := bind(params, url.Values{"r": {third}, "d": {third}, "ed": {third}, "e": {second}}); err != nil {
				t.Fatal(err)
			}
			for field, want := range map[string]string{"R": third, "D": third, "Ed": third, "E": second, "XD": first} {
				if got := text(params, field); got != want {
					t.Errorf("%s: want %s, but got %s", field, want, got)
				}
			}

			for _, param := range []string{"r", "e", "ed", "a"} {
				query := url.Values{"r": {first}}
				query.Set(param, other)
				if err := bind(tc.params(), query); err == nil || !strings.Contains(err.Error(), "should be one of") {
					t.Errorf("%s: want an enum error, but got %v", param, err)
				}
			}

			checkDefaults(t, tc.clientParams(), tc, "D", "XD", "Ed", "Ad")
			checkDefaults(t, tc.response(), tc, "XD")
		})
	}
}

// The generator can't check the default value of a custom format.
func TestUnreadableDefault(t *testing.T) {
	for name, build := range map[string]func(){
		"server": func() { operations.NewPostUnreadableParams() },
		"client": func() { clientops.NewPostUnreadableParams().WithDefaults() },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("want a panic, not a zero value")
				}
			}()
			build()
		})
	}
}

func bind(params binder, query url.Values) error {
	request := httptest.NewRequest(http.MethodPost, "/?"+query.Encode(), http.NoBody)
	route := &middleware.MatchedRoute{}
	route.Formats = strfmt.Default
	route.Consumer = runtime.ConsumerFunc(func(io.Reader, any) error { return nil })

	return params.BindRequest(request, route)
}

func checkDefaults(t *testing.T, value any, tc formatCase, fields ...string) {
	t.Helper()

	wants := map[string]string{
		"D": raw(tc.values[0]), "XD": raw(tc.values[0]), "Ed": raw(tc.values[1]), "Ad": raw(tc.values[0]) + ";" + raw(tc.values[1]),
	}
	for _, field := range fields {
		if got := text(value, field); got != wants[field] {
			t.Errorf("%T.%s: want default %s, but got %s", value, field, wants[field], got)
		}
	}
}

// text returns the text of a field. A slice gives the text of its elements.
func text(value any, field string) string {
	found := reflect.Indirect(reflect.ValueOf(value)).FieldByName(field)
	if found.Kind() == reflect.Pointer && found.IsNil() {
		return "nil"
	}
	found = reflect.Indirect(found)
	if found.Kind() == reflect.Slice {
		texts := make([]string, 0, found.Len())
		for i := range found.Len() {
			texts = append(texts, valueText(found.Index(i)))
		}

		return strings.Join(texts, ";")
	}

	return valueText(found)
}

func valueText(value reflect.Value) string {
	data, err := json.Marshal(value.Interface())
	if err != nil {
		return err.Error()
	}

	return raw(string(data))
}

// raw returns a JSON scalar without quotes.
func raw(value string) string { return strings.Trim(value, `"`) }
