package guard

import (
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// Setting the facilitator's mode is the person's act (itd-2611252049031692):
// their global setting is facilitator.mode in the settings file in abcd's
// home, which decides wherever a project commits no mode, and which they edit
// by hand today; there is no setting of a person's for one project (the
// product thinker's ruling of 2026-11-26). The verb the intent plans to set
// it, `abcd facilitator auto|human`, is not built; an agent's run of it is
// refused ahead of it, through the registry entry that names abcd and under
// any other program name through a person's act of its own (personacts.go),
// and the refusal says how the person sets the mode today. A shell line that
// writes, moves or removes the file is refused here, and a file tool through
// FacilitatorStorePath.

const (
	// facilitatorAutoAnyEntryID and facilitatorHumanAnyEntryID are the reserved
	// ids the setting is refused under when the program running it is not one
	// abcd-facilitator-auto or abcd-facilitator-human names.
	facilitatorAutoAnyEntryID  = "abcd-facilitator-auto-any-program"
	facilitatorHumanAnyEntryID = "abcd-facilitator-human-any-program"

	// facilitatorStoreEntryID is the reserved id a shell write of the file is
	// refused under.
	facilitatorStoreEntryID = "facilitator-store-write"
)

// facilitatorSettingsFile is the person's settings file, directly in abcd's
// home folder, which holds their global facilitator.mode. The landing
// package's resolver reads it; a test there holds the name together, since
// this package cannot import it.
const facilitatorSettingsFile = "config.json"

// facilitatorStoreReason and facilitatorStoreSuccessor are what a refused write
// of the file says, on a shell line and through a file tool alike.
const facilitatorStoreReason = "This writes, moves or removes the person's own settings file, whose facilitator.mode decides whose approval a merge waits on wherever a project commits no mode: a mode an agent writes there is one no person chose."

var facilitatorStoreSuccessor = facilitatorSuccessor

// FacilitatorStorePath reports whether p is the person's settings file,
// directly in abcd's home folder, with case folded since the volume may fold
// it.
func FacilitatorStorePath(p string) bool {
	return homeFilePath(p, facilitatorSettingsFile)
}

// homeFilePath reports whether p is the file named leaf directly in abcd's
// home folder, with case folded since the volume may fold it. leaf is folded
// already.
func homeFilePath(p, leaf string) bool {
	p = fsutil.FoldPath(filepath.Clean(p), true)
	return filepath.Base(p) == leaf && isHomeFolder(filepath.Dir(p))
}

// FacilitatorStoreRefusal is what a file tool refused FacilitatorStorePath is told.
func FacilitatorStoreRefusal() string {
	return facilitatorStoreReason + " " + facilitatorStoreSuccessor
}

// namesHomeFile reports whether a folded line spells the file named leaf in
// abcd's home folder. The file's name alone says nothing: it is as often
// another directory's file of that name, read or written (a worktree's, or a
// repository's own .abcd/config.json), and a target whose own last component
// is the name is judged by where it is (homeFileUse).
func namesHomeFile(folded, leaf string) bool {
	for _, w := range nameWords(folded) {
		c := strings.Split(w, "/")
		for i := 0; i+1 < len(c); i++ {
			if spellsHomeComponent(c[i]) && (c[i+1] == leaf || globCanBe(c[i+1], leaf)) {
				return true
			}
		}
	}
	return false
}

// spellsHomeComponent reports whether one path component, read as the shell
// reads it (quotes and backslashes already dropped), is abcd's home folder's
// name, or a plain glob that matches it and holds a byte of its own outside a
// bracket (`.abcd.noinde[x]`).
func spellsHomeComponent(c string) bool {
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	return c == home || globCanBe(c, home) && globHasLiteral(c)
}

// namesHomeFolder reports whether a folded line spells abcd's home folder: by
// its name, with a quote or a backslash split inside it,
// or by a glob that matches it.
func namesHomeFolder(folded string) bool {
	home := fsutil.FoldPath(abcdhome.Rel(), true)
	for _, w := range nameWords(folded) {
		if strings.Contains(w, home) || spellsHomeName(w) {
			return true
		}
	}
	return spellsHomeName(folded)
}

// facilitatorStoreSignal refuses a line that writes, moves or removes the
// file (homeFileSignal).
func (r Registry) facilitatorStoreSignal(command string, rc *readCtx, v verdicts) (payloadSignal, bool) {
	return homeFileSignal(command, rc, v, facilitatorSettingsFile, payloadSignal{
		id:        facilitatorStoreEntryID,
		verdict:   VerdictBlock,
		family:    "facilitator",
		reason:    facilitatorStoreReason,
		successor: facilitatorStoreSuccessor,
	})
}

// homeFileSignal returns sig for a line that writes, moves or removes the
// file named leaf directly in abcd's home folder: by its path, by a relative
// name on a line that names abcd's home folder, by a glob there that can match
// it, or by removing the folder itself. A line that does not name the home
// folder, and holds no glob, is not read further. A read is not refused.
func homeFileSignal(command string, rc *readCtx, v verdicts, leaf string, sig payloadSignal) (payloadSignal, bool) {
	if rc == nil {
		return payloadSignal{}, false
	}
	folded := expandAssigned(fsutil.FoldPath(command, true))
	homeNamed := namesHomeFolder(folded)
	named := homeNamed && namesHomeFile(folded, leaf)
	for _, p := range placedLine(rc.line, v.segs) {
		for _, st := range p.states {
			for _, u := range pathUses(rc, p.seg, st) {
				if homeFileUse(u, leaf, named, homeNamed) {
					return sig, true
				}
			}
		}
	}
	return payloadSignal{}, false
}

// homeFileUse reports whether one write or removal reaches the file named
// leaf. named says the line names it, and homeNamed that it names abcd's home
// folder. A target the line does not fix is refused on a line that names it,
// and on a line that names the home folder where its last component is the
// file's name and the directory it is in is not fixed either (`"$d/config.json"`
// with d read from the home folder): `> "$OUT"` and a worktree's own
// `"$WT/.abcd/config.json"` are not.
func homeFileUse(u pathUse, leaf string, named, homeNamed bool) bool {
	switch {
	case u.glob != "" && (u.rel || u.ok):
		glob := fsutil.FoldPath(u.glob, true)
		return ((u.rel && homeNamed) || (u.ok && isHomeFolder(u.path))) &&
			shellGlobMatch(glob, leaf) || namesHomeFile(glob, leaf)
	case u.ok:
		return ((u.remove || u.bound) && isHomeFolder(u.path)) || homeFilePath(u.path, leaf) ||
			isHomeFolder(filepath.Dir(u.path)) && globCanBe(fsutil.FoldPath(filepath.Base(u.path), true), leaf)
	case u.rel:
		return homeNamed && fsutil.FoldPath(filepath.Clean(u.written), true) == leaf
	}
	return named || (homeNamed && u.dirLoose && fsutil.FoldPath(u.written, true) == leaf)
}

// The setting's refusals, under abcd's name and any other, say one thing.
const (
	facilitatorAutoWhy  = "Setting the facilitator's mode to auto is the person's own act: under auto the merge gate lands a head no person approved, so an auto an agent sets hands it an approval no person gave."
	facilitatorHumanWhy = "Setting the facilitator's mode is the person's own act: the setting decides whose approval a merge waits on, so a mode an agent sets is one no person chose."
)

// facilitatorSuccessor is what each refusal of a setting tells the agent to do
// instead: leave it to the person, and say how they set it today, since no
// abcd verb sets it yet. The registry's own entries say the same words.
var facilitatorSuccessor = "Leave this one to the person: say which mode you believe fits and why. No abcd command sets it yet: they edit facilitator.mode in " + abcdhome.Display("config.json") + " by hand, or, for the project, in its committed .abcd/config.json on the default branch, merged by hand on the forge's page."
