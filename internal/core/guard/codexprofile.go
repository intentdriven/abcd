package guard

import (
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// A codex profile is the folder abcd gives Codex as CODEX_HOME
// (codex/profiles/<name> in abcd's home folder, itd-2612090324132384). The
// person signs Codex in to it once, so it holds their sign-in, and what abcd
// starts Codex with. An agent's line has no business there, to read or to
// write, and is refused by the path it names. abcd's own launches are not
// shell lines this guard reads.

// codexProfileEntryID is the reserved id a line reaching a profile is refused
// under.
const codexProfileEntryID = "codex-profile-reach"

// codexHomeDir and codexProfilesDir are the two folders below abcd's home. The
// runner package makes them; a test there holds the names together, since this
// package cannot import it.
const (
	codexHomeDir     = "codex"
	codexProfilesDir = "profiles"
)

const (
	codexProfileReason    = "This reaches a Codex profile in abcd's home folder, which holds the person's ChatGPT sign-in and the settings abcd starts Codex with."
	codexProfileSuccessor = "Leave the profile alone: signing in, and anything else in it, is the person's to do in their own terminal. Say what you need from it and why."
)

// CodexProfileStorePath reports whether p is the folder of codex profiles or inside
// it, with case folded since the volume may fold it.
func CodexProfileStorePath(p string) bool {
	if p == "" {
		return false
	}
	parts := strings.Split(filepath.ToSlash(fsutil.FoldPath(filepath.Clean(p), true)), "/")
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	for i := 0; i+2 < len(parts); i++ {
		if parts[i] == home && parts[i+1] == codexHomeDir && parts[i+2] == codexProfilesDir {
			return true
		}
	}
	return false
}

// CodexProfileStoreRefusal is what a file tool refused CodexProfileStorePath is told.
func CodexProfileStoreRefusal() string { return codexProfileReason + " " + codexProfileSuccessor }

// codexProfileSignal refuses a line with a word that names a codex profile, or
// the folder of them: an operand, a redirection or an assignment, in the line
// or in a string it has a shell run. A word holding a blank is prose or a
// pattern, never a path on its own, and is not read. After a change of
// directory into abcd's home folder, a relative word into codex/ counts.
func (r Registry) codexProfileSignal(command string, v verdicts) (payloadSignal, bool) {
	folded := expandAssigned(fsutil.FoldPath(command, true))
	if !strings.Contains(folded, codexHomeDir) && !strings.ContainsAny(folded, "*?[$") {
		return payloadSignal{}, false
	}
	var words []string
	for _, s := range v.segs {
		words = append(words, s.tokens...)
	}
	// A redirection's target is no token of its command.
	words = append(words, redirectTargets(folded)...)
	entered := cdsInto(folded, codexHomeDir) || cdsHome(folded)
	for _, w := range words {
		w = fsutil.FoldPath(w, true)
		if strings.ContainsAny(w, " \t\n") {
			continue
		}
		if namesCodexProfile(w) || entered && relativeIntoCodex(w) {
			return payloadSignal{
				id:        codexProfileEntryID,
				verdict:   VerdictBlock,
				family:    "codex",
				reason:    codexProfileReason,
				successor: codexProfileSuccessor,
			}, true
		}
	}
	return payloadSignal{}, false
}

// namesCodexProfile reports whether a folded word spells abcd's home folder
// followed by codex, and then nothing or profiles: by name, or by a glob that
// can match them.
func namesCodexProfile(word string) bool {
	for _, part := range strings.FieldsFunc(word, func(r rune) bool { return r == '=' || r == ':' || r == '@' }) {
		c := strings.Split(strings.TrimRight(part, "/"), "/")
		for i := 0; i+1 < len(c); i++ {
			if !spellsHomeComponent(c[i]) || !spellsFolder(c[i+1], codexHomeDir) {
				continue
			}
			if i+2 == len(c) || spellsFolder(c[i+2], codexProfilesDir) {
				return true
			}
		}
	}
	return false
}

// spellsFolder reports whether a path component is name, or a glob that can be.
func spellsFolder(c, name string) bool { return c == name || globCanBe(c, name) && globHasLiteral(c) }

// relativeIntoCodex reports whether a relative word, read from abcd's home
// folder or its codex folder, is a profile or the folder of them.
func relativeIntoCodex(word string) bool {
	c := strings.Split(strings.TrimRight(strings.TrimPrefix(word, "./"), "/"), "/")
	if c[0] == codexHomeDir {
		return len(c) == 1 || spellsFolder(c[1], codexProfilesDir)
	}
	return c[0] == codexProfilesDir
}

// cdsHome reports whether a line changes directory into abcd's home folder
// itself.
func cdsHome(folded string) bool {
	words := lineWords(lineText(folded))
	for i := 0; i+1 < len(words); i++ {
		if words[i] != "cd" && words[i] != "pushd" {
			continue
		}
		c := strings.Split(strings.TrimRight(words[i+1], "/"), "/")
		if spellsHomeComponent(c[len(c)-1]) {
			return true
		}
	}
	return false
}

// redirectTargets is each word a line redirects to or from, quotes off. It
// splits at blanks, since lineWords drops the operator itself.
func redirectTargets(folded string) []string {
	var out []string
	words := strings.Fields(lineText(folded))
	for i, w := range words {
		at := strings.LastIndexAny(w, "<>")
		if at < 0 {
			continue
		}
		target := w[at+1:]
		if target == "" && i+1 < len(words) {
			target = words[i+1]
		}
		if end := strings.IndexAny(target, ";|&()"); end >= 0 {
			target = target[:end]
		}
		out = append(out, target)
	}
	return out
}
