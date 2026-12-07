// Command agents-md lints the Markdown that agents read and write: links resolve, documents describe the present,
// citations name files rather than lines, and skills are well formed.
//
//	agents-md [-config file] [root]
//
// It reads .agents-md.yaml at the root unless -config names another file, and exits 1 when it reports a problem and
// 2 when it cannot run.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/rumpl/agents-md/internal/config"
	"github.com/rumpl/agents-md/internal/lint"
	"github.com/rumpl/agents-md/internal/pathmatch"
	"github.com/rumpl/agents-md/internal/rules"
	"github.com/rumpl/agents-md/internal/workspace"
)

const (
	exitClean    = 0
	exitProblems = 1
	exitError    = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("agents-md", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "configuration file (default: "+config.FileName+" at the root, if present)")
	listRules := flags.Bool("list-rules", false, "list the rules and exit")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: agents-md [flags] [root]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitClean
		}
		return exitError
	}
	defs := rules.All()
	if *listRules {
		printRules(stdout, defs)
		return exitClean
	}
	if flags.NArg() > 1 {
		flags.Usage()
		return exitError
	}
	root := "."
	if flags.NArg() == 1 {
		root = flags.Arg(0)
	}

	diagnostics, err := lintRoot(root, *configPath, defs)
	if err != nil {
		fmt.Fprintln(stderr, "agents-md:", err)
		return exitError
	}
	for _, d := range diagnostics {
		fmt.Fprintln(stdout, d)
	}
	if len(diagnostics) > 0 {
		return exitProblems
	}
	return exitClean
}

func lintRoot(root, configPath string, defs []lint.Definition) ([]lint.Diagnostic, error) {
	cfg, err := loadConfig(root, configPath)
	if err != nil {
		return nil, err
	}
	ignore, err := pathmatch.New(cfg.Ignore)
	if err != nil {
		return nil, fmt.Errorf("ignore: %w", err)
	}
	ws, err := workspace.Load(os.DirFS(root), ignore)
	if err != nil {
		return nil, err
	}
	return lint.Run(ws, cfg, defs)
}

// loadConfig reads the named configuration file, else the one at the root, else falls back to the defaults.
func loadConfig(root, path string) (*config.Config, error) {
	if path != "" {
		return config.LoadFile(path)
	}
	cfg, err := config.LoadFile(filepath.Join(root, config.FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return config.Default(), nil
	}
	return cfg, err
}

func printRules(w io.Writer, defs []lint.Definition) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, def := range defs {
		fmt.Fprintf(tw, "%s\t%s\n", def.Name, def.Description)
	}
	tw.Flush()
}
