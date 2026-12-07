package main

import (
	"flag"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

var update = flag.Bool("update", false, "rewrite the files the scripts cmp against")

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"agents-md": main,
	})
}

// TestScript runs the scripts of testdata/script against the agents-md command.
func TestScript(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir:           "testdata/script",
		UpdateScripts: *update,
	})
}
