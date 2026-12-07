package lint

import (
	"bytes"
	"testing"

	"github.com/rogpeppe/go-internal/txtar"

	"github.com/rumpl/agents-md/internal/config"
	"github.com/rumpl/agents-md/internal/txtarfs"
	"github.com/rumpl/agents-md/internal/workspace"
)

// everyDocument reports each document it is given, with its option as the message.
type everyDocument struct{ message string }

func (r everyDocument) Check(ctx *Context) error {
	for _, d := range ctx.Documents() {
		ctx.Report(d.Path, 1, "%s", r.message)
	}
	return nil
}

var testDef = Definition{
	Name: "every",
	New: func(decode func(any) error) (Rule, error) {
		opts := struct {
			Message string `yaml:"message"`
		}{Message: "default"}
		if err := decode(&opts); err != nil {
			return nil, err
		}
		return everyDocument{message: opts.Message}, nil
	},
}

// load parses an archive of Markdown files and a .agents-md.yaml.
func load(t *testing.T, archive string) (*workspace.Workspace, *config.Config) {
	t.Helper()
	a := txtar.Parse([]byte(archive))
	ws, err := workspace.Load(txtarfs.FS(a, config.FileName), nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := txtarfs.File(a, config.FileName)
	cfg, err := config.Load(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return ws, cfg
}

const tree = `
-- b.md --
-- a.md --
-- skip/c.md --
`

func TestRun(t *testing.T) {
	ws, cfg := load(t, tree+`
-- .agents-md.yaml --
rules:
  every:
    message: hi
    exclude: [skip]
`)
	got, err := Run(ws, cfg, []Definition{testDef})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].String() != "a.md:1: hi (every)" || got[1].Path != "b.md" {
		t.Errorf("diagnostics = %v", got)
	}
}

func TestRunDisabled(t *testing.T) {
	ws, cfg := load(t, tree+`
-- .agents-md.yaml --
rules:
  every:
    enabled: false
`)
	if got, err := Run(ws, cfg, []Definition{testDef}); err != nil || len(got) != 0 {
		t.Errorf("Run = %v, %v; want nothing", got, err)
	}
}

func TestRunRejectsBadConfig(t *testing.T) {
	for _, yaml := range []string{
		"rules:\n  nope: {}\n",
		"rules:\n  every:\n    mesage: typo\n",
	} {
		ws, cfg := load(t, tree+"-- .agents-md.yaml --\n"+yaml)
		if _, err := Run(ws, cfg, []Definition{testDef}); err == nil {
			t.Errorf("want an error for %q", yaml)
		}
	}
}
