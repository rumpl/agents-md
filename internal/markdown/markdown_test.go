package markdown

import (
	"reflect"
	"testing"
)

func TestProseSkipsFences(t *testing.T) {
	doc := Parse("a.md", []byte("one\n```go\ncode\n~~~\nstill code\n```\ntwo\n~~~\n```\n~~~\nthree"))
	var got []int
	doc.Prose(func(n int, _ string) { got = append(got, n) })
	if want := []int{1, 7, 11}; !reflect.DeepEqual(got, want) {
		t.Errorf("prose lines = %v, want %v", got, want)
	}
}

func TestAnchors(t *testing.T) {
	doc := Parse("a.md", []byte("# Hello, World!\n## Repeat\n## Repeat\n### [Linked](x.md) `code`\n<a name=\"custom\"></a>\n```\n# not a heading\n```"))
	for anchor, want := range map[string]bool{
		"hello-world":     true,
		"repeat":          true,
		"repeat-1":        true,
		"repeat-2":        false,
		"linked-code":     true,
		"custom":          true,
		"not-a-heading":   false,
		"hello-world-123": false,
	} {
		if got := doc.HasAnchor(anchor); got != want {
			t.Errorf("HasAnchor(%q) = %v, want %v", anchor, got, want)
		}
	}
}

func TestLinkTargets(t *testing.T) {
	got := LinkTargets(`see [a](a.md#x) and [b](https://x.y "t") [c](c.md)`)
	if want := []string{"a.md#x", "https://x.y", "c.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("LinkTargets = %v, want %v", got, want)
	}
	if got := LinkTargets(`  [ref]: docs/ref.md`); !reflect.DeepEqual(got, []string{"docs/ref.md"}) {
		t.Errorf("reference LinkTargets = %v", got)
	}
	if IsRelative("mailto:x@y") || !IsRelative("#anchor") || !IsRelative("../a.md") {
		t.Error("IsRelative misclassifies")
	}
}

func TestFrontmatter(t *testing.T) {
	fields, err := Frontmatter([]byte("---\nname: x\ndescription: \"quoted\"\n---\nbody"))
	if err != nil {
		t.Fatal(err)
	}
	if fields["name"] != "x" || fields["description"] != "quoted" {
		t.Errorf("fields = %v", fields)
	}
	if _, err := Frontmatter([]byte("no")); err == nil {
		t.Error("want an error without front matter")
	}
	if _, err := Frontmatter([]byte("---\nname: x\n")); err == nil {
		t.Error("want an error on unclosed front matter")
	}
}
