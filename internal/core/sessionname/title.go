package sessionname

import (
	"regexp"
	"strings"
)

// A title abcd sets is the name, with the version after it and the repository's
// name in front: "myproject: Alice (v0.18.1)". The version and the repository
// are display only: the register holds the bare name, and every comparison of
// names reads a title without them.
//
// The version (dcn-2612041812481804) is " (v0.18.1)", " (v0.17.1, outdated)",
// " (dev <commit>)" or " (dev)". The repository is the label of the main
// checkout's folder (label) and ": ". It is read off a title only where a
// version ends it too and a name abcd could have handed out stands between, so a
// title the person gave that merely opens with a word and a colon stays whole.
var (
	titleSuffix = regexp.MustCompile(` \((v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?(, outdated)?|dev( [0-9a-f]{4,40})?)\)$`)
	// titleRepository is the shape label writes, followed by the separator. A
	// persona name holds no colon, so a title splits one way only.
	titleRepository = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]{0,23}): `)
)

// BareTitle is title without what abcd sets around the name: the version after
// it and, on a title that ends in one, the repository in front.
func BareTitle(title string) string {
	if _, name, ok := Split(title); ok {
		return strings.TrimRight(name, " ")
	}
	return strings.TrimRight(title, " ")
}

// Split reads a title of the shape abcd sets: the repository's name in front,
// "" when it names none, and what stands between that and the version, byte for
// byte. ok is false when title ends in no version.
func Split(title string) (repository, name string, ok bool) {
	at := titleSuffix.FindStringIndex(title)
	if at == nil {
		return "", "", false
	}
	name = title[:at[0]]
	if m := titleRepository.FindStringSubmatch(name); m != nil && allocatable(name[len(m[0]):]) {
		repository, name = m[1], name[len(m[0]):]
	}
	return repository, name, true
}

// Titled is the title abcd sets for name: the repository, the name and the
// version's suffix. A title with no suffix names no repository, since it could
// not be told from one the person gave.
func Titled(repository, name, suffix string) string {
	switch {
	case name == "":
		return ""
	case repository == "" || suffix == "":
		return name + suffix
	}
	return repository + ": " + name + suffix
}

// RowName is title as the status line shows it: without the repository in
// front, which the row names in an element of its own.
func RowName(title string) string {
	if repository, _, ok := Split(title); ok && repository != "" {
		return title[len(repository)+len(": "):]
	}
	return title
}
