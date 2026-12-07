// Package rules holds the rules of the linter, one per file. All lists them for the CLI.
package rules

import "github.com/rumpl/agents-md/internal/lint"

// All returns every rule, in the order they run.
func All() []lint.Definition {
	return []lint.Definition{
		Links(),
		NoHistory(),
		NoLineReferences(),
		Skills(),
		SkillsIndex(),
	}
}
