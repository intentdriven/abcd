package landing

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// The landing reports (itd-2611011325421304, iss-2611211206046947): once its
// gate passes, origin's URLs read again unchanged after the preflight among its
// checks, a landing keeps a copy of the preflight receipt it counted, which
// names the commit, its scope, how many packages each test stage reused and, from
// a preflight that named its clock, the times the run printed. The copy is the
// landing's report: a worktree's receipts go with the worktree, and a landing
// whose preflight ran before land found only its receipt, so the receipt is the
// one record both flows share. cmd/reuse-measure reads the store.
//
// The store is ReportsDir: one file per landed head, named by its full commit id,
// in a folder per repository named by its root commit, under this account's
// abcd home, outside every working tree. The folders are made at
// abcdhome.DirMode and each report written at abcdhome.FileMode through a
// temporary file and a rename, every level walked by fsutil.EnsureHomeScope, so
// a symlinked level is refused rather than followed, and a symlink or anything
// but a regular file standing at the report's own name is refused too. A receipt
// over reportMax bytes is not kept. The newest reportKeep reports are kept.
//
// The copy is data: the receipt is text a drive lane's preflight could have
// written, and nothing reads it back as an instruction. Keeping it is a report,
// never a gate: a report that is not kept is a notice beside the steps, and the
// landing goes on (TestAReportStoreBehindASymlinkIsRefusedAndTheLandingLands).

// reportsLeaf is the store's folder below abcd's home.
const reportsLeaf = "landing-reports"

// reportKeep is how many reports one repository's store keeps.
const reportKeep = 200

// reportMax is the largest receipt kept. A receipt is a few hundred bytes.
const reportMax = 64 << 10

// ReportsDir is the store of landing reports below home, the person's home
// directory, for the repository whose root commit is root.
func ReportsDir(home, root string) string { return abcdhome.Path(home, reportsLeaf, root) }

// reportsDisplay is a report's path as a message names it.
var reportsDisplay = abcdhome.Display(reportsLeaf, "<root-sha>", "<head>")

// keepReport keeps the receipt the gate counted for head as the landing's
// report (KeepReport), and adds a notice when it cannot.
func keepReport(res *Result, home, dir, head, receipt string) {
	if notice := KeepReport(home, dir, head, receipt); notice != "" {
		res.Notices = append(res.Notices, notice)
	}
}

// KeepReport keeps the receipt at receipt, the one a landing counted for head
// in the repository at dir, as the landing's report under home, and returns
// "" or the notice that says why it was not kept, never an error: a report is
// never a gate. home "" (no home this account may write in, or one RootsFor
// refused) keeps nothing and says nothing: there is no store to keep it in.
// It is the one writer of the store, for `abcd land` and for the drive's
// landing of a lane (internal/core/implement/loop) alike.
func KeepReport(home, dir, head, receipt string) string {
	if home == "" {
		return ""
	}
	if err := saveReport(home, dir, head, receipt); err != nil {
		return clean("the landing's report was not kept in " + reportsDisplay + ": " +
			fsutil.RedactHome(err.Error()) + "; the landing goes on without it")
	}
	return ""
}

// saveReport copies receipt into the store as head's report.
func saveReport(home, dir, head, receipt string) error {
	if !commitID(head) {
		return fmt.Errorf("%q is not a full commit id", head)
	}
	data, err := fsutil.ReadGuarded(receipt, reportMax)
	switch {
	case errors.Is(err, fsutil.ErrTooBig):
		return fmt.Errorf("the receipt is over the %d bytes a report may hold", reportMax)
	case err != nil:
		return fmt.Errorf("reading the receipt: %w", err)
	}
	root, err := gitutil.RootCommit(dir)
	if err != nil {
		return fmt.Errorf("reading the repository's root commit: %w", err)
	}
	if !commitID(root) {
		return errors.New("no root commit names the repository")
	}
	store, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(reportsLeaf, root), abcdhome.DirMode)
	if err != nil {
		return err
	}
	defer store.Close()
	if fi, err := store.Lstat(head); err == nil && !fi.Mode().IsRegular() {
		return fmt.Errorf("%s stands at the report's name and is not a regular file", head[:12])
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := fsutil.WriteFileAtomicInRoot(store, head, data, abcdhome.FileMode); err != nil {
		return err
	}
	pruneReports(store, reportKeep)
	return nil
}

// pruneReports removes all but the newest keep reports from the store, newest
// by modification time, then by name. Only an entry named as a report is
// counted or removed, so a writer's temporary file is never touched. A store
// that cannot be listed prunes nothing: the cap only stops it growing without
// bound.
func pruneReports(store *os.Root, keep int) {
	d, err := store.Open(".")
	if err != nil {
		return
	}
	entries, err := d.ReadDir(-1)
	d.Close()
	if err != nil {
		return
	}
	type kept struct {
		name string
		at   int64
	}
	var reports []kept
	for _, e := range entries {
		if !commitID(e.Name()) || !e.Type().IsRegular() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		reports = append(reports, kept{e.Name(), info.ModTime().UnixNano()})
	}
	if len(reports) <= keep {
		return
	}
	slices.SortFunc(reports, func(a, b kept) int {
		if c := cmp.Compare(b.at, a.at); c != 0 {
			return c
		}
		return strings.Compare(b.name, a.name)
	})
	for _, r := range reports[keep:] {
		_ = store.Remove(r.name)
	}
}

// commitID reports whether s is a full commit id, in either object format.
func commitID(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
