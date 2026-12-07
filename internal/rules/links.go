package rules

import (
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/rumpl/agents-md/internal/lint"
	"github.com/rumpl/agents-md/internal/markdown"
	"github.com/rumpl/agents-md/internal/pathmatch"
	"github.com/rumpl/agents-md/internal/workspace"
)

type linksOptions struct {
	// AllowMissing lists link targets accepted even though they do not exist, in the .dockerignore syntax.
	AllowMissing []string `yaml:"allow_missing"`
	// AllowMissingFrom names an ignore file whose patterns join AllowMissing: a build context that leaves out what
	// .dockerignore excludes still accepts links to those paths.
	AllowMissingFrom string `yaml:"allow_missing_from"`
}

// Links fails on a relative link whose file, or whose heading anchor, does not exist.
func Links() lint.Definition {
	return lint.Definition{
		Name:        "links",
		Description: "relative links point at files that exist and at headings or anchors those files have",
		New: func(decode func(any) error) (lint.Rule, error) {
			var opts linksOptions
			if err := decode(&opts); err != nil {
				return nil, err
			}
			// Validate the inline patterns now; the ignore file is read with the workspace.
			if _, err := pathmatch.New(opts.AllowMissing); err != nil {
				return nil, fmt.Errorf("allow_missing: %w", err)
			}
			return links{opts: opts}, nil
		},
	}
}

type links struct {
	opts linksOptions
}

func (r links) Check(ctx *lint.Context) error {
	allowMissing, err := r.allowMissing(ctx.Workspace)
	if err != nil {
		return err
	}
	for _, doc := range ctx.Documents() {
		doc.Prose(func(number int, line string) {
			for _, target := range markdown.LinkTargets(line) {
				if !markdown.IsRelative(target) {
					continue
				}
				if problem := resolveLink(ctx.Workspace, doc, target, allowMissing); problem != "" {
					ctx.Report(doc.Path, number, "link %q: %s", target, problem)
				}
			}
		})
	}
	return nil
}

func (r links) allowMissing(ws *workspace.Workspace) (*pathmatch.Matcher, error) {
	patterns := r.opts.AllowMissing
	if r.opts.AllowMissingFrom != "" {
		fromFile, err := pathmatch.ReadIgnoreFile(ws.FS(), r.opts.AllowMissingFrom)
		if err != nil {
			return nil, fmt.Errorf("allow_missing_from: %w", err)
		}
		patterns = append(append([]string{}, patterns...), fromFile...)
	}
	m, err := pathmatch.New(patterns)
	if err != nil {
		return nil, fmt.Errorf("allow_missing_from %s: %w", r.opts.AllowMissingFrom, err)
	}
	return m, nil
}

// resolveLink returns what is wrong with a relative link target of from, or "" when it resolves.
func resolveLink(ws *workspace.Workspace, from *markdown.Document, target string, allowMissing *pathmatch.Matcher) string {
	rawPath, fragment, _ := strings.Cut(target, "#")
	decoded, err := url.PathUnescape(rawPath)
	if err != nil {
		return err.Error()
	}
	resolved := from.Path
	if decoded != "" {
		p, ok := workspace.Join(path.Dir(from.Path), decoded)
		if !ok {
			return "points outside the linted root"
		}
		if !ws.Exists(p) {
			if allowMissing.Match(p) {
				return ""
			}
			return "no such file or directory"
		}
		resolved = p
	}
	if fragment == "" || !strings.HasSuffix(resolved, ".md") {
		return ""
	}
	doc, ok := ws.Document(resolved)
	if !ok {
		// An ignored document is not parsed, so its anchors are unknown.
		return ""
	}
	if !doc.HasAnchor(fragment) {
		return fmt.Sprintf("%s has no heading or anchor %q", resolved, fragment)
	}
	return ""
}
