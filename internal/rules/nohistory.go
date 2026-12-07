package rules

import (
	"fmt"
	"regexp"

	"github.com/rumpl/agents-md/internal/lint"
)

// defaultHistoryPatterns match the change-history annotations agents leave in reference documents: what a pull
// request changed, when something was decided, who ruled, and progress markers.
var defaultHistoryPatterns = []string{
	`(?i)\b(?:before|since|after|added by|removed by|changed by) PR #\d+`,
	`(?i)\(done\)`,
	`(?i)\bdecided on \d{4}-\d{2}-\d{2}`,
	`(?i)\bstatus refreshed\b`,
	`(?i)\([A-Z][a-z]+ [A-Z][a-z]+, \d{4}-\d{2}-\d{2}\)`,
}

type noHistoryOptions struct {
	// Patterns are the regular expressions of a history annotation. Setting them replaces the defaults.
	Patterns []string `yaml:"patterns"`
}

// NoHistory fails on a change-history annotation: reference documents describe the present, and version control
// holds the history. Exclude the documents that record past decisions, such as design records.
func NoHistory() lint.Definition {
	return lint.Definition{
		Name:        "no-history",
		Description: "documents describe the present and leave change history to version control",
		New: func(decode func(any) error) (lint.Rule, error) {
			opts := noHistoryOptions{Patterns: defaultHistoryPatterns}
			if err := decode(&opts); err != nil {
				return nil, err
			}
			r := noHistory{}
			for _, p := range opts.Patterns {
				re, err := regexp.Compile(p)
				if err != nil {
					return nil, fmt.Errorf("patterns: %w", err)
				}
				r.patterns = append(r.patterns, re)
			}
			return r, nil
		},
	}
}

type noHistory struct {
	patterns []*regexp.Regexp
}

func (r noHistory) Check(ctx *lint.Context) error {
	for _, doc := range ctx.Documents() {
		doc.Prose(func(number int, line string) {
			for _, re := range r.patterns {
				if m := re.FindString(line); m != "" {
					ctx.Report(doc.Path, number, "%q is change history; describe the present and leave the history to version control", m)
					return
				}
			}
		})
	}
	return nil
}
