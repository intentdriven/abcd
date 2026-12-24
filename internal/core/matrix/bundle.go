package matrix

// bundle.go bundles a scored code or writing copy's clone and then deletes it
// (spc-2610161949559050 step 13, the shape's "bundled and deleted once
// scored"), as a check copy's clone is deleted once its findings are recorded
// (checkcopy.go). A copy not yet scored keeps its clone.
//
// A copy is scored once its trial is written passed or failed. A code copy's
// clone is read once more after that, by its task's review, which assembles
// each request from the clone and seeds its defects there (seed.go), so where
// the run pins a reviewer cell a code copy's clone is bundled only once its
// task's review is drawn; with no reviewer cell, once it is scored. A writing
// copy's text is kept in the run's state as it is handed back, so its clone is
// bundled once it is scored. A copy unexamined, excluded or never run
// keeps its clone, for the person to look into.
//
// The bundle is the copy's tree read as an export reads it (hiddenrun.go):
// through an os.Root, no git run in the clone, no link followed, a link kept
// as a link only where it leads down the tree, and a .git directory left out.
// It is a gzipped tar written beside the run's clones, in the run's own folder
// of the clone store, and recorded in the run's state by its digest; a code
// copy whose trial names its tree's digest is bundled only when the clone is
// still that tree. A clone that cannot be bundled whole is kept, and says why.
//
// The deletion is bounded as a leftover clone's is (handback.go,
// dropLeftover): only the clone at the alias the run records, under the run's
// folder in the clone store of the repository the lab is keyed on, which must
// be a real directory, removed by removeClone, which never follows a link and
// removes one as a link. One sweep of a run runs at a time.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// BundleSchema is a bundle record's shape version.
const BundleSchema = 1

// bundlesDir is the folder of a run's bundles in its folder of the clone
// store. No alias is it (an alias is copy_ and hex), so it is never a copy's
// clone.
const bundlesDir = "bundles"

// maxBundleBytes bounds a bundle as written; a clone past it is kept.
const maxBundleBytes = 256 << 20

// bundleLockWait is how long a sweep waits for another sweep of its run.
const bundleLockWait = 30 * time.Second

// BundleState is what a sweep did with one scored copy's clone.
type BundleState string

const (
	// BundleBundled: the clone is bundled and deleted.
	BundleBundled BundleState = "bundled"
	// BundleKept: the clone is kept, and the reason says why.
	BundleKept BundleState = "kept"
	// BundleRemoved: what sat at the clone's path was no directory (a link
	// or a file), so it was removed as it is, never followed, and nothing was
	// bundled.
	BundleRemoved BundleState = "removed"
)

// BundledCopy is one scored copy's clone as a sweep left it.
type BundledCopy struct {
	Key    TrialKey    `json:"key"`
	State  BundleState `json:"state"`
	Bundle string      `json:"bundle,omitempty"`
	Reason string      `json:"reason"`
}

// bundleRecord is a copy's bundle as the run records it: where it sits, by
// the copy's alias, and the digest of the tree it holds and of its bytes.
type bundleRecord struct {
	SchemaVersion int      `json:"schema_version"`
	Run           string   `json:"run"`
	Key           TrialKey `json:"key"`
	Alias         string   `json:"alias"`
	TreeDigest    string   `json:"tree_digest"`
	SHA256        string   `json:"sha256"`
	Bytes         int      `json:"bytes"`
}

// bundleRel is copy key's bundle record in its run's directory.
func bundleRel(run string, key TrialKey) string {
	return run + "/bundles/" + key.Task + "/" + key.Cell + "/" + strconv.Itoa(key.Repeat) + ".json"
}

// bundleLock is the lock one sweep of run holds.
func bundleLock(run string) string { return run + "/bundles/sweep.lock" }

// bundleFile is the bundle of run's copy made under alias, in store.
func bundleFile(store, run, alias string) string {
	return filepath.Join(store, run, bundlesDir, alias+".tar.gz")
}

