// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

const (
	watchMain = `swagger: "2.0"
info: {title: t, version: "1"}
paths:
  /pets:
    get:
      responses:
        200:
          description: ok
          schema:
            $ref: "other.yaml#/definitions/Pet"
`
	watchOther = `definitions:
  Pet:
    type: object
    properties:
      name: {type: string}
`
)

func TestLocalFile(t *testing.T) {
	cwd, err := os.Getwd()
	require.NoError(t, err)
	abs := filepath.Join(t.TempDir(), "spec.yaml")

	for _, tc := range []struct {
		name        string
		in          string
		want        string
		ok          bool
		skipWindows bool
	}{
		{name: "absolute path", in: abs, want: abs, ok: true},
		{name: "fragment dropped", in: abs + "#/definitions/Pet", want: abs, ok: true},
		{name: "relative path", in: "spec.yaml", want: filepath.Join(cwd, "spec.yaml"), ok: true},
		{name: "file URL", in: "file://" + filepath.ToSlash(abs), want: abs, ok: true, skipWindows: true},
		{name: "http URL", in: "http://example.com/spec.yaml"},
		{name: "https URL", in: "https://example.com/spec.yaml#/definitions/Pet"},
		{name: "fragment only", in: "#/definitions/Pet"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.skipWindows && runtime.GOOS == "windows" {
				t.Skip("file:// + a Windows path is not a valid file URL")
			}

			got, ok := localFile(tc.in)
			if !tc.ok {
				assert.False(t, ok)

				return
			}
			require.True(t, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestRecordingLoader(t *testing.T) {
	dir := t.TempDir()
	main := writeSpecFile(t, dir, "main.yaml", watchMain)
	other := writeSpecFile(t, dir, "other.yaml", watchOther)

	t.Run("without --flatten, records the root spec only", func(t *testing.T) {
		rec := newRecordingLoader((&ServeCmd{}).DocLoader())
		_, err := (&ServeCmd{}).loadSpec(main, rec.Load, nil)
		require.NoError(t, err)
		assert.Equal(t, []string{main}, rec.Files())
	})

	t.Run("with --flatten, records the files $ref's point to", func(t *testing.T) {
		rec := newRecordingLoader((&ServeCmd{}).DocLoader())
		_, err := (&ServeCmd{Flatten: true}).loadSpec(main, rec.Load, nil)
		require.NoError(t, err)

		got := rec.Files()
		require.Len(t, got, 2)
		// compare as the watcher does: on Windows, the path of a $ref is in lower case
		assert.Equal(t, watchKey(main), watchKey(got[0]))
		assert.Equal(t, watchKey(other), watchKey(got[1]))
	})
}

func TestServeWatch(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	main := writeSpecFile(t, dir, "main.yaml", watchMain)
	writeSpecFile(t, dir, "other.yaml", watchOther)

	cmd := ServeCmd{Flatten: true, Watch: true, NoUI: true, debounce: 20 * time.Millisecond}
	handler, visit, err := cmd.serveHandler(t.Context(), []string{main}, "localhost:8080", nil)
	require.NoError(t, err)
	require.Equal(t, []string{"http://localhost:8080/swagger.json"}, visit)

	get := func() string {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/swagger.json", nil))
		require.Equal(t, http.StatusOK, rec.Code)

		return rec.Body.String()
	}
	served := func(substr string) func() bool {
		return func() bool { return strings.Contains(get(), substr) }
	}
	const (
		waitFor = 5 * time.Second
		tick    = 10 * time.Millisecond
	)

	require.Contains(t, get(), `"name"`)

	t.Run("reloads when a $ref'd file changes", func(t *testing.T) {
		writeSpecFile(t, dir, "other.yaml", watchOther+"      age: {type: integer}\n")
		assert.Eventually(t, served(`"age"`), waitFor, tick)
	})

	t.Run("keeps the previous spec when the new one does not load", func(t *testing.T) {
		writeSpecFile(t, dir, "main.yaml", "swagger: [\n")
		assert.Eventually(t, func() bool { return strings.Contains(logs.String(), "reload failed") }, waitFor, tick)
		assert.Contains(t, get(), `"age"`)
	})

	t.Run("reloads after a save by rename, and watches a new $ref", func(t *testing.T) {
		writeSpecFile(t, dir, "third.yaml", "definitions:\n  Color:\n    type: object\n    properties:\n      shade: {type: string}\n")
		tmp := writeSpecFile(t, dir, "main.yaml.tmp",
			strings.Replace(watchMain, "other.yaml#/definitions/Pet", "third.yaml#/definitions/Color", 1))
		require.NoError(t, os.Rename(tmp, main))
		assert.Eventually(t, served(`"shade"`), waitFor, tick)

		writeSpecFile(t, dir, "third.yaml", "definitions:\n  Color:\n    type: object\n    properties:\n      hue: {type: string}\n")
		assert.Eventually(t, served(`"hue"`), waitFor, tick)

		// the rename replaced the file: a later save must still reload
		writeSpecFile(t, dir, "main.yaml",
			strings.Replace(watchMain, "other.yaml#/definitions/Pet", "third.yaml#/definitions/Color", 1)+"basePath: /renamed\n")
		assert.Eventually(t, served(`"/renamed"`), waitFor, tick)
	})

	t.Run("ignores files the spec does not use", func(t *testing.T) {
		before := strings.Count(logs.String(), "reloaded spec")
		writeSpecFile(t, dir, "other.yaml", watchOther) // no longer referenced
		writeSpecFile(t, dir, "notes.yaml", "unrelated: true\n")
		time.Sleep(10 * cmd.debounce)
		assert.Equal(t, before, strings.Count(logs.String(), "reloaded spec"))
	})
}

func TestServeWatchSeveralSpecs(t *testing.T) {
	logs := captureLog(t)
	dir := t.TempDir()
	pets := writeSpecFile(t, dir, "pets.yaml", minimalSpec("Pets"))
	orders := writeSpecFile(t, dir, "orders.yaml", minimalSpec("Orders"))

	cmd := ServeCmd{Flavor: "swagger", Path: "docs", Watch: true, debounce: 20 * time.Millisecond}
	handler, _, err := cmd.serveHandler(t.Context(), []string{pets, orders}, "localhost:8080", nil)
	require.NoError(t, err)

	served := func(pth, substr string) func() bool {
		return func() bool {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, pth, nil))

			return rec.Code == http.StatusOK && strings.Contains(rec.Body.String(), substr)
		}
	}
	const (
		waitFor = 5 * time.Second
		tick    = 10 * time.Millisecond
	)

	writeSpecFile(t, dir, "orders.yaml", minimalSpec("Orders renamed"))
	assert.Eventually(t, served("/specs/orders.json", "Orders renamed"), waitFor, tick)
	assert.True(t, served("/docs", "Orders renamed 1")()) // in the selector

	// an error in a spec keeps the previous version of all the specs
	writeSpecFile(t, dir, "orders.yaml", "swagger: [\n")
	assert.Eventually(t, func() bool { return strings.Contains(logs.String(), "reload failed") }, waitFor, tick)
	assert.Contains(t, logs.String(), orders)
	assert.True(t, served("/swagger.json", "Pets")())
	assert.True(t, served("/specs/orders.json", "Orders renamed")())

	writeSpecFile(t, dir, "orders.yaml", minimalSpec("Orders"))
	writeSpecFile(t, dir, "pets.yaml", minimalSpec("Pets renamed"))
	assert.Eventually(t, served("/swagger.json", "Pets renamed"), waitFor, tick)
}

func TestServeWatchRemoteSpec(t *testing.T) {
	cmd := ServeCmd{Watch: true}
	err := cmd.Execute([]string{"swagger.yaml", "https://example.com/swagger.yaml"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--watch needs a local spec file")
}

func writeSpecFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	pth := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(pth, []byte(content), 0o600))

	return pth
}

// lockedBuffer is a bytes.Buffer safe for the watcher goroutine to write while the test reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

func captureLog(t *testing.T) *lockedBuffer {
	t.Helper()
	logs := &lockedBuffer{}
	previous := log.Writer()
	log.SetOutput(logs)
	t.Cleanup(func() { log.SetOutput(previous) })

	return logs
}
