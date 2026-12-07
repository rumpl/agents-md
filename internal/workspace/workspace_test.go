package workspace

import (
	"testing"

	"github.com/rumpl/agents-md/internal/pathmatch"
	"github.com/rumpl/agents-md/internal/txtarfs"
)

func TestLoad(t *testing.T) {
	fsys := txtarfs.Parse(`
-- README.md --
# r
-- docs/a.md --
# a
-- docs/a.txt --
a
-- .git/x.md --
-- pkg/testdata/fixture.md --
-- node_modules/dep/README.md --
`)
	ignore, err := pathmatch.New([]string{"**/testdata", "**/node_modules"})
	if err != nil {
		t.Fatal(err)
	}
	w, err := Load(fsys, ignore)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, d := range w.Documents() {
		paths = append(paths, d.Path)
	}
	if len(paths) != 2 || paths[0] != "README.md" || paths[1] != "docs/a.md" {
		t.Errorf("documents = %v", paths)
	}
	if !w.Exists("docs") || !w.IsFile("docs/a.txt") || w.IsFile("docs") || w.Exists("nope") {
		t.Error("Exists or IsFile misreports")
	}
}

func TestJoin(t *testing.T) {
	for _, tc := range []struct {
		base, rel, want string
		ok              bool
	}{
		{"docs", "a.md", "docs/a.md", true},
		{"docs", "../README.md", "README.md", true},
		{".", "./x/../y.md", "y.md", true},
		{"docs", "../../out.md", "", false},
	} {
		got, ok := Join(tc.base, tc.rel)
		if got != tc.want || ok != tc.ok {
			t.Errorf("Join(%q, %q) = %q, %v; want %q, %v", tc.base, tc.rel, got, ok, tc.want, tc.ok)
		}
	}
}
