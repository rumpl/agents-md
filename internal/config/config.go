// Package config reads the .agents-md.yaml file: which paths the linter skips, and per rule whether it runs, which
// paths it leaves out and its own options.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

// FileName is the configuration file looked up at the linted root.
const FileName = ".agents-md.yaml"

// DefaultIgnore is the ignore list of a configuration that sets none.
var DefaultIgnore = []string{"**/node_modules", "**/testdata", "**/vendor"}

// Config is the whole configuration file.
type Config struct {
	// Ignore lists the paths no rule reads, in the .dockerignore syntax. Setting it replaces DefaultIgnore; .git is
	// always skipped.
	Ignore []string `yaml:"ignore"`
	// Rules configures the rules by name. A rule missing from the map runs with its defaults.
	Rules map[string]Rule `yaml:"rules"`
}

// Default is the configuration used when there is no configuration file.
func Default() *Config {
	return &Config{Ignore: DefaultIgnore, Rules: map[string]Rule{}}
}

// Load parses a configuration, rejecting unknown keys.
func Load(r io.Reader) (*Config, error) {
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	var cfg Config
	if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if cfg.Ignore == nil {
		cfg.Ignore = DefaultIgnore
	}
	if cfg.Rules == nil {
		cfg.Rules = map[string]Rule{}
	}
	return &cfg, nil
}

// LoadFile parses the configuration file at path.
func LoadFile(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	cfg, err := Load(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Rule is the configuration of one rule: the keys every rule shares, and the rest as the rule's own options.
type Rule struct {
	// Enabled turns the rule off when false. Rules are on by default.
	Enabled *bool
	// Exclude lists the paths the rule does not check, in the .dockerignore syntax.
	Exclude []string

	options yaml.Node
}

// IsEnabled reports whether the rule runs.
func (r Rule) IsEnabled() bool {
	return r.Enabled == nil || *r.Enabled
}

// UnmarshalYAML splits the shared keys from the rule's own options, which DecodeOptions reads later.
func (r *Rule) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode && node.Tag == "!!null" {
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: a rule is configured with a mapping", node.Line)
	}
	r.options = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		var err error
		switch key.Value {
		case "enabled":
			err = value.Decode(&r.Enabled)
		case "exclude":
			err = value.Decode(&r.Exclude)
		default:
			r.options.Content = append(r.options.Content, key, value)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// DecodeOptions decodes the rule's own options into v, rejecting keys v does not declare. Fields of v that the
// configuration does not set keep their value, so v carries the defaults.
func (r Rule) DecodeOptions(v any) error {
	if len(r.options.Content) == 0 {
		return nil
	}
	// A yaml.Node decodes without the strict mode, so the options go through a strict decoder.
	raw, err := yaml.Marshal(&r.options)
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	return dec.Decode(v)
}
