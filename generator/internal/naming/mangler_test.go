// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package naming

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

// expected holds what each [Mangler] gives for a case.
type expected struct {
	codegen, legacy string

	// titled is what NewTitleCased gives, when it differs from codegen.
	titled string
}

// manglerCases are shared by the manglers: each case lists, per method, what the default (codegen), the legacy and,
// when it differs from the default, the title-cased mangler give.
//
//nolint:gochecknoglobals // test table
var manglerCases = []struct {
	in   string
	want map[string]expected
}{
	{
		in: "get pet by id",
		want: map[string]expected{
			"GoName":       {codegen: "GetPetByID", legacy: "GetPetByID"},
			"ExportedName": {codegen: "GetPetByID", legacy: "GetPetByID"},
			"VarName":      {codegen: "getPetByID", legacy: "getPetByID"},
			"CamelName":    {codegen: "getPetByID", legacy: "getPetById"},
			"FileName":     {codegen: "get_pet_by_id", legacy: "get_pet_by_id"},
			"PackageName":  {codegen: "get_pet_by_id", legacy: "get_pet_by_id"},
			"CommandName":  {codegen: "get-pet-by-id", legacy: "get-pet-by-id"},
			"HumanName":    {codegen: "get pet by ID", legacy: "get pet by id"},
			"TitleName":    {codegen: "Get Pet By ID", legacy: "Get Pet By id"},
		},
	},
	{
		in: "getHTTPStatus",
		want: map[string]expected{
			"GoName":       {codegen: "GetHTTPStatus", legacy: "GetHTTPStatus"},
			"ExportedName": {codegen: "GetHTTPStatus", legacy: "GetHTTPStatus"},
			"VarName":      {codegen: "getHTTPStatus", legacy: "getHTTPStatus"},
			"CamelName":    {codegen: "getHTTPStatus", legacy: "getHttpStatus"},
			"FileName":     {codegen: "get_http_status", legacy: "get_http_status"},
			"PackageName":  {codegen: "get_http_status", legacy: "get_http_status"},
			"CommandName":  {codegen: "get-http-status", legacy: "get-http-status"},
			"HumanName":    {codegen: "get HTTP status", legacy: "get HTTP status"},
			"TitleName":    {codegen: "Get HTTP Status", legacy: "Get HTTP Status"},
		},
	},
	{
		in: "ACTIVE",
		want: map[string]expected{
			"GoName":       {codegen: "ACTIVE", legacy: "ACTIVE", titled: "Active"},
			"ExportedName": {codegen: "ACTIVE", legacy: "ACTIVE", titled: "Active"},
			"VarName":      {codegen: "active", legacy: "aCTIVE"},
			"CamelName":    {codegen: "active", legacy: "aCTIVE"},
			"FileName":     {codegen: "active", legacy: "a_c_t_i_v_e"},
			"PackageName":  {codegen: "active", legacy: "a_c_t_i_v_e"},
			"CommandName":  {codegen: "active", legacy: "a-c-t-i-v-e"},
			"HumanName":    {codegen: "active", legacy: "a c t i v e"},
			"TitleName":    {codegen: "ACTIVE", legacy: "A C T I V E", titled: "Active"},
		},
	},
	{
		in: "ACMEChallengeType", // go-openapi/codescan#199
		want: map[string]expected{
			"GoName":       {codegen: "ACMEChallengeType", legacy: "ACMEChallengeType", titled: "AcmeChallengeType"},
			"ExportedName": {codegen: "ACMEChallengeType", legacy: "ACMEChallengeType", titled: "AcmeChallengeType"},
			"VarName":      {codegen: "acmeChallengeType", legacy: "aCMEChallengeType"},
			"CamelName":    {codegen: "acmeChallengeType", legacy: "aCMEChallengeType"},
			"FileName":     {codegen: "acme_challenge_type", legacy: "a_c_m_e_challenge_type"},
			"PackageName":  {codegen: "acme_challenge_type", legacy: "a_c_m_e_challenge_type"},
			"CommandName":  {codegen: "acme-challenge-type", legacy: "a-c-m-e-challenge-type"},
			"HumanName":    {codegen: "acme challenge type", legacy: "a c m e challenge type"},
			"TitleName":    {codegen: "ACME Challenge Type", legacy: "A C M E Challenge Type", titled: "Acme Challenge Type"},
		},
	},
	{
		in: "get ACME status",
		want: map[string]expected{
			"GoName":    {codegen: "GetACMEStatus", legacy: "GetACMEStatus", titled: "GetAcmeStatus"},
			"VarName":   {codegen: "getACMEStatus", legacy: "getACMEStatus", titled: "getAcmeStatus"},
			"CamelName": {codegen: "getACMEStatus", legacy: "getACMEStatus", titled: "getAcmeStatus"},
		},
	},
	{
		in: "x-api-key",
		want: map[string]expected{
			"GoName":       {codegen: "XAPIKey", legacy: "XAPIKey"},
			"ExportedName": {codegen: "XAPIKey", legacy: "XAPIKey"},
			"VarName":      {codegen: "xAPIKey", legacy: "xAPIKey"},
			"CamelName":    {codegen: "xAPIKey", legacy: "xApiKey"},
			"FileName":     {codegen: "x_api_key", legacy: "x_api_key"},
			"PackageName":  {codegen: "x_api_key", legacy: "x_api_key"},
			"CommandName":  {codegen: "x-api-key", legacy: "x-api-key"},
			"HumanName":    {codegen: "x API key", legacy: "x api key"},
			"TitleName":    {codegen: "X API Key", legacy: "X api Key"},
		},
	},
	{
		in: "get /pets/{id}",
		want: map[string]expected{
			"GoName":       {codegen: "GetPetsID", legacy: "GetPetsID"},
			"ExportedName": {codegen: "GetPetsID", legacy: "GetPetsID"},
			"VarName":      {codegen: "getPetsID", legacy: "getPetsID"},
			"CamelName":    {codegen: "getPetsID", legacy: "getPetsId"},
			"FileName":     {codegen: "get_pets_id", legacy: "get_pets_id"},
			"PackageName":  {codegen: "get_pets_id", legacy: "get_pets_id"},
			"CommandName":  {codegen: "get-pets-id", legacy: "get-pets-id"},
			"HumanName":    {codegen: "get pets ID", legacy: "get pets id"},
			"TitleName":    {codegen: "Get Pets ID", legacy: "Get Pets id"},
		},
	},
	{
		in: "#donuts",
		want: map[string]expected{
			"GoName":       {codegen: "HashDonuts", legacy: "Donuts"},
			"ExportedName": {codegen: "HashDonuts", legacy: "Donuts"},
			"VarName":      {codegen: "hashDonuts", legacy: "donuts"},
			"CamelName":    {codegen: "hashDonuts", legacy: "donuts"},
			"FileName":     {codegen: "hash_donuts", legacy: "donuts"},
			"PackageName":  {codegen: "hash_donuts", legacy: "hash_tag_donuts"},
			"CommandName":  {codegen: "hash-donuts", legacy: "donuts"},
			"HumanName":    {codegen: "hash donuts", legacy: "donuts"},
			"TitleName":    {codegen: "Hash Donuts", legacy: "Donuts"},
		},
	},
	{
		in: "rate%",
		want: map[string]expected{
			"GoName":       {codegen: "RatePercent", legacy: "Rate"},
			"ExportedName": {codegen: "RatePercent", legacy: "Rate"},
			"VarName":      {codegen: "ratePercent", legacy: "rate"},
			"CamelName":    {codegen: "ratePercent", legacy: "rate"},
			"FileName":     {codegen: "rate_percent", legacy: "rate"},
			"PackageName":  {codegen: "rate_percent", legacy: "rate"},
			"CommandName":  {codegen: "rate-percent", legacy: "rate"},
			"HumanName":    {codegen: "rate percent", legacy: "rate"},
			"TitleName":    {codegen: "Rate Percent", legacy: "Rate"},
		},
	},
	{
		in: "404",
		want: map[string]expected{
			"GoName":       {codegen: "FourHundredAndFour", legacy: "Nr404"},
			"ExportedName": {codegen: "FourHundredAndFour", legacy: "Nr404"},
			"VarName":      {codegen: "fourHundredAndFour", legacy: "nr404"},
			"CamelName":    {codegen: "fourHundredAndFour", legacy: "404"},
			"FileName":     {codegen: "404", legacy: "404"},
			"PackageName":  {codegen: "four_hundred_and_four", legacy: "nr404"},
			"CommandName":  {codegen: "404", legacy: "404"},
			"HumanName":    {codegen: "404", legacy: "404"},
			"TitleName":    {codegen: "404", legacy: "404"},
		},
	},
	{
		in: "page 2 of 3",
		want: map[string]expected{
			"GoName":       {codegen: "Page2Of3", legacy: "Page2Of3"},
			"ExportedName": {codegen: "Page2Of3", legacy: "Page2Of3"},
			"VarName":      {codegen: "page2Of3", legacy: "page2Of3"},
			"CamelName":    {codegen: "page2Of3", legacy: "page2Of3"},
			"FileName":     {codegen: "page_2_of_3", legacy: "page_2_of_3"},
			"PackageName":  {codegen: "page_2_of_3", legacy: "page_2_of_3"},
			"CommandName":  {codegen: "page-2-of-3", legacy: "page-2-of-3"},
			"HumanName":    {codegen: "page 2 of 3", legacy: "page 2 of 3"},
			"TitleName":    {codegen: "Page 2 Of 3", legacy: "Page 2 Of 3"},
		},
	},
	{
		in: "k8s",
		want: map[string]expected{
			"GoName":       {codegen: "K8s", legacy: "K8s"},
			"ExportedName": {codegen: "K8s", legacy: "K8s"},
			"VarName":      {codegen: "k8s", legacy: "k8s"},
			"CamelName":    {codegen: "k8s", legacy: "k8s"},
			"FileName":     {codegen: "k8s", legacy: "k8s"},
			"PackageName":  {codegen: "k8s", legacy: "k8s"},
			"CommandName":  {codegen: "k8s", legacy: "k8s"},
			"HumanName":    {codegen: "k8s", legacy: "k8s"},
			"TitleName":    {codegen: "K8s", legacy: "K8s"},
		},
	},
	{
		in: "v1.EnvVarSource",
		want: map[string]expected{
			"GoName":       {codegen: "V1EnvVarSource", legacy: "V1EnvVarSource"},
			"ExportedName": {codegen: "V1EnvVarSource", legacy: "V1EnvVarSource"},
			"VarName":      {codegen: "v1EnvVarSource", legacy: "v1EnvVarSource"},
			"CamelName":    {codegen: "v1EnvVarSource", legacy: "v1EnvVarSource"},
			"FileName":     {codegen: "v1_env_var_source", legacy: "v1_env_var_source"},
			"PackageName":  {codegen: "v1_env_var_source", legacy: "v1_env_var_source"},
			"CommandName":  {codegen: "v1-env-var-source", legacy: "v1-env-var-source"},
			"HumanName":    {codegen: "v1 env var source", legacy: "v1 env var source"},
			"TitleName":    {codegen: "V1 Env Var Source", legacy: "V1 Env Var Source"},
		},
	},
	{
		in: "field's",
		want: map[string]expected{
			"GoName":       {codegen: "Fields", legacy: "Fields"},
			"ExportedName": {codegen: "Fields", legacy: "Fields"},
			"VarName":      {codegen: "fields", legacy: "fields"},
			"CamelName":    {codegen: "fields", legacy: "fieldS"},
			"FileName":     {codegen: "fields", legacy: "field_s"},
			"PackageName":  {codegen: "fields", legacy: "field_s"},
			"CommandName":  {codegen: "fields", legacy: "field-s"},
			"HumanName":    {codegen: "fields", legacy: "field s"},
			"TitleName":    {codegen: "Fields", legacy: "Field S"},
		},
	},
	{
		in: "type",
		want: map[string]expected{
			"GoName":       {codegen: "Type", legacy: "Type"},
			"ExportedName": {codegen: "Type", legacy: "Type"},
			"VarName":      {codegen: "typeVar", legacy: "type"},
			"CamelName":    {codegen: "typeVar", legacy: "type"},
			"FileName":     {codegen: "type", legacy: "type"},
			"PackageName":  {codegen: "type_swagger", legacy: "type"},
			"CommandName":  {codegen: "type", legacy: "type"},
			"HumanName":    {codegen: "type", legacy: "type"},
			"TitleName":    {codegen: "Type", legacy: "Type"},
		},
	},
	{
		in: "+",
		want: map[string]expected{
			"GoName":       {codegen: "Plus", legacy: ""},
			"ExportedName": {codegen: "Plus", legacy: "Plus"},
			"VarName":      {codegen: "plus", legacy: ""},
			"CamelName":    {codegen: "plus", legacy: ""},
			"FileName":     {codegen: "plus", legacy: ""},
			"PackageName":  {codegen: "plus", legacy: "plus"},
			"CommandName":  {codegen: "plus", legacy: ""},
			"HumanName":    {codegen: "plus", legacy: ""},
			"TitleName":    {codegen: "Plus", legacy: ""},
		},
	},
	{
		in: "",
		want: map[string]expected{
			"GoName":       {codegen: "Empty", legacy: ""},
			"ExportedName": {codegen: "Empty", legacy: "Empty"},
			"VarName":      {codegen: "empty", legacy: ""},
			"CamelName":    {codegen: "empty", legacy: ""},
			"FileName":     {codegen: "empty", legacy: ""},
			"PackageName":  {codegen: "empty", legacy: ""},
			"CommandName":  {codegen: "", legacy: ""},
			"HumanName":    {codegen: "", legacy: ""},
			"TitleName":    {codegen: "", legacy: ""},
		},
	},
}

