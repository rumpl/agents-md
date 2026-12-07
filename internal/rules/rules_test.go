package rules

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/txtar"

	"github.com/rumpl/agents-md/internal/config"
	"github.com/rumpl/agents-md/internal/lint"
	"github.com/rumpl/agents-md/internal/txtarfs"
	"github.com/rumpl/agents-md/internal/workspace"
)

var update = flag.Bool("update", false, "rewrite the want file of each archive with the diagnostics the rule reports")

// wantFile is the archive file holding the expected diagnostics, one per line. It is not part of the linted tree.
const wantFile = "want"

// TestRules runs each rule over the archives of testdata/<rule>. An archive is the tree to lint, an optional
// .agents-md.yaml configuring that rule alone, and the want file.
func TestRules(t *testing.T) {
	for _, def := range All() {
		archives, err := filepath.Glob(filepath.Join("testdata", def.Name, "*.txtar"))
		if err != nil {
			t.Fatal(err)
		}
		if len(archives) == 0 {
			t.Errorf("rule %s has no archive under testdata/%s", def.Name, def.Name)
		}
		for _, path := range archives {
			t.Run(def.Name+"/"+strings.TrimSuffix(filepath.Base(path), ".txtar"), func(t *testing.T) {
				runArchive(t, def, path)
			})
		}
	}
}

func runArchive(t *testing.T, def lint.Definition, path string) {
	a, err := txtar.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ws, err := workspace.Load(txtarfs.FS(a, wantFile, config.FileName), nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := txtarfs.File(a, config.FileName)
	cfg, err := config.Load(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	diagnostics, err := lint.Run(ws, cfg, []lint.Definition{def})
	if err != nil {
		t.Fatal(err)
	}
	var got strings.Builder
	for _, d := range diagnostics {
		got.WriteString(d.String() + "\n")
	}

	if *update {
		writeWant(t, a, path, got.String())
		return
	}
	want, _ := txtarfs.File(a, wantFile)
	if got.String() != string(want) {
		t.Errorf("diagnostics:\n%s\nwant:\n%s", got.String(), want)
	}
}

func writeWant(t *testing.T, a *txtar.Archive, path, got string) {
	t.Helper()
	files := a.Files[:0]
	for _, f := range a.Files {
		if f.Name != wantFile {
			files = append(files, f)
		}
	}
	a.Files = append(files, txtar.File{Name: wantFile, Data: []byte(got)})
	if err := os.WriteFile(path, txtar.Format(a), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAllNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, def := range All() {
		if def.Name == "" || def.Description == "" || seen[def.Name] {
			t.Errorf("rule %q: empty or repeated name, or no description", def.Name)
		}
		seen[def.Name] = true
	}
}
