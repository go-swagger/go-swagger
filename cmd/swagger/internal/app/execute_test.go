// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package app

import (
	"io"
	"os"
	"testing"

	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/linked"
)

// captureExecute returns the result of execute, and its output.
func captureExecute(t *testing.T, args ...string) (ok bool, output string) {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "output")
	require.NoError(t, err)
	defer file.Close()

	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = file, file
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()

	ok = execute(args)
	_, err = file.Seek(0, io.SeekStart)
	require.NoError(t, err)
	data, err := io.ReadAll(file)
	require.NoError(t, err)

	return ok, string(data)
}

//nolint:paralleltest // the tests change os.Stdout and the linked packages
func TestExecute(t *testing.T) {
	link := func(t *testing.T, validator strfmt.Validator) {
		t.Helper()

		linked.Set(Package{Path: "example.com/shop", RegisterFormats: func(registry strfmt.ExtendedRegistry) error {
			registry.Add("sku", new(strfmt.Email), validator)

			return nil
		}})
		t.Cleanup(func() { linked.Set() })
	}

	t.Run("runs a command", func(t *testing.T) {
		link(t, strfmt.IsEmail)
		ok, output := captureExecute(t, "version")
		assert.TrueT(t, ok, output)
		assert.StringContainsT(t, output, "package: example.com/shop")
	})

	t.Run("rejects a linked format that generated code can't use", func(t *testing.T) {
		link(t, func(text string) bool { return text != "" })
		ok, output := captureExecute(t, "version")
		assert.FalseT(t, ok)
		assert.StringContainsT(t, output, `format "sku": the validator must be an exported function`)
		assert.StringNotContainsT(t, output, "package:")
	})

	t.Run("prints the error of a command", func(t *testing.T) {
		ok, output := captureExecute(t, "no-such-command")
		assert.FalseT(t, ok)
		assert.StringContainsT(t, output, "no-such-command")
	})

	t.Run("completes for a script", func(t *testing.T) {
		t.Setenv(goFlagsCompletion, "") // restores the variable that a completion sets
		ok, output := captureExecute(t, completeRequest, "vers")
		assert.TrueT(t, ok, output)
		assert.StringContainsT(t, output, "version")
	})

	t.Run("completes for bash", func(t *testing.T) {
		t.Setenv(goFlagsCompletion, "")
		t.Setenv("COMP_LINE", "swagger vers")
		t.Setenv("COMP_POINT", "12")
		ok, output := captureExecute(t)
		assert.TrueT(t, ok, output)
		assert.StringContainsT(t, output, "version")
	})
}
