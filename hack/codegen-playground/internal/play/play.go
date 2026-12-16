// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

// Package play runs one playground action on a spec: validate it, or generate code from it and type-check the result.
//
// The generate actions dispatch to the commands of the swagger CLI, so a flag behaves exactly as documented.
package play

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	flags "github.com/jessevdk/go-flags"

	"golang.org/x/mod/modfile"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/playground/envelope"
	"github.com/go-openapi/strfmt"
	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/swag/yamlutils"
	"github.com/go-openapi/validate"

	"github.com/go-swagger/go-swagger/cmd/swagger/commands/generate"
	"github.com/go-swagger/go-swagger/generator"
)

// Actions that do not generate Go code.
const (
	ActionValidate = "validate"
	ActionMarkdown = "markdown"
)

// Actions lists the actions [Run] accepts.
var Actions = []string{ActionValidate, "model", "server", "client", "cli", "operation", "support", ActionMarkdown}

const (
	dirPerm  = 0o755
	filePerm = 0o600
)

// DefaultModule is the module path the generator writes to the go.mod of the output directory, with --init-module.
const DefaultModule = "example.com/play"

// Config describes one run.
type Config struct {
	// Action is one of [Actions].
	Action string
	// Spec is the path of the spec file.
	Spec string
	// Work is the directory local $ref resolution is confined to. It defaults to the directory of Spec.
	Work string
	// Out is the directory the generated files are written to. Run empties it first.
	Out string
	// Module is the module path of the generated code, passed as --module-path. It defaults to [DefaultModule].
	// A --module-path in Args wins.
	Module string
	// Args are extra flags of the swagger command, such as "--keep-spec-order" for generate or "--yaml11" for validate.
	Args []string
	// Exports holds the export data zip used to type-check the output. Without it, the output is not checked.
	Exports []byte
}

// Severity of a [Diagnostic], highest first.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityInfo    = "info"
	SeverityHint    = "hint"
)

// Source of a [Diagnostic].
const (
	SourceArgs      = "args"
	SourceValidate  = "validate"
	SourceGenerate  = "generate"
	SourceTypecheck = "typecheck"
)

// Diagnostic is one error, warning, info or hint.
type Diagnostic struct {
	Severity string `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
	// Code is the code of a generator diagnostic, such as codegen.undecodable-media.
	Code string `json:"code,omitempty"`
	// Location is the JSON pointer of a generator diagnostic into the spec, such as /paths/~1pets/get.
	Location string `json:"location,omitempty"`
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`
	Col      int    `json:"col,omitempty"`
}

// Build is the result of the type check of the generated code.
type Build struct {
	// Checked is false when no type check ran: no Go output, no export data, or generation failed.
	Checked bool `json:"checked"`
	// OK is true when every checked package type-checks without error.
	OK bool `json:"ok"`
	// Packages is the number of generated packages checked.
	Packages int `json:"packages"`
	// NotChecked lists the imports the export data does not cover, such as the package of an x-go-type.
	NotChecked []string `json:"notChecked,omitempty"`
	// Reason says why Checked is false.
	Reason string `json:"reason,omitempty"`
}

// Steps of a run, as [Envelope] times them.
const (
	StepValidate  = "validate"
	StepGenerate  = "generate"
	StepTypecheck = "typecheck"
)

