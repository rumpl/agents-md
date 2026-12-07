package markdown

import (
	"bufio"
	"bytes"
	"errors"
	"regexp"
	"strings"
)

var frontmatterField = regexp.MustCompile(`(?m)^([a-z-]+):\s*(.*)$`)

// Frontmatter returns the top-level scalar fields of a document's YAML front matter, unquoted.
func Frontmatter(content []byte) (map[string]string, error) {
	scanner := bufio.NewScanner(bytes.NewReader(content))
	scanner.Buffer(nil, 1<<20)
	if !scanner.Scan() || scanner.Text() != "---" {
		return nil, errors.New("no front matter")
	}
	var block strings.Builder
	for scanner.Scan() {
		if scanner.Text() == "---" {
			fields := map[string]string{}
			for _, m := range frontmatterField.FindAllStringSubmatch(block.String(), -1) {
				fields[m[1]] = strings.Trim(strings.TrimSpace(m[2]), `"'`)
			}
			return fields, nil
		}
		block.WriteString(scanner.Text() + "\n")
	}
	return nil, errors.New("front matter is not closed")
}
