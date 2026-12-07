package pathmatch

import (
	"testing"
	"testing/fstest"
)

func TestMatch(t *testing.T) {
	m, err := New([]string{"**/testdata", "docs/design/e*-*", "README.md", ".github", "!.github/workflows/e2e.yml"})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		"testdata":                  true,
		"a/b/testdata/x.md":         true,
		"docs/design/e1-plan.md":    true,
		"docs/design/notes.md":      false,
		"README.md":                 true,
		"sdk/README.md":             false,
		".github/workflows/ci.yml":  true,
		".github/workflows/e2e.yml": false,
	} {
		if got := m.Match(path); got != want {
			t.Errorf("Match(%q) = %v, want %v", path, got, want)
		}
	}
	var none *Matcher
	if none.Match("x") {
		t.Error("nil matcher matched")
	}
}

func TestReadIgnoreFile(t *testing.T) {
	fsys := fstest.MapFS{".dockerignore": {Data: []byte("# comment\nREADME.md\n\n.github\n")}}
	got, err := ReadIgnoreFile(fsys, ".dockerignore")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "README.md" || got[1] != ".github" {
		t.Errorf("patterns = %q", got)
	}
}