func methods(m Mangler) map[string]func(string) string {
	return map[string]func(string) string{
		"GoName":       m.GoName,
		"ExportedName": m.ExportedName,
		"VarName":      m.VarName,
		"CamelName":    m.CamelName,
		"FileName":     m.FileName,
		"PackageName":  m.PackageName,
		"CommandName":  m.CommandName,
		"HumanName":    m.HumanName,
		"TitleName":    m.TitleName,
	}
}

func TestManglers(t *testing.T) {
	t.Parallel()

	for _, m := range []struct {
		name    string
		mangler Mangler
		legacy  bool
		titled  bool
	}{
		{name: "codegen", mangler: New()},
		{name: "legacy", mangler: NewLegacy(), legacy: true},
		{name: "titled", mangler: NewTitleCased(), titled: true},
	} {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			fns := methods(m.mangler)
			for _, c := range manglerCases {
				for method, want := range c.want {
					expect := want.codegen
					switch {
					case m.legacy:
						expect = want.legacy
					case m.titled && want.titled != "":
						expect = want.titled
					}

					assert.EqualTf(t, expect, fns[method](c.in), "%s(%q)", method, c.in)
				}
			}
		})
	}
}

func TestInitialisms(t *testing.T) {
	t.Parallel()

	for _, m := range []struct {
		name    string
		mangler Mangler
	}{
		{name: "codegen", mangler: New("ACME")},
		{name: "legacy", mangler: NewLegacy("ACME")},
	} {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()

			assert.Contains(t, m.mangler.Initialisms(), "ACME")
			assert.Contains(t, m.mangler.Initialisms(), "HTTP")
			assert.EqualT(t, "GetACMEStatus", m.mangler.GoName("get acme status"))
		})
	}

	t.Run("should upper-case a lower-case extra initialism", func(t *testing.T) {
		t.Parallel()

		for _, m := range []Mangler{New("xy"), NewLegacy("xy")} {
			assert.Contains(t, m.Initialisms(), "XY")
			assert.EqualT(t, "XY", m.GoName("xy"))
			assert.EqualT(t, "GetXYItem", m.GoName("get xy item"))
		}
		assert.EqualT(t, "GetXYItem", GoMangler(New("xy")).IdentExported("get xy item"))
	})
}

