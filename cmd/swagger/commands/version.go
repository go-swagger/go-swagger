// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package commands

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/go-swagger/go-swagger/cmd/swagger/internal/selfupdate"
)

var (
	// Version for the swagger command.
	Version string
	// Commit for the swagger command.
	Commit string
)

// PrintVersion the command.
type PrintVersion struct {
	Check bool `description:"check GitHub for a newer release" long:"check"`

	// for tests
	updater *selfupdate.Updater
	exe     string
	out     io.Writer
}

// Execute this command.
func (p *PrintVersion) Execute(_ []string) error {
	out := p.writer()

	switch {
	case Version != "":
		// released version
		fmt.Fprintln(out, "version:", Version)
		fmt.Fprintln(out, "commit:", Commit)
	case moduleVersion() != "":
		// built from source, with module (e.g. go install)
		fmt.Fprintln(out, "version:", moduleVersion())
		fmt.Fprintln(out, "commit:", fmt.Sprintf("(unknown, mod sum: %q)", moduleSum()))
	default:
		// built from source, local repo
		fmt.Fprintln(out, "dev")
	}

	if !p.Check {
		return nil
	}

	return p.check(context.Background(), out)
}

func (p *PrintVersion) check(ctx context.Context, out io.Writer) error {
	latest, err := updaterOrDefault(p.updater).Latest(ctx)
	if err != nil {
		return err
	}

	install := selfupdate.Classify(executableOrDefault(p.exe))
	current := runningVersion()
	if current == "" {
		fmt.Fprintf(out, "the latest release is %s: this development build has no version to compare\n", latest)
		printUpgrade(out, install)

		return nil
	}

	newer, err := selfupdate.Newer(current, latest)
	if err != nil {
		return err
	}

	if !newer {
		fmt.Fprintln(out, "swagger is up to date")

		return nil
	}

	fmt.Fprintf(out, "a newer release is available: %s\n", latest)
	printUpgrade(out, install)

	return nil
}

func printUpgrade(out io.Writer, install selfupdate.Install) {
	if install == selfupdate.InstallFile {
		fmt.Fprintln(out, "run swagger self-update to install it")

		return
	}

	fmt.Fprintln(out, install.Hint())
}

func (p *PrintVersion) writer() io.Writer {
	if p.out != nil {
		return p.out
	}

	return os.Stdout
}

// runningVersion returns the version stamped at build time, or else the version of the module built by go install.
// It returns an empty string for a development build.
func runningVersion() string {
	if Version != "" {
		return Version
	}

	return moduleVersion()
}

func buildInfo() *debug.BuildInfo {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}

	return info
}

func moduleVersion() string {
	info := buildInfo()
	if info == nil || info.Main.Version == "(devel)" {
		return ""
	}

	return info.Main.Version
}

func moduleSum() string {
	info := buildInfo()
	if info == nil {
		return ""
	}

	return info.Main.Sum
}

func updaterOrDefault(u *selfupdate.Updater) *selfupdate.Updater {
	if u != nil {
		return u
	}

	return selfupdate.New()
}

// executableOrDefault returns exe, or else the path of the running binary, with symbolic links resolved.
func executableOrDefault(exe string) string {
	if exe != "" {
		return exe
	}

	exe, err := os.Executable()
	if err != nil {
		return ""
	}

	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}

	return exe
}
