package matrix

// seed.go makes a code task's seeded-defect copies, which reviewer recall is
// measured on (spc-2610161949559050 step 13, acceptance criterion 14;
// adr-2610161733400551): a defect is seeded into a copy on purpose, so a
// reviewer's recall has a denominator whose truth is known by construction
// and not only by the copies the hidden tests happen to fail.
//
// A seeded copy is a passing copy's change cut back: the copy's tree with the
// change it made to one file undone (the file put back as the frozen commit
// holds it, or removed where the copy added it), and proved a defect by abcd's
// own run of the task's hidden tests on that tree, which must fail it. A cut
// that leaves the tests passing proves nothing and seeds nothing. So a seed is
// made only where abcd placed and ran the task's hidden tests and the copy
// passed them on the tree its trial names; a copy whose score is the host's
// report, or that changed fewer than two files a review reads (cutting the
// one back would leave nothing to review), is not seeded, and says why.
//
// The seeded copy keeps its source copy's key, so it is scored against the
// builder that wrote the change, and goes to the reviewers under an opaque
// label of its own, its request assembled from the cut-back tree as any
// copy's is (review.go). It is made in a fresh export in the clone store
// (hiddenrun.go), never in the copy's clone, and the export is removed
// whatever the outcome. Running the hidden tests runs the copy's code on this
// machine once more, as its own scoring did, bounded the same way.
//
// Each seed's outcome is recorded once, as it is proved, so a review draw cut
// short (a host's command limit) resumes from the seeds already made.

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/core/reading"
	"github.com/intentdriven/abcd/internal/termsafe"
)

// maxSeedTries is how many of a copy's files are cut back, one at a time,
// before the copy is left unseeded: each try is one more run of its hidden
// tests.
const maxSeedTries = 2

// seedRecord is one passing copy's seed as the run records it: the copy it
// was seeded from, whether a defect was seeded and proved, the path whose
// change was cut back, why where none was, and the seeded copy's label,
// request and manifest.
type seedRecord struct {
	SchemaVersion int             `json:"schema_version"`
	Run           string          `json:"run"`
	Task          string          `json:"task"`
	Source        TrialKey        `json:"source"`
	Seeded        bool            `json:"seeded"`
	CutBack       string          `json:"cut_back,omitempty"`
	Reason        string          `json:"reason"`
	Label         string          `json:"label,omitempty"`
	Request       string          `json:"request,omitempty"`
	Manifest      *ReviewManifest `json:"manifest,omitempty"`
}

// seedRel is the seed of copy key of task in run's review.
func seedRel(run, task string, key TrialKey) string {
	return reviewAskRel(run, task, "seed-"+key.Cell+"-"+strconv.Itoa(key.Repeat)+".json")
}

// seedInputs is one copy's seeding.
type seedInputs struct {
	RepoRoot, Store, Run string
	Task                 Task
	Tests                []ContentRef
	Frozen               string
	Trial                TrialRecord
	Clone                string
	Label                string
}

