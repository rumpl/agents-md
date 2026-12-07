package markdown

import "regexp"

var (
	inlineLink    = regexp.MustCompile(`\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	referenceLink = regexp.MustCompile(`^\s{0,3}\[[^\]]+\]:\s+(\S+)`)
	scheme        = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// LinkTargets returns the targets of the inline links and of the reference definition on a line.
func LinkTargets(line string) []string {
	var targets []string
	for _, m := range inlineLink.FindAllStringSubmatch(line, -1) {
		targets = append(targets, m[1])
	}
	if m := referenceLink.FindStringSubmatch(line); m != nil {
		targets = append(targets, m[1])
	}
	return targets
}

// IsRelative reports whether a link target has no URL scheme, so names a path or a fragment.
func IsRelative(target string) bool {
	return !scheme.MatchString(target)
}
