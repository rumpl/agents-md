package rules

import (
	"bytes"
	"errors"
	"io/fs"
	"path"

	"github.com/rumpl/agents-md/internal/lint"
	"github.com/rumpl/agents-md/internal/markdown"
)

type skillsOptions struct {
	// Dir is the directory holding one directory per skill.
	Dir string `yaml:"dir"`
	// Index is the document that must list every skill by the path of its SKILL.md; empty skips the check.
	Index string `yaml:"index"`
	// MaxDescription is the longest description the agent harnesses load.
	MaxDescription int `yaml:"max_description"`
	// PluginMarkers are the entries that make a directory without SKILL.md a plugin rather than a broken skill.
	PluginMarkers []string `yaml:"plugin_markers"`
}

// Skills fails on a skill whose SKILL.md lacks a name equal to its directory or a description the harnesses load, on
// a directory that is neither a skill nor a plugin, and on a skill the index does not list.
func Skills() lint.Definition {
	return lint.Definition{
		Name:        "skills",
		Description: "every skill has a SKILL.md with a matching name and a loadable description, and the index lists it",
		New: func(decode func(any) error) (lint.Rule, error) {
			opts := skillsOptions{
				Dir:            ".agents/skills",
				Index:          "AGENTS.md",
				MaxDescription: 1024,
				PluginMarkers:  []string{".claude-plugin"},
			}
			if err := decode(&opts); err != nil {
				return nil, err
			}
			if opts.Dir == "" {
				return nil, errors.New("dir: name the skills directory, or disable the rule")
			}
			if opts.MaxDescription <= 0 {
				return nil, errors.New("max_description: must be positive")
			}
			return skills{opts: opts}, nil
		},
	}
}

type skills struct {
	opts skillsOptions
}

func (r skills) Check(ctx *lint.Context) error {
	fsys := ctx.Workspace.FS()
	entries, err := fs.ReadDir(fsys, r.opts.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	index, err := r.readIndex(ctx, entries)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := path.Join(r.opts.Dir, entry.Name())
		skillPath := path.Join(dir, "SKILL.md")
		if ctx.Excluded(skillPath) {
			continue
		}
		content, err := fs.ReadFile(fsys, skillPath)
		if errors.Is(err, fs.ErrNotExist) {
			if !r.isPlugin(ctx, dir) {
				ctx.Report(dir, 0, "has neither SKILL.md nor a plugin marker %v", r.opts.PluginMarkers)
			}
			continue
		}
		if err != nil {
			return err
		}
		r.checkSkill(ctx, skillPath, entry.Name(), content)
		if index != nil && !bytes.Contains(index, []byte(skillPath)) {
			ctx.Report(r.opts.Index, 0, "does not list the skill %s (%s)", entry.Name(), skillPath)
		}
	}
	return nil
}

// readIndex returns the index document, or nil when the check is off. A missing index is reported when there is a
// skill to list.
func (r skills) readIndex(ctx *lint.Context, entries []fs.DirEntry) ([]byte, error) {
	if r.opts.Index == "" {
		return nil, nil
	}
	index, err := fs.ReadFile(ctx.Workspace.FS(), r.opts.Index)
	if errors.Is(err, fs.ErrNotExist) {
		for _, e := range entries {
			if e.IsDir() {
				ctx.Report(r.opts.Index, 0, "is missing; it lists the skills of %s", r.opts.Dir)
				break
			}
		}
		return nil, nil
	}
	return index, err
}

func (r skills) isPlugin(ctx *lint.Context, dir string) bool {
	for _, marker := range r.opts.PluginMarkers {
		if ctx.Workspace.Exists(path.Join(dir, marker)) {
			return true
		}
	}
	return false
}

func (r skills) checkSkill(ctx *lint.Context, skillPath, dirName string, content []byte) {
	fields, err := markdown.Frontmatter(content)
	if err != nil {
		ctx.Report(skillPath, 1, "%v", err)
		return
	}
	if fields["name"] != dirName {
		ctx.Report(skillPath, 0, "name %q, want the directory name %q", fields["name"], dirName)
	}
	switch description := fields["description"]; {
	case description == "":
		ctx.Report(skillPath, 0, "no description")
	case len(description) > r.opts.MaxDescription:
		ctx.Report(skillPath, 0, "description of %d characters, over %d", len(description), r.opts.MaxDescription)
	}
}