// seedTask is the seeds of code task's passing copies among judged, each read
// where it is recorded and made and recorded where it is not. A task whose
// hidden tests abcd did not place has no seed.
func seedTask(proc *lab.Procedure, repoRoot, home string, rec RunRecord, task Task, judged []TrialRecord, taken map[string]bool) ([]seedRecord, error) {
	refs, abcdRuns, err := readHiddenRecord(proc, rec.RunID, task.ID)
	if err != nil || !abcdRuns {
		return nil, err
	}
	store := cloneStore(home, rec.RootSHA)
	var out []seedRecord
	for _, t := range judged {
		if t.Status != StatusPassed || !t.AbcdRanHiddenTests() || t.TreeDigest == "" {
			continue
		}
		rel := seedRel(rec.RunID, task.ID, t.Key)
		raw, err := proc.ReadState(rel)
		if err == nil {
			s, err := readSeed(raw, rec.RunID, task.ID, t.Key)
			if err != nil {
				return nil, err
			}
			if s.Seeded {
				taken[s.Label] = true
			}
			out = append(out, s)
			continue
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		alias, err := readAlias(proc, rec.RunID, t.Key)
		if err != nil {
			return nil, err
		}
		label, err := mintLabelApart(taken)
		if err != nil {
			return nil, err
		}
		s, err := seedCopy(seedInputs{RepoRoot: repoRoot, Store: store, Run: rec.RunID, Task: task, Tests: refs,
			Frozen: rec.FrozenCommit, Trial: t, Clone: cloneDir(store, rec.RunID, alias), Label: label})
		if err != nil {
			return nil, fmt.Errorf("copy %s's seeded defect was not made: %w", t.Key, err)
		}
		data, err := encodeCheck(s)
		if err != nil {
			return nil, err
		}
		// A seed carries the copy's own words, as a request does.
		if err := screen(repoRoot, []screened{{lab.StateFile{Rel: rel, Data: data}, data}}); err != nil {
			return nil, fmt.Errorf("copy %s's seeded defect is not recorded: %w", t.Key, err)
		}
		if err := proc.WriteState(rel, data); err != nil {
			return nil, err
		}
		if s.Seeded {
			taken[s.Label] = true
		}
		out = append(out, s)
	}
	return out, nil
}

// readSeed reads a recorded seed, held to its run, task and source copy.
func readSeed(raw []byte, run, task string, key TrialKey) (seedRecord, error) {
	var s seedRecord
	if err := jsonstrict.Decode(raw, &s); err != nil || s.Run != run || s.Task != task || s.Source != key {
		return seedRecord{}, fmt.Errorf("copy %s's seed does not read as its own", key)
	}
	if s.Seeded && (!reviewLabelRe.MatchString(s.Label) || s.Request == "" || s.Manifest == nil || s.Manifest.Label != s.Label) {
		return seedRecord{}, fmt.Errorf("copy %s's seed does not read as a seeded copy's", key)
	}
	return s, nil
}

// mintLabelApart mints one opaque label none of taken holds.
func mintLabelApart(taken map[string]bool) (string, error) {
	for {
		ls, err := mintLabels(1)
		if err != nil {
			return "", err
		}
		if !taken[ls[0]] {
			return ls[0], nil
		}
	}
}

// seedCopy seeds a defect into the passing copy in.Trial: each candidate
// file, up to maxSeedTries, is cut back in a fresh export of the copy's
// clone, and the first cut its hidden tests fail is the seeded copy, its
// request assembled from that tree under in.Label. It returns an error only
// where the hidden tests could not be run to an outcome or a tree could not be
// read or written; a copy that cannot be seeded is a record saying why.
func seedCopy(in seedInputs) (seedRecord, error) {
	s := seedRecord{SchemaVersion: ReviewSchema, Run: in.Run, Task: in.Task.ID, Source: in.Trial.Key}
	ctx, cancel := context.WithTimeout(context.Background(), complianceDeadline)
	tree, err := readFrozenTree(ctx, in.RepoRoot, in.Frozen)
	var copied map[string]treeEntry
	var rules *exportRules
	if err == nil {
		// Read as the review reads it, so no file it leaves out is cut back.
		rules, err = readExportRules(ctx, in.RepoRoot, in.Frozen)
		defer rules.close()
	}
	if err == nil {
		copied, err = readCopyTree(ctx, in.Clone, tree.files, rules)
	}
	if err != nil {
		cancel()
		return s, err
	}
	changed := changedByCopy(ctx, in.RepoRoot, in.Clone, in.Frozen, tree.files, copied)
	cancel()
	admitted, cands := seedCandidates(changed, tree.files, copied)
	switch {
	case admitted < 2:
		s.Reason = "the copy changed fewer than two files a review reads, so cutting one back would leave nothing of its change to review"
		return s, nil
	case len(cands) == 0:
		s.Reason = "no file the copy changed is a text file a review reads that can be cut back"
		return s, nil
	}
	if len(cands) > maxSeedTries {
		cands = cands[:maxSeedTries]
	}
	var last string
	for _, p := range cands {
		seeded, why, unshown, err := seedOnce(in, tree, p)
		if err != nil {
			return seedRecord{}, err
		}
		if seeded != nil {
			return *seeded, nil
		}
		// Cutting one file back leaves the others a reviewer is not shown, so
		// no other cut is tried.
		if unshown {
			s.Reason = why
			return s, nil
		}
		last = why
	}
	s.Reason = clipTo(termsafe.SanitizeLine("no cut-back the copy was tried with made its hidden tests fail ("+last+"), so it seeds no defect"), maxReasonBytes)
	return s, nil
}

// seedOnce cuts back the copy's change to p in a fresh export of its clone
// and runs the hidden tests on that tree: the seeded copy where they fail it,
// else why it is not one, and whether that is a change not shown whole.
func seedOnce(in seedInputs, tree frozenTree, p string) (_ *seedRecord, why string, unshown bool, _ error) {
	work, err := makeExport(in.Store, in.Run)
	if err != nil {
		return nil, "", false, err
	}
	var out *seedRecord
	err = func() error {
		dir := filepath.Join(work, "seeded")
		if err := os.Mkdir(dir, 0o700); err != nil {
			return errors.New("the seeded copy's tree could not be made in the clone store")
		}
		ctx, cancel := context.WithTimeout(context.Background(), complianceDeadline)
		defer cancel()
		// Only hidden tests seed a copy, so its export leaves nothing out.
		digest, w, err := exportCopy(ctx, in.Clone, dir, nil)
		switch {
		case err != nil:
			return err
		case w != "":
			why = w
			return nil
		case digest != in.Trial.TreeDigest:
			why = "the copy's clone is not the tree its trial scored"
			return nil
		}
		if err := cutBack(ctx, in.RepoRoot, dir, tree, p); err != nil {
			return err
		}
		seededDigest, w, err := copyTreeDigest(ctx, dir, nil)
		switch {
		case err != nil:
			return err
		case w != "":
			why = w
			return nil
		}
		ran, err := runHiddenTests(context.Background(), hiddenRunInputs{RepoRoot: in.RepoRoot, Store: in.Store, Run: in.Run, Task: in.Task.ID,
			Tests: in.Tests, Clone: dir, Frozen: in.Frozen, TreeDigest: seededDigest, Command: in.Task.TestCommand, Deadline: hiddenRunDeadline})
		if err != nil {
			return fmt.Errorf("its hidden tests did not run to an outcome on the cut-back tree: %w", err)
		}
		if ran.Status != StatusFailed {
			why = "cutting back one file left its hidden tests " + string(ran.Status)
			return nil
		}
		actx, acancel := context.WithTimeout(context.Background(), complianceDeadline)
		defer acancel()
		req, man, err := assembleReview(actx, reviewInputs{RepoRoot: in.RepoRoot, Frozen: in.Frozen, Dir: dir, Store: in.Store,
			Run: in.Run, Label: in.Label, Also: []string{in.Clone, work}})
		if reason := man.unshown(); reason != "" {
			why, unshown = reason, true
			return nil
		}
		if err != nil {
			why = "the cut-back tree's review request could not be assembled: " + err.Error()
			return nil
		}
		body, err := encodeReviewRequest(req)
		if err != nil {
			return err
		}
		out = &seedRecord{SchemaVersion: ReviewSchema, Run: in.Run, Task: in.Task.ID, Source: in.Trial.Key, Seeded: true, CutBack: p,
			Reason: clipTo(termsafe.SanitizeLine("the copy's change cut back, its hidden tests fail: "+ran.Reason), maxReasonBytes),
			Label:  in.Label, Request: string(body), Manifest: &man}
		return nil
	}()
	if rerr := removeExport(work); rerr != nil && err == nil {
		err = errors.New("the seeded copy's tree could not be removed from the clone store")
	}
	if err != nil {
		return nil, "", false, err
	}
	return out, why, unshown, nil
}

// seedCandidates is how many paths the copy changed that a review reads, and,
// of those, the ones a seed may cut back, in the order they are tried: a file
// the copy added or modified, read whole as text, whose frozen side, where it
// has one, is a regular file a review reads too. A path that reads as a test
// is tried last, since cutting back a test the copy wrote seldom fails the
// hidden tests.
func seedCandidates(changed []string, frozen, copied map[string]treeEntry) (int, []string) {
	admitted := 0
	var plain, tests []string
	for _, p := range changed {
		if _, ok := reading.ReviewKind(p); !ok {
			continue
		}
		admitted++
		ce, inCopy := copied[p]
		if !inCopy || ce.withheld != "" || ce.mode == "120000" || !diffable(ce.data) {
			continue
		}
		if fe, inFrozen := frozen[p]; inFrozen && ((fe.mode != "100644" && fe.mode != "100755") || fe.size > maxReviewFileBytes) {
			continue
		}
		if looksLikeTest(p) {
			tests = append(tests, p)
		} else {
			plain = append(plain, p)
		}
	}
	sort.Strings(plain)
	sort.Strings(tests)
	return admitted, append(plain, tests...)
}

// looksLikeTest reports whether p's name reads as a test's.
func looksLikeTest(p string) bool {
	for _, part := range strings.Split(strings.ToLower(p), "/") {
		switch part {
		case "test", "tests", "__tests__", "spec", "specs", "testdata":
			return true
		}
	}
	base := strings.ToLower(path.Base(p))
	return strings.Contains(base, "test") || strings.Contains(base, "spec")
}

// cutBack undoes the copy's change to p in the tree at dir: the frozen
// commit's file put back where it holds one, the file removed where the copy
// added it. It works through an os.Root of dir and replaces p whole, never
// writing through what sits there.
func cutBack(ctx context.Context, repoRoot, dir string, tree frozenTree, p string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	name := filepath.FromSlash(p)
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.New("the seeded copy's file could not be cut back")
	}
	fe, ok := tree.files[p]
	if !ok {
		return nil
	}
	data, err := readBlob(ctx, repoRoot, fe.oid, fe.size)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if fe.mode == "100755" {
		mode = 0o755
	}
	if err := writeNew(root, name, data, mode); err != nil {
		return errors.New("the seeded copy's file could not be cut back")
	}
	return nil
}
