package capture

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// iss-2609012043443066: a reading run without its commit marker is one the next
// ingest sweep may roll back, so an answer naming one of its items could be left
// pointing at nothing. The disposition writer refuses it.

// commitRun writes a run's commit marker, the record the ingest writes last.
func commitRun(t *testing.T, repo, run string) {
	t.Helper()
	writeFile(t, filepath.Join(repo, filepath.FromSlash(issueschema.ReadingsRecordDir), run, issueschema.RunRecordFileName),
		`{"run_id":"`+run+`"}`)
}

// ingestItem writes one item of run into the ledger and leaves the run without
// its commit marker.
func ingestItem(t *testing.T, repo, ir, run, position string) string {
	t.Helper()
	res, err := IngestReading(IngestReadingRequest{
		RepoRoot: repo, IssuesRoot: ir,
		Run: run, Manifest: "sha256:" + strings.Repeat("a", 64),
		Position: position, Regime: issueschema.ReadingRegime(position),
		Items: []ReadingItem{{Pattern: "a stated constraint", Body: bodyFor(position)}},
	})
	if err != nil {
		t.Fatalf("IngestReading: %v", err)
	}
	return res.Records[0].ID
}

const (
	committedRun   = "rdg-2612250000000001"
	uncommittedRun = "rdg-2612250000000002"
	committedWhy   = "the tension is one the record makes and the next reading will show again"
)

// requireUncommittedRefusal holds the refusal to its words: the run, the marker
// it lacks, and what to do next.
func requireUncommittedRefusal(t *testing.T, err error, run string) {
	t.Helper()
	if !errors.Is(err, ErrRequestRefused) {
		t.Fatalf("an answer naming an item of an uncommitted run: err = %v, want ErrRequestRefused", err)
	}
	for _, want := range []string{run, "not committed", issueschema.RunRecordFileName, "abcd reading ingest",
		"checkout that ran the ingest", "do not ingest again",
		"may be working in that checkout", "left half done", "cannot be answered"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal must say %q; got %v", want, err)
		}
	}
}

func TestDispositionRefusesAnUncommittedRun(t *testing.T) {
	for _, req := range []DispositionRequest{
		{State: issueschema.DispositionAccepted, Grounds: committedWhy},
		{State: issueschema.DispositionRejected, Grounds: committedWhy},
		{State: issueschema.DispositionHeld, ExitCondition: "the next reading returns it again"},
	} {
		t.Run(req.State, func(t *testing.T) {
			repo, ir := ledger(t)
			item := ingestItem(t, repo, ir, uncommittedRun, "detection")
			req.RepoRoot, req.IssuesRoot, req.Item = repo, ir, item

			_, err := Disposition(req)
			requireUncommittedRefusal(t, err, uncommittedRun)
			if got := dispositionFiles(t, ir); len(got) != 0 {
				t.Fatalf("a refused disposition wrote %v", got)
			}

			commitRun(t, repo, uncommittedRun)
			if _, err := Disposition(req); err != nil {
				t.Fatalf("the same answer once the run is committed: %v", err)
			}
		})
	}
}

// A --recurs citation names an item as much as the answered one is named.
func TestDispositionRefusesToCiteAnItemThatMayGo(t *testing.T) {
	repo, ir := ledger(t)
	answered := ingestItem(t, repo, ir, committedRun, "detection")
	commitRun(t, repo, committedRun)
	cited := ingestItem(t, repo, ir, uncommittedRun, "detection")

	req := DispositionRequest{RepoRoot: repo, IssuesRoot: ir, Item: answered,
		State: issueschema.DispositionAccepted, Grounds: committedWhy, Recurs: []string{cited}}
	_, err := Disposition(req)
	requireUncommittedRefusal(t, err, uncommittedRun)
	// The item refused is the one cited, so the words ask for its new id to be
	// cited: it is not the item to answer.
	if msg := err.Error(); !strings.Contains(msg, "cite the new id") || strings.Contains(msg, "answer the new id") {
		t.Errorf("a refused citation must ask for the new id to be cited, not answered; got %v", err)
	}

	absent := req
	absent.Recurs = []string{"rdi-2612250000000009"}
	if _, err := Disposition(absent); !errors.Is(err, ErrUnknownIssueID) {
		t.Fatalf("citing an item the ledger does not hold: err = %v, want ErrUnknownIssueID", err)
	}
	if got := dispositionFiles(t, ir); len(got) != 0 {
		t.Fatalf("a refused disposition wrote %v", got)
	}

	commitRun(t, repo, uncommittedRun)
	if _, err := Disposition(req); err != nil {
		t.Fatalf("the citation once its run is committed: %v", err)
	}
}

