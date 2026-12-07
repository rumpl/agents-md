// Package lint runs rules over a workspace. It knows the shape of a rule, not which rules exist: the caller passes
// the definitions.
package lint

import (
	"fmt"
	"sort"
	"strings"

	"github.com/rumpl/agents-md/internal/config"
	"github.com/rumpl/agents-md/internal/markdown"
	"github.com/rumpl/agents-md/internal/pathmatch"
	"github.com/rumpl/agents-md/internal/workspace"
)

// Rule checks a workspace and reports what it finds through the context. An error means the rule could not run, not
// that it found a problem.
type Rule interface {
	Check(ctx *Context) error
}

// Definition describes a rule and builds it from its options.
type Definition struct {
	Name        string
	Description string
	// New builds the rule. decode fills the rule's options struct from the configuration and leaves the fields the
	// configuration does not set alone.
	New func(decode func(options any) error) (Rule, error)
}

// Diagnostic is one problem a rule found. Line is 0 when the problem is about a whole file.
type Diagnostic struct {
	Rule    string
	Path    string
	Line    int
	Message string
}

func (d Diagnostic) String() string {
	if d.Line > 0 {
		return fmt.Sprintf("%s:%d: %s (%s)", d.Path, d.Line, d.Message, d.Rule)
	}
	return fmt.Sprintf("%s: %s (%s)", d.Path, d.Message, d.Rule)
}

// Context is what a rule sees: the workspace, the paths the configuration excludes from the rule, and where it
// reports.
type Context struct {
	Workspace *workspace.Workspace

	rule        string
	exclude     *pathmatch.Matcher
	diagnostics []Diagnostic
}

// Documents returns the documents the rule checks: every loaded document the rule's exclude list does not match.
// Use Workspace.Document to read an excluded document, for example as a link target.
func (c *Context) Documents() []*markdown.Document {
	var docs []*markdown.Document
	for _, d := range c.Workspace.Documents() {
		if !c.Excluded(d.Path) {
			docs = append(docs, d)
		}
	}
	return docs
}

// Excluded reports whether the configuration excludes path from the rule.
func (c *Context) Excluded(path string) bool {
	return c.exclude.Match(path)
}

// Report records a problem at a line of a file; line 0 is the whole file.
func (c *Context) Report(path string, line int, format string, args ...any) {
	c.diagnostics = append(c.diagnostics, Diagnostic{Rule: c.rule, Path: path, Line: line, Message: fmt.Sprintf(format, args...)})
}

type configured struct {
	name    string
	rule    Rule
	exclude *pathmatch.Matcher
}

// Run builds the rules the configuration enables, runs them over the workspace and returns their diagnostics sorted
// by path and line. It fails on a configuration that names an unknown rule or carries invalid options before running
// any rule.
func Run(ws *workspace.Workspace, cfg *config.Config, defs []Definition) ([]Diagnostic, error) {
	rules, err := build(cfg, defs)
	if err != nil {
		return nil, err
	}
	var diagnostics []Diagnostic
	for _, r := range rules {
		ctx := &Context{Workspace: ws, rule: r.name, exclude: r.exclude}
		if err := r.rule.Check(ctx); err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.name, err)
		}
		diagnostics = append(diagnostics, ctx.diagnostics...)
	}
	sort.SliceStable(diagnostics, func(i, j int) bool {
		a, b := diagnostics[i], diagnostics[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Line < b.Line
	})
	return diagnostics, nil
}

func build(cfg *config.Config, defs []Definition) ([]configured, error) {
	known := map[string]bool{}
	for _, def := range defs {
		known[def.Name] = true
	}
	var unknown []string
	for name := range cfg.Rules {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("unknown rule %s", strings.Join(unknown, ", "))
	}

	var rules []configured
	for _, def := range defs {
		rc := cfg.Rules[def.Name]
		if !rc.IsEnabled() {
			continue
		}
		rule, err := def.New(rc.DecodeOptions)
		if err != nil {
			return nil, fmt.Errorf("rule %s: %w", def.Name, err)
		}
		exclude, err := pathmatch.New(rc.Exclude)
		if err != nil {
			return nil, fmt.Errorf("rule %s: exclude: %w", def.Name, err)
		}
		rules = append(rules, configured{name: def.Name, rule: rule, exclude: exclude})
	}
	return rules, nil
}
