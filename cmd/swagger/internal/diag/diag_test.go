// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package diag

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestSeverity(t *testing.T) {
	t.Parallel()

	t.Run("should order hint < info < warning < error", func(t *testing.T) {
		t.Parallel()

		assert.Less(t, SeverityHint, SeverityInfo)
		assert.Less(t, SeverityInfo, SeverityWarning)
		assert.Less(t, SeverityWarning, SeverityError)
	})

	t.Run("should parse each name it prints", func(t *testing.T) {
		t.Parallel()

		for sev := SeverityHint; sev <= SeverityError; sev++ {
			parsed, err := ParseSeverity(sev.String())
			require.NoError(t, err)
			assert.EqualT(t, sev, parsed)
		}
	})

	t.Run("should reject an unknown name", func(t *testing.T) {
		t.Parallel()

		_, err := ParseSeverity("debug")
		require.Error(t, err)
	})
}

func TestLogger(t *testing.T) {
	t.Parallel()

	newLogger := func(minSeverity Severity) (*Logger, *bytes.Buffer) {
		var buf bytes.Buffer

		return NewLogger(slog.New(slog.NewTextHandler(&buf, nil)), minSeverity), &buf
	}

	t.Run("should drop diagnostics below the minimum severity", func(t *testing.T) {
		t.Parallel()

		logger, buf := newLogger(SeverityWarning)
		logger.Log(SeverityHint, "a hint")
		logger.Log(SeverityInfo, "an info")
		logger.Log(SeverityWarning, "a warning")
		logger.Log(SeverityError, "an error")

		out := buf.String()
		assert.StringNotContainsT(t, out, "a hint")
		assert.StringNotContainsT(t, out, "an info")
		assert.StringContainsT(t, out, `level=WARN msg="a warning" severity=warning`)
		assert.StringContainsT(t, out, `level=ERROR msg="an error" severity=error`)
	})

	t.Run("should log hints and info at the info level", func(t *testing.T) {
		t.Parallel()

		logger, buf := newLogger(SeverityHint)
		logger.Log(SeverityHint, "a hint", slog.String("code", "x"))
		logger.Log(SeverityInfo, "an info")

		out := buf.String()
		assert.StringContainsT(t, out, `level=INFO msg="a hint" severity=hint code=x`)
		assert.StringContainsT(t, out, `level=INFO msg="an info" severity=info`)
	})
}

func TestNew(t *testing.T) {
	// not parallel: SetQuiet changes the package settings

	t.Run("should default to info", func(t *testing.T) {
		logger, err := New(Options{})
		require.NoError(t, err)
		assert.FalseT(t, logger.Enabled(SeverityHint))
		assert.TrueT(t, logger.Enabled(SeverityInfo))
	})

	t.Run("should take the minimum severity from the options", func(t *testing.T) {
		logger, err := New(Options{MinSeverity: "error"})
		require.NoError(t, err)
		assert.FalseT(t, logger.Enabled(SeverityWarning))
		assert.TrueT(t, logger.Enabled(SeverityError))
	})

	t.Run("should reject an unknown minimum severity", func(t *testing.T) {
		_, err := New(Options{MinSeverity: "loud"})
		require.Error(t, err)
	})

	t.Run("should write colorized diagnostics to the output set by the root command", func(t *testing.T) {
		var buf bytes.Buffer
		SetOutput(&buf)
		t.Cleanup(func() { SetOutput(nil) })

		logger, err := New(Options{Colorized: true})
		require.NoError(t, err)
		logger.Log(SeverityWarning, "to the file")
		assert.StringContainsT(t, buf.String(), "to the file")
	})

	t.Run("should mute every logger after SetQuiet", func(t *testing.T) {
		var buf bytes.Buffer
		SetOutput(&buf)
		SetQuiet()
		t.Cleanup(func() {
			SetOutput(nil)
			global.mx.Lock()
			global.quiet = false
			global.mx.Unlock()
		})

		logger, err := New(Options{Colorized: true})
		require.NoError(t, err)
		logger.Log(SeverityError, "muted")
		assert.EqualT(t, "", buf.String())
	})
}

func TestReported(t *testing.T) {
	t.Parallel()

	assert.NoError(t, Reported(nil))
	cause := errors.New("cause")
	assert.FalseT(t, IsReported(cause))
	assert.TrueT(t, IsReported(Reported(cause)))
	assert.TrueT(t, IsReported(fmt.Errorf("wrapped: %w", Reported(cause))))
	assert.ErrorIs(t, Reported(cause), cause)
	assert.EqualT(t, "cause", Reported(cause).Error())
}

func TestQuietLoggerEnablesNothing(t *testing.T) {
	t.Parallel()

	logger, err := New(Options{Quiet: true})
	require.NoError(t, err)
	assert.FalseT(t, logger.Enabled(SeverityError))
}
