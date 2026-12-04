package generator

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestRenameTimeout(t *testing.T) {
	for idx, toPin := range makeClientTimeoutNameTest() {
		i := idx
		testCase := toPin
		renameTimeout := rename(timeoutVarNamePreferences)
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assert.EqualTf(t, testCase.expected, renameTimeout(testCase.seenIDs, testCase.name, 0), "unexpected deconflicting value [%d]", i)
		})
	}
}

func TestDeconflictTag(t *testing.T) {
	assert.EqualT(t, "runtimeops", deconflictTag(nil, "runtime"))
	assert.EqualT(t, "apiops", deconflictTag([]string{"tag1"}, apiPkg))
	assert.EqualT(t, "apiops1", deconflictTag([]string{"tag1", "apiops"}, apiPkg))
	assert.EqualT(t, "tlsops", deconflictTag([]string{"tag1"}, "tls"))
	assert.EqualT(t, "mytag", deconflictTag([]string{"tag1", "apiops"}, "mytag"))

	assert.EqualT(t, "operationsops", renameOperationPackage([]string{"tag1"}, "operations"))
	assert.EqualT(t, "operationsops11", renameOperationPackage([]string{"tag1", "operationsops1", "operationsops"}, "operations"))
}

func makeClientTimeoutNameTest() []struct {
	seenIDs  map[string]any
	name     string
	expected string
} {
	return []struct {
		seenIDs  map[string]any
		name     string
		expected string
	}{
		{
			seenIDs:  nil,
			name:     "witness",
			expected: "witness",
		},
		{
			seenIDs: map[string]any{
				"id": true,
			},
			name:     "timeout",
			expected: "timeout",
		},
		{
			seenIDs: map[string]any{
				"timeout":        true,
				"requesttimeout": true,
			},
			name:     "timeout",
			expected: "httpRequestTimeout",
		},
		{
			seenIDs: map[string]any{
				"timeout":            true,
				"requesttimeout":     true,
				"httprequesttimeout": true,
				"swaggertimeout":     true,
				"operationtimeout":   true,
				"optimeout":          true,
			},
			name:     "timeout",
			expected: "operTimeout",
		},
		{
			seenIDs: map[string]any{
				"timeout":            true,
				"requesttimeout":     true,
				"httprequesttimeout": true,
				"swaggertimeout":     true,
				"operationtimeout":   true,
				"optimeout":          true,
				"opertimeout":        true,
				"opertimeout1":       true,
			},
			name:     "timeout",
			expected: "operTimeout11",
		},
	}
}

func TestAliasTagPackages(t *testing.T) {
	const (
		tagPath  = "example.com/api/restapi/operations/jwk"
		typePath = "github.com/user/package"
	)

	t.Run("should alias a tag package whose name an imported type uses", func(t *testing.T) {
		ops := GenOperations{
			{PackageAlias: "jwk", Tags: []string{"jwk"}},
			{PackageAlias: "jwk", Tags: []string{"jwk"}},
			{PackageAlias: "other", Tags: []string{"other"}},
		}
		defaultImports := map[string]string{"jwk": tagPath, "other": "example.com/api/restapi/operations/other"}
		imports := map[string]string{"jwk": typePath}

		aliasTagPackages(ops, defaultImports, imports)

		assert.EqualT(t, "jwkops", ops[0].PackageAlias)
		assert.EqualT(t, "jwkops", ops[1].PackageAlias, "every operation of the tag takes the same alias")
		assert.EqualT(t, "other", ops[2].PackageAlias)
		assert.EqualT(t, tagPath, defaultImports["jwkops"])
		assert.NotContains(t, defaultImports, "jwk")
		assert.EqualT(t, typePath, imports["jwk"])
	})

	t.Run("should keep the alias when both maps name the same package", func(t *testing.T) {
		ops := GenOperations{{PackageAlias: "jwk", Tags: []string{"jwk"}}}
		defaultImports := map[string]string{"jwk": tagPath}

		aliasTagPackages(ops, defaultImports, map[string]string{"jwk": tagPath})

		assert.EqualT(t, "jwk", ops[0].PackageAlias)
		assert.EqualT(t, tagPath, defaultImports["jwk"])
	})

	t.Run("should do nothing when tag packages are skipped", func(t *testing.T) {
		ops := GenOperations{{PackageAlias: "jwk", Tags: []string{"jwk"}}}
		defaultImports := map[string]string{}

		aliasTagPackages(ops, defaultImports, map[string]string{"jwk": typePath})

		assert.EqualT(t, "jwk", ops[0].PackageAlias)
		assert.Empty(t, defaultImports)
	})
}
