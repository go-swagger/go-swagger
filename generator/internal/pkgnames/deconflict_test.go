// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package pkgnames

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestDeconflictTag(t *testing.T) {
	assert.EqualT(t, "runtimeops", DeconflictTag(nil, "runtime"))
	assert.EqualT(t, "apiops", DeconflictTag([]string{"tag1"}, "api"))
	assert.EqualT(t, "apiops1", DeconflictTag([]string{"tag1", "apiops"}, "api"))
	assert.EqualT(t, "tlsops", DeconflictTag([]string{"tag1"}, "tls"))
	assert.EqualT(t, "mytag", DeconflictTag([]string{"tag1", "apiops"}, "mytag"))

	assert.EqualT(t, "operationsops", RenameOperation([]string{"tag1"}, "operations"))
	assert.EqualT(t, "operationsops11", RenameOperation([]string{"tag1", "operationsops1", "operationsops"}, "operations"))
}
