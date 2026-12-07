// Package txtarfs turns a txtar archive into a file system, so tests describe a file tree as one readable text file.
package txtarfs

import (
	"testing/fstest"

	"github.com/rogpeppe/go-internal/txtar"
)

// FS returns the files of the archive as an in-memory file system, leaving out the names in skip.
func FS(a *txtar.Archive, skip ...string) fstest.MapFS {
	skipped := map[string]bool{}
	for _, name := range skip {
		skipped[name] = true
	}
	fsys := fstest.MapFS{}
	for _, f := range a.Files {
		if !skipped[f.Name] {
			fsys[f.Name] = &fstest.MapFile{Data: f.Data}
		}
	}
	return fsys
}

// Parse is FS over the text of an archive.
func Parse(data string, skip ...string) fstest.MapFS {
	return FS(txtar.Parse([]byte(data)), skip...)
}

// File returns the content of the named file of the archive.
func File(a *txtar.Archive, name string) ([]byte, bool) {
	for _, f := range a.Files {
		if f.Name == name {
			return f.Data, true
		}
	}
	return nil, false
}
