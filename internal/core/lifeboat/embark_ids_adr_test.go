package lifeboat

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// A decision's number that another file holds is reported, naming both files,
// and the unpacking goes on: nearly every project has a 0001, and two ADRs of
// one day's date share a number too.
func TestEmbarkReportsASharedDecisionNumber(t *testing.T) {
	const adrs = ".abcd/development/decisions/adrs/"
	packed := packSource(t, embarkableSourceFixture(t))
	for _, row := range []struct {
		name, id, held, declares, added, lands, other string
	}{
		{name: "0001 beside another 0001", id: "adr-1", held: adrs + "0001-other.md",
			lands: adrs + "0001-record-architecture-decisions.md", other: adrs + "0001-other.md"},
		{name: "a subfolder", id: "adr-2", held: adrs + "old/0002-other.md",
			lands: adrs + "0002-single-binary.md", other: adrs + "old/0002-other.md"},
		{name: "by its frontmatter", id: "adr-2", held: adrs + "0099-other.md", declares: "adr-2",
			lands: adrs + "0002-single-binary.md", other: adrs + "0099-other.md"},
		{name: "twice in the lifeboat", id: "adr-1", added: "docs/adrs/0001-zz.md",
			lands: adrs + "0001-zz.md", other: "0001-record-architecture-decisions.md"},
		{name: "one day's date into an empty target", id: "adr-20200926", added: "docs/adrs/20200926-a.md docs/adrs/20200926-b.md",
			lands: adrs + "20200926-b.md", other: "20200926-a.md"},
	} {
		t.Run(row.name, func(t *testing.T) {
			lifeboat := filepath.Join(t.TempDir(), "lifeboat")
			copyTree(t, packed, lifeboat)
			for _, rel := range strings.Fields(row.added) {
				mustWrite(t, filepath.Join(lifeboat, filepath.FromSlash(rel)), []byte("# "+path.Base(rel)+"\n"))
			}
			reseal(t, lifeboat)
			target := t.TempDir()
			if row.held != "" {
				mustWrite(t, filepath.Join(target, filepath.FromSlash(row.held)), idRecord(row.declares))
			}

			plan, err := EmbarkProbe(lifeboat, target)
			if err != nil || len(plan.Conflicts) != 0 {
				t.Fatalf("EmbarkProbe: err %v, conflicts %+v", err, plan.Conflicts)
			}
			if len(plan.SharedIDs) != 1 || plan.SharedIDs[0].Path != row.lands {
				t.Fatalf("shared = %+v, want one for %s", plan.SharedIDs, row.lands)
			}
			raw, err := json.Marshal(plan)
			if err != nil || !strings.Contains(string(raw), `"shared_ids"`) {
				t.Errorf("--json does not carry shared_ids: %v", err)
			}
			res, err := EmbarkFrom(lifeboat, target)
			if err != nil {
				t.Fatalf("EmbarkFrom: %v (%+v)", err, res.Conflicts)
			}
			if _, err := os.Stat(filepath.Join(target, filepath.FromSlash(row.lands))); err != nil {
				t.Errorf("%s did not land: %v", row.lands, err)
			}
			for name, out := range map[string]string{"probe": plan.Render(), "from": res.Render()} {
				for _, want := range []string{row.id, row.lands, row.other} {
					if !strings.Contains(out, want) {
						t.Errorf("%s render does not name %q:\n%s", name, want, out)
					}
				}
			}
			if len(res.SharedIDs) != 1 {
				t.Errorf("from result shared = %+v, want one", res.SharedIDs)
			}
		})
	}
}

// An id abcd minted for a decision carries the moment and four random digits,
// so two records never share one by chance: it stops the unpacking.
func TestEmbarkStopsAtAMintedDecisionID(t *testing.T) {
	const (
		adrs   = ".abcd/development/decisions/adrs/"
		id     = "adr-2609012206053814"
		minted = "docs/adrs/2609012206053814-minted.md"
	)
	packed := packSource(t, embarkableSourceFixture(t))
	for _, row := range []struct {
		name, held, declares, added string
	}{
		{name: "under another name in the target", held: adrs + "2609012206053814-other.md", added: minted},
		{name: "declared by another file of the target", held: adrs + "0099-other.md", declares: id, added: minted},
		{name: "twice in the lifeboat", added: minted + " docs/adrs/2609012206053814-zz.md"},
	} {
		t.Run(row.name, func(t *testing.T) {
			lifeboat := filepath.Join(t.TempDir(), "lifeboat")
			copyTree(t, packed, lifeboat)
			for _, rel := range strings.Fields(row.added) {
				mustWrite(t, filepath.Join(lifeboat, filepath.FromSlash(rel)), []byte("# "+path.Base(rel)+"\n"))
			}
			reseal(t, lifeboat)
			target := t.TempDir()
			if row.held != "" {
				mustWrite(t, filepath.Join(target, filepath.FromSlash(row.held)), idRecord(row.declares))
			}
			before := contentFingerprint(t, target)

			plan, err := EmbarkProbe(lifeboat, target)
			if err != nil {
				t.Fatalf("EmbarkProbe: %v", err)
			}
			if cf := idConflictOf(t, plan); !strings.Contains(cf.Detail, id) {
				t.Errorf("detail %q does not name %s", cf.Detail, id)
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
