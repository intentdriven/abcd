package sessionname

import (
	"regexp"
	"strings"
)

// titleSuffix is the version a session's title carries after its name
// (dcn-2612041812481804): " (v0.18.1)", " (v0.17.1, outdated)", " (dev
// <commit>)" or " (dev)". It is display only: the register holds the bare
// name, and every comparison of names reads a title without it.
var titleSuffix = regexp.MustCompile(` \((v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?(, outdated)?|dev( [0-9a-f]{4,40})?)\)$`)

// BareTitle is title without the version suffix abcd sets after the name.
func BareTitle(title string) string {
	return strings.TrimRight(titleSuffix.ReplaceAllString(title, ""), " ")
}

// Suffixed splits a title where the version suffix abcd sets begins: what
// stands in front of it, byte for byte, and false when title ends in none.
func Suffixed(title string) (name string, ok bool) {
	at := titleSuffix.FindStringIndex(title)
	if at == nil {
		return "", false
	}
	return title[:at[0]], true
}

// Titled is the title abcd sets for name: the name and the suffix.
func Titled(name, suffix string) string {
	if name == "" {
		return ""
	}
	return name + suffix
}
