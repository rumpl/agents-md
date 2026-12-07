// Package pathmatch matches slash-separated paths against gitignore-style patterns.
package pathmatch

import (
	"bytes"
	"fmt"
	"io/fs"

	"github.com/moby/patternmatcher"
	"github.com/moby/patternmatcher/ignorefile"
)

// Matcher matches paths against a set of patterns. The zero value and nil match nothing.
type Matcher struct {
	pm *patternmatcher.PatternMatcher
}

// New compiles patterns, in the .dockerignore syntax: `**` spans directories and `!` re-includes.
func New(patterns []string) (*Matcher, error) {
	if len(patterns) == 0 {
		return &Matcher{}, nil
	}
	pm, err := patternmatcher.New(patterns)
	if err != nil {
		return nil, err
	}
	return &Matcher{pm: pm}, nil
}

// ReadIgnoreFile returns the patterns of an ignore file such as .dockerignore or .gitignore.
func ReadIgnoreFile(fsys fs.FS, name string) ([]string, error) {
	content, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	patterns, err := ignorefile.ReadAll(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return patterns, nil
}

// Match reports whether path, or one of its parent directories, matches.
func (m *Matcher) Match(path string) bool {
	if m == nil || m.pm == nil {
		return false
	}
	// The patterns were validated by New, which is the only source of a match error.
	ok, _ := m.pm.MatchesOrParentMatches(path)
	return ok
}
