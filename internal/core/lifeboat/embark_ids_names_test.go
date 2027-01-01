package lifeboat

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// Every id a record's readers take from it counts: its name's and the one its
// frontmatter declares, for each name the family's store or the record
// resolver reads. Each one held is named.
func TestEmbarkCountsEveryIDTheReadersTake(t *testing.T) {
	const (
		intents   = ".abcd/development/intents/"
		specs     = ".abcd/development/specs/"
		issues    = ".abcd/work/issues/"
		decisions = ".abcd/work/decisions/"
		dcn       = "dcn-2609150000000001"
	)
	packed := packSource(t, embarkableSourceFixture(t))
	for _, row := range []struct {
		name  string
		added map[string]string // lifeboat file -> the id it declares
		held  map[string]string // target file -> the id it declares
		path  string            // the incoming record refused
		names []string          // what its detail names
	}{
		{name: "intent named zero, into the target",
			added: map[string]string{"rescue/intents/drafts/itd-0-x.md": "itd-1"},
			held:  map[string]string{intents + "planned/itd-1-held.md": "itd-1"},
			path:  intents + "drafts/itd-0-x.md", names: []string{"itd-1", "itd-1-held.md"}},
		{name: "intent named zero, in the target",
			held: map[string]string{intents + "drafts/itd-0-x.md": "itd-2"},
			path: intents + "planned/itd-2-beta.md", names: []string{"itd-2", "itd-0-x.md"}},
		{name: "intent named zero, twice in the lifeboat",
			added: map[string]string{"rescue/intents/drafts/itd-0-x.md": "itd-1"},
			path:  intents + "drafts/itd-1-alpha.md", names: []string{"itd-1", "itd-0-x.md"}},
		{name: "spec named zero, into the target",
			added: map[string]string{"rescue/specs/open/spc-000-x.md": "spc-2"},
			held:  map[string]string{specs + "closed/spc-2-held.md": "spc-2"},
			path:  specs + "open/spc-000-x.md", names: []string{"spc-2", "spc-2-held.md"}},
		{name: "spec named zero, in the target",
			held: map[string]string{specs + "open/spc-0-x.md": "spc-1"},
			path: specs + "open/spc-1-alpha.md", names: []string{"spc-1", "spc-0-x.md"}},
		{name: "spec named zero, twice in the lifeboat",
			added: map[string]string{"rescue/specs/open/spc-000-x.md": "spc-1"},
			path:  specs + "open/spc-1-alpha.md", names: []string{"spc-1", "spc-000-x.md"}},
		{name: "spec without a slug",
			held: map[string]string{specs + "closed/spc-1.md": ""},
			path: specs + "open/spc-1-alpha.md", names: []string{"spc-1", "closed/spc-1.md"}},
		{name: "decision record with a doubled hyphen",
			held: map[string]string{decisions + dcn + "-a--b.md": ""},
			path: decisions + dcn + "-no-wiki.md", names: []string{dcn, "-a--b.md"}},
		{name: "decision record with a trailing hyphen",
			held: map[string]string{decisions + dcn + "-a-.md": ""},
			path: decisions + dcn + "-no-wiki.md", names: []string{dcn, "-a-.md"}},
		{name: "issue zero twice in the lifeboat",
			added: map[string]string{"activity/issues/open/iss-0-a.md": "", "activity/issues/resolved/iss-0-b.md": ""},
			path:  issues + "resolved/iss-0-b.md", names: []string{"iss-0", "iss-0-a.md"}},
		{name: "issue name only some ledger readers take, in the target",
			held: map[string]string{issues + "resolved/iss-1-A.md": ""},
			path: issues + "open/iss-1-open-thing.md", names: []string{"iss-1", "resolved/iss-1-A.md"}},
		{name: "issue name only some ledger readers take, twice in the lifeboat",
			added: map[string]string{"activity/issues/resolved/iss-1-A.md": ""},
			path:  issues + "resolved/iss-1-A.md", names: []string{"iss-1", "iss-1-open-thing.md"}},
		{name: "both ids of one record",
			added: map[string]string{"rescue/intents/drafts/itd-5-x.md": "itd-6"},
			held:  map[string]string{intents + "drafts/itd-5-held.md": "itd-5", intents + "drafts/itd-6-held.md": "itd-6"},
			path:  intents + "drafts/itd-5-x.md", names: []string{"itd-5", "itd-5-held.md", "itd-6", "itd-6-held.md"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			lifeboat := filepath.Join(t.TempDir(), "lifeboat")
			copyTree(t, packed, lifeboat)
			for rel, id := range row.added {
				mustWrite(t, filepath.Join(lifeboat, filepath.FromSlash(rel)), idRecord(id))
			}
			reseal(t, lifeboat)
			target := t.TempDir()
			for rel, id := range row.held {
				mustWrite(t, filepath.Join(target, filepath.FromSlash(rel)), idRecord(id))
			}
			before := contentFingerprint(t, target)

			plan, err := EmbarkProbe(lifeboat, target)
			if err != nil {
				t.Fatalf("EmbarkProbe: %v", err)
			}
			var detail string
			for _, c := range plan.Conflicts {
				if c.Path == row.path && c.Kind == ConflictDuplicateID {
					detail = c.Detail
				}
			}
			for _, want := range row.names {
				if !strings.Contains(detail, want) {
					t.Errorf("detail for %s = %q, want it to name %q (conflicts %+v)", row.path, detail, want, plan.Conflicts)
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