func TestGoMangler(t *testing.T) {
	t.Parallel()

	t.Run("should hand over the GoMangler behind the default mangler", func(t *testing.T) {
		t.Parallel()

		g := GoMangler(New("ACME"))
		assert.EqualT(t, "GetACMEPets", g.IdentExported("get acme /pets"))
	})

	t.Run("should build a GoMangler with the legacy initialisms", func(t *testing.T) {
		t.Parallel()

		g := GoMangler(NewLegacy("ACME"))
		assert.EqualT(t, "GetACMEPets", g.IdentExported("get acme /pets"))
	})

	t.Run("should keep a word in upper case, unless title-cased", func(t *testing.T) {
		t.Parallel()

		assert.EqualT(t, "GetACMEPets", GoMangler(New()).IdentExported("get ACME /pets"))
		assert.EqualT(t, "GetACMEPets", GoMangler(NewLegacy()).IdentExported("get ACME /pets"))
		assert.EqualT(t, "GetAcmePets", GoMangler(NewTitleCased()).IdentExported("get ACME /pets"))
	})
}

func TestPrefixForName(t *testing.T) {
	for in, want := range map[string]string{
		"":      "",
		"hello": "",
		"+1":    "Plus",
		"-1":    "Minus",
		"#tag":  "HashTag",
		"*":     "Asterisk",
		"/":     "ForwardSlash",
		"=":     "EqualSign",
		"8":     "Nr",
		"@":     "Nr",
	} {
		assert.EqualTf(t, want, PrefixForName(in), "PrefixForName(%q)", in)
	}
}
