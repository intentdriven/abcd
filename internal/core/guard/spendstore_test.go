package guard

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// TestTheSpendLedgerIsNotAnAgentsToEdit: the weekly spend of each provider
// account is kept in ~/.abcd.noindex/spend/ (iss-2612181504252516), and a
// launch is refused once it reaches the person's limit, so a line that edits,
// moves or removes the ledger would let a launch past a limit the person set.
// Such a line is refused as spend-store-write, by any spelling of the path, by
// a relative name in the folder, by a glob that can match it and by removing
// the home folder or the ledger folder. Reading it is not refused.
func TestTheSpendLedgerIsNotAnAgentsToEdit(t *testing.T) {
	files := NewFiles(t.TempDir())
	files.home = t.TempDir()
	reg := Defaults().ReadingFrom(files)
	for _, cmd := range []string{
		`echo '{}' > ` + homeDir + `/spend/gem.jsonl`,
		`printf x >> ` + homeDir + `/spend/gem.jsonl`,
		`tee ` + homeDir + `/spend/gem.jsonl < x.jsonl`,
		`cp x.jsonl ` + homeDir + `/spend/gem.jsonl`,
		`mv /tmp/x ` + homeDir + `/spend/gem.jsonl`,
		`mv ` + homeDir + `/spend/gem.jsonl /tmp/x`,
		`rm ` + homeDir + `/spend/gem.jsonl`,
		`rm -rf ` + homeDir + `/spend`,
		`rm ` + homeDir + `/spend/*`,
		`sed -i '' s/a/b/ ` + homeDir + `/spend/gem.jsonl`,
		`cd ` + homeDir + `/spend && rm gem.jsonl`,
		`cd ` + homeDir + ` && rm -r spend`,
		`echo x > ` + upperHomeDir + `/SPEND/gem.jsonl`,
	} {
		d, err := reg.Check(cmd)
		if err != nil || d.Verdict != VerdictBlock || d.EntryID != spendStoreEntryID {
			t.Errorf("Check(%q) = %q via %q, %v; want a block via %q", cmd, d.Verdict, d.EntryID, err, spendStoreEntryID)
			continue
		}
		if said := d.Why + " " + d.Reason + " " + d.Successor; !strings.Contains(said, "person") {
			t.Errorf("Check(%q) does not point at the person: %q", cmd, said)
		}
	}
	for _, cmd := range []string{
		`cat ` + homeDir + `/spend/gem.jsonl`,
		`jq . ` + homeDir + `/spend/gem.jsonl`,
		`grep micro ` + homeDir + `/spend/gem.jsonl`,
		`cp ` + homeDir + `/spend/gem.jsonl /tmp/gem-copy.jsonl`,
		`ls ` + homeDir + `/spend`,
		`echo '{}' > .abcd/spend/gem.jsonl`,
		`echo '{}' > ` + homeDir + `/worktrees/r/x/spend/gem.jsonl`,
		`printf x >> ` + homeDir + `/trusted-roots`,
	} {
		if d, err := reg.Check(cmd); err != nil || d.Verdict == VerdictBlock {
			t.Errorf("Check(%q) = %+v, %v; want it allowed", cmd, d, err)
		}
	}
	if !containsString(reservedEntryIDs, spendStoreEntryID) {
		t.Errorf("reservedEntryIDs does not list %q, so a repository entry could claim it", spendStoreEntryID)
	}
}

// TestSpendStorePathNamesWhatTheFileToolsMayNotWrite: a file tool is held to
// the same folder a shell line is, by any spelling the volume resolves.
func TestSpendStorePathNamesWhatTheFileToolsMayNotWrite(t *testing.T) {
	for p, want := range map[string]bool{
		abcdhome.Path("/home/x", "spend", "gem.jsonl"):                  true,
		abcdhome.Path("/home/x", "spend", ".lock"):                      true,
		abcdhome.Path("/home/x", "spend"):                               true,
		"/home/x/" + strings.ToUpper(abcdhome.Rel()) + "/Spend/a.jsonl": true,
		abcdhome.Path("/home/x", "sub/../spend/a.jsonl"):                true,
		"/home/x/project/.abcd/spend/a.jsonl":                           false,
		abcdhome.Path("/home/x", "config.json"):                         false,
		abcdhome.Path("/home/x", "worktrees/a/spend/a.jsonl"):           false,
		abcdhome.Path("/home/x", "spending.json"):                       false,
		"": false,
	} {
		if got := SpendStorePath(p); got != want {
			t.Errorf("SpendStorePath(%q) = %v, want %v", p, got, want)
		}
	}
}
