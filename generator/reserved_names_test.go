// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"

	"github.com/go-swagger/go-swagger/generator/internal/gentest"
)

func TestMemberNamesResolve(t *testing.T) {
	t.Parallel()

	fixed := reservedNames{}
	fixed.methods("Validate", "WithDefaults")
	fixed.fields("Payload")

	resolve := func(t *testing.T, m memberNames, goNames map[string]string) (map[string]string, []string) {
		t.Helper()

		var reports []string
		resolved, err := m.resolve(goNames, func(member, from, to, reason string) error {
			reports = append(reports, fmt.Sprintf("%s: %s -> %s (%s)", member, from, to, reason))

			return nil
		})
		require.NoError(t, err)

		return resolved, reports
	}

	t.Run("should rename a member that takes a fixed name", func(t *testing.T) {
		t.Parallel()

		resolved, reports := resolve(t, memberNames{suffix: "Field", fixed: fixed},
			map[string]string{"validate": "Validate", "name": "Name"})
		assert.Equal(t, map[string]string{"validate": "ValidateField", "name": "Name"}, resolved)
		assert.Equal(t, []string{"validate: Validate -> ValidateField (method Validate)"}, reports)
	})

	t.Run("should add a number when the name with the suffix is taken", func(t *testing.T) {
		t.Parallel()

		resolved, _ := resolve(t, memberNames{suffix: "Field", fixed: fixed},
			map[string]string{"validate": "Validate", "validateField": "ValidateField", "validateField2": "ValidateField2"})
		assert.EqualT(t, "ValidateField3", resolved["validate"])
	})

	t.Run("should rename a member that takes a method derived from another member", func(t *testing.T) {
		t.Parallel()

		resolved, reports := resolve(t, memberNames{suffix: "Field", derived: []derivedName{{prefix: "Get"}}},
			map[string]string{"name": "Name", "getName": "GetName"})
		assert.Equal(t, map[string]string{"name": "Name", "getName": "GetNameField"}, resolved)
		assert.Equal(t, []string{"getName: GetName -> GetNameField (method GetName)"}, reports)
	})

	t.Run("should rename a member when a method derived from it takes a fixed name", func(t *testing.T) {
		t.Parallel()

		resolved, _ := resolve(t, memberNames{suffix: "Param", fixed: fixed, derived: []derivedName{{prefix: "With"}}},
			map[string]string{"defaults": "Defaults"})
		assert.EqualT(t, "DefaultsParam", resolved["defaults"])
	})

	t.Run("should rename a member scoped to a list", func(t *testing.T) {
		t.Parallel()

		scoped := reservedNames{}
		scoped.methods("Build")
		m := memberNames{suffix: "Param", scoped: map[string]reservedNames{"path\x00build": scoped}}
		resolved, _ := resolve(t, m, map[string]string{"path\x00build": "Build", "header\x00token": "Build"})
		assert.EqualT(t, "BuildParam", resolved["path\x00build"])
		assert.EqualT(t, "Build", resolved["header\x00token"])
	})

	t.Run("should keep a name from x-go-name, and report the conflict", func(t *testing.T) {
		t.Parallel()

		m := memberNames{suffix: "Field", fixed: fixed, explicit: map[string]bool{"check": true}}
		resolved, reports := resolve(t, m, map[string]string{"check": "Validate", "validate": "Validate"})
		assert.Equal(t, map[string]string{"check": "Validate", "validate": "ValidateField"}, resolved)
		assert.Equal(t, []string{
			"validate: Validate -> ValidateField (method Validate)",
			"check: Validate -> Validate (method Validate)",
		}, reports)
	})

	t.Run("should not depend on the order of the members", func(t *testing.T) {
		t.Parallel()

		goNames := map[string]string{"a": "Validate", "b": "ValidateField", "c": "Payload", "d": "PayloadField"}
		first, _ := resolve(t, memberNames{suffix: "Field", fixed: fixed}, goNames)
		for range 20 {
			again, _ := resolve(t, memberNames{suffix: "Field", fixed: fixed}, goNames)
			assert.Equal(t, first, again)
		}
	})

	t.Run("should number members with the same Go name", func(t *testing.T) {
		t.Parallel()

		resolved, reports := resolve(t, memberNames{suffix: "Field"},
			map[string]string{"my-key": "MyKey", "my_key": "MyKey", "my.key": "MyKey", "myKey2": "MyKey2"})
		assert.Equal(t, map[string]string{"my-key": "MyKey", "my.key": "MyKey3", "my_key": "MyKey4", "myKey2": "MyKey2"}, resolved)
		assert.Equal(t, []string{
			"my.key: MyKey -> MyKey3 (field MyKey for my-key)",
			"my_key: MyKey -> MyKey4 (field MyKey for my-key)",
		}, reports)
	})

	t.Run("should skip a number that gives a reserved name", func(t *testing.T) {
		t.Parallel()

		reserved := reservedNames{}
		reserved.methods("MyKey2")
		resolved, _ := resolve(t, memberNames{suffix: "Field", fixed: reserved}, map[string]string{"my-key": "MyKey", "my_key": "MyKey"})
		assert.Equal(t, map[string]string{"my-key": "MyKey", "my_key": "MyKey3"}, resolved)
	})

	t.Run("should keep the name of the first member asked for", func(t *testing.T) {
		t.Parallel()

		numbered := make(map[string]bool)
		resolved, _ := resolve(t, memberNames{suffix: "Field", first: "my_key", numbered: numbered},
			map[string]string{"my-key": "MyKey", "my_key": "MyKey"})
		assert.Equal(t, map[string]string{"my-key": "MyKey2", "my_key": "MyKey"}, resolved)
		assert.Equal(t, map[string]bool{"my-key": true}, numbered)
	})

	t.Run("should keep names from x-go-name, and report those that are the same", func(t *testing.T) {
		t.Parallel()

		m := memberNames{suffix: "Field", explicit: map[string]bool{"b": true, "c": true}, first: "a"}
		resolved, reports := resolve(t, m, map[string]string{"a": "MyKey", "b": "MyKey", "c": "MyKey"})
		assert.Equal(t, map[string]string{"a": "MyKey2", "b": "MyKey", "c": "MyKey"}, resolved)
		assert.Equal(t, []string{
			"a: MyKey -> MyKey2 (field MyKey for b)",
			"c: MyKey -> MyKey (field MyKey for b)",
		}, reports)
	})

	t.Run("should stop with an error from the reporter", func(t *testing.T) {
		t.Parallel()

		report := nameConflictReporter(true, nil, func(m string) string { return m }, func(string) string { return "/here" })
		_, err := memberNames{suffix: "Field", fixed: fixed}.resolve(map[string]string{"validate": "Validate"}, report)
		require.ErrorIs(t, err, ErrNameConflict)
		assert.StringContainsT(t, err.Error(), "/here: validate is named ValidateField instead of Validate")
	})
}

