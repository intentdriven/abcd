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
	spendStoreReason    = "This writes, moves or removes the ledger of what each provider account has spent this week, which a launch will be checked against once a route calls it (none does yet): the ledger is kept as it is so that figure stays true."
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
	// No early return on the text: a name built from parts (a variable, an
	// ANSI-C quote, a brace expansion) holds neither the folder's name nor a
	// glob, and is judged by the target the line resolves (u.ok).
	folded := expandAssigned(fsutil.FoldPath(command, true))
	ctx := spendLine{
		homeNamed: namesHomeFolder(folded),
		cd:        cdsInto(folded, spendHomeDir),
		named:     namesHomeFile(folded, spendHomeDir),
		words:     lineWords(lineText(decodeANSICQuotes(folded))),
		assigns:   assignedValues(folded),
		atHome:    namesHomeItself(folded, spendHomeDir),
	}
	sig := payloadSignal{
		id:        spendStoreEntryID,
		verdict:   VerdictBlock,
		family:    "spend",
		reason:    spendStoreReason,
		successor: spendStoreSuccessor,
	}
	for _, p := range placedLine(rc.line, v.segs) {
		if ctx.named && changesBelow(p.seg) {
			return sig, true
		}
		for _, st := range p.states {
			home, _ := st.home(rc)
			for _, u := range usesAsRun(rc, p.seg, st) {
				if ctx.use(u, home) || ctx.atHome && linksUnplacedFolder(u) {
					return sig, true
				}
			}
		}
	}
	return payloadSignal{}, false
}

// spendLine is what a whole line says about the ledger's folder.
type spendLine struct {
	// homeNamed: the line names abcd's home folder; cd: it changes directory
	// into the ledger's folder; named: it spells the folder (any spelling the
	// shell reads the same); words: its words, as the shell reads a name.
	homeNamed, cd, named bool
	words                []string
	assigns              map[string]string
	// atHome: a word is the home folder or the ledger's folder itself.
	atHome bool
}

// changesBelow reports whether a segment is a find over a path it lists that
// executes something on what it finds or deletes it: the commands it runs are
// not placed by the write model, so a find that names the folder is refused.
func changesBelow(s segment) bool {
	if len(sitesNamed(s, "find")) == 0 {
		return false
	}
	for _, t := range s.tokens {
		switch t {
		case "-exec", "-execdir", "-ok", "-okdir", "-delete", "-fprint", "-fprint0", "-fprintf", "-fls":
			return true
		}
	}
	return false
}

// bound reports whether the line binds the variable name: an assignment
// (`name=`, a substitution's too), a `for name in` list, or a `read` that
// names it, as a loop fed by a listing does.
func (c spendLine) bound(name string) bool {
	read := false
	for i, w := range c.words {
		switch {
		case strings.HasPrefix(w, name+"=") || strings.HasPrefix(w, "export") && strings.Contains(w, name+"="):
			return true
		case w == "for" && i+1 < len(c.words) && c.words[i+1] == name:
			return true
		case w == "read":
			read = true
		case read && w == name:
			return true
		}
	}
	return false
}

// variablesIn is the names of the variables a word the line does not fix
// spells ($name, ${name}, ${name:-w}).
func variablesIn(text string) []string {
	var out []string
	for i := 0; i < len(text); i++ {
		if text[i] != '$' {
			continue
		}
		j := i + 1
		if j < len(text) && text[j] == '{' {
			j++
		}
		k := j
		for k < len(text) && (text[k] == '_' || text[k] >= '0' && text[k] <= '9' || text[k] >= 'a' && text[k] <= 'z' || text[k] >= 'A' && text[k] <= 'Z') {
			k++
		}
		if k > j {
			out = append(out, text[j:k])
		}
	}
	return out
}

// use reports whether one write or removal the line makes reaches the ledger's
// folder or a file in it. A target the line leaves to a variable it does not
// bind to the folder (`"$DEST"`), and a relative name elsewhere, land wherever
// that is and are not refused.
func (c spendLine) use(u pathUse, home string) bool {
	switch {
	case u.glob != "" && (u.rel || u.ok):
		glob := fsutil.FoldPath(u.glob, true)
		if u.ok && SpendStorePath(u.path) {
			return true
		}
		return namesHomeFile(glob, spendHomeDir) || ((u.rel && c.homeNamed) || (u.ok && isHomeFolder(u.path))) && shellGlobMatch(glob, spendHomeDir)
	case u.ok:
		return ((u.remove || u.bound) && isHomeFolder(u.path)) || treeInHome(u, spendHomeDir, home) || (u.linked && isHomeFolder(u.path)) || SpendStorePath(u.path)
	case u.rel:
		w := fsutil.FoldPath(filepath.ToSlash(filepath.Clean(u.written)), true)
		return c.cd || c.homeNamed && (w == spendHomeDir || strings.HasPrefix(w, spendHomeDir+"/"))
	}
	if c.cd {
		return true
	}
	for _, text := range wordSpellings(u) {
		if text != "" && (namesHomeFile(text, spendHomeDir) || namesHomeFile(applyAssigned(text, c.assigns), spendHomeDir)) {
			return true
		}
		if !c.named {
			continue
		}
		for _, name := range variablesIn(text) {
			if c.bound(name) {
				return true
			}
		}
	}
	// A directory the line does not fix, a name it spells out as a ledger file.
	return c.named && u.dirLoose && strings.HasSuffix(fsutil.FoldPath(u.written, true), ".jsonl")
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