// BundleScored bundles and deletes the clone of every copy of run, in the lab
// labID of the checkout at repoRoot, that is scored and that nothing reads in
// its clone again, under the account's home at home; it is idempotent, and a
// sweep cut short between a bundle and its deletion deletes the clone when it
// is asked again. It refuses a run keyed on another repository's root commit
// than its lab's. A clone it cannot bundle whole is kept and named, never an
// error; an error is a record it could not read or write. ctx ends the sweep:
// it is looked at before each copy and ends the copy being packed, which stays
// whole, so what was packed stays packed and the rest is not touched; the
// error is then ctx's, with what was packed before it.
func BundleScored(ctx context.Context, repoRoot, home, labID, run string) ([]BundledCopy, error) {
	if !runIDRe.MatchString(run) {
		return nil, fmt.Errorf("%q is not a run id", clip(run))
	}
	proc, err := lab.OpenProcedure(repoRoot, labID)
	if err != nil {
		return nil, err
	}
	defer proc.Close()
	rec, d, err := readRun(proc, run)
	if err != nil {
		return nil, err
	}
	if rec.RootSHA != proc.Entry().RootSHA {
		return nil, fmt.Errorf("the run %s is keyed on another repository's root commit than its lab, so none of its clones is bundled or deleted", run)
	}
	// The copy the repository's own check scored is read by the rules its
	// export was, read afresh for each copy: reading one copy's paths leaves
	// folders behind that would change what git says of the next's.
	var rules func() (*exportRules, error)
	if d.Experiment != nil && len(d.Experiment.Check) > 0 {
		rules = func() (*exportRules, error) { return readExportRules(ctx, repoRoot, rec.FrozenCommit) }
	}
	var out []BundledCopy
	err = proc.WithStateLock(bundleLock(run), bundleLockWait, func() error {
		var err error
		out, err = bundleLocked(ctx, proc, home, rec, d, rules)
		return err
	})
	if errors.Is(err, fsutil.ErrLockContention) {
		return nil, fmt.Errorf("another sweep of the run %s has held its clones for %s, so none is bundled now: %w", run, bundleLockWait, err)
	}
	return out, err
}

