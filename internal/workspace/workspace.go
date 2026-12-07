// Package workspace is the tree being linted: its Markdown documents and the paths they can point at.
package workspace

import (
	"io/fs"
	"path"
	"strings"

	"github.com/rumpl/agents-md/internal/markdown"
	"github.com/rumpl/agents-md/internal/pathmatch"
)

// Workspace is a file tree and the Markdown documents in it that are not ignored.
type Workspace struct {
	fsys   fs.FS
	docs   []*markdown.Document
	byPath map[string]*markdown.Document
}

// Load reads every Markdown file of fsys that ignore does not match. It never descends into .git and skips symlinks.
func Load(fsys fs.FS, ignore *pathmatch.Matcher) (*Workspace, error) {
	w := &Workspace{fsys: fsys, byPath: map[string]*markdown.Document{}}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "." {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || ignore.Match(p) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") || d.Type()&fs.ModeSymlink != 0 || ignore.Match(p) {
			return nil
		}
		content, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		doc := markdown.Parse(p, content)
		w.docs = append(w.docs, doc)
		w.byPath[p] = doc
		return nil
	})
	if err != nil {
		return nil, err
	}
	return w, nil
}

// FS is the file tree of the workspace.
func (w *Workspace) FS() fs.FS { return w.fsys }

// Documents returns the Markdown documents, in walk order.
func (w *Workspace) Documents() []*markdown.Document { return w.docs }

// Document returns the loaded document at path.
func (w *Workspace) Document(p string) (*markdown.Document, bool) {
	doc, ok := w.byPath[p]
	return doc, ok
}

// Exists reports whether path names a file or a directory of the workspace.
func (w *Workspace) Exists(p string) bool {
	_, err := fs.Stat(w.fsys, p)
	return err == nil
}

// IsFile reports whether path names a regular file of the workspace.
func (w *Workspace) IsFile(p string) bool {
	info, err := fs.Stat(w.fsys, p)
	return err == nil && !info.IsDir()
}

// Join resolves rel against the directory base, both slash-separated from the root. It reports false when the result
// leaves the root.
func Join(base, rel string) (string, bool) {
	p := path.Clean(path.Join(base, rel))
	if p == ".." || strings.HasPrefix(p, "../") || path.IsAbs(p) {
		return "", false
	}
	return p, true
}
