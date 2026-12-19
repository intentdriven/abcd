package guard

import (
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The weekly spend of each provider account is kept in ~/.abcd.noindex/spend/,
// one file per account (iss-2612181504252516), and a launch on an account is
// refused once its week's spend reaches the limit the person set. A line that
// edits, moves or removes the ledger would let a launch past that limit, so it
// is refused here, as the settings file is (facilitatorstore.go), and a file
// tool through SpendStorePath. A read is not refused: the abcd processes that
// write the ledger are not shell lines this guard reads.

// spendStoreEntryID is the reserved id a shell write of the ledger is refused
// under.
const spendStoreEntryID = "spend-store-write"

// spendHomeDir is the ledger's folder, directly in abcd's home folder. The
// spendlimit package writes it; a test there holds the name together, since
// this package cannot import it.
const spendHomeDir = "spend"

const (
	spendStoreReason    = "This writes, moves or removes the ledger of what each provider account has spent this week, which a launch is checked against before it starts: an edit there lets a launch past a spending limit the person set."
	spendStoreSuccessor = "Leave the ledger to abcd: if a figure in it looks wrong, tell the person which account and why, and let them look at it; the limit itself is theirs to change with `abcd ahoy connect <provider> --weekly-limit <usd>`."
)

// SpendStorePath reports whether p is the spend ledger's folder or inside it,
// below abcd's home folder, with case folded since the volume may fold it.
func SpendStorePath(p string) bool {
	if p == "" {
		return false
	}
	parts := strings.Split(filepath.ToSlash(fsutil.FoldPath(filepath.Clean(p), true)), "/")
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	for i := 0; i+1 < len(parts); i++ {
		if parts[i] == home && parts[i+1] == spendHomeDir {
			return true
		}
	}
	return false
}

// SpendStoreRefusal is what a file tool refused SpendStorePath is told.
func SpendStoreRefusal() string {
	return spendStoreReason + " " + spendStoreSuccessor
}

// spendStoreSignal refuses a line that writes, moves or removes the ledger or
// its folder: by its path, by a relative name on a line that names abcd's home
// folder, by a glob there that can match the folder, and by removing the home
// folder itself (homeFileSignal's reading, for a folder).
func (r Registry) spendStoreSignal(command string, rc *readCtx, v verdicts) (payloadSignal, bool) {
	if rc == nil {
		return payloadSignal{}, false
	}
	folded := fsutil.FoldPath(command, true)
	homeNamed := namesHomeFolder(folded)
	named := cdsInto(folded, spendHomeDir)
	if !homeNamed && !strings.ContainsAny(command, "*?[") {
		return payloadSignal{}, false
	}
	for _, p := range placedLine(rc.line, v.segs) {
		for _, st := range p.states {
			for _, u := range pathUses(rc, p.seg, st) {
				if spendStoreUse(u, named, homeNamed) {
					return payloadSignal{
						id:        spendStoreEntryID,
						verdict:   VerdictBlock,
						family:    "spend",
						reason:    spendStoreReason,
						successor: spendStoreSuccessor,
					}, true
				}
			}
		}
	}
	return payloadSignal{}, false
}

// cdsInto reports whether a folded line changes directory into the folder
// named leaf directly in abcd's home folder, by any spelling of the path the
// shell reads the same: what a relative write after it lands in.
func cdsInto(folded, leaf string) bool {
	words := lineWords(lineText(folded))
	for i := 0; i+1 < len(words); i++ {
		if words[i] != "cd" && words[i] != "pushd" {
			continue
		}
		c := strings.Split(strings.TrimRight(words[i+1], "/"), "/")
		for j := 0; j+1 < len(c); j++ {
			if spellsHomeComponent(c[j]) && c[j+1] == leaf {
				return true
			}
		}
	}
	return false
}

// spendStoreUse reports whether one write or removal reaches the ledger's
// folder or a file in it. named says the line changes directory into the
// folder, so a relative write lands in it, and homeNamed that the line names
// abcd's home folder. A target the line leaves to a variable, or a relative
// name elsewhere, is not refused: it lands wherever that is.
func spendStoreUse(u pathUse, named, homeNamed bool) bool {
	switch {
	case u.glob != "" && (u.rel || u.ok):
		glob := fsutil.FoldPath(u.glob, true)
		if u.ok && SpendStorePath(u.path) {
			return true
		}
		return namesHomeFile(glob, spendHomeDir) || ((u.rel && homeNamed) || (u.ok && isHomeFolder(u.path))) && shellGlobMatch(glob, spendHomeDir)
	case u.ok:
		return ((u.remove || u.bound) && isHomeFolder(u.path)) || SpendStorePath(u.path)
	case u.rel:
		w := fsutil.FoldPath(filepath.ToSlash(filepath.Clean(u.written)), true)
		return named || homeNamed && (w == spendHomeDir || strings.HasPrefix(w, spendHomeDir+"/"))
	}
	return named
}
