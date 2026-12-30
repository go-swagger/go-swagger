// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package plugins

import (
	"os"
	"testing"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestMain(m *testing.M) {
	code := m.Run()
	gentest.RemovePlugins()
	os.Exit(code)
}