// bundleLocked is BundleScored once it holds the run's sweep lock.
func bundleLocked(ctx context.Context, proc *lab.Procedure, home string, rec RunRecord, d Declaration, rules func() (*exportRules, error)) ([]BundledCopy, error) {
	run := rec.RunID
	trials, err := readTrials(proc, run, run+"/trials")
	if err != nil {
		return nil, err
	}
	kinds := map[string]TaskKind{}
	for _, t := range d.Tasks {
		kinds[t.ID] = t.Kind
	}
	reviewed := false
	for _, p := range rec.Cells {
		reviewed = reviewed || p.Role == RoleReviewer
	}
	// An experiment's launch draws every review itself, so a review not drawn
	// there is one it could not draw; a hand-made run's is merely not asked for
	// yet, which says nothing.
	asksItself := reviewed && d.Experiment != nil
	drawn := map[string]bool{}
	sort.Slice(trials, func(i, j int) bool { return trials[i].Key.String() < trials[j].Key.String() })
	store := cloneStore(home, rec.RootSHA)
	var out []BundledCopy
	for _, t := range trials {
		if t.Status != StatusPassed && t.Status != StatusFailed {
			continue
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		switch kinds[t.Key.Task] {
		case KindCode:
			if reviewed {
				d, ok := drawn[t.Key.Task]
				if !ok {
					if d, err = stateExists(proc, reviewAskRel(run, t.Key.Task, "asked.json")); err != nil {
						return out, err
					}
					drawn[t.Key.Task] = d
				}
				if !d {
					if asksItself {
						out = append(out, BundledCopy{Key: t.Key, State: BundleKept,
							Reason: "the review of its task was not drawn, so its clone is kept"})
					}
					continue
				}
			}
		case KindWriting:
		default:
			continue
		}
		var own *exportRules
		if rules != nil && t.CheckUsed() == ScoredByDeclaredCheck {
			if own, err = rules(); err != nil {
				return out, err
			}
		}
		bc, err := bundleOne(ctx, proc, store, rec, t, own)
		own.close()
		if err != nil {
			return out, err
		}
		if bc != nil {
			out = append(out, *bc)
		}
	}
	return out, nil
}

// bundleOne bundles and deletes scored copy t's clone, nil where it has none
// left to bundle. rules are the frozen commit's, read for this copy alone, and
// nil for one the repository's own check did not score.
func bundleOne(ctx context.Context, proc *lab.Procedure, store string, rec RunRecord, t TrialRecord, rules *exportRules) (*BundledCopy, error) {
	run, key := rec.RunID, t.Key
	alias, err := readAlias(proc, run, key)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, err
	}
	clone := cloneDir(store, run, alias)
	kept := func(why string) *BundledCopy {
		return &BundledCopy{Key: key, State: BundleKept, Reason: clipTo(termsafe.SanitizeLine(why), maxReasonBytes)}
	}
	fi, err := os.Lstat(clone)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return kept("its clone could not be read, so it is kept"), nil
	}
	folder := filepath.Join(store, run)
	if !fsutil.IsRealDir(store) || !fsutil.IsRealDir(folder) {
		return kept("the run's folder in the clone store is not a real directory, so the copy's clone is kept"), nil
	}
	raw, err := proc.ReadState(bundleRel(run, key))
	switch {
	case err == nil:
		var br bundleRecord
		if derr := jsonstrict.Decode(raw, &br); derr != nil || br.Run != run || br.Key != key || br.Alias != alias {
			return kept("its bundle record does not read as its own, so its clone is kept"), nil
		}
		// A sweep cut short between its bundle and the deletion: the clone
		// is deleted only where the bundle on disk is the one recorded and
		// the clone is still the tree it holds.
		if why := bundleStands(ctx, store, run, alias, br, clone, fi, rules.whole()); why != "" {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			return kept(why), nil
		}
		if err := removeClone(clone); err != nil {
			return &BundledCopy{Key: key, State: BundleKept, Bundle: bundleFile(store, run, alias),
				Reason: clipTo(termsafe.SanitizeLine("it is bundled, and its clone could not be deleted: "+err.Error()), maxReasonBytes)}, nil
		}
		return &BundledCopy{Key: key, State: BundleBundled, Bundle: bundleFile(store, run, alias), Reason: "its clone is bundled and deleted"}, nil
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	if !fi.IsDir() {
		// A link is removed as the link it is: what it leads to is never
		// read, bundled or deleted.
		if err := removeClone(clone); err != nil {
			return kept("what sits at its clone's path is not a directory and could not be removed: " + err.Error()), nil
		}
		return &BundledCopy{Key: key, State: BundleRemoved,
			Reason: "what sat at its clone's path was not a directory, so it was removed as it is, never followed, and nothing was bundled"}, nil
	}
	packCtx, cancel := context.WithTimeout(ctx, complianceDeadline)
	data, digest, why, err := makeBundle(packCtx, clone, rules.whole())
	// The trial's digest is of what its check ran on, which the export of a
	// declared check narrows by the commit's ignore rules.
	scored := digest
	if rules != nil && err == nil && why == "" {
		scored, why, err = copyTreeDigest(packCtx, clone, rules)
	}
	cancel()
	if cerr := ctx.Err(); cerr != nil {
		// A stop is not a copy that could not be bundled: nothing was written,
		// and the clone stays whole.
		return nil, cerr
	}
	switch {
	case err != nil:
		return kept("its clone could not be bundled (" + err.Error() + "), so it is kept"), nil
	case why != "":
		return kept("its clone cannot be bundled whole (" + why + "), so it is kept"), nil
	case t.TreeDigest != "" && scored != t.TreeDigest:
		return kept("its clone is no longer the tree its trial scored, so it is kept as it is for the person to look into"), nil
	}
	path, err := writeBundle(store, run, alias, data)
	if err != nil {
		return kept("its bundle could not be written (" + err.Error() + "), so its clone is kept"), nil
	}
	sum := sha256.Sum256(data)
	br := bundleRecord{SchemaVersion: BundleSchema, Run: run, Key: key, Alias: alias, TreeDigest: digest,
		SHA256: hex.EncodeToString(sum[:]), Bytes: len(data)}
	enc, err := encodeCheck(br)
	if err != nil {
		return nil, err
	}
	if err := proc.WriteState(bundleRel(run, key), enc); err != nil {
		return nil, err
	}
	if err := removeClone(clone); err != nil {
		return &BundledCopy{Key: key, State: BundleKept, Bundle: path,
			Reason: clipTo(termsafe.SanitizeLine("it is bundled, and its clone could not be deleted: "+err.Error()), maxReasonBytes)}, nil
	}
	return &BundledCopy{Key: key, State: BundleBundled, Bundle: path, Reason: "its clone is bundled and deleted"}, nil
}

