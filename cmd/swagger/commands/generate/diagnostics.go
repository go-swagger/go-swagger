// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generate

import (
	"fmt"
	"log/slog"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/diag"
	"github.com/go-swagger/go-swagger/generator"
)

// Codes of the diagnostics of the generate commands.
const (
	codeDeprecatedOption generator.Code = "cmd.deprecated-option"
	codeIgnoredOption    generator.Code = "cmd.ignored-option"
	codeImports          generator.Code = "cmd.imports"
)

// diagnosticCallback returns the callback set with SetOnDiagnostic, or one that logs according to the diagnostics
// options of the command.
func diagnosticCallback(s sharedCommand) (func(generator.Diagnostic), error) {
	if onDiagnostic := s.diagnosticHandler(); onDiagnostic != nil {
		return onDiagnostic, nil
	}

	logger, err := diag.New(s.diagnosticOptions())
	if err != nil {
		return nil, err
	}

	return generatorDiagnosticHandler(logger), nil
}

// generatorDiagnosticHandler builds the OnDiagnostic callback that routes generator diagnostics to logger.
func generatorDiagnosticHandler(logger *diag.Logger) func(generator.Diagnostic) {
	return func(d generator.Diagnostic) {
		severity := generatorSeverity(d.Severity)
		if !logger.Enabled(severity) {
			return
		}

		attrs := []slog.Attr{slog.String("diagnostic", string(d.Code))}
		if d.Location != "" {
			attrs = append(attrs, slog.String("location", d.Location))
		}

		logger.Log(severity, d.Message, attrs...)
	}
}

// generatorSeverity maps a generator severity to a [diag.Severity].
func generatorSeverity(severity generator.Severity) diag.Severity {
	switch severity {
	case generator.SeverityError:
		return diag.SeverityError
	case generator.SeverityWarning:
		return diag.SeverityWarning
	case generator.SeverityInfo:
		return diag.SeverityInfo
	default:
		return diag.SeverityHint
	}
}

// report sends a diagnostic of the command to the callback of opts, if any.
func reportf(opts *generator.GenOpts, severity generator.Severity, code generator.Code, format string, args ...any) {
	if opts.OnDiagnostic == nil {
		return
	}

	opts.OnDiagnostic(generator.Diagnostic{Severity: severity, Code: code, Message: fmt.Sprintf(format, args...)})
}

// deprecated warns that a deprecated option is ignored.
func deprecated(opts *generator.GenOpts, option string) {
	reportf(opts, generator.SeverityWarning, codeDeprecatedOption, "deprecated option %s is ignored", option)
}
