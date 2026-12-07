package rules

import (
	"bytes"
	"errors"
	"io/fs"

	"github.com/rumpl/agents-md/internal/lint"
)

type skillsIndexOptions struct {
	// Dir is the directory holding one directory per skill.
	Dir string `yaml:"dir"`
	// Index is the document that lists every skill by the path of its SKILL.md from the root.
	Index string `yaml:"index"`
}

// SkillsIndex fails on a skill the index document does not list, so agents reading the index find every skill.
func SkillsIndex() lint.Definition {
	return lint.Definition{
		Name:        "skills-index",
		Description: "the index document lists every skill by the path of its SKILL.md",
		New: func(decode func(any) error) (lint.Rule, error) {
			opts := skillsIndexOptions{Dir: defaultSkillsDir, Index: "AGENTS.md"}
			if err := decode(&opts); err != nil {
				return nil, err
			}
			if opts.Dir == "" {
				return nil, errors.New("dir: name the skills directory, or disable the rule")
			}
			if opts.Index == "" {
				return nil, errors.New("index: name the index document, or disable the rule")
			}
			return skillsIndex{opts: opts}, nil
		},
	}
}

type skillsIndex struct {
	opts skillsIndexOptions
}

func (r skillsIndex) Check(ctx *lint.Context) error {
	dirs, err := skillDirs(ctx.Workspace.FS(), r.opts.Dir)
	if err != nil {
		return err
	}
	// A directory without SKILL.md, such as a plugin, has nothing to list.
	var listed []skillDir
	for _, d := range dirs {
		if ctx.Workspace.IsFile(d.skillFile) && !ctx.Excluded(d.skillFile) {
			listed = append(listed, d)
		}
	}
	if len(listed) == 0 {
		return nil
	}
	index, err := fs.ReadFile(ctx.Workspace.FS(), r.opts.Index)
	if errors.Is(err, fs.ErrNotExist) {
		ctx.Report(r.opts.Index, 0, "is missing; it lists the skills of %s", r.opts.Dir)
		return nil
	}
	if err != nil {
		return err
	}
	for _, d := range listed {
		if !bytes.Contains(index, []byte(d.skillFile)) {
			ctx.Report(r.opts.Index, 0, "does not list the skill %s (%s)", d.name, d.skillFile)
		}
	}
	return nil
}
