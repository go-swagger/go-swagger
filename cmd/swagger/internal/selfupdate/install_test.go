// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package selfupdate

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestClassify(t *testing.T) {
	for _, tc := range []struct {
		name string
		exe  string
		want Install
	}{
		{"release binary", "/usr/local/bin/swagger", InstallFile},
		{"go install", "/home/me/go/bin/swagger", InstallFile},
		{"release binary on windows", `C:\tools\swagger.exe`, InstallFile},
		{"package or docker image", "/usr/bin/swagger", InstallPackage},
		{"homebrew", "/opt/homebrew/Cellar/go-swagger/0.38.0/bin/swagger", InstallHomebrew},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.exe)
			assert.EqualT(t, tc.want, got)

			if got == InstallFile {
				assert.Empty(t, got.Hint())
			} else {
				assert.NotEmpty(t, got.Hint())
			}
		})
	}
}
