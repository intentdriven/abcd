package termsafe

import "strings"

// PlainName is name, a folder's or a repository's, as it may be shown to a
// reader that did not choose it: ASCII letters, digits, dot, underscore and
// hyphen, every other rune a hyphen, no dot, underscore or hyphen in front, and
// at most max bytes. It is "" when nothing is left.
func PlainName(name string, max int) string {
	s := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '-'
	}, name)
	s = strings.TrimLeft(s, ".-_")
	if len(s) > max {
		s = s[:max]
	}
	return s
}
