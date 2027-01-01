// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/go-openapi/codegen/gentesting"
	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

// TestServerContract checks the server generated for todolist.allparams.yml: the params each operation binds
// from a request, the requests it refuses, and the responses its responders write.
func TestServerContract(t *testing.T) {
	tg := generateServer(t, "../testdata/codegen/todolist.allparams.yml")
	t.Parallel()

	drv := tg.Build(t)
	srv := gentest.NewServer(t, drv, tg.ModulePath())

	get := func(target string) gentesting.Request {
		u, _ := url.Parse(target)

		return gentesting.Request{Method: http.MethodGet, Path: u.Path, Query: u.Query()}
	}

	t.Run("binds query params", func(t *testing.T) {
		srv.Binds(t, get("/tasks?size=5&completed=true"), "GetTasks", map[string]any{"Size": 5, "Completed": true})
		srv.Binds(t, get("/tasks"), "GetTasks", map[string]any{"Size": 20, "Completed": nil}) // the default of size
		srv.Binds(t, get("/withBoolDefault"), "WithBoolDefault", map[string]any{"Verbose": false})
		srv.Binds(t, get("/withArray?sha256="+sha("a")+"&sha256="+sha("b")), "WithArray",
			map[string]any{"Sha256": []string{sha("a"), sha("b")}})
	})

	t.Run("binds the path and the body", func(t *testing.T) {
		srv.Binds(t, gentesting.Request{Method: http.MethodPut, Path: "/tasks/3", Body: `{"content":"hello"}`},
			"UpdateTask", map[string]any{"ID": 3})
		srv.Binds(t, gentesting.Request{
			Method: http.MethodPost, Path: "/tasks", Query: url.Values{"type": {"x"}},
			Body: `{"content":"hello","completed":true}`,
		},
			"CreateTask", map[string]any{"Type": "x"})
	})

	t.Run("refuses invalid requests", func(t *testing.T) {
		srv.Refuses(t, gentesting.Request{Method: http.MethodDelete, Path: "/tasks/0"}, http.StatusUnprocessableEntity,
			gentesting.ErrorContains("id in path should be greater than or equal to 1"))
		srv.Refuses(t, get("/tasks?size=big"), http.StatusUnprocessableEntity,
			gentesting.ErrorContains("size in query must be of type int32"))
		srv.Refuses(t, get("/withArray"), http.StatusUnprocessableEntity,
			gentesting.ErrorContains("sha256 in query is required"))
		srv.Refuses(t, get("/withArray?sha256=short"), http.StatusUnprocessableEntity,
			gentesting.ErrorContains("should be at least 64 chars long"))
		srv.Refuses(t, gentesting.Request{Method: http.MethodPost, Path: "/tasks", Body: `{"completed":true}`},
			http.StatusUnprocessableEntity, gentesting.ErrorContains("content in body is required"))
	})

	t.Run("writes responses", func(t *testing.T) {
		srv := gentest.NewServer(t, drv, tg.ModulePath()) // its own replies

		srv.Serves(t, get("/tasks"), gentesting.Response{Status: http.StatusNotImplemented}) // no reply set

		srv.Replies(t, "UpdateTask", gentest.Reply("UpdateTaskOK").WithPayload(`{"id":3,"content":"hello"}`))
		// createdAt is a strfmt.DateTime value: omitempty does not drop a zero struct, so it encodes the zero time
		srv.Serves(t, gentesting.Request{Method: http.MethodPut, Path: "/tasks/3", Body: `{"content":"hello"}`},
			gentesting.Response{Status: http.StatusOK, Body: `{"id":3,"content":"hello","createdAt":"0001-01-01T00:00:00.000Z"}`})

		srv.Replies(t, "DeleteTask", gentest.Reply("DeleteTaskNoContent"))
		srv.Serves(t, gentesting.Request{Method: http.MethodDelete, Path: "/tasks/3"},
			gentesting.Response{Status: http.StatusNoContent})

		srv.Replies(t, "GetTasks", gentest.Reply("GetTasksDefault", http.StatusTeapot))
		srv.Serves(t, get("/tasks"), gentesting.Response{Status: http.StatusTeapot})
	})
}

// sha returns a 64 character string, the length the spec wants for sha256.
func sha(c string) string {
	b := make([]byte, 64)
	for i := range b {
		b[i] = c[0]
	}

	return string(b)
}