// An admission written beside a standing acceptance does not pass through the
// disposition writer, and it names the item too.
func TestAdmitRefusesAnUncommittedRun(t *testing.T) {
	for _, standing := range []bool{false, true} {
		name := "both records"
		if standing {
			name = "admission beside a standing acceptance"
		}
		t.Run(name, func(t *testing.T) {
			repo, ir := ledger(t)
			item := ingestItem(t, repo, ir, uncommittedRun, issueschema.PositionWidening)
			commitComparativeRun(t, repo, "rdg-2612250000000003", uncommittedRun)
			if standing {
				writeFile(t, filepath.Join(ir, issueschema.DispositionsDir, item, "dsp-2612250000000001.md"),
					"---\nschema_version: 1\nid: \"dsp-2612250000000001\"\nitem: \""+item+"\"\nstate: \"accepted\"\n"+
						"disposition_grounds: \""+committedWhy+"\"\n---\n\n")
			}
			_, err := Admit(AdmitRequest{RepoRoot: repo, IssuesRoot: ir, Item: item, Grounds: committedWhy})
			requireUncommittedRefusal(t, err, uncommittedRun)
			if _, err := os.Stat(filepath.Join(ir, issueschema.AdmissionsDir, uncommittedRun)); !os.IsNotExist(err) {
				entries, _ := os.ReadDir(filepath.Join(ir, issueschema.AdmissionsDir, uncommittedRun))
				if len(entries) != 0 {
					t.Fatalf("a refused admission wrote %v", entries)
				}
			}

			commitRun(t, repo, uncommittedRun)
			if _, err := Admit(AdmitRequest{RepoRoot: repo, IssuesRoot: ir, Item: item, Grounds: committedWhy}); err != nil {
				t.Fatalf("the same admission once the run is committed: %v", err)
			}
		})
	}
}

// linkAt makes at a link to target, with the folders above it.
func linkAt(t *testing.T, target, at string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, at); err != nil {
		t.Fatal(err)
	}
}

// Only a plain file that can be seen commits a run. A link or a directory at the
// marker's name commits nothing, nor does a marker that cannot be probed, and
// nor does one reached through a linked folder.
func TestDispositionRefusesAMarkerThatCommitsNothing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		plant func(t *testing.T, marker string)
	}{
		{"a link to a file", func(t *testing.T, marker string) {
			elsewhere := filepath.Join(t.TempDir(), "elsewhere.json")
			writeFile(t, elsewhere, "{}")
			linkAt(t, elsewhere, marker)
		}},
		{"a directory", func(t *testing.T, marker string) {
			if err := os.MkdirAll(marker, 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"a run folder that cannot be searched", func(t *testing.T, marker string) {
			if os.Geteuid() == 0 {
				t.Skip("root searches a folder whatever its mode says")
			}
			writeFile(t, marker, "{}")
			dir := filepath.Dir(marker)
			if err := os.Chmod(dir, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		}},
		{"a linked run folder", func(t *testing.T, marker string) {
			elsewhere := t.TempDir()
			writeFile(t, filepath.Join(elsewhere, issueschema.RunRecordFileName), "{}")
			linkAt(t, elsewhere, filepath.Dir(marker))
		}},
		{"a linked readings folder", func(t *testing.T, marker string) {
			elsewhere := t.TempDir()
			writeFile(t, filepath.Join(elsewhere, uncommittedRun, issueschema.RunRecordFileName), "{}")
			linkAt(t, elsewhere, filepath.Dir(filepath.Dir(marker)))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo, ir := ledger(t)
			item := ingestItem(t, repo, ir, uncommittedRun, "detection")
			tc.plant(t, filepath.Join(repo, filepath.FromSlash(issueschema.ReadingsRecordDir),
				uncommittedRun, issueschema.RunRecordFileName))

			_, err := Disposition(DispositionRequest{RepoRoot: repo, IssuesRoot: ir, Item: item,
				State: issueschema.DispositionAccepted, Grounds: committedWhy})
			if !errors.Is(err, ErrPathUnsafe) {
				t.Fatalf("the answer must be refused as unsafe; err = %v", err)
			}
			if got := dispositionFiles(t, ir); len(got) != 0 {
				t.Fatalf("a refused disposition wrote %v", got)
			}
		})
	}
}
