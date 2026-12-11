package guard

import (
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestASettingsWriteThroughAHomeTheLineSetsIsRefused: where a word of the
// line sets HOME (a prefix, export, env, an assignment read back, in a
// shell's payload, eval or a function), $HOME is a word the line does not
// fix, so a write under it on a line that names the settings file is
// refused.
func TestASettingsWriteThroughAHomeTheLineSetsIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	h := abcdhome.Path(files.home)
	for _, cmd := range []string{
		`HOME=` + h + ` sh -c 'cp /tmp/c $HOME/config.json'`,
		`HOME=` + h + ` sh -c 'cp /tmp/c $HOME/con''fig.json'`,
		`export HOME=` + h + `; sh -c 'cp /tmp/c $HOME/config.json'`,
		`HOME=` + h + `; export HOME; bash -c 'cp /tmp/c $HOME/config.json'`,
		`env HOME=` + h + ` sh -c 'cp /tmp/c $HOME/config.json'`,
		`HOME=` + h + ` eval 'cp /tmp/c $HOME/config.json'`,
		`f() { cp /tmp/c $HOME/config.json; }; HOME=` + h + ` f`,
		`X=` + h + `; HOME=$X sh -c 'cp /tmp/c $HOME/config.json'`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != facilitatorStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, facilitatorStoreEntryID)
		}
	}
}

// TestTheSettingsFileReadsAHomeWordAsUnfixed: the settings file's rule reads
// $HOME, however HOME is spelled or set on the line, as a word the line does
// not fix, as it did before the lab store's rule came: a write under it named
// for the file, or on a line that names the file, is refused, a copy of the
// file out to $HOME/notes.txt included.
func TestTheSettingsFileReadsAHomeWordAsUnfixed(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	h := abcdhome.Path(files.home)
	for _, cmd := range []string{
		`env HO''ME=` + h + ` sh -c 'cp /tmp/c $HOME/config.json'`,
		`export "HO"ME=` + h + `; sh -c 'cp /tmp/c $HOME/config.json'`,
		`printf -v HO''ME %s ` + h + `; cp /tmp/c $HOME/config.json`,
		`: HOME; cp /tmp/c $HOME/` + abcdhome.Rel() + `/config.json`,
		`cp ` + h + `/config.json $HOME/notes.txt`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != facilitatorStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, facilitatorStoreEntryID)
		}
	}
}

// TestAFindThatMovesWhatItFindsIsNotAWriteToTheSettingsFile: a find whose
// clause runs mv takes away what it finds below where it starts; on a line
// that only reads the settings file, it is not a write to it.
func TestAFindThatMovesWhatItFindsIsNotAWriteToTheSettingsFile(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	h := abcdhome.Path(files.home)
	for _, cmd := range []string{
		`jq .facilitator ` + h + `/config.json; find /tmp/build -name '*.o' -exec mv {} /tmp/objs \;`,
		`find /tmp/y -name '*.log' -exec mv {} /tmp/z \; ; cat ` + h + `/config.json`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want it allowed", cmd, d.Verdict, d.EntryID, err)
		}
	}
}
