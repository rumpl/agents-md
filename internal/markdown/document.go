// Package markdown is the document model the rules read: the prose lines of a document outside its fenced code
// blocks, the anchors GitHub gives its headings, the link targets of a line and the front matter.
package markdown

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

var (
	heading     = regexp.MustCompile(`^#{1,6}\s+(.*?)\s*#*\s*$`)
	htmlAnchor  = regexp.MustCompile(`<a\s+(?:name|id)="([^"]+)"`)
	headingLink = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	slugDrop    = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
)

// Document is one Markdown file, by its slash-separated path from the linted root.
type Document struct {
	Path  string
	Lines []string

	anchors func() map[string]bool
}

// Parse builds the document at path from its content.
func Parse(path string, content []byte) *Document {
	d := &Document{Path: path, Lines: strings.Split(string(content), "\n")}
	d.anchors = sync.OnceValue(d.collectAnchors)
	return d
}

// Prose calls visit for every line outside fenced code blocks, with its 1-based number.
func (d *Document) Prose(visit func(number int, line string)) {
	fence := ""
	for i, line := range d.Lines {
		trimmed := strings.TrimSpace(line)
		if marker := fenceMarker(trimmed); marker != "" {
			switch {
			case fence == "":
				fence = marker
			case strings.HasPrefix(trimmed, fence):
				fence = ""
			}
			continue
		}
		if fence == "" {
			visit(i+1, line)
		}
	}
}

func fenceMarker(line string) string {
	for _, marker := range []string{"```", "~~~"} {
		if strings.HasPrefix(line, marker) {
			return marker
		}
	}
	return ""
}

// HasAnchor reports whether fragment names a heading or an HTML anchor of the document.
func (d *Document) HasAnchor(fragment string) bool {
	return d.anchors()[fragment]
}

// collectAnchors is the set of fragment targets of the document: its heading slugs, numbered as GitHub numbers
// repeats, and its HTML anchors.
func (d *Document) collectAnchors() map[string]bool {
	set := map[string]bool{}
	seen := map[string]int{}
	d.Prose(func(_ int, line string) {
		for _, m := range htmlAnchor.FindAllStringSubmatch(line, -1) {
			set[m[1]] = true
		}
		m := heading.FindStringSubmatch(line)
		if m == nil {
			return
		}
		base := Slug(m[1])
		if n := seen[base]; n > 0 {
			set[fmt.Sprintf("%s-%d", base, n)] = true
		} else {
			set[base] = true
		}
		seen[base]++
	})
	return set
}

// Slug is the anchor GitHub gives a heading.
func Slug(text string) string {
	text = headingLink.ReplaceAllString(text, "$1")
	text = strings.ToLower(strings.TrimSpace(text))
	return strings.ReplaceAll(slugDrop.ReplaceAllString(text, ""), " ", "-")
}
