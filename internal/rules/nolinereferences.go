package rules

import (
	"errors"
	"path"
	"regexp"
	"strings"

	"github.com/rumpl/agents-md/internal/lint"
	"github.com/rumpl/agents-md/internal/markdown"
	"github.com/rumpl/agents-md/internal/workspace"
)

var defaultLineReferenceExtensions = []string{"go", "yaml", "yml", "md", "sh", "ts", "proto", "json", "tf"}

type noLineReferencesOptions struct {
	// Extensions are the file extensions whose `path:line` citations are checked. Setting them replaces the defaults.
	Extensions []string `yaml:"extensions"`
}

// NoLineReferences fails on a document that cites a line of a file in the workspace, which goes stale with the next
// edit of that file; name the file and the symbol instead.
func NoLineReferences() lint.Definition {
	return lint.Definition{
		Name:        "no-line-references",
		Description: "documents cite files and symbols, not line numbers that go stale",
		New: func(decode func(any) error) (lint.Rule, error) {
			opts := noLineReferencesOptions{Extensions: defaultLineReferenceExtensions}
			if err := decode(&opts); err != nil {
				return nil, err
			}
			if len(opts.Extensions) == 0 {
				return nil, errors.New("extensions: list at least one extension, or disable the rule")
			}
			quoted := make([]string, len(opts.Extensions))
			for i, ext := range opts.Extensions {
				quoted[i] = regexp.QuoteMeta(strings.TrimPrefix(ext, "."))
			}
			re := regexp.MustCompile("(?:^|[\\s`(\\[])([A-Za-z0-9_.][A-Za-z0-9_./-]*\\.(?:" + strings.Join(quoted, "|") + ")):\\d+")
			return noLineReferences{citation: re}, nil
		},
	}
}

type noLineReferences struct {
	citation *regexp.Regexp
}

func (r noLineReferences) Check(ctx *lint.Context) error {
	for _, doc := range ctx.Documents() {
		doc.Prose(func(number int, line string) {
			for _, m := range r.citation.FindAllStringSubmatch(line, -1) {
				if workspaceFile(ctx.Workspace, doc, m[1]) {
					ctx.Report(doc.Path, number, "%q cites a line number; name the file and the symbol instead", strings.TrimSpace(m[0]))
				}
			}
		})
	}
	return nil
}

// workspaceFile reports whether a cited path names a file of the workspace, from the root or from the citing
// document. A citation of a file elsewhere, such as a dependency, is left alone.
func workspaceFile(ws *workspace.Workspace, from *markdown.Document, cited string) bool {
	for _, base := range []string{".", path.Dir(from.Path)} {
		if p, ok := workspace.Join(base, cited); ok && ws.IsFile(p) {
			return true
		}
	}
	return false
}
