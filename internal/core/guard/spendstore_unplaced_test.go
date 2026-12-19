package guard

import "testing"

// homeBroken is the home folder's display name with its last letter split by a
// backslash, put in a bracket glob, or put in a brace expansion with nothing
// beside it: spellings the shell reads as the folder itself.
func homeBroken(kind string) string {
	n := len(homeDir) - 1
	switch kind {
	case "backslash":
		return homeDir[:n] + `\` + homeDir[n:]
	case "glob":
		return homeDir[:n] + "[" + homeDir[n:] + "]"
	case "quote":
		return homeDir[:n] + "''" + homeDir[n:]
	case "dquote":
		return homeDir[:n] + `""` + homeDir[n:]
	}
	return homeDir[:n] + "{" + homeDir[n:] + ",}"
}

// A write whose target the line does not place (a glob, a variable, a loop's
// name, a command's output) into the spend ledger's folder is refused as the
// placed ones are; a copy out of the ledger and a variable the line does not
// bind to it are not (iss-2612181504252516, round four).

func TestAnUnplacedWriteIntoTheSpendLedgerIsRefused(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	h := homeDir
	for _, cmd := range []string{
		`truncate -s 0 ` + h + `/spend/*.jsonl`,
		`sed -i '' d ` + h + `/spend/*.jsonl`,
		`tee ` + h + `/spend/*.jsonl < /dev/null`,
		`D=` + h + `/spend; : > "$D/gem.jsonl"`,
		`for f in ` + h + `/spend/*; do : > "$f"; done`,
		`: > ` + homeBroken("glob") + `/spend/gem.jsonl`,
		`ls ` + h + `/spend/*.jsonl | while read -r f; do : > "$f"; done`,
		`d=$(dirname ` + h + `/spend/gem.jsonl); : > "$d/gem.jsonl"`,
		`find ` + h + `/spend -name '*.jsonl' -exec truncate -s 0 {} +`,
		`find ` + h + `/spend -delete`,
		`cd ` + h + `/spend && : > gem.jsonl`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want a block", cmd, d.Verdict, d.EntryID, err)
		}
	}
	for _, cmd := range []string{
		`cp ` + h + `/spend/g.jsonl "$DEST"`,
		`for f in a b; do : > "$f"; done`,
		`D=/tmp/out; : > "$D/gem.jsonl"`,
		`find ` + h + `/spend -name '*.jsonl' -print`,
		`ls ` + h + `/spend/*.jsonl | while read -r f; do cat "$f"; done`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("Check(%q) = %q via %q, %v; want it allowed", cmd, d.Verdict, d.EntryID, err)
		}
	}
}

// A name built from parts the shell puts together (a variable, an ANSI-C
// quote, a brace expansion) reaches the same file, for the spend ledger and
// for the settings file the weekly limit is kept in. The settings half is
// older than the ledger's.
func TestANameBuiltFromPartsIsReadForTheLedgerAndTheSettingsFile(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	for entry, leaf := range map[string]string{spendStoreEntryID: `spend/gem.jsonl`, facilitatorStoreEntryID: `config.json`} {
		for _, cmd := range []string{
			`a=.abcd.noin; : > ~/${a}dex/` + leaf,
			`: > ~/$'\x2e'abcd.noindex/` + leaf,
			`rm -f ` + homeBroken("brace") + `/` + leaf,
		} {
			d, err := reg.Check(cmd)
			if err != nil || d.Verdict != VerdictBlock || d.EntryID != entry {
				t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, entry)
			}
		}
	}
	// The settings file's own name spelled with a glob.
	for _, cmd := range []string{
		`cp x ` + homeDir + `/config.jso[n]`,
		`cp x ` + homeDir + `/config.js?n`,
		`cp x ` + homeDir + `/conf*.json`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != facilitatorStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, facilitatorStoreEntryID)
		}
	}
}
