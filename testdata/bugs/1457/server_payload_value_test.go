// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore
// +build ignore

package operations

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-openapi/runtime"

	"payload-value-1457/models"
)

func write(t *testing.T, resp interface {
	WriteResponse(rw http.ResponseWriter, producer runtime.Producer)
}, producer runtime.Producer,
) string {
	t.Helper()

	rec := httptest.NewRecorder()
	resp.WriteResponse(rec, producer)

	return strings.TrimSpace(rec.Body.String())
}

// TestPayloadValue sets every kind of payload by value: the methods take the address of a model, and copy the others.
func TestPayloadValue(t *testing.T) {
	json := runtime.JSONProducer()

	t.Run("a model is copied, then pointed to", func(t *testing.T) {
		pet := models.Pet{Name: "rex"}
		resp := NewGetObjectOK().WithPayloadValue(pet)
		pet.Name = "changed"

		if resp.Payload == nil || resp.Payload.Name != "rex" {
			t.Fatalf("expected a copy of the pet, got %+v", resp.Payload)
		}
		if got := write(t, resp, json); got != `{"name":"rex"}` {
			t.Fatalf("unexpected body %s", got)
		}

		var other GetObjectOK
		other.SetPayloadValue(models.Pet{Name: "max"})
		if other.Payload == nil || other.Payload.Name != "max" {
			t.Fatalf("expected max, got %+v", other.Payload)
		}
	})

	t.Run("an inline object is copied, then pointed to", func(t *testing.T) {
		resp := NewGetInlineOK().WithPayloadValue(GetInlineOKBody{Count: 3})
		if got := write(t, resp, json); got != `{"count":3}` {
			t.Fatalf("unexpected body %s", got)
		}
	})

	t.Run("other payloads are assigned as is", func(t *testing.T) {
		if got := write(t, NewGetArrayOK().WithPayloadValue([]*models.Pet{{Name: "rex"}}), json); got != `[{"name":"rex"}]` {
			t.Fatalf("unexpected array body %s", got)
		}
		if got := write(t, NewGetMapOK().WithPayloadValue(map[string]string{"a": "b"}), json); got != `{"a":"b"}` {
			t.Fatalf("unexpected map body %s", got)
		}
		if got := write(t, NewGetStringOK().WithPayloadValue("hello"), json); got != `"hello"` {
			t.Fatalf("unexpected string body %s", got)
		}

		dog := &models.Dog{Bark: true}
		if got := write(t, NewGetBaseOK().WithPayloadValue(dog), json); !strings.Contains(got, `"kind":"Dog"`) {
			t.Fatalf("unexpected base type body %s", got)
		}

		stream := NewGetStreamOK().WithPayloadValue(io.NopCloser(strings.NewReader("bytes")))
		if got := write(t, stream, runtime.ByteStreamProducer()); got != "bytes" {
			t.Fatalf("unexpected stream body %s", got)
		}
	})

	t.Run("a header that takes the name of the methods is renamed", func(t *testing.T) {
		resp := NewGetConflictOK().WithPayloadValue(models.Pet{Name: "rex"}).WithPayloadValueHeader("h")
		rec := httptest.NewRecorder()
		resp.WriteResponse(rec, json)
		if got := rec.Header().Get("payload-value"); got != "h" {
			t.Fatalf("unexpected header %q", got)
		}
	})
}