const nameConflictsSpec = "../testdata/enhancements/name-conflicts/fixture-1857.yaml"

// fixtureNameConflicts1857 generates code from a spec whose names take the names of generated methods and fields.
// The code must build, with one warning per renamed member. configure sets the options, wantWarnings is the expected
// number of warnings.
func fixtureNameConflicts1857(defaults optionsBuilder, configure func(*GenOpts), wantWarnings int, wantNames ...string) generateFixture {
	var collector *diagnosticsCollector

	return generateFixture{
		spec: nameConflictsSpec,
		prepare: func(t *testing.T, spec, target string) *GenOpts {
			g := defaults(t, spec, target)
			if configure != nil {
				configure(g)
			}
			collector = collectDiagnostics(g)

			return g
		},
		verify: func(target string) func(*testing.T) {
			return func(t *testing.T) {
				var conflicts []string
				for line := range strings.SplitSeq(collector.String(), "\n") {
					if strings.Contains(line, string(CodeNameConflict)) {
						conflicts = append(conflicts, line)
					}
				}
				assert.Lenf(t, conflicts, wantWarnings, "got:\n%s", strings.Join(conflicts, "\n"))
				for _, name := range wantNames {
					assert.StringContainsT(t, collector.String(), " is named "+name+" instead of ")
				}

				t.Run("should tidy go mod", gentest.GoModTidy(target))
				t.Run("should build", gentest.GoExecInDir(target, "build", "./..."))
			}
		},
	}
}

func fixtureServerNameConflicts1857() generateFixture {
	return fixtureNameConflicts1857(defaultServerOpts, nil, 16,
		"ValidateField2", "ContextValidateField", "MarshalJSONField", "SetNameField", "SetTagField",
		"BuildParam", "MustParam", "StringFullParam", "HTTPRequestParam",
		"CodeHeader", "PayloadHeader", "StatusCodeHeader",
	)
}

func fixtureServerNameConflictsOptions1857() generateFixture {
	return fixtureNameConflicts1857(defaultServerOpts, func(g *GenOpts) {
		g.WantsGetters = true
		g.WantsStringer = true
		g.StrictResponders = true
	}, 18, "GetNameField", "StringField")
}

func fixtureClientNameConflicts1857() generateFixture {
	return fixtureNameConflicts1857(defaultClientOpts, nil, 15,
		"ValidateField2", "HTTPClientParam", "DefaultsParam", "CodeHeader", "ErrorHeader", "IsSuccessHeader", "PayloadHeader",
	)
}

func fixtureClientNameConflictsOptions1857() generateFixture {
	return fixtureNameConflicts1857(defaultClientOpts, func(g *GenOpts) {
		g.WantsGetters = true
		g.WantsStringer = true
	}, 17, "GetNameField", "StringField")
}

func TestStopOnNameConflict(t *testing.T) {
	t.Parallel()

	opts := NewGenOpts(ForServer(), WithSpec(nameConflictsSpec), WithTarget(t.TempDir()))
	opts.StopOnNameConflict = true
	opts.InitModule = true

	err := GenerateServer("", nil, nil, opts)
	require.Error(t, err)
	assert.TrueT(t, errors.Is(err, ErrNameConflict), "got: %v", err)
}

func TestNameConflictWithGoName(t *testing.T) {
	t.Parallel()

	specDoc, err := loads.Spec("../testdata/enhancements/name-conflicts/fixture-1857-x-go-name.yaml")
	require.NoError(t, err)

	opts := opts(t)
	collector := collectDiagnostics(opts)
	genModel, err := makeGenDefinition("item", "models", specDoc.Spec().Definitions["item"], specDoc, opts)
	require.NoError(t, err)

	goNames := make(map[string]string)
	for _, property := range genModel.Properties {
		goNames[property.OriginalName] = property.GoName
	}
	assert.Equal(t, map[string]string{"check": "Validate", "validate": "ValidateField"}, goNames)
	assert.StringContainsT(t, collector.String(),
		`property "check" keeps the name Validate from x-go-name, but the generated type has a method Validate`)
}
