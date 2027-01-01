package lifeboat

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// idRecord is a record whose frontmatter declares id, or a bare body where id
// is empty.
func idRecord(id string) []byte {
	if id == "" {
		return []byte("# another record\n")
	}
	return []byte("---\nid: " + id + "\nslug: other\n---\n# another record\n")
}

// idConflictOf returns the plan's one conflict, which must be a duplicate id.
func idConflictOf(t *testing.T, plan EmbarkPlan) Conflict {
	t.Helper()
	if len(plan.Conflicts) != 1 || plan.Conflicts[0].Kind != ConflictDuplicateID {
		t.Fatalf("conflicts = %+v, want one %s", plan.Conflicts, ConflictDuplicateID)
	}
	return plan.Conflicts[0]
}

// An incoming record whose id the target holds under another path refuses the
// whole write, in every record family and status folder, and the probe names
// the id and both files.
func TestEmbarkRefusesAnIDTheTargetHolds(t *testing.T) {
	const (
		adrs      = ".abcd/development/decisions/adrs/"
		issues    = ".abcd/work/issues/"
		intents   = ".abcd/development/intents/"
		specs     = ".abcd/development/specs/"
		decisions = ".abcd/work/decisions/"
	)
	lifeboat := packSource(t, embarkableSourceFixture(t))
	for _, row := range []struct {
		name, id, held, declares, incoming string
	}{
		{"adr", "adr-1", adrs + "0001-other.md", "", adrs + "0001-record-architecture-decisions.md"},
		{"adr in a subfolder", "adr-2", adrs + "old/0002-other.md", "", adrs + "0002-single-binary.md"},
		{"adr by its frontmatter", "adr-2", adrs + "0099-other.md", "adr-2", adrs + "0002-single-binary.md"},
		{"issue now resolved", "iss-1", issues + "resolved/iss-1-open-thing.md", "", issues + "open/iss-1-open-thing.md"},
		{"issue now wontfix", "iss-2", issues + "wontfix/iss-2-other.md", "", issues + "resolved/iss-2-resolved-thing.md"},
		{"issue now open", "iss-3", issues + "open/iss-3-other.md", "", issues + "wontfix/iss-3-wont-thing.md"},
		{"issue zero-padded", "iss-1", issues + "open/iss-001-other.md", "", issues + "open/iss-1-open-thing.md"},
		{"intent shipped", "itd-1", intents + "shipped/itd-1-alpha.md", "itd-1", intents + "drafts/itd-1-alpha.md"},
		{"intent discipline", "itd-2", intents + "disciplines/itd-2-other.md", "itd-2", intents + "planned/itd-2-beta.md"},
		{"intent superseded", "itd-3", intents + "superseded/itd-3-other.md", "itd-3", intents + "shipped/itd-3-gamma.md"},
		{"intent draft", "itd-4", intents + "drafts/itd-4-other.md", "itd-4", intents + "superseded/itd-4-delta.md"},
		{"intent planned", "itd-1", intents + "planned/itd-1-Other.md", "", intents + "drafts/itd-1-alpha.md"},
		{"intent by its frontmatter", "itd-2", intents + "drafts/itd-900-other.md", "itd-2", intents + "planned/itd-2-beta.md"},
		{"spec closed", "spc-1", specs + "closed/spc-1-alpha.md", "spc-1", specs + "open/spc-1-alpha.md"},
		{"spec open", "spc-2", specs + "open/spc-2-other.md", "spc-2", specs + "closed/spc-2-beta.md"},
		{"spec by its frontmatter", "spc-1", specs + "open/spc-900-other.md", "spc-001", specs + "open/spc-1-alpha.md"},
		{"decision record", "dcn-2609150000000001", decisions + "dcn-2609150000000001-other.md", "", decisions + "dcn-2609150000000001-no-wiki.md"},
	} {
		t.Run(row.name, func(t *testing.T) {
			target := t.TempDir()
			mustWrite(t, filepath.Join(target, filepath.FromSlash(row.held)), idRecord(row.declares))
			before := contentFingerprint(t, target)

			plan, err := EmbarkProbe(lifeboat, target)
			if err != nil {
				t.Fatalf("EmbarkProbe: %v", err)
			}
			cf := idConflictOf(t, plan)
			if cf.Path != row.incoming {
				t.Errorf("conflict path = %q, want %q", cf.Path, row.incoming)
			}
			for _, p := range plan.Planned {
				if p.TargetPath == row.incoming {
					t.Errorf("the conflicting record is still planned: %+v", p)
				}
			}
			for _, want := range []string{row.id, row.held, row.incoming} {
				if out := plan.Render(); !strings.Contains(out, want) {
					t.Errorf("probe render does not name %q:\n%s", want, out)
				}
			}
			res, err := EmbarkFrom(lifeboat, target)
			if !errors.Is(err, ErrEmbarkConflicts) || res.Written != 0 {
				t.Fatalf("EmbarkFrom = written %d, err %v; want the conflict refusal", res.Written, err)
			}
			if contentFingerprint(t, target) != before {
				t.Error("the refused embark wrote into the target")
			}
		})
	}
}

