package ahoy

// A yes to a question asked after the plan can make a later step of the same
// run write or remove more than the question names. Each such question says so
// before it is answered, judged by what that later step asks, of the
// repository and the computer as the yes would leave them.

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// alsoLead opens the sentence naming what a yes brings besides what its
// question names.
const alsoLead = "A yes also "

// withAlso is the question text with also as a paragraph of its own above its
// last line, which asks; text as it is where also is "".
func withAlso(text, also string) string {
	i := strings.LastIndex(text, "\n")
	if also == "" || i < 0 {
		return text
	}
	return text[:i] + "\n" + also + text[i:]
}

// ignoreLineBrings is what a yes to replacing the /.abcd/ line makes the name
// guard's step write, which a no leaves unwritten, or "".
func (a *applyCtx) ignoreLineBrings(plan ignorePlan) string {
	if !a.approved[SafeAutocreate] {
		return ""
	}
	raw, err := fsutil.ReadGuarded(filepath.Join(a.cwd, ".gitignore"), gitignoreMaxBytes)
	if err != nil {
		return ""
	}
	root, err := os.OpenRoot(a.cwd)
	if err != nil {
		return ""
	}
	defer func() { _ = root.Close() }()
	// What a no leaves: the block as it is, with the lines it lacks where the
	// settings approval adds them.
	kept := raw
	if a.approved[ConfigChange] || a.visibilityForced {
		if added, _ := missingAdded(a.cwd, raw, plan); added != nil {
			kept = added
		}
	}
	folder := tierThere(a.cwd) || a.has(localTierGapID)
	writes := func(text []byte) banlistWrites {
		return banlistWritesFor(a.cwd, root, a.has, ignoresUnder(a.cwd, withTierKept(a.cwd, text, folder)))
	}
	no, yes := writes(kept), writes(rewrittenIgnore(raw, plan.replace))
	var files []string
	if yes.publicFamily && !no.publicFamily {
		file := banlist.PublicConfigRelPath + ", the documentation check's settings"
		// Where the plan takes the house-style rule's default, that
		// question is not put, so the value is said here.
		if p, ok := a.prompter.(*planDefaults); ok {
			if _, taken := p.planValue(emDashPromptKey, ""); taken {
				file += ", with an em dash in a list item as a warning"
			}
		}
		files = append(files, file)
	}
	if yes.privateStub && !no.privateStub {
		files = append(files, banlist.PrivateRelPath+", this computer's list of banned names")
	}
	if len(files) == 0 {
		return ""
	}
	return alsoLead + "has setup write " + strings.Join(files, ", and ") + "."
}

// downloadBrings is what a yes to the abcd download makes the later steps
// change besides the file and its record, or "". driven is whether the run
// writes or repairs abcd's PATH entry (entryGapDriven).
func downloadBrings(cwd string, det DetectionResult, opts InstallOptions, target string, driven bool) string {
	var also []string
	// With the download at target, abcd's dead links elsewhere are removed
	// (clearStrandedEntries). One that points at target works again, and
	// stays.
	if driven && det.pluginRoot != "" {
		var dead []string
		for _, path := range strandedEntries(target, det.pluginRoot) {
			if dest, err := os.Readlink(path); err == nil && resolveSymlinkDest(path, dest) == resolvePath(target) {
				continue
			}
			dead = append(dead, displayPath(path))
		}
		switch len(dead) {
		case 0:
		case 1:
			also = append(also, "removes abcd's own dead PATH entry "+dead[0]+", which runs nothing")
		default:
			also = append(also, "removes abcd's own dead PATH entries "+planJoin(dead)+", which run nothing")
		}
	}
	// --outbound names the copy in the clone's settings (stepOutboundBinary).
	if opts.Outbound && filepath.IsAbs(target) && !insideRepo(cwd, target) {
		if cur, err := localAbcdBinary(cwd); err == nil && cur == "" {
			also = append(also, "names that copy in this clone's .git/config, as --outbound asks")
		}
	}
	if len(also) == 0 {
		return ""
	}
	return alsoLead + strings.Join(also, ", and ") + "."
}
