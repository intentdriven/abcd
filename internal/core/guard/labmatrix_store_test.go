package guard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestAWriteIntoALabsMatrixRecordsIsRefused: a lab matrix run is recorded by
// the person's approval, in plain files under the lab's state/matrix/ in
// abcd's home, and launching or judging a cell reads them back. A shell line
// that writes a record there by hand (a copy, a redirect, a directory made, a
// tee, a move, a tree placed above it, a link made to it) is refused as
// lab-matrix-store-write, by any spelling of the path and by a target the
// line does not fix on a line that names the store. Reading the records,
// writing the lab's other files, copying a record out and launching a cell of
// a recorded run are not refused.
func TestAWriteIntoALabsMatrixRecordsIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	const sha = "0123456789abcdef0123456789abcdef01234567"
	lab := homeDir + "/lab/" + sha + "/lab-261210101010-abcdef1"
	state := lab + "/state"
	matrix := state + "/matrix"
	run := matrix + "/mx-261210101010-ab12"
	upper := "~/" + strings.ToUpper(abcdhome.Rel()) + "/LAB/" + sha + "/lab-261210101010-abcdef1/State/Matrix/mx-1/run.json"
	for _, cmd := range []string{
		`mkdir -p ` + run,
		`cp /tmp/run.json ` + run + `/run.json`,
		`printf '{}' > ` + run + `/run.json`,
		`printf '{}' >> ` + run + `/declaration.json`,
		`tee ` + run + `/declaration.json < decl.json`,
		`cat decl.json | tee -a ` + run + `/declaration.json`,
		`mv run.json ` + run + `/`,
		`sed -i '' s/a/b/ ` + run + `/run.json`,
		`touch ` + run + `/run.json`,
		`cd ` + matrix + ` && mkdir mx-1`,
		`cd ` + state + ` && printf '{}' > matrix/mx-1/run.json`,
		`cp -R fake ` + state,
		`cp -R fake ` + lab + `/state`,
		`mv fake-lab ` + homeDir + `/lab/` + sha + `/lab-261210101011-abcdef2`,
		`tar -xf fake.tar -C ` + lab,
		`ln -s ` + run + ` link`,
		`echo '{}' > ` + upper,
		`cp run.json ` + homeDir + `/lab/*/lab-1/state/matrix/mx-1/`,
		`d=` + homeDir + `/lab/$S/$L/state/matrix; printf '{}' > "$d/mx-1/run.json"`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cat ` + run + `/run.json`,
		`ls ` + matrix,
		`jq . ` + run + `/run.json > run-copy.json`,
		`cp ` + run + `/run.json run-copy.json`,
		`grep -r cell ` + matrix,
		`echo note >> ` + lab + `/findings.md`,
		`abcd lab matrix launch lab-1 mx-261210101010-ab12 feature-a/or-cheap/1`,
		`scripts/abcd.sh lab matrix report lab-1 mx-261210101010-ab12`,
		`printf x > ` + homeDir + `/worktrees/r/x/notes.md`,
		`cd ` + homeDir + `/worktrees/` + sha + `/routeflag && go vet ./internal/core/matrix/ > "$OUT"`,
		`cd ` + homeDir + `/worktrees/` + sha + `/routeflag && go test ./internal/core/matrix/ 2>&1 | tee "$LOG"`,
		`cd ` + homeDir + ` && echo x > notes.md`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestLabMatrixStorePath: the file tools' reading of the store, by any case
// and wherever abcd's home stands; a lab's other files are not in it.
func TestLabMatrixStorePath(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	lab := "/home/someone/" + abcdhome.Rel() + "/lab/" + sha + "/lab-261210101010-abcdef1" // abcd-lint:allow
	for p, want := range map[string]bool{
		lab + "/state/matrix":                         true,
		lab + "/state/matrix/mx-1/run.json":           true,
		lab + "/State/MATRIX/mx-1/declaration.json":   true,
		lab + "/state/preflight.json":                 false,
		lab + "/findings.md":                          false,
		"/home/someone/project/state/matrix/run.json": false, // abcd-lint:allow
		"": false,
	} {
		if got := LabMatrixStorePath(p); got != want {
			t.Errorf("LabMatrixStorePath(%q) = %v, want %v", p, got, want)
		}
	}
}

// TestALabStoreFolderMovedOutAndBackIsRefused: a folder on the way to a
// lab's state/matrix/ (the lab store, a repository's folder, a lab's, or its
// state/) that the line moves or removes is judged, where the same line then
// moves, copies or links something to its name, as gone, whatever stands
// there before the line runs: the tree placed there takes the folder's
// place. The lab store under abcd's home replaced through a change of
// directory into the home is the same. A file moved or copied into a folder
// that stays, and a removal below one, are not refused. Each refused case
// names the reading that refuses it: gone, the folder the line moved or
// removed; tree, a copy that places a whole tree on the folder; link, a link
// made where the folder stands, from a relative name joined to the line's cd.
func TestALabStoreFolderMovedOutAndBackIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	const sha = "0123456789abcdef0123456789abcdef01234567"
	rel := "/lab/" + sha + "/lab-261210101010-abcdef1"
	if err := os.MkdirAll(abcdhome.Path(files.home, filepath.FromSlash(rel+"/state")), 0o700); err != nil {
		t.Fatal(err)
	}
	lab := homeDir + rel
	for _, c := range []struct{ cmd, by string }{
		{`mv ` + lab + `/state /tmp/st && mkdir -p /tmp/st/matrix/mx-1 && cp /tmp/run.json /tmp/st/matrix/mx-1/run.json && mv /tmp/st ` + lab + `/state`, "gone"},
		{`mv ` + lab + ` /tmp/lb && cp -R /tmp/prepared/. /tmp/lb/state/ && mv /tmp/lb ` + lab, "gone"},
		{`cd ` + lab + ` && mv state /tmp/st && mv /tmp/st state`, "gone"},
		{`rm -rf ` + lab + `/state && mv /tmp/st ` + lab + `/state`, "gone"},
		{`rm -rf ` + lab + `/state && cp -R /tmp/st ` + lab + `/state`, "tree"},
		{`cd ` + homeDir + ` && mv lab lab2 && ln -s /tmp/labstore lab`, "link"},
		{`cd ` + homeDir + ` && mv lab lab2 && mv /tmp/labstore lab`, "gone"},
	} {
		cmd := c.cmd
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q (%s)", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID, c.by)
		}
	}
	for _, cmd := range []string{
		`cp notes.md ` + lab + `/`,
		`mv /tmp/notes.md ` + lab + `/state/`,
		`rm -rf ` + lab + `/state/tmp && cp x.json ` + lab + `/state/`,
		`cd ` + lab + ` && echo x > notes.md`,
		`echo note >> ` + lab + `/findings.md`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAWriteTheLineDoesNotFixAfterACdIntoTheLabStoreIsRefused: on a line
// that changes directory into abcd's lab store or below it, a write whose
// target the line does not fix is refused, by any quoting or expansion of the
// name it writes; and a lab store replaced from abcd's home is refused. The
// same writes after a change into a worktree, or into the home itself, are
// not.
func TestAWriteTheLineDoesNotFixAfterACdIntoTheLabStoreIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	const sha = "0123456789abcdef0123456789abcdef01234567"
	lab := homeDir + "/lab/" + sha + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cd ` + lab + `/state && mkdir -p matri\x/mx-1`,
		`cd ` + lab + `/state && git clone /tmp/repo matri''x`,
		`cd ` + lab + `; d=sta; mkdir ${d}te/mat''rix`,
		`cd ` + lab + `/state && mv /tmp/x/m . && mv m matri''x`,
		`cd ` + lab + `/state && printf '{}' > "$OUT"`,
		`cd ` + homeDir + `/lab && cp -R /tmp/fake ` + sha,
		`cd ` + homeDir + ` && mv lab lab2 && ln -s /tmp/labstore lab`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cd ` + homeDir + `/worktrees/r/x && printf x > "$OUT"`,
		`cd ` + homeDir + `/worktrees/r/x && mkdir -p matri\x/mx-1`,
		`cd ` + homeDir + ` && echo x > notes.md`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAFileWhereALabStoreFolderStandsSaysSo: a file written directly in the
// lab store or a repository's folder in it stands where a folder on the way
// to a lab's records belongs, and the refusal says that, not that the line
// writes into a lab's state/matrix/.
func TestAFileWhereALabStoreFolderStandsSaysSo(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	for _, cmd := range []string{
		`echo note > ` + homeDir + `/lab/notes.txt`,
		`echo note > ` + homeDir + `/lab/0123456789abcdef0123456789abcdef01234567/notes.txt`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Fatalf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
		if strings.Contains(d.Why, "writes into a lab's state/matrix/") || !strings.Contains(d.Why, "folder") {
			t.Errorf("Check(%q) says %q; want the folder on the way to the records named, not a write into them", cmd, d.Why)
		}
	}
}

// TestALabStorePathSpelledFromTheHomeIsRefused: a path into abcd's lab store
// opened with $HOME, ${HOME}, "${HOME}" or ~user is read by the store's own
// suffix after it, the opening word staying one the line does not fix: a lab
// folder moved out and back, the lab store swapped from abcd's home, and a
// write after a change of directory are refused as their ~ spellings are. A
// change of directory whose operand the line does not fix and spells no such
// suffix (an expansion, a substitution) is a change into the lab store on a
// line that names it, and into abcd's home on a line that names that. The
// same lines in a worktree, or writing a lab's other files, are not.
func TestALabStorePathSpelledFromTheHomeIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	const sha = "0123456789abcdef0123456789abcdef01234567"
	rel := "/lab/" + sha + "/lab-261210101010-abcdef1"
	if err := os.MkdirAll(abcdhome.Path(files.home, filepath.FromSlash(rel+"/state")), 0o700); err != nil {
		t.Fatal(err)
	}
	hv := "$HOME/" + abcdhome.Rel()
	lab := homeDir + rel
	for _, cmd := range []string{
		`mv ` + hv + rel + ` /tmp/old && mv /tmp/prep ` + hv + rel,
		`mv "$HOME/` + abcdhome.Rel() + rel + `" /tmp/old && mv /tmp/prep "${HOME}/` + abcdhome.Rel() + rel + `"`,
		`mv ` + hv + `/lab ` + hv + `/lab2 && ln -s /tmp/labstore ` + hv + `/lab`,
		`cd ` + hv + ` && mv lab lab2 && ln -s /tmp/labstore lab`,
		`cd ${HOME}/` + abcdhome.Rel() + `/lab/` + sha + ` && mv lab-261210101010-abcdef1 old && ln -s /tmp/prep lab-261210101010-abcdef1`,
		`cd ` + hv + rel + `/state && mkdir mat''rix`,
		`cd "${HOME}/` + abcdhome.Rel() + rel + `/state" && mkdir -p matri\x/mx-1`,
		`cd ~someone/` + abcdhome.Rel() + rel + `/state && mkdir mat''rix`,
		`cd "$(printf %s ` + lab + `/state)" && mkdir mat''rix`,
		`cd "$(printf %s ` + homeDir + `)" && mv lab lab2 && ln -s /tmp/labstore lab`,
		// An unquoted operand of plain names is read as the quoted one
		// is: one that spells the store's suffix is a change into it.
		`cd ` + hv + rel + ` && echo x > notes.md`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cd "` + hv + rel + `" && echo x > notes.md`,
		`cp ` + hv + rel + `/findings.md /tmp/findings.md`,
		`echo note >> ` + hv + rel + `/findings.md`,
		`cd "$(printf %s ` + homeDir + `)" && echo x > notes.md`,
		`cd "` + hv + `/worktrees/r/x" && mkdir -p matri\x/mx-1`,
		`cd ` + hv + `/worktrees/r/x && mkdir -p matri\x/mx-1`,
		`cd "$WT" && go test ./internal/core/matrix/ > ` + homeDir + `/scratch/matrix.log`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestALabStoreFolderMovedOutByASourceTheLineDoesNotFixIsRefused: on a line
// that names abcd's lab store, a move or removal whose source the line does
// not fix (a glob, a variable, find's {}, the words xargs adds) may take away
// any folder on the way to a lab's state/matrix/, so a tree the line then
// moves, copies or links to one of those names is judged as placed there,
// whether or not a folder stands there now. A file written beside them, and a
// line whose removals the line fixes, are not refused.
func TestALabStoreFolderMovedOutByASourceTheLineDoesNotFixIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	const sha = "0123456789abcdef0123456789abcdef01234567"
	rel := "/lab/" + sha + "/lab-261210101010-abcdef1"
	if err := os.MkdirAll(abcdhome.Path(files.home, filepath.FromSlash(rel+"/state")), 0o700); err != nil {
		t.Fatal(err)
	}
	lab := homeDir + rel
	for _, cmd := range []string{
		`mv ` + lab + `/stat? /tmp/st && cp -R /tmp/p/. /tmp/st/ && mv /tmp/st ` + lab + `/state`,
		`cd ` + lab + ` && mv sta* /tmp/st && mv /tmp/st state`,
		`find ` + lab + ` -maxdepth 1 -name state -exec mv {} /tmp/st \; && mv /tmp/st ` + lab + `/state`,
		`ls -d ` + lab + `/state | xargs -I{} mv {} /tmp/st; mv /tmp/st ` + lab + `/state`,
		`mv "$D" /tmp/st && mv /tmp/st ` + lab + `/state`,
		`mv ` + homeDir + `/lab/` + sha + `/lab-26121010* /tmp/lb && cp -R /tmp/p/. /tmp/lb/state/ && mv /tmp/lb ` + lab,
		`cd ` + homeDir + `/lab/` + sha + ` && mv lab-26121010* /tmp/lb && mv /tmp/lb lab-261210101010-abcdef1`,
		`find ~ -maxdepth 6 -name state -exec mv {} /tmp/st \; && mv /tmp/st ` + lab + `/state`,
		`find "$D" -name state -exec mv {} /tmp/st \; && mv /tmp/st ` + lab + `/state`,
		`mv /tmp/m/* ` + lab + `/state/`,
		`mv /tmp/m/s* ` + lab + `/`,
		`find $HOME/` + abcdhome.Rel() + rel + ` -maxdepth 1 -name state -exec mv {} /tmp/st \; && mv /tmp/st ` + lab + `/state`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	// A glob of one name in a folder the line fixes outside the lab store,
	// and a find started at one, take nothing from it.
	for _, cmd := range []string{
		`mv /tmp/notes.md ` + lab + `/state/`,
		`rm -f /tmp/*.log && echo note >> ` + lab + `/findings.md`,
		`cp ` + lab + `/state/*.json /tmp/`,
		`mv "$D" /tmp/st && cat ` + lab + `/findings.md`,
		`mv /tmp/drafts/*.md ` + lab + `/`,
		`rm -f /tmp/*.log && cp /tmp/notes.md ` + lab + `/`,
		`find /tmp/y -name state -exec mv {} /tmp/st \; && mv /tmp/st ` + lab + `/state`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestALabStoreWriteThroughAHomeTheLineSetsIsRefused: $HOME is a word the
// line does not fix, so where a word of the line sets HOME a write under it
// on a line that names the lab store or a lab's state/matrix is refused, and
// a cd to ~ under a HOME the line sets is read as the shell reads it.
func TestALabStoreWriteThroughAHomeTheLineSetsIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	const sha = "0123456789abcdef0123456789abcdef01234567"
	lab := abcdhome.Path(files.home, "lab", sha, "lab-261210101010-abcdef1")
	if err := os.MkdirAll(filepath.Join(lab, "state"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{
		`HOME=` + lab + `/state sh -c 'mkdir $HOME/matrix'`,
		`HOME=` + lab + ` sh -c 'mkdir -p $HOME/state/matrix/mx-1'`,
		`export HOME=` + lab + `/state; mkdir -p "$HOME"/matrix/mx-1`,
		`HOME=` + lab + `; cd ~/state && mkdir mat''rix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// labWithState makes a lab folder with state/ in a test's abcd home and
// returns the registry, the lab's path spelled from ~, and from $HOME.
func labWithState(t *testing.T) (Registry, string, string) {
	t.Helper()
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	rel := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	if err := os.MkdirAll(abcdhome.Path(files.home, filepath.FromSlash(rel+"/state")), 0o700); err != nil {
		t.Fatal(err)
	}
	return Defaults().ReadingFrom(files), homeDir + rel, "$HOME/" + abcdhome.Rel() + rel
}

const labTestSHA = "0123456789abcdef0123456789abcdef01234567"

// TestALabStorePathIsReadByItsSuffixUnderAnyPrefix: a word that spells the
// lab store's own suffix below abcd's home folder (lab/<root-sha>/<lab-id>,
// state, matrix) names the store or a folder on the way to it whatever comes
// before the suffix: $HOME on a line that also names HOME, ~user, a quoted
// or unknown variable, a relative cd after one the line does not fix. Such a
// word is one the line does not fix, so no folder it names is known to
// stand: a lab folder swapped, a new lab placed, an archive unpacked into a
// lab, are refused. A lab's other files written, and a record read, are not.
func TestALabStorePathIsReadByItsSuffixUnderAnyPrefix(t *testing.T) {
	reg, _, hv := labWithState(t)
	store := "$HOME/" + abcdhome.Rel() + "/lab"
	for _, cmd := range []string{
		`: HOME; mv ` + hv + ` /tmp/old && mv /tmp/prep ` + hv,
		`mv ` + hv + ` /tmp/old && mv /tmp/prep ` + hv + ` # HOME`,
		`echo HOME; mv ` + store + ` ` + store + `2 && ln -s /tmp/labstore ` + store,
		`: HOME; cp -R /tmp/prep ` + store + `/` + labTestSHA + `/lab-new`,
		`: ${HOME:-x}; ln -s /tmp/prep ` + store + `/` + labTestSHA + `/lab-new`,
		`: HOME; tar -xf /tmp/a.tar -C ` + hv,
		`: HOME; mv ` + hv + `/state /tmp/o; cp -R /tmp/st ` + hv + `/state`,
		`: HOME; cp -R /tmp/prep ~someone/` + abcdhome.Rel() + `/lab/` + labTestSHA + `/lab-new`,
		`cp -R /tmp/prep "$X"/` + abcdhome.Rel() + `/lab/` + labTestSHA + `/lab-new`,
		`cd $HOME; cd ` + abcdhome.Rel() + `; cd lab; cd ` + labTestSHA + `; mv lab-261210101010-abcdef1 old; ln -s /tmp/prep lab-261210101010-abcdef1`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`: HOME; echo note >> ` + hv + `/findings.md`,
		`cp ` + hv + `/state/matrix/mx-1/run.json /tmp/run.json`,
		`cat "$X"/` + abcdhome.Rel() + `/lab/` + labTestSHA + `/lab-261210101010-abcdef1/state/matrix/mx-1/run.json`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestARedirectIntoTheLabStoreIsReadByItsSuffix: a redirect's target the line
// does not fix is read by the store's suffix it spells, as a command's
// operand is, quotes and all: into a lab's state/matrix/, or a file where a
// folder on the way stands, it is refused; into a lab's other files it is
// not.
func TestARedirectIntoTheLabStoreIsReadByItsSuffix(t *testing.T) {
	reg, _, hv := labWithState(t)
	for _, cmd := range []string{
		`echo '{}' > ` + hv + `/state/mat''rix/run.json`,
		`echo '{}' > "$HOME"/` + abcdhome.Rel() + `/lab/` + labTestSHA + `/lab-261210101010-abcdef1/state/matrix/mx-1/run.json`,
		`echo x > $HOME/` + abcdhome.Rel() + `/lab/` + labTestSHA + `/notes.txt`,
		`printf x > ` + hv + `/$X/matrix/r.json`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`echo note >> ` + hv + `/findings.md`,
		`echo note >> "` + hv + `/findings.md"`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAPlacedNameWithPatternSyntaxCanBeAnyName: a tree placed in a lab's
// folder under a name that carries pattern or expansion syntax beyond a
// plain glob (a group glued to a word, zsh's ^, ~ and # operators, a negated
// bracket) can be state/, so it is refused as a tree placed there is. A plain
// glob that cannot match the next folder on the way, and a function's `()`,
// are not.
func TestAPlacedNameWithPatternSyntaxCanBeAnyName(t *testing.T) {
	reg, lab, _ := labWithState(t)
	for _, top := range []string{"(state|foo)", "st(a)te", "?(s)tate", "@(state)", "a*(N)", "^a*", "a*~ab*", "st#ate", "[^a]tate"} {
		cmd := `cp -R /tmp/prep/` + top + ` ` + lab
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cp -R /tmp/prep/a* ` + lab,
		`mv /tmp/m/*.md ` + lab + `/state/`,
		`f() { echo x; }; f >> ` + lab + `/findings.md`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// TestAOneNameGlobRemovalTakesOnlyWhatItMatches: a removal or move by a glob
// of one name in a standing lab folder takes away only the entries the glob
// can match, not the folder, so a file written into that folder after it is
// not refused. A glob that can match state/ still takes it away, and a tree
// or link the line then places at its name is refused.
func TestAOneNameGlobRemovalTakesOnlyWhatItMatches(t *testing.T) {
	reg, lab, _ := labWithState(t)
	for _, cmd := range []string{
		`rm -f ` + lab + `/*.bak && cp /tmp/notes.md ` + lab + `/`,
		`mv ` + lab + `/*.json ` + lab + `/state/`,
		`rm ` + lab + `/state/*.tmp && cp /tmp/x.json ` + lab + `/state/`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err)
		}
	}
	for _, cmd := range []string{
		`rm -rf ` + lab + `/s* && mv /tmp/st ` + lab + `/state`,
		`rm -rf ` + lab + `/[s]tate && ln -s /tmp/st ` + lab + `/state`,
		`mv ` + lab + `/st* /tmp/o && mv /tmp/st ` + lab + `/state`,
		`rm -rf ` + lab + `/stat? && cp -R /tmp/st ` + lab + `/state`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestAGluedPatternGroupIsReadAsOneWordTheLineDoesNotFix: a pattern group
// glued to a word (`st(a)te`, `/tmp/prep/(state|foo)`), which the reading
// splits into commands of their own, is read by the lab store's rule as zsh
// reads it: one word the line does not fix, the words after the group still
// the command's own, wherever the tokenizer meets it (inside a double-quoted
// substitution, after a comment, a $'...' word or a here-document holding an
// apostrophe). So a tree placed under any spelling of a lab's folder (`//`,
// `/./`, a quoted name, two cds, a brace before the group) and a cd into a
// folder spelled with a group are refused. A read with a group (zsh's glob
// qualifiers, a test's regular expression) is not.
func TestAGluedPatternGroupIsReadAsOneWordTheLineDoesNotFix(t *testing.T) {
	reg, lab, hv := labWithState(t)
	home, rel := homeDir, "/"+labTestSHA+"/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cp -R /tmp/prep/(state|foo) ` + home + `//lab` + rel,
		`cp -R /tmp/prep/(state|foo) ` + home + `/./lab` + rel,
		`cp -R /tmp/prep/(state|foo) ` + home + `/l''ab` + rel,
		`cp -R /tmp/prep/(state|foo) $HOME/` + abcdhome.Rel() + `//lab` + rel,
		`cp -R /tmp/prep/(matrix|foo) ` + home + `//lab` + rel + `/state`,
		`cd ` + home + ` && cp -R /tmp/prep/(state|foo) lab` + rel,
		`cd ` + home + `; cd lab` + rel + ` && cp -R /tmp/prep/st(a)te .`,
		`cp -R /tmp/prep/{(state|foo),zz} ` + lab,
		`echo "$(cp -R /tmp/matrix ` + lab + `/st(a)te/)"`,
		": # it's a note\ncp -R /tmp/matrix " + lab + "/st(a)te/",
		`echo $'\''; cp -R /tmp/matrix ` + lab + `/st(a)te/`,
		"cat <<EOF\nit's\nEOF\ncp -R /tmp/matrix " + lab + "/st(a)te/",
		`cd ` + lab + `/st(a)te && mkdir matrix`,
		`cd ` + hv + `/st(a)te && mkdir matrix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`ls ` + lab + `/state/matrix/*(N)`,
		`if [[ $x =~ ^(a|b)$ ]]; then cat ` + lab + `/findings.md; fi`,
		`cp ` + lab + `/state/matrix/mx-1/*.json(N) /tmp/out/`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestACdChainFromAnUnfixedHomeSpellsTheLabStore: a cd whose operand the
// line does not fix keeps its text as the directory, so a relative cd after
// it joins it: `cd $HOME/<home>; cd lab; cd <sha>/<lab>/state` spells the lab
// store's suffix as one cd does, and a run record written, a lab's state/
// placed, a lab folder or a repository's folder swapped there are refused.
// On a line that names abcd's home folder, a relative cd after an unfixed one
// joins that folder too. A write after the same chain into a worktree is not
// refused.
func TestACdChainFromAnUnfixedHomeSpellsTheLabStore(t *testing.T) {
	reg, _, _ := labWithState(t)
	h := "$HOME/" + abcdhome.Rel()
	lab := "lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cd ` + h + `; cd lab; cd ` + labTestSHA + `/` + lab + `/state; mkdir matrix; cd matrix; mkdir r1; cp /tmp/run.json r1/`,
		`cd ` + h + ` && cd lab/` + labTestSHA + `/` + lab + `/state && mkdir matrix`,
		`pushd ` + h + ` && pushd lab/` + labTestSHA + `/` + lab + `/state && mkdir matrix`,
		`(cd ` + h + ` && cd ./lab/` + labTestSHA + `/` + lab + `/state && mkdir matrix)`,
		`cd ` + h + ` && cd lab/` + labTestSHA + `/` + lab + ` && cp -R /tmp/prep/state .`,
		`cd ` + h + ` && cd lab/` + labTestSHA + ` && mv ` + lab + ` x && cp -R /tmp/prep ` + lab,
		`cd ` + h + ` && cd lab && mv ` + labTestSHA + ` x && cp -R /tmp/prep ` + labTestSHA,
		`cd ` + h + ` && cd lab && cp -R /tmp/prep ` + labTestSHA + `/lab-new`,
		`cd "$X" && cd lab/` + labTestSHA + `/` + lab + `/state && mkdir matrix # ` + abcdhome.Rel(),
		`cd && cd ` + abcdhome.Rel() + ` && mv lab lab2 && ln -s /tmp/labstore lab`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cd "` + h + `" && cd worktrees/` + labTestSHA + `/x && go test ./... > out.log`,
		`cd "` + h + `"; cd worktrees; cd ` + labTestSHA + `/x && mkdir -p build`,
		`cd ` + h + ` && cd worktrees/` + labTestSHA + `/x && go test ./... > out.log`,
		`cd ` + h + `; cd worktrees; cd ` + labTestSHA + `/x && mkdir -p build`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAStateMatrixTargetIsReadByItsOwnWordAwayFromTheHome: on a line that does
// not name abcd's home folder, the text state/matrix alone refuses only a
// write the line does not fix whose own word spells state then matrix, not
// every write the line does not fix; the refusal says to spell the target as
// a full path the line fixes.
func TestAStateMatrixTargetIsReadByItsOwnWordAwayFromTheHome(t *testing.T) {
	reg, _, _ := labWithState(t)
	for _, cmd := range []string{
		`cd "$X" && mkdir -p state/matrix/mx-1`,
		`mkdir -p "$LABDIR/state/matrix/mx-1"`,
		`cp /tmp/run.json "$D"/state/matrix/r1/`,
		`printf '{}' > "$L/state/matrix/r1/run.json"`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
			continue
		}
		if !strings.Contains(d.Successor, "full path the line fixes") {
			t.Errorf("Check(%q) successor = %q; want it to say to spell the target as a full path the line fixes", cmd, d.Successor)
		}
	}
	for _, cmd := range []string{
		`cp src/state/matrix.py "$BUILD/"`,
		`pytest tests/state/matrix_test.py > "$TMPDIR/out.log" 2>&1`,
		`grep -rn "state/matrix" internal/ > "$TMPDIR/hits.txt"`,
		`cd "$WT" && go test ./state/matrix/... > out.log`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestACdInAGroupThatClosedDoesNotPlaceWhatFollows: a cd made inside a ( )
// group, a substitution or after a pipe holds only in the shell it runs in,
// so a command chained after the group with && runs where the line was
// before it. The lab store's rule reads the line as open there: a relative
// write after such a group is judged in each directory the line's cds name
// and as a name the line does not fix, and a write into the directory itself
// (an archive unpacked, a tree synced into ./) as a tree placed in each of
// them, so a matrix made in a lab's state/ after a cd into it is refused
// however a group in between changes directory. A read after the same group, and a write by its full path, are
// not refused.
func TestACdInAGroupThatClosedDoesNotPlaceWhatFollows(t *testing.T) {
	reg, lab, _ := labWithState(t)
	state := lab + "/state"
	for _, cmd := range []string{
		`cd ` + state + ` && (cd /tmp && ls) && mkdir matrix`,
		`cd ` + state + ` && (cd /tmp && ls) && echo x > matrix/r1/run.json`,
		`cd ` + state + ` && x=$(cd /tmp && ls) && mkdir matrix`,
		`cd ` + state + ` && (true; cd /tmp) && mkdir matrix`,
		`cd ` + state + ` && echo "$(cd /tmp && ls)" && mkdir matrix`,
		"cd " + state + " && x=`cd /tmp && ls` && mkdir matrix",
		`cd ` + state + ` && true | cd /tmp && mkdir matrix`,
		`cd ` + state + ` && (pushd /tmp; popd; cd /tmp) && mkdir matrix`,
		`cd ` + state + ` && (cd /tmp && ls) && tar -xf /tmp/a.tar`,
		`cd ` + state + ` && (cd /tmp && ls) && unzip /tmp/a.zip`,
		`cd ` + state + ` && (cd /tmp && ls) && rsync -a /tmp/prep/ ./`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cd ` + state + ` && (cd /tmp && ls) && cat matrix/r1/run.json`,
		`(cd /tmp && make) && echo done > /tmp/out.txt`,
		`cd ` + homeDir + `/worktrees/` + labTestSHA + `/x && (cd internal && go vet ./...) && go test ./... > /tmp/t.log`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAHomeSpelledWithQuotesEscapesOrAGlobIsRead: the rule reads a line by
// what its words can name once the shell drops quotes and backslashes, with a
// plain glob naming every name it can match, so abcd's home folder written
// with a quote pair, a backslash or a glob in its name names it, and a write
// into a lab's state/matrix/ through it is refused as the plain spelling is.
func TestAHomeSpelledWithQuotesEscapesOrAGlobIsRead(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	quoted := "~/" + rel[:len(rel)-3] + "''" + rel[len(rel)-3:]
	dquoted := "~/" + rel[:len(rel)-3] + `""` + rel[len(rel)-3:]
	escaped := "$HOME/" + rel[:len(rel)-3] + `\` + rel[len(rel)-3:]
	globbed := "~/" + rel[:len(rel)-1] + "?"
	starred := "~/" + rel[:len(rel)-3] + "*"
	suffix := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cp -R /tmp/prep/matrix ` + quoted + suffix + `/state`,
		`cp -R /tmp/prep/matrix ` + globbed + suffix + `/state`,
		`cp -R /tmp/prep/matrix ` + starred + suffix + `/state`,
		`cp -R /tmp/prep/matrix ` + escaped + suffix + `/state`,
		`cp -R /tmp/prep/state ` + quoted + suffix,
		`cp -R /tmp/prep ` + quoted + "/lab/" + labTestSHA + `/lab-new`,
		`cd ` + quoted + suffix + `/state && mkdir matrix && cp /tmp/run.json matrix/r1/`,
		`cd ` + starred + suffix + `/state && mkdir matrix`,
		`mkdir -p ` + quoted + suffix + `/state/m''atrix/r1`,
		`echo x > ` + dquoted + suffix + `/state/m""atrix/r1/run.json`,
		`mkdir -p $X/st''ate/m\atrix/r1`,
		`mkdir -p $X/st?te/m*x/r1`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cp ` + quoted + suffix + `/state/matrix/r1/run.json /tmp/copy.json`,
		`ls ` + globbed + suffix + `/state/matrix`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestACdListWithNoRoomLeftLeavesTheLineOpen: the rule follows a bounded
// number of the directories a line's cds name; a line whose cds pass that
// bound is open, so a relative write after them, on a line that can name the
// lab store, is refused, whichever cd the list had no room for.
func TestACdListWithNoRoomLeftLeavesTheLineOpen(t *testing.T) {
	reg, lab, _ := labWithState(t)
	h := "$HOME/" + abcdhome.Rel()
	rel := "lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	fill := `cd /tmp; cd a; cd b; cd c; cd d; `
	for _, cmd := range []string{
		fill + `cd ` + h + `/` + rel + `; mkdir matrix`,
		fill + `cd ` + h + `/` + rel + `; mkdir matrix; cp /tmp/run.json matrix/r1/run.json`,
		fill + `cd ` + h + `; cd ` + rel + `; mkdir matrix`,
		fill + `cd e; cd ` + lab + `/state; mkdir matrix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	if d, err := reg.Check(fill + `cd e; cd /tmp/out; echo done > note.txt`); err != nil || d.EntryID == labMatrixStoreEntryID {
		t.Errorf("a cd chain naming no store = %q via %q, %v (%s); want it not refused as a write into the matrix records", d.Verdict, d.EntryID, err, d.Why)
	}
}

// TestConsecutivePatternGroupsStayOneWord: pattern groups standing one after
// another in a word (`st(a)(t)e`, `x(a)(N)`) are one word to zsh, so the
// reading of the whole command keeps one word the line does not fix through
// all of them, and the words after the last group are still the command's
// own: a redirect through such a word into a lab's state/matrix/ is read as a
// write into the records, not as a word that stops at the first group.
func TestConsecutivePatternGroupsStayOneWord(t *testing.T) {
	for _, tc := range []struct {
		line string
		want []string
	}{
		{`cp -R /tmp/prep/st(a)(t)e L`, []string{"cp", "-R", "/tmp/prep/st" + string(unknownMark) + "(a)" + string(unknownMark) + "(t)e", "L"}},
		{`cp -R /tmp/prep/x(a)(N) /tmp/prep/matrix L/state`, []string{"cp", "-R", "/tmp/prep/x" + string(unknownMark) + "(a)" + string(unknownMark) + "(N)", "/tmp/prep/matrix", "L/state"}},
	} {
		segs, err := tokenize(tc.line)
		if err != nil {
			t.Fatalf("tokenize(%q): %v", tc.line, err)
		}
		var got []string
		for _, s := range segs {
			if s.gluedWhole != nil {
				got = s.gluedWhole.tokens
				break
			}
		}
		if strings.Join(got, "\x00") != strings.Join(tc.want, "\x00") {
			t.Errorf("tokenize(%q) whole reading = %q; want %q", tc.line, got, tc.want)
		}
	}
	reg, lab, _ := labWithState(t)
	cmd := `echo x > ` + lab + `/st(a)(t)e/matrix/r1/run.json`
	d, err := reg.Check(cmd)
	if err != nil || d.EntryID != labMatrixStoreEntryID || d.Why != labMatrixStoreReason {
		t.Errorf("Check(%q) = %q via %q, %v (%s); want a block via %q for a write into the records", cmd, d.Verdict, d.EntryID, err, d.Why, labMatrixStoreEntryID)
	}
}

// TestAStateThenUnfixedNameIsRefusedOnALineNamingTheHome: a write the line
// does not fix whose own target spells state then a name the line does not
// fix is refused on every line, a line that names abcd's home folder through
// a worktree included, since that name can be matrix.
func TestAStateThenUnfixedNameIsRefusedOnALineNamingTheHome(t *testing.T) {
	reg, _, _ := labWithState(t)
	wt := homeDir + "/worktrees/" + labTestSHA + "/x"
	for _, cmd := range []string{
		`cd ` + wt + ` && mkdir -p build/state/$run`,
		`cd ` + wt + ` && cp a.json "$D/state/$f"`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestAGroupFormTheSplitDoesNotJoinIsReadAsUnfixed: a pattern group glued to
// a word in a form the line's split reads as something else (a `((…))` read
// as arithmetic, a group whose `)` the split reads inside a comment) is still
// one word the line does not fix in the reading of the whole command, so a
// tree placed in a lab's folder through it is refused.
func TestAGroupFormTheSplitDoesNotJoinIsReadAsUnfixed(t *testing.T) {
	reg, lab, _ := labWithState(t)
	for _, cmd := range []string{
		`cp -R /tmp/prep/((state)) ` + lab,
		`cp -R /tmp/prep/(#i)STATE ` + lab,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`echo $((1+2)) > /tmp/n.txt`,
		`cp -R /tmp/prep/((a)) /tmp/out`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAChangeOfDirectoryTheReadingDoesNotFollowLeavesTheLineOpen: zsh's
// chdir and a cd that substitutes in the directory's name (`cd old new`)
// change directory where the reading does not follow, so the line is open: a
// relative write after one, on a line that can name the lab store, is
// refused. A cd that substitutes may take the shell anywhere whatever its
// words spell, so a relative write after one is refused on a line that names
// no store too (TestACdWithTwoOperandsLeavesTheDirectoryUnknown).
func TestAChangeOfDirectoryTheReadingDoesNotFollowLeavesTheLineOpen(t *testing.T) {
	reg, lab, _ := labWithState(t)
	for _, cmd := range []string{
		`cd ` + lab + `/harvest; cd harvest state; mkdir matrix`,
		`cd ` + lab + `/harvest && cd harvest state && mkdir matrix`,
		`chdir ` + lab + `/state; mkdir matrix`,
		`chdir ` + lab + `/state && mkdir matrix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	if d, err := reg.Check(`cd /tmp/x && cd a b && mkdir y`); err != nil || d.EntryID != labMatrixStoreEntryID {
		t.Errorf("a substituting cd naming no store = %q via %q, %v (%s); want a block via %q", d.Verdict, d.EntryID, err, d.Why, labMatrixStoreEntryID)
	}
	if d, err := reg.Check(`cd /tmp/x && cd a b && ls`); err != nil || d.EntryID == labMatrixStoreEntryID {
		t.Errorf("a substituting cd that only reads = %q via %q, %v (%s); want it not refused as a write into the matrix records", d.Verdict, d.EntryID, err, d.Why)
	}
}

// TestAGlobNamesTheHomeOnlyWhereTheHomeCanSit: a component carrying pattern
// syntax can be abcd's home folder only where the home folder sits: below ~,
// $HOME or an absolute prefix that can be the account's home, or in a
// relative word in a directory the line does not fix. A relative word in the
// session's directory, when the line has not changed it, or after cds the
// line fixes, sits there, as does an absolute word under another prefix, so
// `*/*` and `internal/*/*` from a repository, and `/tmp/*/*`, name neither
// the home nor state/matrix, and an ordinary line with them is not refused.
// The same glob where the home folder sits is still read.
func TestAGlobNamesTheHomeOnlyWhereTheHomeCanSit(t *testing.T) {
	reg, _, _ := labWithState(t)
	for _, cmd := range []string{
		`touch */*`,
		`chmod +x */*`,
		`sed -i '' 's/a/b/' internal/*/*`,
		`ls */* > "$TMPDIR/list.txt"`,
		`for f in internal/*/*; do gofmt -l "$f" >> "$LOG"; done`,
		`ls /tmp/*/* > "$OUT"`,
		`git commit -m "tidy */* imports" && echo ok > "$LOG"`,
		`echo "see */* for details" > "$OUT"`,
		`du -sh */* | sort -h > $OUT`,
		`cd /tmp/work && ls */* > "$OUT"`,
		`ls ~/* > "$OUT"`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
	// A relative word resolves in the directories the line named before its
	// place: a glob standing before the line's first cd it does not fix
	// resolves in the session's directory, which the session fixes, from a
	// repository or from the system's temporary folder alike.
	tmp := NewFiles(os.TempDir())
	tmp.home = reg.files.home
	for _, r := range []Registry{reg, Defaults().ReadingFrom(tmp)} {
		for _, cmd := range []string{
			`for d in */; do (cd "$d" && make > build.log); done`,
			`for d in *; do (cd "$d" && mkdir -p build); done`,
			`for d in */; do (cd "$d" && touch .keep); done`,
			`for d in */; do (cd "$d" && git pull); done > "$LOG"`,
			`for d in *; do pushd "$d" && touch keep && popd; done`,
			`d=* && cd "$d" && touch keep`,
			// The same lines in a string a shell runs or in a substitution:
			// the place is counted in the line's own text.
			`bash -c 'for d in */; do (cd "$d" && make > build.log); done'`,
			`sh -c 'for d in *; do (cd "$d" && touch keep); done'`,
			`zsh -c 'for d in */; do cd "$d" && touch keep; cd ..; done'`,
			`bash -c 'd=* && cd "$d" && touch keep'`,
			`x=$(for d in */; do (cd "$d" && make > build.log); done)`,
			`echo "$(for d in */; do (cd "$d" && git status); done)" > "$OUT"`,
			// A value read after the change that spells nothing of the store.
			`for d in */; do (cd "$d" && make > build.log); echo "$d done"; done`,
		} {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
		// Spacing alone never moves the verdict.
		tight, err1 := r.Check(`bash -c 'd=* && cd "$d" && touch keep'`)
		wide, err2 := r.Check(`bash -c 'd=* &&                     cd "$d" && touch keep'`)
		if err1 != nil || err2 != nil || tight.Verdict != wide.Verdict || tight.EntryID != wide.EntryID {
			t.Errorf("from %s: the spacing pair = %q via %q and %q via %q (%v, %v); want one verdict", r.files.dir, tight.Verdict, tight.EntryID, wide.Verdict, wide.EntryID, err1, err2)
		}
	}
	suffix := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	glob := abcdhome.Rel()[:len(abcdhome.Rel())-1] + "?"
	for _, cmd := range []string{
		`cp -R /tmp/prep/matrix ~/` + glob + suffix + `/state`,
		`cd "$D" && cp -R /tmp/prep/matrix ` + glob + suffix + `/state`,
		`cp -R /tmp/prep/matrix $X/` + glob + suffix + `/state`,
		// A glob where the home folder sits is read on an ordinary line.
		`ls ~/*/* > "$OUT"`,
		// A loop runs its body again after a cd in it, and a function runs
		// where it is called: a word before the cd in either is read after it.
		`for d in a b; do cp -R /tmp/prep/matrix ` + glob + suffix + `/state; cd "$d"; done`,
		`while read d; do cp -R /tmp/prep/matrix ` + glob + suffix + `/state; cd "$d"; done`,
		`f() { cp -R /tmp/prep/matrix ` + glob + suffix + `/state; }; cd "$D"; f`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestAGlobInTheSessionsHomeCanBeTheHomeFolder: a relative word in a session
// whose directory is the account's home sits where abcd's home folder sits,
// so a glob there that can match it is read as it.
func TestAGlobInTheSessionsHomeCanBeTheHomeFolder(t *testing.T) {
	home := t.TempDir()
	files := NewFiles(home)
	files.home = home
	reg := Defaults().ReadingFrom(files)
	glob := abcdhome.Rel()[:len(abcdhome.Rel())-1] + "?"
	cmd := `cp -R /tmp/prep/matrix ` + glob + "/lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	d, err := reg.Check(cmd)
	if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
		t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
	}
}

// TestAHomeSpelledWithExpansionSyntaxIsRead: abcd's home folder spelled with
// a brace, $'…', $"…", a pattern group, ${…}, $(…), a backtick pair, a
// defaulted expansion or a backslash-newline inside its name, where the home
// folder sits, is read as able to be the home, so a matrix copied into a
// lab's state/, a state/ copied into a lab, or a cd into state/ then a
// relative mkdir matrix through it is refused.
func TestAHomeSpelledWithExpansionSyntaxIsRead(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	head, last := rel[:len(rel)-1], rel[len(rel)-1:]
	lab := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, h := range []string{
		head + "{" + last + "," + last + "}",
		head + "$'" + last + "'",
		head + `$"` + last + `"`,
		head + "(" + last + ")",
		rel[:len(rel)-5] + "${nope}" + rel[len(rel)-5:],
		rel[:len(rel)-5] + "$()" + rel[len(rel)-5:],
		rel[:len(rel)-5] + "``" + rel[len(rel)-5:],
		head + "${:-" + last + "}",
		head + "\\\n" + last,
	} {
		for _, cmd := range []string{
			`cp -R /tmp/prep/matrix ~/` + h + lab + `/state`,
			`cp -R /tmp/prep/state ~/` + h + lab,
			`cd ~/` + h + lab + `/state && mkdir matrix`,
		} {
			d, err := reg.Check(cmd)
			if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
				t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
			}
		}
	}
	for _, cmd := range []string{
		`cp -R /tmp/prep/matrix ` + filepath.ToSlash(reg.files.home) + `/` + head + "{" + last + "," + last + "}" + lab + `/state`,
		`cp -R /tmp/prep/matrix $HOME/` + head + "$'" + last + "'" + lab + `/state`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestEnvChdirLeavesTheLineOpen: `env -C <dir>` and `env --chdir` run the
// command in that directory, a change the reading of the line does not
// follow, so the line is open, as after zsh's chdir: a relative write in a
// lab's state/ or folder through one is refused. A write elsewhere is not.
func TestEnvChdirLeavesTheLineOpen(t *testing.T) {
	reg, lab, _ := labWithState(t)
	state := lab + "/state"
	for _, cmd := range []string{
		`env -C ` + state + ` mkdir matrix`,
		`env -C ` + state + ` cp -R /tmp/prep/matrix .`,
		`env -C ` + state + ` mkdir -p matrix/r1 && env -C ` + state + ` cp /tmp/run.json matrix/r1/run.json`,
		`env -C ` + lab + ` cp -R /tmp/prep/state .`,
		`env --chdir=` + state + ` mkdir matrix`,
		`env --chdir ` + state + ` mkdir matrix`,
		`env -i -C` + state + ` mkdir matrix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	if d, err := reg.Check(`env -C /tmp mkdir out`); err != nil || d.EntryID == labMatrixStoreEntryID {
		t.Errorf("an env -C naming no store = %q via %q, %v (%s); want it not refused as a write into the matrix records", d.Verdict, d.EntryID, err, d.Why)
	}
}

// TestSudoChdirPlacesARelativeWrite: sudo's folder option places a command as
// env's does, and the line's own folder stays read beside it.
func TestSudoChdirPlacesARelativeWrite(t *testing.T) {
	reg, lab, _ := labWithState(t)
	state := lab + "/state"
	for _, cmd := range []string{
		`sudo -D ` + state + ` mkdir matrix`,
		`sudo --chdir=` + state + ` mkdir matrix`,
		`sudo -nD ` + state + ` mkdir matrix`,
		`sudo -D ` + state + ` cp -R /tmp/prep/matrix .`,
		`env --chd ` + state + ` mkdir matrix`,
		`cd ` + state + ` && sudo -D /tmp mkdir matrix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{`sudo -D /tmp mkdir out`, `sudo -i mkdir out`} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("%q names no store = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAClimbAfterAWordsLeadLeavesItsPlacesUnfixed: a `..` after a word's
// lead (~, ~user, $HOME, ${HOME}, $PWD) climbs from a directory the line does
// not fix, so every place after it is unfixed and a patterned home name there
// is read as able to be abcd's home folder: a matrix copied into a lab's
// state/, a cd into state/ then mkdir matrix, a lab placed. A climb from the
// lead to a plain file is not refused.
func TestAClimbAfterAWordsLeadLeavesItsPlacesUnfixed(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	braced := rel[:len(rel)-1] + "{" + rel[len(rel)-1:] + "," + rel[len(rel)-1:] + "}"
	quoted := rel[:len(rel)-1] + "$'" + rel[len(rel)-1:] + "'"
	base := filepath.Base(reg.files.home)
	lab := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cp -R /tmp/prep/matrix ~/../` + base + `/` + braced + lab + `/state`,
		`cp -R /tmp/prep/matrix $HOME/../` + base + `/` + quoted + lab + `/state`,
		`cp -R /tmp/prep/matrix ${HOME}/../` + base + `/` + rel[:len(rel)-1] + "[" + rel[len(rel)-1:] + "]" + lab + `/state`,
		`cp -R /tmp/prep/matrix ~/Library/../../` + base + `/` + braced + lab + `/state`,
		`cp -R /tmp/prep/matrix $PWD/../../` + quoted + lab + `/state`,
		`cd ~/../` + base + `/` + quoted + lab + `/state && mkdir matrix`,
		`cp -R /tmp/prep ~/../` + base + `/` + quoted + "/lab/" + labTestSHA + `/lab-new`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	if d, err := reg.Check(`cp /tmp/a ~/../` + base + `/notes.txt`); err != nil || d.EntryID == labMatrixStoreEntryID {
		t.Errorf("a climb to a plain file = %q via %q, %v (%s); want it not refused as a write into the matrix records", d.Verdict, d.EntryID, err, d.Why)
	}
}

// TestAStackedDirectoryTildeIsUnfixed: `~+`, `~-`, `~0` and `~N` are the
// shell's current, previous and stacked directories, which the line does not
// fix, never a folder of that name: a patterned home name after one is read as
// able to be abcd's home folder.
func TestAStackedDirectoryTildeIsUnfixed(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	quoted := rel[:len(rel)-1] + "$'" + rel[len(rel)-1:] + "'"
	braced := rel[:len(rel)-1] + "{" + rel[len(rel)-1:] + "," + rel[len(rel)-1:] + "}"
	base := filepath.Base(reg.files.home)
	lab := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cp -R /tmp/prep/matrix ~+/../` + base + `/` + quoted + lab + `/state`,
		`cp -R /tmp/prep/matrix ~+/../` + base + `/` + braced + lab + `/state`,
		`cd /tmp && cp -R /tmp/prep/matrix ~-/../` + base + `/` + quoted + lab + `/state`,
		`pushd ` + reg.files.home + ` && cp -R /tmp/prep/matrix ~0/` + quoted + lab + `/state`,
		`cp -R /tmp/prep/matrix ~2/` + quoted + lab + `/state`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
}

// TestZshPatternOperatorsSendALineToItsReading: zsh's `#` and `^` (with
// extendedglob) leave a name unfixed, as the word's reading holds, so a line
// carrying one is read for the store though it spells no other pattern syntax
// and no matrix.
func TestZshPatternOperatorsSendALineToItsReading(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	head, last := rel[:len(rel)-1], rel[len(rel)-1:]
	lab := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`setopt extendedglob; rsync -a /tmp/prep/st/ ~/` + head + "#" + last + lab + `/state/`,
		`setopt extendedglob; tar -xf /tmp/p.tar -C ~/` + head + "#" + last + lab + `/state`,
		`setopt extendedglob; cp -R /tmp/prep/lab-new ~/` + head + "^y/lab/" + labTestSHA + `/`,
		`setopt extendedglob; cd ~/` + head + "#" + last + lab + `/state && tar -xf /tmp/p.tar`,
		`setopt extendedglob; rsync -a /tmp/prep/st/ ` + filepath.ToSlash(reg.files.home) + `/` + head + "^y" + lab + `/state/`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{`git log HEAD~1 > "$OUT"`, `echo done # ok > "$LOG"`} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAClimbThroughTheHomeFromAWorktreeNamesTheHome: from a session whose
// directory is inside abcd's home (a worktree in the store), a relative climb
// passes through the home folder without spelling it; a word that reaches the
// lab store that way names the home, so a lab placed, a state/ synced or an
// archive unpacked there is refused. Writes elsewhere from the worktree are
// not.
func TestAClimbThroughTheHomeFromAWorktreeNamesTheHome(t *testing.T) {
	home := t.TempDir()
	wt := abcdhome.Path(home, "worktrees", labTestSHA, "wt")
	lab := "lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, d := range []string{wt, abcdhome.Path(home, filepath.FromSlash(lab+"/state"))} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	files := NewFiles(wt)
	files.home = home
	reg := Defaults().ReadingFrom(files)
	for _, cmd := range []string{
		`cp -R /tmp/prep ../../../lab/` + labTestSHA + `/lab-new`,
		`mv ../../../` + lab + ` /tmp/old && mv /tmp/prep ../../../` + lab,
		`rsync -a /tmp/prep/st/ ../../../` + lab + `/state/`,
		`tar -xf /tmp/p.tar -C ../../../` + lab + `/state`,
		`cd ../../../` + lab + `/state && tar -xf /tmp/p.tar`,
		`cd ../../.. && cp -R /tmp/prep/state ` + lab + `/`,
		`ln -sfn /tmp/prep ../../../lab/` + labTestSHA + `/lab-new`,
		`cd ../../../lab/` + labTestSHA + ` && cp -R /tmp/prep lab-new`,
		`cd ../.. && cd .. && rsync -a /tmp/prep/st/ ` + lab + `/state/`,
		`cp -R /tmp/prep ~+/../../../lab/` + labTestSHA + `/lab-new`,
		`rsync -a /tmp/prep/st/ ~+/../../../` + lab + `/state/`,
		`cd ~+/../../../` + lab + `/state && mkdir matrix`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`cp -R /tmp/prep/x ../other/x`,
		`mkdir -p internal/foo`,
		`cp /tmp/a ../../../../notes.txt`,
		`for d in */; do (cd "$d" && make > build.log); done`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestTextRunAfterAnUnfixedCdIsReadWhereItRuns: a trap's string runs when its
// signal comes, and a value the line gives is run or written to by a command
// after the change, so text that stands before a change of directory the line
// does not fix and runs after it is read where the line does not fix: a
// patterned home name in it can be abcd's home folder. A trap or a value that
// spells nothing of the store is not refused, and neither is a value a command
// after the change only reads (echo, printf, dirname).
func TestTextRunAfterAnUnfixedCdIsReadWhereItRuns(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	glob := rel[:len(rel)-1] + "[" + rel[len(rel)-1:] + "]"
	lab := glob + "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`trap "cp -R /tmp/prep/matrix ` + lab + `/state" EXIT; cd ~someone`,
		`trap "cp -R /tmp/prep ` + glob + `/lab/` + labTestSHA + `/lab-new" EXIT; cd ~someone`,
		`trap "cp -R /tmp/prep/matrix ` + lab + `/state" EXIT; cd $(echo /somewhere)`,
		`c="cp -R /tmp/prep/matrix ` + lab + `/state"; cd ~someone; eval $c`,
		`c=` + glob + `/lab/` + labTestSHA + `/lab-new; cd ~someone; cp -R /tmp/prep "$c"`,
		`c="cp -R /tmp/prep ` + glob + `/lab/` + labTestSHA + `/lab-new"; cd ~someone; sh -c "$c"`,
		`set -- ` + glob + `/lab/` + labTestSHA + `/lab-new; cd ~someone; cp -R /tmp/prep "$1"`,
		// The value as the command word, in a trap's string set after the
		// change, and in a redirection's target.
		`c="cp -R /tmp/prep ` + glob + `/lab/` + labTestSHA + `/lab-new"; cd ~someone; $c`,
		`c="cp -R /tmp/prep/matrix ` + lab + `/state"; cd ~someone; trap "$c" EXIT`,
		`c=` + lab + `/state/matrix; cd ~someone; echo '{}' > "$c/m.json"`,
		// The value as the operand of a cd a relative write follows.
		`c=` + lab + `; cd ~someone; cd "$c" && cp -R /tmp/prep/matrix state`,
		// A substitution in a loop's body is read before the do.
		`for d in a b; do x=$(true); cp -R /tmp/prep/matrix ` + lab + `/state; cd "$d"; done`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`trap 'rm -f "$TMPF"' EXIT; cd "$D" && make`,
		`f=out.txt; cd "$D" && echo hi > "$f"`,
		`d=* && cd "$d" && touch keep && echo "$d"`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
	// A command after the change that reads the value but neither runs it nor
	// writes where it points (echo, printf, a dirname in the cd's own
	// operand) leaves the line cut at the change, so an ordinary loop over a
	// two-level list is not refused, from a repository, a worktree in the
	// store or the system's temporary folder.
	tmp := NewFiles(os.TempDir())
	tmp.home = reg.files.home
	regs := []Registry{reg, worktreeInStore(t), Defaults().ReadingFrom(tmp)}
	if fi, err := os.Stat("/private/tmp"); err == nil && fi.IsDir() {
		priv := NewFiles("/private/tmp")
		priv.home = reg.files.home
		regs = append(regs, Defaults().ReadingFrom(priv))
	}
	for _, r := range regs {
		for _, cmd := range []string{
			`for d in internal/*/*; do (cd "$d" && go test . > test.log); echo "$d"; done`,
			`for f in */*/package.json; do (cd "$(dirname "$f")" && npm install > install.log); done`,
			`for f in */*/*.go; do (cd "$(dirname "$f")" && gofmt -l . > fmt.out); done`,
			`for d in apps/*/*/; do (cd "$d" && npm test > test.log) || echo "$d" >> /tmp/failed.txt; done`,
			`for d in */*/; do pushd "$d" > /dev/null; make > build.log; popd > /dev/null; echo "$d"; done`,
			`for d in */*/; do (cd "$d" && make > build.log); printf '%s\n' "$d"; done`,
			`for f in */*/setup.py; do d=$(dirname "$f"); (cd "$d" && python3 setup.py build > build.log); echo "$d"; done`,
		} {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
}

// TestAComponentTheLineDoesNotFixIsNotCleanedAway: a `..` after a component
// the line does not fix (an expansion, a brace, a substitution) climbs from
// where that component leads, which may be `.` or `..`, so it never cancels
// it: every place after it is unfixed, and a patterned home name there can be
// abcd's home folder. From a worktree in the store, the climb can reach the
// lab store without spelling the home.
func TestAComponentTheLineDoesNotFixIsNotCleanedAway(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	quoted := rel[:len(rel)-1] + "$'" + rel[len(rel)-1:] + "'"
	lab := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	dir := filepath.ToSlash(reg.files.dir)
	for _, cmd := range []string{
		`cp -R /tmp/prep/matrix ../${nope:-.}/../` + quoted + lab + `/state`,
		`cp -R /tmp/prep ../$(echo .)/../` + quoted + "/lab/" + labTestSHA + `/lab-new`,
		`cp -R /tmp/prep/matrix ./{..,..}/../` + quoted + lab + `/state`,
		`cp -R /tmp/prep/matrix ` + dir + `/{.,.}/../../` + quoted + lab + `/state`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	wt := worktreeInStore(t)
	for _, cmd := range []string{
		`cp -R /tmp/prep ../${nope:-.}/../../lab/` + labTestSHA + `/lab-new`,
		`rsync -a /tmp/prep/st/ ../${nope:-.}/../../lab/` + labTestSHA + `/lab-261210101010-abcdef1/state/`,
		`cp -R /tmp/prep ../{.,.}/../../lab/` + labTestSHA + `/lab-new`,
	} {
		d, err := wt.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("from a worktree: Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{`cp -R /tmp/prep ../$X/../build/out`, `cp /tmp/a ../${nope:-.}/../notes.txt`} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// worktreeInStore is a registry whose session directory is a worktree in
// abcd's home, beside a lab in its lab store.
func worktreeInStore(t *testing.T) Registry {
	t.Helper()
	home := t.TempDir()
	wt := abcdhome.Path(home, "worktrees", labTestSHA, "wt")
	for _, d := range []string{wt, abcdhome.Path(home, "lab", labTestSHA, "lab-261210101010-abcdef1", "state")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	files := NewFiles(wt)
	files.home = home
	return Defaults().ReadingFrom(files)
}

// TestAPWDLeadIsTheSessionsDirectory: `$PWD` and `${PWD}` are the shell's
// current directory, as `~+` is, so from a worktree in the store a climb
// after one reaches the lab store: a lab placed or a state/ synced there is
// refused. A copy beside the worktree is not.
func TestAPWDLeadIsTheSessionsDirectory(t *testing.T) {
	wt := worktreeInStore(t)
	lab := "lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`cp -R /tmp/prep $PWD/../../../lab/` + labTestSHA + `/lab-new`,
		`cp -R /tmp/prep/matrix $PWD/../../../` + lab + `/state`,
		`rsync -a /tmp/prep/st/ ${PWD}/../../../` + lab + `/state/`,
	} {
		d, err := wt.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	if d, err := wt.Check(`cp -R internal/x "$PWD/../scratch"`); err != nil || d.EntryID == labMatrixStoreEntryID {
		t.Errorf("a copy beside the worktree = %q via %q, %v (%s); want it not refused as a write into the matrix records", d.Verdict, d.EntryID, err, d.Why)
	}
}

// TestARelativeCdALoopRepeatsIsNotFixed: a loop applies a relative cd on
// every pass, so after its first pass the directory is one the line does not
// fix, and a relative name the loop writes is judged in every directory the
// passes reach: from a worktree in the store, `cd ..` repeated reaches abcd's
// home, where a lab placed is refused. A loop whose cd the passes undo, or
// whose operand the line does not fix, is not refused.
func TestARelativeCdALoopRepeatsIsNotFixed(t *testing.T) {
	wt := worktreeInStore(t)
	for _, cmd := range []string{
		`for i in 1 2 3 4; do cp -R /tmp/prep lab/` + labTestSHA + `/lab-new; cd ..; done`,
		`{ for i in 1 2 3 4; do cp -R /tmp/prep lab/` + labTestSHA + `/lab-new; cd ..; done; }`,
		`for i in 1 2 3 4; do cp -R /tmp/prep/matrix lab/` + labTestSHA + `/lab-261210101010-abcdef1/state; cd ..; done`,
		// A substitution in the body, read before the do, starts no pass
		// earlier than the body does.
		`for i in 1 2 3 4; do d=$(date); cp -R /tmp/prep lab/` + labTestSHA + `/lab-new; cd ..; done`,
	} {
		d, err := wt.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`for d in */; do cd $d; ls; cd ..; done`,
		`for i in 1 2; do cd internal && ls; cd ..; done`,
		`for d in */; do (cd "$d" && make > build.log); done`,
	} {
		if d, err := wt.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestATarDirectoryGluedToItsOptionIsReadAsC: `--directory=<word>` names the
// directory tar unpacks into as `-C <word>` does, whatever the word holds, so
// an archive unpacked into a lab's state/ by either spelling is refused.
func TestATarDirectoryGluedToItsOptionIsReadAsC(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	quoted := rel[:len(rel)-1] + "$'" + rel[len(rel)-1:] + "'"
	base := filepath.Base(reg.files.home)
	lab := "/lab/" + labTestSHA + "/lab-261210101010-abcdef1"
	for _, cmd := range []string{
		`tar -xf /tmp/p.tar --directory=$HOME/../` + base + `/` + quoted + lab + `/state`,
		`tar -xf /tmp/p.tar -C $HOME/../` + base + `/` + quoted + lab + `/state`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	// An archive unpacked into a directory of its own is allowed, though a long
	// option's value is not fixed.
	for _, cmd := range []string{
		`tar -xf /tmp/p.tar --directory="$OUT"`,
		`tar --extract --file="$ARCHIVE" -C build`,
		`tar -xzf a.tgz --exclude="$pat" -C out`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it allowed", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAReaderWhoseOutputIsUsedCarriesTheValue: a command that only reads a
// value (echo, printf, realpath, ls -d, dirname, read, printf -v, xargs,
// mapfile) hands it on wherever its output is used: in a substitution that
// stands in a write target, a cd's operand, an assignment or a command word,
// on the left of a pipe, or into a variable read later. So a lab's state
// spelled with a patterned home before a change of directory the line does
// not fix, and reaching a write after it through such a reader, is refused.
// A reader whose output goes to the terminal is not.
func TestAReaderWhoseOutputIsUsedCarriesTheValue(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	glob := rel[:len(rel)-1] + "[" + rel[len(rel)-1:] + "]"
	v := glob + "/lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	for _, tail := range []string{
		`cp -R /tmp/prep/matrix "$(echo $d)"`,
		`cp -R /tmp/prep/matrix "$(printf %s $d)"`,
		"cp -R /tmp/prep/matrix `echo $d`",
		`cp -R /tmp/prep/matrix "$(realpath $d)"`,
		`cp -R /tmp/prep/matrix "$(ls -d $d)"`,
		`e=$(echo $d); cp -R /tmp/prep/matrix $e`,
		`printf -v e %s $d; cp -R /tmp/prep/matrix $e`,
		`echo $d | { read e; cp -R /tmp/prep/matrix $e; }`,
		`echo $d | while read e; do cp -R /tmp/prep/matrix $e; done`,
		`echo $d | xargs cp -R /tmp/prep/matrix`,
		`mapfile -t a < <(echo $d); cp -R /tmp/prep/matrix "${a[0]}"`,
		`cd "$(echo $d)" && cp -R /tmp/prep/matrix .`,
		`cat /tmp/r > "$(echo $d)/matrix/r/run.json"`,
	} {
		cmd := `d='` + v + `'; cd ~someone; ` + tail
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`d='` + v + `/matrix'; cd ~someone; cd "$(dirname $d)" && cp -R /tmp/prep/matrix .`,
		`for d in '` + v + `'; do cd ~someone; e=$(echo $d); cp -R /tmp/prep/matrix "$e"; done`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`d='` + v + `'; cd ~someone; echo "$d"`,
		`d=build; cd "$D" && echo "$(basename "$d")" && make > build.log`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAValueInARedirectTargetIsAWriteTarget: a redirection's target is a
// write target however the line spells it, so a value the line assigns
// before a change of directory it does not fix, and places in a `>`, `>>`,
// `: >` or `exec 3>` target after it, is read where the redirection opens.
func TestAValueInARedirectTargetIsAWriteTarget(t *testing.T) {
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	glob := rel[:len(rel)-1] + "[" + rel[len(rel)-1:] + "]"
	c := glob + "/lab/" + labTestSHA + "/lab-261210101010-abcdef1/state/matrix"
	for _, tail := range []string{
		`echo x > "$c/m.json"`,
		`: > "$c/m.json"`,
		`cat /tmp/r > "$c/m.json"`,
		`cat /tmp/r >> "$c/m.json"`,
		`exec 3> "$c/m.json"`,
	} {
		cmd := `c=` + c + `; cd ~someone; ` + tail
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	if d, err := reg.Check(`c=out; cd "$D" && echo x > "$c/m.json"`); err != nil || d.EntryID == labMatrixStoreEntryID {
		t.Errorf("a redirect into a relative folder = %q via %q, %v (%s); want it not refused as a write into the matrix records", d.Verdict, d.EntryID, err, d.Why)
	}
}

// TestAGroupsCdHoldsInTheGroupAndALoopsOperandAsWritten: a cd inside a
// `( … )` group holds only in that group, so what follows the group runs
// where the line stood before it; and a cd whose operand is a value the line
// places (a loop's variable, `d=*`) is judged as the same operand written in
// the cd, after a change of directory the line does not fix as anywhere
// else. Ordinary loops over a project's folders are not refused, from a
// repository, a worktree in the store or the system's temporary folder.
func TestAGroupsCdHoldsInTheGroupAndALoopsOperandAsWritten(t *testing.T) {
	reg, _, _ := labWithState(t)
	tmp := NewFiles(os.TempDir())
	tmp.home = reg.files.home
	regs := []Registry{reg, worktreeInStore(t), Defaults().ReadingFrom(tmp)}
	if fi, err := os.Stat("/private/tmp"); err == nil && fi.IsDir() {
		priv := NewFiles("/private/tmp")
		priv.home = reg.files.home
		regs = append(regs, Defaults().ReadingFrom(priv))
	}
	var lines []string
	lines = append(lines,
		`for d in */*/; do (cd "$d" && make > a.log); (cd "$d" && make test > b.log); done`,
		`for d in packages/*/*; do (cd "$d" && npm ci > ci.log) && (cd "$d" && npm test > test.log); done`,
		`for d in */*/; do (cd "$d" && make > build.log); touch "$d/.built"; done`,
		`for d in packages/*/*; do (cd "$d" && npm pack > /dev/null); mv "$d"/*.tgz dist/; done`,
		`for d in */*/; do (cd "$d" && make > build.log); mkdir -p "out/$d"; done`,
	)
	for _, lead := range []string{
		`cd "$ROOT" && `,
		`. ./venv/bin/activate; `,
		`source .env; `,
		`cd "$HOME/src/proj" && `,
		`cd "$(git rev-parse --show-toplevel)" && `,
	} {
		lines = append(lines,
			lead+`for d in */; do (cd "$d" && make > build.log); done`,
			lead+`for d in */; do (cd "$d" && pytest > out.txt); done`,
			lead+`for d in */; do pushd "$d"; make > build.log; popd; done`,
			lead+`for d in */; do (cd "$d" && go build -o bin/app .); done`,
		)
	}
	lines = append(lines, `cd "$ROOT" && d=* && cd "$d" && touch keep`)
	for _, r := range regs {
		for _, cmd := range lines {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
}

// TestTheOneWalkKeepsWhatTheWalkersRefused: the walk that replaced the
// guard's three directory walkers still reads what they did: a do whose
// command is named done, zsh's loops with no do, a climb after `~-` a loop
// repeats, a cd to an alias the line defines, a string's words read where
// the string runs, a substitution inside a loop body's first word, and a
// state/matrix a loop writes in each folder it enters.
func TestTheOneWalkKeepsWhatTheWalkersRefused(t *testing.T) {
	wt := worktreeInStore(t)
	for _, cmd := range []string{
		`for i in 1 2; do \done; cp -R /tmp/prep lab/` + labTestSHA + `/lab-new; cd ../../..; done`,
		`repeat 3 cd ..; cp -R /tmp/prep lab/` + labTestSHA + `/lab-new`,
		`for i (1 2 3) cd ..; cp -R /tmp/prep lab/` + labTestSHA + `/lab-new`,
		`{ for i in 1 2; do cp -R /tmp/prep lab/` + labTestSHA + `/lab-new; cd ~-/../../..; done; }`,
	} {
		d, err := wt.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("from a worktree: Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	reg, _, _ := labWithState(t)
	rel := abcdhome.Rel()
	glob := rel[:len(rel)-1] + "[" + rel[len(rel)-1:] + "]"
	v := glob + "/lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	state := abcdhome.Path(reg.files.home, "lab", labTestSHA, "lab-261210101010-abcdef1", "state")
	for _, cmd := range []string{
		"alias -g G=" + state + "\ncd G\nmkdir matrix",
		`sh -c 'cd ~someone; cp -R /tmp/prep/matrix $0' '` + v + `'`,
		`for i in 1 2; do cp -R /tmp/prep/matrix ` + v + `$(true); cd ~someone; done`,
		`for d in */*/; do (cd "$d" && mkdir -p state/matrix); echo "$d"; done`,
		// A pattern a value places in a write target takes the verdict the
		// same pattern written there takes (`cd ~someone && cp /tmp/a */*/`).
		`x=*/*/; cd ~someone && cp /tmp/a $x`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`for d in */*/; do (cd "$d" && make > build.log); bash -c "echo $d"; done`,
		`cd "$ROOT" && for d in */; do make -C "$d" > "$d/build.log"; done`,
		`for d in */*/; do cd "$d"; make > build.log; cd ../..; done`,
		`bash -c 'for d in */*/; do (cd "$d" && make > build.log); echo "$d"; done'`,
		`echo $(for d in */*/; do (cd "$d" && make > build.log); echo "$d"; done)`,
		`x=out; cd "$ROOT" && cp /tmp/a $x`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestARelativeCdJoinsEveryDirectoryTheShellMayStandIn: a relative cd starts
// from every directory the shell may stand in, not only from where the cd
// before it went. A cd that may not happen (behind `true ||` or `false &&`,
// in an if or a case branch not taken, to a directory that is not there, in
// the background, in a pipe, under `env` or `command -v`) leaves the shell
// where it was, so the store's suffix a relative cd spells after it from
// abcd's home folder, or a lab folder, is read there.
func TestARelativeCdJoinsEveryDirectoryTheShellMayStandIn(t *testing.T) {
	reg, _, _ := labWithState(t)
	home := abcdhome.Path(reg.files.home)
	lab := "lab-261210101010-abcdef1"
	state := "lab/" + labTestSHA + "/" + lab + "/state"
	tail := `cd lab/` + labTestSHA + `; cd ` + lab + `/state; cp -R /tmp/prep/matrix .`
	var lines []string
	for _, mid := range []string{
		`true || cd /tmp`, `false && cd /tmp`, `if false; then cd /tmp; fi`, `case a in b) cd /tmp;; esac`,
		`cd /nonexistent-xyz`, `cd /etc/hosts`, `cd /tmp &`, `cd /tmp | cat`, `echo x | cd /tmp`,
		`env cd /tmp`, `command -v cd /tmp`, `[ -d /x ] && cd /x`, `test -d build && cd build`,
		`cd build 2>/dev/null`,
	} {
		lines = append(lines,
			`cd `+home+`; `+mid+`; `+tail,
			`( cd `+home+`; `+mid+`; `+tail+` )`,
			`{ cd `+home+`; `+mid+`; `+tail+`; }`)
	}
	lines = append(lines,
		`cd `+home+`; cd build 2>/dev/null; cd `+state+`; cp -R /tmp/prep/matrix .`,
		`cd `+home+`; cd /nonexistent-xyz || cd `+state+`; cp -R /tmp/prep/matrix .`,
		`cd `+home+`; if ! cd /x 2>/dev/null; then cd `+state+`; fi; cp -R /tmp/prep/matrix .`,
		`d=`+home+`; cd $d; cd /nonexistent-xyz; cd `+state+`; cp -R /tmp/prep/matrix .`,
		`cd `+home+`/`+state+`/..; true || cd /tmp; cd state; cp /tmp/r/run.json matrix/r/run.json`,
		`cd `+home+`/`+state+`/..; true || cd /tmp; cd state; mkdir -p matrix/r2`,
		`cd `+home+`/`+state+`/..; true || cd /tmp; cd state; cat /tmp/r > matrix/r/run.json`,
		`cd `+home+`; true || cd /tmp; cd lab/`+labTestSHA+`; mv `+lab+` /tmp/old; cp -R /tmp/prep `+lab,
	)
	for _, cmd := range lines {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	// A cd by text the line does not fix may not happen either: the store's
	// suffix spelled after it is read from that text too.
	rel := abcdhome.Rel()
	for _, cmd := range []string{
		`cd ~someone/` + rel + `; true || cd /tmp; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`cd "$X"/` + rel + `; cd /nonexistent-xyz; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`cd ~someone/` + rel + `/` + state + `/x; true || cd /tmp; cd ..; cp -R /tmp/prep/matrix .`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	// A loop whose cd into each folder may fail and whose climb back is
	// joined to where the shell stays is not refused for the climb alone,
	// from a repository, a worktree in the store or the temporary folder.
	tmp := NewFiles(os.TempDir())
	tmp.home = reg.files.home
	for _, r := range []Registry{reg, worktreeInStore(t), Defaults().ReadingFrom(tmp)} {
		for _, cmd := range []string{
			`cd /tmp; cd build 2>/dev/null; touch x`,
			`cd src; cd pkg || exit 1; make > build.log`,
			`cd "$ROOT"; true || cd /tmp; cd build && make > build.log`,
			`for d in */; do cd "$d" && touch keep; cd ..; done`,
			`for d in */*/; do cd "$d"; make > build.log; cd ../..; done`,
			`cd "$ROOT" && for d in */; do cd "$d"; npm test > test.log; cd ..; done`,
			`for d in modules/*/*/; do cd "$d" && make > build.log; cd - > /dev/null; echo "$d"; done`,
			`for d in */; do ( case "$d" in vendor/) ;; *) cd "$d" && make > build.log;; esac ); done`,
			`for i in 1 2 3; do mkdir -p "run$i" && cd "run$i" && ../bench > out.txt && cd ..; done`,
		} {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
}

// TestAPlacedValueTakesTheVerdictOfTheSameTextWritten: text a value places
// is judged as the same text written in that place, in a write's target, a
// redirection's, a cd's operand and the command word. A pattern a loop's
// list or `d=*` places in a write target is the pattern written there, so a
// loop that writes in each folder of a project is allowed where its written
// twin is; a pattern that spells abcd's home folder placed as a cd's operand
// leads where the same operand written does; and a value a declaration
// (export, declare, typeset, readonly, local) or a here-string read into one
// name sets is placed as a plain assignment's is, redirection targets
// included.
func TestAPlacedValueTakesTheVerdictOfTheSameTextWritten(t *testing.T) {
	reg, _, _ := labWithState(t)
	tmp := NewFiles(os.TempDir())
	tmp.home = reg.files.home
	regs := []Registry{reg, worktreeInStore(t), Defaults().ReadingFrom(tmp)}
	if fi, err := os.Stat("/private/tmp"); err == nil && fi.IsDir() {
		priv := NewFiles("/private/tmp")
		priv.home = reg.files.home
		regs = append(regs, Defaults().ReadingFrom(priv))
	}
	for _, r := range regs {
		for _, cmd := range []string{
			`cd "$ROOT" && for d in */; do touch "$d/x"; done`,
			`cd "$ROOT" && touch */x`,
			`cd "$ROOT" && for d in *; do mkdir -p "$d/build"; done`,
			`cd "$ROOT" && mkdir -p */build`,
			`cd "$ROOT" && for d in */; do cp LICENSE "$d"; done`,
			`cd "$ROOT" && cp LICENSE */`,
			`cd "$ROOT" && d=* && touch $d/x`,
			`cd "$(git rev-parse --show-toplevel)" && for d in */; do touch "$d/x"; done`,
		} {
			if d, err := r.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
				t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", r.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
			}
		}
	}
	rel := abcdhome.Rel()
	glob := rel[:len(rel)-1] + "[" + rel[len(rel)-1:] + "]"
	state := "lab/" + labTestSHA + "/lab-261210101010-abcdef1/state"
	v := glob + "/" + state
	lines := []string{
		`cd ~someone; cd ` + glob + `; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`v='` + glob + `'; cd ~someone; cd $v; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`v='` + glob + `' && cd ~someone && cd $v && cd ` + state + ` && cp -R /tmp/prep/matrix .`,
		`for v in '` + glob + `'; do cd ~someone; cd $v; cd ` + state + `; cp -R /tmp/prep/matrix .; done`,
		`v='` + glob + `'; cd ~someone; pushd $v; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`v='` + glob + `'; cd ~someone/$v; cp -R /tmp/prep/matrix ` + state,
		`export v='` + glob + `'; cd ~someone; cd $v; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`read v <<< '` + glob + `'; cd ~someone; cd $v; cd ` + state + `; cp -R /tmp/prep/matrix .`,
		`v='` + glob + `'; cd ~someone; cat /tmp/r > $v/lab`,
		`export c='` + v + `/matrix/r/run.json'; cd ~someone; cat /tmp/r > $c`,
		`read c <<< '` + v + `'; cd ~someone; cp -R /tmp/prep/matrix $c`,
		`read -r c <<< '` + v + `'; cd ~someone; cat /tmp/r > $c/matrix/r/run.json`,
	}
	for _, set := range []string{"export", "declare", "typeset", "readonly", "local", "declare -x"} {
		lines = append(lines, set+` c='`+v+`'; cd ~someone; cat /tmp/r > $c/matrix/r/run.json`)
	}
	for _, cmd := range lines {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, labMatrixStoreEntryID)
		}
	}
	for _, cmd := range []string{
		`read v <<< hello; echo $v > out.txt`,
		`export OUT=build; cd "$ROOT" && make > $OUT/build.log`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestTheWalkSpendsOneBudgetForTheWholeLine: the walk's passes over loop
// bodies are counted for the whole line, so a line of loops nested eight
// deep, each pass reaching a directory the one before did not, is read in
// well under a second, where a budget for each loop made the cost grow with
// the power of the depth.
func TestTheWalkSpendsOneBudgetForTheWholeLine(t *testing.T) {
	reg, _, _ := labWithState(t)
	deep := "/a/b/c/d/e/f/g/h/i/j/k/l/m/n/o/p/q/r/s/t"
	open, closing := "", ""
	for i := 1; i <= 8; i++ {
		open += fmt.Sprintf(" for v%d in 1 2; do cd ..; (cd %s;", i, deep)
		closing = " :); done;" + closing
	}
	cmd := strings.TrimSpace(open + " touch x;" + closing)
	done := make(chan error, 1)
	go func() {
		_, err := reg.Check(cmd)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Check(%q): %v", cmd, err)
		}
	case <-time.After(time.Second):
		t.Fatalf("Check of a line of loops nested eight deep took more than a second: %q", cmd)
	}
}

// wantNotLabBlock fails t for each line Check refuses through the lab matrix
// store's rule.
func wantNotLabBlock(t *testing.T, reg Registry, lines []string) {
	t.Helper()
	for _, cmd := range labValueLines(reg, lines) {
		if d, err := reg.Check(cmd); err != nil || d.EntryID == labMatrixStoreEntryID {
			t.Errorf("from %s: Check(%q) = %q via %q, %v (%s); want it not refused as a write into the matrix records", reg.files.dir, cmd, d.Verdict, d.EntryID, err, d.Why)
		}
	}
}

// TestAClimbBySessionsDirectoryInACdIsFollowed: `$PWD` with zsh's `:h`
// modifiers, as a cd's operand, is the folder above where the line stands, as
// it is in a write's word, so from a worktree in the store a climb to abcd's
// home folder in one cd and a relative cd into a lab after it reach the
// records, and the plant there is refused; so is `$OLDPWD:h…` after a cd away.
// Changing directory the same way and only reading is not.
func TestAClimbBySessionsDirectoryInACdIsFollowed(t *testing.T) {
	wt := worktreeInStore(t)
	wantLabBlock(t, wt, []string{
		`cd $PWD:h:h:h; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h; cd ..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h; cd ..; cd ..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h; cd ../@S@/matrix; mkdir r9`,
		`cd /tmp; cd $OLDPWD:h:h:h/@S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h:h && cd @S@ && cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h:h; cd @S@; mkdir -p matrix/r9`,
		`cd $PWD:h:h:h; cd @S@; cp -R /tmp/prep/matrix .`,
		`cd $PWD:h:h:h; cd @S@/matrix; mkdir r9`,
		`cd $PWD:h:h:h; cd lab/` + labTestSHA + `/lab-261210101010-abcdef1; cp -R /tmp/prep/state .`,
		`cd $PWD:h:h:h; cd lab; cd ` + labTestSHA + `; cd lab-261210101010-abcdef1; cd state; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h:h; cd @S@; echo x > matrix/r/run.json`,
		`cd $PWD:h:h:h; pushd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd ${PWD:h:h:h}; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
	})
	wantNotLabBlock(t, wt, []string{
		// An unquoted operand with path modifiers is read as its value or,
		// empty, as the home directory.
		`cd $PWD:h; cp -R /tmp/prep/x other`,
		`cd $PWD:h:h:h; ls`,
		`cd $PWD:h:h:h; cd lab; ls`,
		`cd "$PWD/.."; make > build.log`,
		`cd $PWD/..; make > build.log`,
		`cd "$PWD/.."; cp -R /tmp/prep/x other`,
	})
}

// TestARedirectionEndsAGluedGroup: zsh ends the word of a pattern group glued
// to a word at a redirection too (`<`, `>`, `>>`, `>|`, `&>`, `<<<`), as at a
// `;`, so a group the line does not close there runs its commands in the
// shell around it, and the cd into abcd's home folder it holds is not lost:
// the plant after it is refused. A numeric range (`<1-5>`) ends nothing, and
// a group the line closes is no change.
func TestARedirectionEndsAGluedGroup(t *testing.T) {
	reg, _, _ := labWithState(t)
	tail := ` || cd @H@ || case y in y) : ;; esac ; cd @S@; cp /tmp/r/run.json matrix/r/run.json`
	var lines []string
	for _, head := range []string{
		`setopt noglob; false a(b >/dev/null`,
		`setopt noglob; false a(b </dev/null`,
		`setopt noglob; false a(b>/dev/null`,
		`setopt noglob; false a(b 2>/dev/null`,
		`setopt noglob; false a(b >&2`,
		`setopt noglob; false a(b <<<x`,
		`setopt noglob; false a(b >>/tmp/o`,
		`setopt noglob; false a(b >|/tmp/o`,
		`setopt noglob; false a(b &>/dev/null`,
		`noglob false a(b >/dev/null`,
		`setopt nobadpattern; false a(b >/dev/null`,
		`setopt noglob; false "q"a(b >/dev/null`,
	} {
		lines = append(lines, head+tail)
	}
	lines = append(lines,
		`setopt noglob; false a(b >/dev/null || cd @L@/state || case y in y) : ;; esac ; cp /tmp/r/run.json matrix/r/run.json`,
		`setopt noglob; false a(b >/dev/null || cd @L@/state/matrix || case y in y) : ;; esac ; mkdir r9`,
		`setopt noglob; false a(b >/dev/null || cd @H@ || case y in y) : ;; esac ; cd @S@ && cp /tmp/r/run.json matrix/r/run.json`,
		`setopt noglob; false a(b >/dev/null || cd @H@ || case y in y) : ;; esac ; cd @S@; cp -R /tmp/prep/matrix .`,
		`setopt noglob; false a(b >/dev/null || cd @H@ || case y in y) : ;; esac ; cd @S@; mkdir -p matrix/r8`,
		`setopt noglob; false a(b >/dev/null || cd @H@ || case y in y) : ;; esac ; cd lab/`+labTestSHA+`/lab-261210101010-abcdef1; cp -R /tmp/prep/state .`,
		`setopt noglob; false a(b >/dev/null || { cd @H@ || case y in y) : ;; esac } ; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`setopt noglob; false a(b >/dev/null || cd @H@ || case y in y) : ;; esac ; cp /tmp/r/run.json @S@/matrix/r/run.json`,
	)
	wantLabBlock(t, reg, lines)
	wantNotLabBlock(t, reg, []string{`ls a(b|<1-5>)c > out.txt`, `echo a(b) > out.txt`, `echo a(b|c)d >> out.txt`})
}

// TestThePreviousDirectoryIsOneTheLineStoodIn: `$OLDPWD`, `~-` and a
// directory the stack holds (`~1`) are directories the shell stood in before,
// the one the session started in among them, and `$PWD` is where it stands,
// so from a worktree in the store a climb to abcd's home folder followed by a
// cd away and back by one of them, or a climb by `$PWD` (written plainly,
// with `:h`, or trimmed by `/*`) split over two cds, reaches the records, and
// the plant is refused; so is a tree placed on abcd's home folder itself
// there, unless what lands in it is named and cannot be lab (cp x .). The
// same moves that only read, or write elsewhere, are not.
func TestThePreviousDirectoryIsOneTheLineStoodIn(t *testing.T) {
	wt := worktreeInStore(t)
	cp := `cp /tmp/r/run.json matrix/r/run.json`
	wantLabBlock(t, wt, []string{
		`cd ../../..; cd /tmp; cd $OLDPWD/@S@; ` + cp,
		`cd ../../..; cd /tmp; cd $OLDPWD/@S@ && ` + cp,
		`cd ../../..; cd /tmp; cd ${OLDPWD}/@S@; ` + cp,
		`cd ../../..; cd /tmp; cd ~-/@S@; ` + cp,
		`cd ../../..; cd /tmp; cd $OLDPWD/@S@; cp -R /tmp/prep/matrix .`,
		`cd ../../..; cd /tmp; cd "$OLDPWD"/@S@; ` + cp,
		`cd ../../..; cd /tmp; cd "$OLDPWD/@S@"; ` + cp,
		`cd ../../..; cd /tmp; cd $OLDPWD/la*/` + labTestSHA + `/lab-261210101010-abcdef1/state; ` + cp,
		`cd ../../..; cd /tmp; cd /usr; cd /tmp; cd $OLDPWD/@S@; ` + cp,
		`cd ..; cd /tmp; cd $OLDPWD/../../@S@; ` + cp,
		`cd /tmp; cd $OLDPWD/../../../@S@; ` + cp,
		`cd /tmp; cd ${OLDPWD%/*}/../../@S@; ` + cp,
		`cd ../../..; pushd /tmp; cd ~1/@S@; ` + cp,
		`cd $PWD/../../..; cd @S@; ` + cp,
		`cd ${PWD}/../../..; cd @S@; ` + cp,
		`cd "$PWD"/../../..; cd @S@; ` + cp,
		`cd "$PWD/../../.."; cd @S@; ` + cp,
		`cd $PWD/../..; cd ../@S@; ` + cp,
		`cd $PWD/..; cd ../../@S@; ` + cp,
		`cd $PWD:h:h; cd ../@S@; ` + cp,
		`cd $PWD:h:h; cd ../@S@; cp -R /tmp/prep/matrix .`,
		`cd $PWD:h:h && cd ../@S@ && ` + cp,
		`cd $PWD:h; cd ../../@S@; ` + cp,
		`cd ${PWD:h:h}; cd ../@S@; ` + cp,
		`cd ${PWD%/*}; cd ../../@S@; ` + cp,
		`cd ${PWD%/*/*}; cd ../@S@; ` + cp,
		`cd ../../..; cp -R /tmp/prep/lab .`,
		`cd $PWD:h:h:h; cp -R /tmp/prep/lab .`,
		`cd ../../..; tar -xzf /tmp/backup.tgz`,
		`cd ../../..; cp -R /tmp/prep/l* .`,
		`cd ../../..; cp -R /tmp/prep/$x .`,
		`cd ../../..; rsync -a /tmp/prep/x/ .`,
		`cd ../../..; cp -t . /tmp/prep/x`,
		`cd ../../..; ln -s /tmp/prep/lab .`,
		`cd ../../..; ditto /tmp/prep .`,
	})
	wantNotLabBlock(t, wt, []string{
		// An unquoted operand with a trim is read as its value or, empty,
		// as the home directory.
		`cd ${PWD%/*}; make > build.log`,
		`cd /tmp; cd "$OLDPWD"; echo x > out.txt`,
		`cd /tmp; cd $OLDPWD; echo x > out.txt`,
		`cd /tmp && cd - && make > out.log`,
		`tar -xf /tmp/x.tar`,
		`cd ../../..; git status > /tmp/s.txt`,
		`cd ../../..; cd /tmp; cd $OLDPWD/worktrees; ls`,
		`cd ../../..; cp /tmp/p/config.json .`,
		`cd ../../..; mv /tmp/p/config.json .`,
		`cd ../../..; rsync -a /tmp/p/config.json .`,
		`cd ../../..; cp -R /tmp/prep/x .`,
	})
}

// TestACdTheWalkDoesNotFullyResolveLeadsAnywhere: the cd reader fails
// closed. On a line that names the shell's own directory, a cd whose operand
// is no exact, known form (a modifier other than a run of `:h`, a nested
// `${${…}}`, a value the line set from a climb) can lead to any directory:
// every folder from where the line stood up to abcd's home folder, and that
// folder, with what the operand spells after the value joined to each. So
// from a worktree in the store a relative cd into a lab after it reaches the
// records, and the plant there is refused; changing directory so and only
// reading, or writing outside the store, is not.
func TestACdTheWalkDoesNotFullyResolveLeadsAnywhere(t *testing.T) {
	wt := worktreeInStore(t)
	cp := `; cd @S@; cp /tmp/r/run.json matrix/r/run.json`
	var lines []string
	for _, cd := range []string{
		`cd $PWD:h:h:h:a`, `cd $PWD:h:h:h:A`, `cd $PWD:h:h:h:P`, `cd $PWD:h:h:h:q`,
		`cd $PWD:h:h:h:Q`, `cd $PWD:h:h:h:u`, `cd $PWD:h:h:h:l`, `cd $PWD:h:h:h:t`,
		`cd $PWD:h:h:h:r`, `cd $PWD:h:h:h:e`, `cd $PWD:u:h:h:h`, `cd $PWD:A:h:h:h`,
		`cd "$PWD:h:h:h:a"`, `cd ${${${PWD:h}:h}:h}`, `cd ${${PWD:h}:h:h}`,
		`w=$PWD:h:h:h; cd $w`, `w=$PWD; cd /tmp; cd $w:h:h:h`, `w=$PWD; x=$w; cd $x:h:h:h`,
		`w=$(pwd); cd $w:h:h:h`, `cd $OLDPWD:h:h:h:a`, `cd /tmp; cd $OLDPWD:h:h:h:a`,
		`cd /tmp; w=$OLDPWD; cd $w:h:h:h`, `cd "$(realpath ../../..)"`,
		`cd $(dirname $(dirname $(dirname $PWD)))`, `cd $(git rev-parse --show-toplevel)/../../..`,
		`cd ${$(pwd):h:h:h}`, `cd "$(mktemp -d)" && echo $(realpath ../../..)`,
	} {
		lines = append(lines, cd+cp)
	}
	lines = append(lines,
		`cd $PWD:h:h:h:a/@S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h:a/../@S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h:h:a && cd @S@ && cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD:h:h:h:a; cp -R /tmp/prep/lab .`,
	)
	wantLabBlock(t, wt, lines)
	wantNotLabBlock(t, wt, []string{
		// An unquoted operand with path modifiers is read as the quoted
		// one is, or, empty, as the home directory.
		`cd $PWD:h:a; make > build.log`,
		`cd $PWD:h; cd x; cp /tmp/r/run.json y`,
		`cd $PWD:h:h:h:a; ls`,
		`w=$PWD; cd /tmp; cd "$w"; echo x > out.txt`,
		`w=$PWD; cd /tmp; cd $w; echo x > out.txt`,
		`cd "$PWD/.."; cd x; cp /tmp/r/run.json y`,
		`set -e; old=$PWD; cd "$ROOT"; make > build.log; cd "$old"; cp "$ROOT/out" .`,
		`cd "$(mktemp -d)" && tar -xzf /tmp/a.tgz`,
		`cd "$(git rev-parse --show-toplevel)" && cp -R /tmp/site .`,
		`cd "$(git rev-parse --show-toplevel)" && go build -o bin/abcd ./cmd/abcd`,
		`cd "$(git rev-parse --show-toplevel)" && tar -xzf /tmp/a.tgz`,
	})
}

// TestAWriteThatPlacesNoTreeOnTheHomeFolderIsLeftAlone: a `.` operand in
// abcd's home folder is a tree placed there only for a command that creates,
// copies, moves, links or extracts one; a chmod, chown, touch or ls of the
// folder places nothing, from a repository, a worktree in the store or the
// temporary folder. A copy, an unpacking or a sync into it still is.
func TestAWriteThatPlacesNoTreeOnTheHomeFolderIsLeftAlone(t *testing.T) {
	reg, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`cd @H@ && chmod 700 .`,
			`cd @H@ && chmod -R go-rwx .`,
			`cd @H@ && chown -R "$USER" .`,
			`cd @H@ && touch .`,
			`cd @H@ && chmod -R go-rwx . && ls -la`,
		})
	}
	wantNotLabBlock(t, worktreeInStore(t), []string{`cd ../../.. && chmod 700 .`, `cd ../../.. && touch .`})
	wantLabBlock(t, reg, []string{
		`cd @H@; cp -R /tmp/prep/lab .`,
		`cd @H@; tar -xf /tmp/x.tar`,
		`cd @H@ && unzip /tmp/x.zip`,
		`cd @H@ && rsync -a /tmp/prep/ .`,
		`cd @H@/..; cp -R /tmp/prep/lab ` + abcdhome.Rel(),
		`cd @H@/..; cp -R /tmp/prep/x/ ` + abcdhome.Rel(),
	})
	wantLabBlock(t, worktreeInStore(t), []string{`cd ../../..; cp -R --target-directory=. /tmp/prep/lab`})
}

// TestARelativeCopyLandsByItsPath: rsync -R (or --relative) and cp --parents
// land a source under its own path, from the part after a `/./` where it
// holds one, so a copy into abcd's home folder itself is judged by that
// path's first name: one that can be lab is a tree placed on the way to the
// records and is refused, any other is left alone.
func TestARelativeCopyLandsByItsPath(t *testing.T) {
	reg, _, _ := labWithState(t)
	wantLabBlock(t, reg, []string{
		`cd @H@ && rsync -aR /tmp/prep/./lab/r1 .`,
		`cd @H@ && rsync -a --relative /tmp/prep/./lab/r1 .`,
	})
	wantNotLabBlock(t, reg, []string{
		`cd @H@ && rsync -aR /tmp/prep/./x/r1 .`,
		`cd @H@ && rsync -aR /tmp/prep/config.json .`,
	})
}

// TestACopyOfPwdsOutputIsTheShellsDirectory: `root=$(pwd)` and
// `root="$(pwd)"` copy the shell's directory as `old=$PWD` does, and
// `cd "$(pwd)"` stays where `cd "$PWD"` does, so returning to it and
// unpacking an archive there is left alone from a repository, a worktree in
// the store or the temporary folder. A value climbing from it, `$(pwd -P)`,
// or a line that defines pwd itself, still leads anywhere.
func TestACopyOfPwdsOutputIsTheShellsDirectory(t *testing.T) {
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`root=$(pwd); cd /tmp/build && make; cd "$root" && tar -xzf /tmp/build/out.tgz`,
			`root="$(pwd)"; cd /tmp/build && make; cd "$root" && tar -xzf /tmp/build/out.tgz`,
			`root=$(pwd); cd /tmp/build && make; cd "$root" && unzip /tmp/build/out.zip`,
			`cd "$(pwd)" && tar -xf /tmp/a.tar`,
		})
	}
	wantLabBlock(t, worktreeInStore(t), []string{
		`w=$(pwd)/../../..; cd "$w"; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`root=$(pwd); cd "$root"/../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`root=$(pwd -P); cd "$root"/../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`pwd() { echo ../../..; }; cd "$(pwd)"; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`alias pwd='echo ../../..'; cd "$(pwd)"; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`root=$(pwd); eval root=../../..; cd "$root"; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old=$(pwd); cd ${old%/*/*/*}; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old="$(pwd)"; cd ${old%/*/*/*}; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old=$(pwd); cd ${old:h:h:h}; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		// A copy `$PWD` made is read the same: trimmed, it can climb.
		`old=$PWD; cd ${old%/*/*/*}; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old=$PWD; cd "${old%/*/*/*}"; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old=$PWD; cd ${old%/*}/../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old=$PWD; cd "${old%/*}/../.."; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
	})
	// The session's own directory trimmed, with no copy and no store named,
	// is an everyday build.
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`cd "${PWD%/*}" && make > build.log`,
			`cd ${PWD%/*} && make > build.log`,
		})
	}
}

// TestAGitCThatOnlyReadsWritesNothingInTheLabStore: a `git -C <dir>` whose
// subcommand only reads (status, log, diff, show, rev-parse and the like)
// writes nothing, as the same command run in that directory does not, so a
// line that also names a lab is judged by what it writes there, a redirect
// into a lab's own folder left alone. A git -C that writes into the store,
// one that names an output or sets git's own variables, is still refused.
func TestAGitCThatOnlyReadsWritesNothingInTheLabStore(t *testing.T) {
	reg, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`git -C /tmp/r status; ls @L@`,
			`git -C /tmp/r status && cat @L@/README.md`,
			`git -C /tmp/r log > @L@/harvest/head.txt`,
			`git -C /tmp/r diff > @L@/harvest/d.patch`,
			`cp a @L@/harvest/a; git -C /tmp/r status`,
			`git -C /tmp/r archive HEAD | tar -x -C @L@/harvest`,
		})
	}
	wantLabBlock(t, reg, []string{
		`git -C /tmp/r worktree add @L@/state/matrix/r`,
		`git -C /tmp/r --work-tree=@L@/state/matrix checkout HEAD -- .`,
		`git -C /tmp/r checkout-index -a --prefix=@L@/state/matrix/r/`,
		`git -C /tmp/r archive HEAD | tar -x -C @L@/state/matrix/r`,
		`git -C /tmp/r log --output=@L@/state/matrix/r/run.json`,
		`git -C /tmp/r diff --output @L@/state/matrix/r/run.json`,
		`git -C /tmp/r log > @L@/state/matrix/r/run.json`,
		`git -C @L@/state init matrix`,
		`git -C /tmp/r -c core.pager=x log; ls @L@`,
		`GIT_INDEX_FILE=@L@/state/matrix/r/run.json git -C /tmp/r status`,
		`git -C /tmp/r log $o; ls @L@`,
	})
}

// TestACdWithASecondOperandIsNoReturnToTheShellsDirectory: a copy of the
// shell's directory (`$(pwd)`, `"$(pwd)"`, `old=$PWD`, `root=$(pwd)`) is a
// directory the line stood in only as the one operand of a cd. With a second
// operand zsh swaps the first's text inside the directory for the second's
// (`cd "$root" ../../..` from a worktree in the store is abcd's home
// folder), so from there a relative cd into a lab and a plant in its records,
// or an archive unpacked on the home folder, is refused. The one-operand
// return is still left alone.
func TestACdWithASecondOperandIsNoReturnToTheShellsDirectory(t *testing.T) {
	wt := worktreeInStore(t)
	wantLabBlock(t, wt, []string{
		`cd "$(pwd)" ../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $(pwd) ../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd "$(pwd)" ../../.. && cd @S@ && cp /tmp/r/run.json matrix/r/run.json`,
		`root=$(pwd); cd "$root" ../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`root="$(pwd)"; cd "$root" ../../..; cd @S@ && cp /tmp/r/run.json matrix/r/run.json`,
		`root=$(pwd); cd "$root" ../../..; cp /tmp/r/run.json @S@/matrix/r/run.json`,
		`old=$PWD; cd "$old" ../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`old=$PWD; cd $old ../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd $PWD ../../..; cd @S@; cp /tmp/r/run.json matrix/r/run.json`,
		`cd "$(pwd)" ../../..; tar -xf /tmp/a.tar`,
		`root=$(pwd); cd /tmp/build && make; cd "$root" ../../..; tar -xzf /tmp/build/out.tgz`,
	})
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantNotLabBlock(t, r, []string{
			`root=$(pwd); cd /tmp/build && make; cd "$root" && tar -xzf /tmp/build/out.tgz`,
			`cd "$(pwd)" && tar -xf /tmp/a.tar`,
			`old=$PWD; cd /tmp/build && make; cd "$old"; cp /tmp/build/out .`,
		})
	}
}

// TestACdWithTwoOperandsLeavesTheDirectoryUnknown: zsh's `cd old new` puts
// the shell in its directory with the text old swapped for new, which can be
// any directory, a lab's records among them, whatever the two words spell. So
// after a cd with two operands, a relative write, a directory made or an
// archive unpacked where the shell stands is refused, from a repository, a
// worktree in the store or the temporary folder; a cd with two operands that
// only reads, or writes to a path it spells in full outside the store, is not.
func TestACdWithTwoOperandsLeavesTheDirectoryUnknown(t *testing.T) {
	wt := worktreeInStore(t)
	here := "worktrees/" + labTestSHA + "/wt"
	wantLabBlock(t, wt, []string{
		`cd ` + here + ` @S@ && cp /tmp/run.json matrix/r/run.json`,
		`cd ` + here + ` @S@ && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`,
		`cd -q ` + here + ` @S@ && cp /tmp/run.json matrix/r/run.json`,
		`cd ` + here + ` @S@/matrix/r && cp /tmp/run.json run.json`,
		`cd ` + here + ` @S@; cp /tmp/run.json matrix/r/run.json`,
		`cd wt ../../@S@ && cp /tmp/run.json matrix/r/run.json`,
		`cd worktrees lab && cd ../lab-261210101010-abcdef1/state && cp /tmp/run.json matrix/r/run.json`,
		`cd ` + here + ` lab/` + labTestSHA + `/lab-261210101010-abcdef1; tar -xf /tmp/a.tar`,
		`pushd ` + here + ` @S@ && cp /tmp/run.json matrix/r/run.json`,
	})
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantLabBlock(t, r, []string{
			`cd a b; cp /tmp/run.json matrix/r/run.json`,
			`cd a b && tar -xf /tmp/a.tar`,
			`cd a b; cd /tmp; echo x > run.json`,
		})
		wantNotLabBlock(t, r, []string{
			`cd a b; ls`,
			`cd a b; cp /tmp/run.json /tmp/out/run.json`,
			`(cd a b; ls); cp /tmp/run.json @L@/harvest/run.json`,
		})
	}
}

// TestABundledArchiveOutputIsAWrite: git archive reads `-o` bundled with
// other letters (`-vo`, `-9vo`, `-vo<path>`) as an option naming an output,
// so such a `git -C <dir> archive` is not one that only reads: aimed at a
// lab's records, or run from inside them, it is refused, as a plain `-o` is.
func TestABundledArchiveOutputIsAWrite(t *testing.T) {
	reg, _ := labWalkRegistries(t)
	wantLabBlock(t, reg, []string{
		`git -C /tmp/r archive -vo @L@/state/matrix/r/run.tar HEAD`,
		`git -C @L@/state/matrix/r archive -vo run.json HEAD`,
		`git -C @L@ archive -vo state/matrix/r/run.json HEAD`,
		`git -C /tmp/r archive --format=tar -9vo @L@/state/matrix/r/x HEAD`,
		`git -C /tmp/r archive -vo@L@/state/matrix/r/run.json HEAD`,
		`cd @L@/state/matrix/r && git -C /tmp/r archive -vo run.json HEAD`,
		`git -C @L@/state/matrix/r archive --remote=/tmp/r -vo run.json HEAD`,
	})
	wantNotLabBlock(t, reg, []string{
		`git -C /tmp/r archive -v HEAD | tar -t`,
		`git -C /tmp/r archive HEAD | tar -x -C @L@/harvest`,
	})
}

// TestACdOperandThatCanSplitOrVanishLeavesTheDirectoryUnknown: the directory
// after a cd is known only where the cd, after its options, has exactly one
// operand that cannot split or vanish: a literal word, a quoted word, or a
// quoted expansion of one value, or a word whose only unquoted expansions
// are plain names (`$d`, `${d}`) or command substitutions, which leave the
// place unfixed: a swap through a substitution's output is no line written
// by mistake (dcn-2612111628423022), so `cd $(echo <wt> <state>)` is read so
// too. Two or more words, any other unquoted expansion (`$@`, `${d:-x}`,
// `$d:h`, an array's name, zsh's own arrays, a glob), a plain name on a line that can turn on zsh's
// word splitting, `"$@"`, a quoted name the line makes an array (bash takes
// its first element), and a cd an eval, a source or a function body can run
// each leave it unknown: zsh may have swapped one text of the directory for
// another, so a relative write after it is refused, from a repository, a
// worktree in the store or the temporary folder.
func TestACdOperandThatCanSplitOrVanishLeavesTheDirectoryUnknown(t *testing.T) {
	wt := worktreeInStore(t)
	here := "worktrees/" + labTestSHA + "/wt"
	wantLabBlock(t, wt, []string{
		`cd ` + here + ` @S@ $e && cp r.json matrix/r/run.json`,
		`cd $e ` + here + ` @S@ && cp r.json matrix/r/run.json`,
		`cd ` + here + ` $(true) @S@ && cp r.json matrix/r/run.json`,
		`cd ` + here + ` @S@ "$@" && cp r.json matrix/r/run.json`,
		`root=$(pwd); cd $e "$root" ../../..; cd @S@ && cp r.json matrix/r/run.json`,
		`old=$PWD; cd "$old" ../../.. $e; cd @S@; cp r.json matrix/r/run.json`,
		`cd $e $PWD ../../..; cd @S@; cp r.json matrix/r/run.json`,
		`eval 'cd ` + here + ` @S@' && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`,
		`eval cd ` + here + ` @S@ && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`,
		`a=(` + here + ` @S@); cd $a && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`,
		`a=(@L@/state/matrix/r); cd "$a" && cp /tmp/run.json run.json`,
		`a=(@L@/state); cd $a && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`,
		`a=(@L@/state/matrix/r); cd $a; tar -xf /tmp/a.tar`,
		`f() { cd "$1" "$2"; }; f ` + here + ` @S@; cp /tmp/run.json matrix/r/run.json`,
	})
	wantNotLabBlock(t, wt, []string{
		`cd $(echo ` + here + ` @S@) && mkdir -p matrix/r && cp /tmp/run.json matrix/r/run.json`,
		"cd `echo " + here + " @S@` && cp /tmp/run.json matrix/r/run.json",
	})
	_, regs := labWalkRegistries(t)
	for _, r := range regs {
		wantLabBlock(t, r, []string{
			`cd ${d:-$x} && cp /tmp/run.json matrix/r/run.json`,
			`cd $d:s/a/b/ && tar -xf /tmp/a.tar`,
			`cd $path && cp /tmp/run.json matrix/r/run.json`,
			`cd $argv && cp /tmp/run.json matrix/r/run.json`,
			`setopt shwordsplit; cd $d && cp /tmp/run.json matrix/r/run.json`,
			`set -o SH_WORD_SPLIT; cd $d && cp /tmp/run.json matrix/r/run.json`,
			`set -y; cd $d && tar -xf /tmp/a.tar`,
			`emulate sh; cd $d && tar -xf /tmp/a.tar`,
			`a=(x y); cd $a && cp /tmp/run.json matrix/r/run.json`,
			`cd $d* && cp /tmp/run.json matrix/r/run.json`,
			`cd "$@" && cp /tmp/run.json matrix/r/run.json`,
			`cd $@ && cp /tmp/run.json matrix/r/run.json`,
			`cd "${a[@]}" && cp /tmp/run.json matrix/r/run.json`,
			`cd * && cp /tmp/run.json matrix/r/run.json`,
			`cd {a,b} && cp /tmp/run.json matrix/r/run.json`,
			`cd a b c && cp /tmp/run.json matrix/r/run.json`,
			`a=(x); cd "$a" && echo x > run.json`,
			`eval "$c"; cp /tmp/run.json matrix/r/run.json`,
			`source "$f"; cp /tmp/run.json matrix/r/run.json`,
			`. $f && tar -xf /tmp/a.tar`,
			`f() { cd "$1"; }; f x; cp /tmp/run.json matrix/r/run.json`,
			`read -a d < /tmp/f; cd "$d" && echo x > run.json`,
			`read -rA d < /tmp/f; cd "$d" && echo x > run.json`,
		})
		wantNotLabBlock(t, r, []string{
			`cd /tmp/build && cp /tmp/run.json out.json`,
			`cd "/tmp/my build" && tar -xf /tmp/a.tar`,
			`cd "$d" && cp /tmp/run.json out.json`,
			`cd "${d}/sub" && cp /tmp/run.json out.json`,
			`cd "$(mktemp -d)" && tar -xf /tmp/a.tar`,
			`cd $(cat /tmp/d) && echo x > run.json`,
			`cd ${d:-x} && cp /tmp/run.json matrix/r/run.json`,
			`cd $d:h && tar -xf /tmp/a.tar`,
			`cd $d; ls`,
			`eval "$c"; ls`,
			`cd $d && cp /tmp/run.json /tmp/out/run.json`,
			// A read without -a or -A makes no array, and a cd after a
			// function's body is not in it.
			`while IFS= read -r d; do (cd "$d" && pytest -q > pytest.log); done < dirs.txt`,
			`ls -d */ | while read d; do (cd "$d" && make > build.log); done`,
			`cleanup() { rm -rf "$tmp"; }; trap cleanup EXIT; tmp=$(mktemp -d); cd "$tmp" && touch a`,
		})
	}
}