// A lifeboat carrying one id twice refuses the whole write, in every record
// family, and the probe names the id and both files.
func TestEmbarkRefusesAnIDTheLifeboatCarriesTwice(t *testing.T) {
	packed := packSource(t, embarkableSourceFixture(t))
	for _, row := range []struct {
		name, id, second, declares, first string
	}{
		{"adr", "adr-1", "docs/adrs/0001-zz.md", "", "docs/adrs/0001-record-architecture-decisions.md"},
		{"issue in two folders", "iss-1", "activity/issues/resolved/iss-1-open-thing.md", "", "activity/issues/open/iss-1-open-thing.md"},
		{"intent in two buckets", "itd-1", "rescue/intents/planned/itd-1-zz.md", "itd-1", "rescue/intents/drafts/itd-1-alpha.md"},
		{"intent by its frontmatter", "itd-2", "rescue/intents/superseded/itd-900-zz.md", "itd-2", "rescue/intents/planned/itd-2-beta.md"},
		{"spec in two folders", "spc-2", "rescue/specs/open/spc-2-zz.md", "spc-2", "rescue/specs/closed/spc-2-beta.md"},
		{"decision record", "dcn-2609150000000001", "rescue/decisions/dcn-2609150000000001-zz.md", "", "rescue/decisions/dcn-2609150000000001-no-wiki.md"},
	} {
		t.Run(row.name, func(t *testing.T) {
			lifeboat := filepath.Join(t.TempDir(), "lifeboat")
			copyTree(t, packed, lifeboat)
			mustWrite(t, filepath.Join(lifeboat, filepath.FromSlash(row.second)), idRecord(row.declares))
			reseal(t, lifeboat)
			target := t.TempDir()
			before := contentFingerprint(t, target)

			plan, err := EmbarkProbe(lifeboat, target)
			if err != nil {
				t.Fatalf("EmbarkProbe: %v", err)
			}
			idConflictOf(t, plan)
			out := plan.Render()
			for _, want := range []string{row.id, path.Base(row.first), path.Base(row.second)} {
				if !strings.Contains(out, want) {
					t.Errorf("probe render does not name %q:\n%s", want, out)
				}
			}
			if _, err := EmbarkFrom(lifeboat, target); !errors.Is(err, ErrEmbarkConflicts) {
				t.Fatalf("EmbarkFrom = %v, want the conflict refusal", err)
			}
			if contentFingerprint(t, target) != before {
				t.Error("the refused embark wrote into the target")
			}
		})
	}
}

// A record the target already holds byte for byte is left alone, whatever else
// claims its id there.
func TestEmbarkAgainOverHeldRecordsIsNoConflict(t *testing.T) {
	lifeboat := packSource(t, embarkableSourceFixture(t))
	target := t.TempDir()
	if _, err := EmbarkFrom(lifeboat, target); err != nil {
		t.Fatalf("EmbarkFrom: %v", err)
	}
	mustWrite(t, filepath.Join(target, ".abcd/work/issues/resolved/iss-1-other.md"), idRecord(""))
	before := contentFingerprint(t, target)
	res, err := EmbarkFrom(lifeboat, target)
	if err != nil {
		t.Fatalf("second EmbarkFrom: %v (conflicts %+v)", err, res.Conflicts)
	}
	if res.Written != 0 || res.Unchanged == 0 {
		t.Errorf("second embark wrote %d, unchanged %d", res.Written, res.Unchanged)
	}
	if contentFingerprint(t, target) != before {
		t.Error("the second embark changed the target")
	}
}

// A status folder that cannot be listed leaves no id provably free, so the
// probe and the write both stop there.
func TestEmbarkStopsAtAStatusFolderItCannotList(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode-0 folder still lists")
	}
	lifeboat := packSource(t, embarkableSourceFixture(t))
	target := t.TempDir()
	folder := filepath.Join(target, ".abcd/work/issues/resolved")
	mustWrite(t, filepath.Join(folder, "iss-900-other.md"), idRecord(""))
	// Write and search but no read: a record could still be created there.
	if err := os.Chmod(folder, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })

	if _, err := EmbarkProbe(lifeboat, target); err == nil || !strings.Contains(err.Error(), "issues/resolved") {
		t.Errorf("EmbarkProbe = %v, want an error naming the folder", err)
	}
	if res, err := EmbarkFrom(lifeboat, target); err == nil || res.Written != 0 {
		t.Errorf("EmbarkFrom = written %d, err %v; want an error and nothing written", res.Written, err)
	}
}

// A record that takes a planned id between the plan and the write refuses the
// write when it is judged again under the locks.
func TestEmbarkRejudgesIDsBeforeItWrites(t *testing.T) {
	lifeboat := packSource(t, embarkableSourceFixture(t))
	target := t.TempDir()
	late := filepath.Join(target, ".abcd/work/issues/resolved/iss-1-open-thing.md")
	t.Cleanup(func() { afterEmbarkPlan = nil })
	afterEmbarkPlan = func() { mustWrite(t, late, idRecord("")) }

	res, err := EmbarkFrom(lifeboat, target)
	if !errors.Is(err, ErrEmbarkConflicts) {
		t.Fatalf("EmbarkFrom = %v, want the conflict refusal", err)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0].Kind != ConflictDuplicateID {
		t.Fatalf("conflicts = %+v, want one %s", res.Conflicts, ConflictDuplicateID)
	}
	if files := targetFiles(t, target); len(files) != 1 {
		t.Errorf("the refused embark left %v", files)
	}
}