// Envelope is the result of a run, written as JSON by the swaggerplay command.
//
// The embedded [envelope.Base] carries the timed steps: [StepValidate], or [StepGenerate] then [StepTypecheck].
// The command sets its memory figures.
type Envelope struct {
	envelope.Base

	Action      string       `json:"action"`
	Args        []string     `json:"args"`
	OK          bool         `json:"ok"`
	Files       []string     `json:"files"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	Build       Build        `json:"build"`
}

// Run runs the action described by cfg.
func Run(cfg Config) (env Envelope) {
	start := time.Now()
	env = Envelope{Action: cfg.Action, Files: []string{}, Diagnostics: []Diagnostic{}}

	if cfg.Module == "" {
		cfg.Module = DefaultModule
	}
	if cfg.Work == "" {
		cfg.Work = filepath.Dir(cfg.Spec)
	}

	if cfg.Action == ActionValidate {
		env.Args = append(append([]string{ActionValidate}, cfg.Args...), cfg.Spec)
		env.Diagnostics = validateSpec(cfg.Spec, cfg.Args)
		env.Since(StepValidate, start)
		env.OK = !hasErrors(env.Diagnostics)
		env.Build.Reason = "no generated code"

		return env
	}

	args, err := generateArgs(cfg)
	if err != nil {
		env.Diagnostics = append(env.Diagnostics, Diagnostic{Severity: SeverityError, Source: SourceArgs, Message: err.Error()})
		return env
	}
	env.Args = args

	if err = resetOut(cfg.Out); err != nil {
		env.Diagnostics = append(env.Diagnostics, Diagnostic{Severity: SeverityError, Source: SourceGenerate, Message: err.Error()})
		return env
	}

	// the error of the command comes back from dispatch too, where generateDiagnostics splits it: skip its diagnostic
	collect := func(d generator.Diagnostic) {
		if d.Code != generate.CodeFailed {
			env.Diagnostics = append(env.Diagnostics, fromGenerator(d))
		}
	}
	err = dispatch(args, collect)
	env.Since(StepGenerate, start)
	if err != nil {
		env.Diagnostics = append(env.Diagnostics, generateDiagnostics(err)...)
		env.Build.Reason = "generation failed"

		return env
	}

	env.Files = listFiles(cfg.Out)
	env.OK = true

	if cfg.Action == ActionMarkdown {
		env.Build.Reason = "no Go code"
		return env
	}
	if len(cfg.Exports) == 0 {
		env.Build.Reason = "no export data in this build"
		return env
	}

	module, err := modulePath(cfg.Out)
	if err != nil {
		env.Diagnostics = append(env.Diagnostics, Diagnostic{Severity: SeverityError, Source: SourceTypecheck, Message: err.Error()})
		env.Build.Reason = "no go.mod in the output"

		return env
	}

	tcStart := time.Now()
	build, diags := typecheck(cfg.Out, module, cfg.Exports)
	env.Since(StepTypecheck, tcStart)
	env.Build = build
	env.Diagnostics = append(env.Diagnostics, diags...)

	return env
}

// generateArgs builds the command line of the swagger generate command for cfg.
func generateArgs(cfg Config) ([]string, error) {
	if cfg.Action == ActionValidate || !slices.Contains(Actions, cfg.Action) {
		return nil, fmt.Errorf("unknown action %q: want one of %s", cfg.Action, strings.Join(Actions, ", "))
	}

	args := []string{cfg.Action, "--spec", cfg.Spec, "--restricted", "--rooted", cfg.Work}
	if cfg.Action == ActionMarkdown {
		args = append(args, "--output", filepath.Join(cfg.Out, "API.md"))
	} else {
		// the generator writes the go.mod it needs to resolve import paths. A --module-path in cfg.Args comes later
		// and wins.
		args = append(args, "--target", cfg.Out, "--init-module", "--module-path", cfg.Module)
	}

	return append(args, cfg.Args...), nil
}

// dispatch runs the swagger generate command given by args, as the swagger CLI would, and sends its diagnostics
// to onDiagnostic.
func dispatch(args []string, onDiagnostic func(generator.Diagnostic)) error {
	parser, err := newParser(onDiagnostic)
	if err != nil {
		return err
	}

	_, err = parser.ParseArgs(args)

	return err
}

// newParser returns a parser holding the swagger generate commands [Run] accepts. The commands send their diagnostics
// to onDiagnostic, or log them when it is nil.
func newParser(onDiagnostic func(generator.Diagnostic)) (*flags.Parser, error) {
	parser := flags.NewParser(nil, flags.HelpFlag|flags.PassDoubleDash)
	commands := map[string]any{
		"model":        &generate.Model{},
		"server":       &generate.Server{},
		"client":       &generate.Client{},
		"cli":          &generate.Cli{},
		"operation":    &generate.Operation{},
		"support":      &generate.Support{},
		ActionMarkdown: &generate.Markdown{},
	}
	for name, data := range commands {
		if c, ok := data.(interface {
			SetOnDiagnostic(fn func(generator.Diagnostic))
		}); ok && onDiagnostic != nil {
			c.SetOnDiagnostic(onDiagnostic)
		}
		if _, err := parser.AddCommand(name, "", "", data); err != nil {
			return nil, err
		}
	}

	return parser, nil
}

// validateFlags are the flags of the swagger validate command.
//
// The command itself joins all its errors in one message and logs the warnings, so the validate action does not run it.
type validateFlags struct {
	AllowDuplicateKeys bool `long:"allow-duplicate-keys"`
	YAML11             bool `long:"yaml11"`
	SkipWarnings       bool `long:"skip-warnings"`
	StopOnError        bool `long:"stop-on-error"`
}

// validateSpec validates a spec and returns one diagnostic per error and warning. The args are [validateFlags].
func validateSpec(spec string, args []string) []Diagnostic {
	var opts validateFlags
	rest, err := flags.NewParser(&opts, flags.None).ParseArgs(args)
	if err == nil && len(rest) > 0 {
		err = fmt.Errorf("unexpected arguments: %s", strings.Join(rest, " "))
	}
	if err != nil {
		return []Diagnostic{{Severity: SeverityError, Source: SourceArgs, Message: err.Error()}}
	}

	var yamlOpts []yamlutils.Option
	if opts.AllowDuplicateKeys {
		yamlOpts = append(yamlOpts, yamlutils.WithAllowDuplicateKeys())
	}
	if opts.YAML11 {
		yamlOpts = append(yamlOpts, yamlutils.WithYAML11())
	}

	doc, err := loads.Spec(spec, loads.WithLoadingOptions(loading.WithYAMLOptions(yamlOpts...)))
	if err != nil {
		return []Diagnostic{{Severity: SeverityError, Source: SourceValidate, Message: err.Error()}}
	}

	validate.SetContinueOnErrors(!opts.StopOnError)
	result, _ := validate.NewSpecValidator(doc.Schema(), strfmt.Default).Validate(doc)

	diags := make([]Diagnostic, 0, len(result.Errors)+len(result.Warnings))
	for _, e := range result.Errors {
		diags = append(diags, Diagnostic{Severity: SeverityError, Source: SourceValidate, Message: e.Error()})
	}
	if opts.SkipWarnings {
		return diags
	}
	for _, w := range result.Warnings {
		diags = append(diags, Diagnostic{Severity: SeverityWarning, Source: SourceValidate, Message: w.Error()})
	}

	return diags
}

// generateDiagnostics splits a generation error into diagnostics.
//
// A spec that fails validation yields one error listing each problem on a line starting with "- ".
func generateDiagnostics(err error) []Diagnostic {
	if flagsErr, ok := errors.AsType[*flags.Error](err); ok {
		return []Diagnostic{{Severity: SeverityError, Source: SourceArgs, Message: flagsErr.Message}}
	}

	var diags []Diagnostic
	for _, line := range splitLines(err.Error()) {
		if msg, ok := strings.CutPrefix(line, "- "); ok {
			diags = append(diags, Diagnostic{Severity: SeverityError, Source: SourceValidate, Message: msg})
		}
	}
	if len(diags) > 0 {
		return diags
	}

	return []Diagnostic{{Severity: SeverityError, Source: SourceGenerate, Message: err.Error()}}
}

// resetOut empties the output directory.
func resetOut(out string) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, dirPerm); err != nil {
		return err
	}

	return nil
}

// modulePath returns the module path declared by the go.mod in dir.
func modulePath(dir string) (string, error) {
	content, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", err
	}

	declared := modfile.ModulePath(content)
	if declared == "" {
		return "", fmt.Errorf("%s declares no module", filepath.Join(dir, "go.mod"))
	}

	return declared, nil
}

// listFiles returns the files below dir, as slash-separated paths relative to dir.
func listFiles(dir string) []string {
	files := []string{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil //nolint:nilerr // an unreadable entry is left out of the listing
		}
		rel, _ := filepath.Rel(dir, p)
		files = append(files, filepath.ToSlash(rel))

		return nil
	})
	sort.Strings(files)

	return files
}

// fromGenerator converts a diagnostic of the generator, or of the generate command.
func fromGenerator(d generator.Diagnostic) Diagnostic {
	var severity string
	switch d.Severity {
	case generator.SeverityError:
		severity = SeverityError
	case generator.SeverityWarning:
		severity = SeverityWarning
	case generator.SeverityInfo:
		severity = SeverityInfo
	default:
		severity = SeverityHint
	}

	return Diagnostic{Severity: severity, Source: SourceGenerate, Message: d.Message, Code: string(d.Code), Location: d.Location}
}

func splitLines(s string) []string {
	lines := []string{}
	for line := range strings.SplitSeq(s, "\n") {
		if line = strings.TrimRight(line, "\r "); line != "" {
			lines = append(lines, line)
		}
	}

	return lines
}

func hasErrors(diags []Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == SeverityError {
			return true
		}
	}

	return false
}
