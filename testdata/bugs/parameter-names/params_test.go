// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package restapi

import (
	"context"
	"io"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/runtime/middleware"
	"github.com/go-openapi/strfmt"

	client "github.com/go-swagger/go-swagger/testdata/bugs/parameter-names/client/operations"
	"github.com/go-swagger/go-swagger/testdata/bugs/parameter-names/restapi/operations"
)

func ptr[T any](v T) *T { return &v }

func check(t *testing.T, name string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

// newClient returns a client of a server that runs the handlers set by configure.
func newClient(t *testing.T, configure func(*operations.ParameterNamesAPI)) client.ClientService {
	t.Helper()
	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}
	api := operations.NewParameterNamesAPI(doc)
	configure(api)
	server := httptest.NewServer(api.Serve(nil))
	t.Cleanup(server.Close)

	transport := httptransport.New(strings.TrimPrefix(server.URL, "http://"), "/", []string{"http"})

	return client.New(transport, strfmt.Default)
}

func TestItem(t *testing.T) {
	var got *operations.GetItemParams
	c := newClient(t, func(api *operations.ParameterNamesAPI) {
		api.GetItemHandler = operations.GetItemHandlerFunc(func(params operations.GetItemParams) middleware.Responder {
			got = &params

			return operations.NewGetItemNoContent()
		})
	})

	params := client.NewGetItemParams()
	params.XRequestID = ptr(int64(7))
	params.PA, params.PA2 = "a", 1
	params.PL, params.PL2 = []string{"x", "y"}, []int64{1, 2}
	params.QA, params.QA2 = ptr("q"), ptr(int64(2))
	params.QL, params.QL2 = [][]string{{"a", "b"}, {"a"}}, [][]string{{"c"}}
	params.QM, params.QM2 = []int64{3, 4}, []string{"m", "n"}
	params.HA, params.HA2 = ptr("h"), ptr(int64(5))
	params.HL, params.HL2 = []string{"i", "j"}, []int64{6}
	if _, err := c.GetItem(params); err != nil {
		t.Fatal(err)
	}

	check(t, "x-request-id", got.XRequestID, params.XRequestID)
	check(t, "p-a", got.PA, params.PA)
	check(t, "p_a", got.PA2, params.PA2)
	check(t, "p-l", got.PL, params.PL)
	check(t, "p_l", got.PL2, params.PL2)
	check(t, "q-a", got.QA, params.QA)
	check(t, "q_a", got.QA2, params.QA2)
	check(t, "q-l", got.QL, params.QL)
	check(t, "q_l", got.QL2, params.QL2)
	check(t, "q-m", got.QM, params.QM)
	check(t, "q_m", got.QM2, params.QM2)
	check(t, "H-a", got.HA, params.HA)
	check(t, "H_a", got.HA2, params.HA2)
	check(t, "H-l", got.HL, params.HL)
	check(t, "H_l", got.HL2, params.HL2)

	// an invalid value is reported under the name of its parameter
	params.QA2 = ptr(int64(0))
	if _, err := c.GetItem(params); err == nil || !strings.Contains(err.Error(), "422") {
		t.Errorf("q_a: got error %v, want status 422", err)
	}
}

func TestItemURL(t *testing.T) {
	u := operations.GetItemURL{
		PA: "a", PA2: 1, PL: []string{"x", "y"}, PL2: []int64{1, 2},
		QA: ptr("q"), QA2: ptr(int64(2)), QM: []int64{3, 4}, QM2: []string{"m"},
	}
	built, err := u.Build()
	if err != nil {
		t.Fatal(err)
	}
	check(t, "path", built.Path, "/items/a/1/x,y/1,2")
	check(t, "query", built.RawQuery, "q-a=q&q-m=3&q-m=4&q_a=2&q_m=m")
}

func TestForm(t *testing.T) {
	var got *operations.PostFormParams
	c := newClient(t, func(api *operations.ParameterNamesAPI) {
		api.PostFormHandler = operations.PostFormHandlerFunc(func(params operations.PostFormParams) middleware.Responder {
			got = &params

			return operations.NewPostFormNoContent()
		})
	})

	params := client.NewPostFormParams()
	params.FA, params.FA2 = ptr("f"), ptr(int64(1))
	params.FL, params.FL2 = []string{"k", "l"}, []int64{2, 3}
	if _, err := c.PostForm(params); err != nil {
		t.Fatal(err)
	}

	check(t, "f-a", got.FA, params.FA)
	check(t, "f_a", got.FA2, params.FA2)
	check(t, "f-l", got.FL, params.FL)
	check(t, "f_l", got.FL2, params.FL2)
}

func TestFiles(t *testing.T) {
	var first, second string
	c := newClient(t, func(api *operations.ParameterNamesAPI) {
		api.PostFilesHandler = operations.PostFilesHandlerFunc(func(params operations.PostFilesParams) middleware.Responder {
			a, _ := io.ReadAll(params.FA)
			b, _ := io.ReadAll(params.FA2)
			first, second = string(a), string(b)

			return operations.NewPostFilesNoContent()
		})
	})

	params := client.NewPostFilesParams()
	params.FA = runtime.NamedReader("a.txt", strings.NewReader("first"))
	params.FA2 = runtime.NamedReader("b.txt", strings.NewReader("second"))
	if _, err := c.PostFilesContext(context.Background(), params); err != nil {
		t.Fatal(err)
	}

	check(t, "f-a", first, "first")
	check(t, "f_a", second, "second")
}
