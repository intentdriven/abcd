package guard

// The question a trial run of shell lines asks of each line before any starts
// (core/probe, iss-2612170710530084): does it hold a delete at all. It is far
// stricter than the registry, which judges a command in command position: here
// a delete's name anywhere in the line refuses it, in a quoted string, a
// document or an argument to echo. Over-refusing costs a reworded line; the
// sandbox the lines run under, not this reading, is what keeps a delete that no
// reading can see from reaching anything.

import (
	"slices"
	"strings"
)

// deleteNames are the programs and library calls that delete, lower-cased: a
// volume that ignores case runs a program under any casing of its name.
var deleteNames = []string{
	"rm", "rmdir", "unlink", "shred", "srm", "trash", "delete", "remove",
	"rmtree", "removeall", "remove_tree", "rm_rf", "unlinksync", "rmsync", "rmdirsync", "removesync",
}

// gitDeletes are the words after git that delete.
var gitDeletes = []string{"clean", "prune", "drop", "clear", "expire"}

// HoldsDelete reports the word in line that names a delete, "" for none. The
// line is read three ways: as written, with its quotes and backslashes taken
// out, and as the words the guard's tokenizer makes of it, which expands a
// brace group and decodes an ANSI-C string.
func HoldsDelete(line string) string {
	bare := strings.NewReplacer("\\\n", "", `\`, "", `'`, "", `"`, "").Replace(line)
	texts := []string{line, bare}
	if segs, err := tokenize(line); err == nil {
		for _, s := range segs {
			texts = append(texts, strings.Join(s.tokens, " "))
		}
	}
	for _, text := range texts {
		if found := deleteWord(text); found != "" {
			return found
		}
	}
	return ""
}

func deleteWord(text string) string {
	words := strings.FieldsFunc(text, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == ':')
	})
	var git, branch, push bool
	for _, w := range words {
		lower := strings.ToLower(w)
		git = git || lower == "git"
		branch = branch || lower == "branch" || lower == "tag"
		push = push || lower == "push"
	}
	for _, w := range words {
		lower := strings.ToLower(w)
		for _, part := range strings.Split(lower, ":") {
			if slices.Contains(deleteNames, part) {
				return part
			}
		}
		switch {
		case strings.HasPrefix(lower, "-") && (strings.Contains(lower, "delete") || strings.Contains(lower, "remove") || lower == "--prune"):
			return lower
		case git && slices.Contains(gitDeletes, lower):
			return "git " + lower
		// The short delete option alone or in a cluster of short options, read
		// as the registry reads a flag.
		case git && (branch || push) && (flagMatches("-d", w, false) || flagMatches("-D", w, false)):
			return "git " + w
		case git && push && len(w) > 1 && w[0] == ':':
			return "git push " + w
		}
	}
	return ""
}