// bundleStands says why a recorded bundle does not stand for the clone at
// clone (fi, as read), "" where it does: the bundle file is there, a regular
// file within its bound whose digest is the one recorded, and the clone is
// still a directory holding the tree the bundle holds.
func bundleStands(ctx context.Context, store, run, alias string, br bundleRecord, clone string, fi os.FileInfo, rules *exportRules) string {
	data, err := fsutil.ReadGuarded(bundleFile(store, run, alias), maxBundleBytes)
	if err != nil {
		return "its bundle is recorded and cannot be read, so its clone is kept"
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != br.SHA256 {
		return "its bundle is not the one recorded, so its clone is kept"
	}
	if !fi.IsDir() {
		return "its clone is not a directory, so it is kept as it is"
	}
	ctx, cancel := context.WithTimeout(ctx, complianceDeadline)
	defer cancel()
	var left []string
	digest, why, err := exportInto(ctx, clone, "", nil, rules, &left)
	if err != nil || why != "" || len(left) > 0 || digest != br.TreeDigest {
		return "its clone is not the tree its bundle holds, so it is kept"
	}
	return ""
}

// makeBundle is the copy's tree at clone as a gzipped tar, read as an export
// reads it, and its tree's digest (copyTreeDigest). why says why the tree
// cannot be bundled whole: a bundled copy's clone is deleted, so one holding a
// link a bundle cannot carry is not bundled.
func makeBundle(ctx context.Context, clone string, rules *exportRules) ([]byte, string, string, error) {
	var buf boundedBuffer
	buf.limit = maxBundleBytes
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	var left []string
	digest, why, err := exportInto(ctx, clone, "", tw, rules, &left)
	if err != nil || why != "" {
		return nil, "", why, err
	}
	if len(left) > 0 {
		return nil, "", fmt.Sprintf("it holds %d links a bundle cannot carry, the first of them %s", len(left), exportShown(left[0])), nil
	}
	if err := tw.Close(); err != nil {
		return nil, "", "", err
	}
	if err := gz.Close(); err != nil {
		return nil, "", "", err
	}
	if buf.over {
		return nil, "", fmt.Sprintf("its bundle is larger than the %d bytes a bundle holds", maxBundleBytes), nil
	}
	return bytes.Clone(buf.buf.Bytes()), digest, "", nil
}

// writeBundle writes data as the bundle of run's copy alias in store, in the
// run's folder's bundles folder, a real directory, through an os.Root of it,
// and returns its path.
func writeBundle(store, run, alias string, data []byte) (string, error) {
	folder := filepath.Join(store, run)
	if err := fsutil.EnsureRealDirAll(folder, bundlesDir, 0o700); err != nil {
		return "", errors.New("the run's bundles folder is not a real directory")
	}
	dir := filepath.Join(folder, bundlesDir)
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() {
		return "", errors.New("the run's bundles folder is not a real directory")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if at, err := root.Stat("."); err != nil || !os.SameFile(fi, at) {
		return "", errors.New("the run's bundles folder was replaced while it was opened")
	}
	if err := fsutil.WriteFileAtomicInRoot(root, alias+".tar.gz", data, 0o600); err != nil {
		return "", err
	}
	return bundleFile(store, run, alias), nil
}
