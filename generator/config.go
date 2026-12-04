// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// LanguageDefinition in the configuration file.
//
// Its Layout is applied as a set of overrides on top of the default render plan
// during [GenOpts.Prepare] (see resolveSections).
type LanguageDefinition struct {
	Layout     SectionOpts    `mapstructure:"layout"`
	Formatting FormattingOpts `mapstructure:"formatting"`
}

// FormattingOpts configures how the generated go code is formatted.
//
// In a configuration file:
//
//	formatting:
//	  gofumpt:
//	    enabled: true
//	    lang_version: go1.25
//	    extra_rules: [group_params]
type FormattingOpts struct {
	GoFumpt GoFumptOpts `mapstructure:"gofumpt"`
}

// GoFumptOpts applies the rules of gofumpt (mvdan.cc/gofumpt) on top of gofmt.
type GoFumptOpts struct {
	Enabled bool `mapstructure:"enabled"`

	// LangVersion is the go version the generated code targets, as in "go1.25". gofumpt holds back
	// the rules that need a newer language. Empty means go1, which holds back all of them.
	LangVersion string `mapstructure:"lang_version"`

	// ExtraRules turns on rules gofumpt leaves off, as named by its -extra flag: "group_params",
	// "clothe_returns", "balance_calls".
	ExtraRules []string `mapstructure:"extra_rules"`
}

// LanguageConfig structure that is obtained from parsing a config file.
type LanguageConfig map[string]LanguageDefinition

// ReadConfig at the specified path, when no path is specified it will look into
// the current directory and load a .swagger.{yml,json,hcl,toml,properties} file
// Returns a viper config or an error.
func ReadConfig(fpath string) (*viper.Viper, error) {
	v := viper.New()
	if fpath != "" {
		if !fileExists(fpath, "") {
			return nil, fmt.Errorf("can't find file for %q", fpath)
		}
		file, err := os.Open(fpath)
		if err != nil {
			return nil, err
		}
		defer func() { _ = file.Close() }()
		ext := filepath.Ext(fpath)
		if len(ext) > 0 {
			ext = ext[1:]
		}
		v.SetConfigType(ext)
		if err := v.ReadConfig(file); err != nil {
			return nil, err
		}
		return v, nil
	}

	v.SetConfigName(".swagger")
	v.AddConfigPath(".")
	if err := v.ReadInConfig(); err != nil {
		var e viper.UnsupportedConfigError
		if !errors.As(err, &e) && v.ConfigFileUsed() != "" {
			return nil, err
		}
	}
	return v, nil
}
