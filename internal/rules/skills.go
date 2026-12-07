package rules

import (
	"errors"
	"io/fs"
	"path"

	"github.com/rumpl/agents-md/internal/lint"
	"github.com/rumpl/agents-md/internal/markdown"
)

const defaultSkillsDir = ".agents/skills"

// skillDir is one directory of the skills directory, by its paths from the root.
type skillDir struct {
	name      string
	dir       string
	skillFile string
}

// skillDirs returns the directories of the skills directory, or none when it does not exist.
func skillDirs(fsys fs.FS, dir string) ([]skillDir, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var dirs []skillDir
	for _, entry := range entries {
		if entry.IsDir() {
			d := path.Join(dir, entry.Name())
			dirs = append(dirs, skillDir{name: entry.Name(), dir: d, skillFile: path.Join(d, "SKILL.md")})
		}
	}
	return dirs, nil
}

type skillsOptions struct {
	// Dir is the directory holding one directory per skill.
	Dir string `yaml:"dir"`
	// MaxDescription is the longest description the agent harnesses load.
	MaxDescription int `yaml:"max_description"`
	// PluginMarkers are the entries that make a directory without SKILL.md a plugin rather than a broken skill.
	PluginMarkers []string `yaml:"plugin_markers"`
}

// Skills fails on a skill whose SKILL.md lacks a name equal to its directory or a description the harnesses load, and
// on a directory that is neither a skill nor a plugin.
func Skills() lint.Definition {
	return lint.Definition{
		Name:        "skills",
		Description: "every skill has a SKILL.md with a matching name and a loadable description",
		New: func(decode func(any) error) (lint.Rule, error) {
			opts := skillsOptions{
				Dir:            defaultSkillsDir,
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
	dirs, err := skillDirs(ctx.Workspace.FS(), r.opts.Dir)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		if ctx.Excluded(d.skillFile) {
			continue
		}
		content, err := fs.ReadFile(ctx.Workspace.FS(), d.skillFile)
		if errors.Is(err, fs.ErrNotExist) {
			if !r.isPlugin(ctx, d.dir) {
				ctx.Report(d.dir, 0, "has neither SKILL.md nor a plugin marker %v", r.opts.PluginMarkers)
			}
			continue
		}
		if err != nil {
			return err
		}
		r.checkFrontmatter(ctx, d, content)
	}
	return nil
}

func (r skills) isPlugin(ctx *lint.Context, dir string) bool {
	for _, marker := range r.opts.PluginMarkers {
		if ctx.Workspace.Exists(path.Join(dir, marker)) {
			return true
		}
	}
	return false
}

func (r skills) checkFrontmatter(ctx *lint.Context, d skillDir, content []byte) {
	fields, err := markdown.Frontmatter(content)
	if err != nil {
		ctx.Report(d.skillFile, 1, "%v", err)
		return
	}
	if fields["name"] != d.name {
		ctx.Report(d.skillFile, 0, "name %q, want the directory name %q", fields["name"], d.name)
	}
	switch description := fields["description"]; {
	case description == "":
		ctx.Report(d.skillFile, 0, "no description")
	case len(description) > r.opts.MaxDescription:
		ctx.Report(d.skillFile, 0, "description of %d characters, over %d", len(description), r.opts.MaxDescription)
	}
}
