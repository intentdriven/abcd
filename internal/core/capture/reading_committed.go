package capture

// The writer's side of the reading ingest's commit marker
// (iss-2609012043443066).
//
// A reading run's records reach the ledger before its run record does, and the
// run record is the commit marker: a run without one never happened, and the
// next ingest that validates removes its items (core/reading's orphan sweep).
// An answer written in between would be left naming an item that is gone. The
// sweep is not where that is stopped, because rolling back a run that never
// happened is what it is for; the answer is refused instead.

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/intentdriven/abcd/internal/core/issueschema"
)

// requireCommittedRun refuses to let a record name item while run, the run that
// returned it, has no commit marker. The marker is the file the sweep itself
// probes, so an item this admits is one no sweep removes. act is what the
// refusal asks for with the id a second ingest gives the item.
func requireCommittedRun(repoRoot, item, run, act string) error {
	runsRoot := filepath.Join(repoRoot, filepath.FromSlash(issueschema.ReadingsRecordDir))
	if err := refuseSymlinkedDir(runsRoot); err != nil {
		return err
	}
	dir := filepath.Join(runsRoot, run)
	if err := refuseSymlinkedDir(dir); err != nil {
		return err
	}
	fi, err := os.Lstat(filepath.Join(dir, issueschema.RunRecordFileName))
	switch {
	case err == nil && fi.Mode().IsRegular():
		return nil
	case err == nil:
		return fmt.Errorf("%w: %s/%s/%s is not a regular file, so it commits no run",
			ErrPathUnsafe, issueschema.ReadingsRecordDir, run, issueschema.RunRecordFileName)
	case !os.IsNotExist(err):
		return fmt.Errorf("%w: probing the commit marker of run %s: %v", ErrPathUnsafe, run, err)
	}
	return refused(fmt.Errorf("%w: %s was returned by run %s, which is not committed here: %s/%s/%s is absent, so "+
		"nothing shows the item will stay (nothing written). If `abcd reading` in the checkout that ran the ingest "+
		"lists the run as interrupted, run `abcd reading ingest --reading-json <path>` on its output there and %s "+
		"the new id. If that ingest finished, do not ingest again, which writes the items twice: bring the run's "+
		"folder from where it was made, that checkout or a commit. Someone else may be working in that checkout, "+
		"and any ingest run in it also undoes the other ingests left half done there, so ask before touching it. "+
		"With neither way open the item cannot be answered: capture what it found as a new issue",
		ErrInvariantViolation, item, run, issueschema.ReadingsRecordDir, run, issueschema.RunRecordFileName, act))
}

// requireAnswerable holds every item a disposition names to
// requireCommittedRun: the one it answers, and each prior item its recurs
// cites, which must also be one the ledger holds.
func requireAnswerable(repoRoot, issuesRoot string, head itemHead, recurs []string) error {
	if err := requireCommittedRun(repoRoot, head.item, head.run, "answer"); err != nil {
		return err
	}
	for _, prior := range recurs {
		path, err := findReadingItem(issuesRoot, prior)
		if err != nil {
			return err
		}
		if err := requireCommittedRun(repoRoot, prior, filepath.Base(filepath.Dir(path)), "cite"); err != nil {
			return err
		}
	}
	return nil
}
