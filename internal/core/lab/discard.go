package lab

// discard.go clears away a lab an experiment minted and never started
// (spc-2612160118357936): a person who reads the plan and says no leaves no
// clone of their repository behind for it.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/intentdriven/abcd/internal/fsutil"
)

// mintMade is everything an experiment's mint and preflight write in a lab
// home, true for a directory. snapshot/ is the mint's own clone, so what is in
// it is not named here.
var mintMade = map[string]bool{
	intentionName: false, findingsName: false, correctionsName: false, amendmentsName: false,
	snapshotDir: true, labHomeDir: true, binDir: true, stateDir: true, probesDir: true, harvestDir: true,
	preflightMD: false, preflightJSON: false, haltName("preflight"): false,
}

// DiscardExperiment removes the home of the lab id an experiment minted and
// never started, and appends the lab's registry line again with the time it was
// discarded: the registry is only ever added to, and a lab's last line is what
// it is now. It removes only what the mint and the preflight made and follows no
// link: a lab a run is recorded in, one a person minted, and one holding
// anything else are refused with nothing changed. Once the registry has the
// line nothing opens the lab, so no run can enter a home half gone; a removal
// that fails after it is finished by asking again.
func DiscardExperiment(repoRoot, id string) error {
	s, e, err := find(repoRoot, id)
	if err != nil {
		return err
	}
	if err := e.drivenBy(DriverExperiment); err != nil {
		return err
	}
	sr, err := os.OpenRoot(s.dir)
	if err != nil {
		return fmt.Errorf("cannot open the lab store: %v", redact(err, s.home))
	}
	defer sr.Close()
	fi, err := sr.Lstat(id)
	gone := errors.Is(err, os.ErrNotExist)
	switch {
	case gone:
	case err != nil:
		return fmt.Errorf("cannot read the lab home %s: %v", s.display(id), redact(err, s.home))
	case !fi.IsDir():
		return fmt.Errorf("%w: the lab home %s is not a real directory, so nothing is removed", ErrRefused, s.display(id))
	default:
		if err := onlyMintMade(sr, s, id); err != nil {
			return err
		}
	}
	if e.Discarded == "" {
		e.Discarded = stamp()
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if err := fsutil.AppendLineIn(sr, indexName, line, fileMode); err != nil {
			return fmt.Errorf("cannot register the lab %s as discarded, so it is kept: %v", id, redact(err, s.home))
		}
	}
	if gone {
		return nil
	}
	if err := sr.RemoveAll(id); err != nil {
		return fmt.Errorf("the lab %s is registered as discarded, and its home %s is not all removed: %v", id, s.display(id), redact(err, s.home))
	}
	return nil
}

// onlyMintMade refuses the lab home id, a directory of sr, unless everything in
// it is what an experiment's mint and preflight make (mintMade), each a real
// file or directory. A file among the procedure's records is a run's; the empty
// directories of a record that failed to be written are none.
func onlyMintMade(sr *os.Root, s store, id string) error {
	lr, err := sr.OpenRoot(id)
	if err != nil {
		return fmt.Errorf("cannot open the lab home %s: %v", s.display(id), redact(err, s.home))
	}
	defer lr.Close()
	err = fs.WalkDir(lr.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || rel == "." {
			return err
		}
		if rel == procedureDir || strings.HasPrefix(rel, procedureDir+"/") {
			if d.IsDir() {
				return nil
			}
			return fmt.Errorf("%w: a run is recorded in the lab %s, so it is kept", ErrRefused, id)
		}
		dir, ours := mintMade[rel]
		if !ours || dir != d.IsDir() || !dir && !d.Type().IsRegular() {
			return fmt.Errorf("%w: the lab %s holds %q, which its experiment did not make, so it is kept", ErrRefused, id, clip(rel))
		}
		if rel == snapshotDir {
			return fs.SkipDir
		}
		return nil
	})
	if err != nil && !errors.Is(err, ErrRefused) {
		return fmt.Errorf("cannot read the lab home %s, so it is kept: %v", s.display(id), redact(err, s.home))
	}
	return err
}
