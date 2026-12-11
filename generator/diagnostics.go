// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"fmt"
	"sync"
)

// Severity of a [Diagnostic], lowest first: hint < info < warning < error.
type Severity int

const (
	// SeverityHint marks a decision the generator took that a spec author may not expect, such as a renamed type.
	SeverityHint Severity = iota
	// SeverityInfo marks a fact about the run, such as its summary.
	SeverityInfo
	// SeverityWarning marks a part of the spec the generator skipped or worked around.
	SeverityWarning
	// SeverityError marks a part of the spec the generator could not handle, while it went on with the rest.
	SeverityError
)

// String returns the name of the severity: hint, info, warning or error.
func (s Severity) String() string {
	switch s {
	case SeverityHint:
		return "hint"
	case SeverityInfo:
		return "info"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "error"
	default:
		return fmt.Sprintf("severity(%d)", int(s))
	}
}

// Code identifies the kind of a [Diagnostic]. Codes start with "codegen.".
type Code string

// Diagnostic is an observation of the generator about the spec or the run.
//
// Errors that stop the generation are returned, not reported as diagnostics.
type Diagnostic struct {
	Severity Severity
	Code     Code
	Message  string

	// Location is a JSON pointer into the analyzed spec, such as "/definitions/Pet/properties/name", or empty when
	// the diagnostic is about the run. The analyzed spec is flattened: an inline schema may live under a definition the
	// flattener added.
	Location string
}

// String formats the diagnostic as "location: severity: message [code]".
func (d Diagnostic) String() string {
	location := d.Location
	if location == "" {
		location = "-"
	}

	return fmt.Sprintf("%s: %s: %s [%s]", location, d.Severity, d.Message, d.Code)
}

// diagnostics delivers diagnostics to the callback of [GenOpts.OnDiagnostic].
//
// It serializes the calls: parallel rendering reports from several goroutines. A nil *diagnostics, or one without a
// callback, drops every diagnostic.
type diagnostics struct {
	mx       sync.Mutex
	callback func(Diagnostic)
}

func newDiagnostics(callback func(Diagnostic)) *diagnostics {
	return &diagnostics{callback: callback}
}

// report delivers diagnostic.
func (d *diagnostics) report(diagnostic Diagnostic) {
	if d == nil || d.callback == nil {
		return
	}

	d.mx.Lock()
	defer d.mx.Unlock()

	d.callback(diagnostic)
}
