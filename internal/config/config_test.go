package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	cfg, err := Load(strings.NewReader(`
ignore: ["**/fixtures"]
rules:
  links:
    allow_missing_from: .dockerignore
  no-history:
    enabled: false
  no-line-references:
    exclude: ["docs/design/**"]
    extensions: [go]
  skills:
`))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Ignore, []string{"**/fixtures"}) {
		t.Errorf("ignore = %v", cfg.Ignore)
	}
	if cfg.Rules["no-history"].IsEnabled() || !cfg.Rules["links"].IsEnabled() || !cfg.Rules["skills"].IsEnabled() {
		t.Error("enabled misread")
	}
	lineRefs := cfg.Rules["no-line-references"]
	if !reflect.DeepEqual(lineRefs.Exclude, []string{"docs/design/**"}) {
		t.Errorf("exclude = %v", lineRefs.Exclude)
	}
	opts := struct {
		Extensions []string `yaml:"extensions"`
		Other      string   `yaml:"other"`
	}{Other: "default"}
	if err := lineRefs.DecodeOptions(&opts); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(opts.Extensions, []string{"go"}) || opts.Other != "default" {
		t.Errorf("options = %+v", opts)
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Ignore, DefaultIgnore) || cfg.Rules == nil {
		t.Errorf("defaults = %+v", cfg)
	}
}

func TestUnknownKeys(t *testing.T) {
	if _, err := Load(strings.NewReader("ignroe: []")); err == nil {
		t.Error("want an error on an unknown top-level key")
	}
	cfg, err := Load(strings.NewReader("rules:\n  links:\n    alow_missing: [x]\n"))
	if err != nil {
		t.Fatal(err)
	}
	var opts struct {
		AllowMissing []string `yaml:"allow_missing"`
	}
	if err := cfg.Rules["links"].DecodeOptions(&opts); err == nil {
		t.Error("want an error on an unknown rule option")
	}
}
