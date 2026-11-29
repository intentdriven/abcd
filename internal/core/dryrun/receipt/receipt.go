// Package receipt is the preview gate's record (iss-2611281623098395): a verb
// that moves, rewrites or deletes a record or a transcript runs for real only
// after a dry run of the same call, over the same state, within Bound.
//
// The dry run writes a receipt keyed on the call (the command and its
// arguments) and holding a digest of the state it read: the checkout's HEAD,
// when the verb acts on one, and the bytes of every path its plan touches. The
// real run plans again first, so a refusal the plan meets is the same refusal
// either way, then consumes the receipt for its call: one that is missing,
// older than Bound, or whose state no longer matches the state the real run
// reads refuses the run before anything is written. The receipt is removed
// when it is consumed, so one dry run admits one real run.
//
// The receipts live in the checkout's local tier (LocalRelDir), or in abcd's
// home (HomeLeaf) for a verb that acts on no checkout, such as `history
// discard --root-sha` or `--pending`. The bound is the decision recorded with
// the gate: long enough to read a plan and run it, short enough that a plan is
// not acted on after the session that read it has moved on.
//
// The package is transport-free: it writes no output, and its refusal is an
// error the front door renders.
package receipt

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/localtier"
)

// Bound is how long a dry run's receipt admits the real run.
const Bound = 30 * time.Minute

// BoundText is Bound as a refusal and the docs say it.
const BoundText = "30 minutes"

// LocalRelDir is the checkout store, below the repository root.
const LocalRelDir = localtier.RelDir + "/dry-runs"

// HomeLeaf is the home store, below abcd's home.
const HomeLeaf = "dry-runs"

// schemaVersion is the receipt's own version. A receipt of another version
// admits nothing.
const schemaVersion = 1

// maxReceiptBytes caps a receipt read: one is a few hundred bytes plus a line
// per touched path.
const maxReceiptBytes = 1 << 20

// now is the clock, a seam for the package's own tests.
var now = time.Now

// Call is one invocation as the gate keys it: the command path below the
// root, then the positional arguments, then every flag the caller set as
// --name=value in name order, the output and dry-run flags left out.
type Call struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func (c Call) key() string {
	b, _ := json.Marshal(c)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:16])
}

// Target is one path a plan touches: Show is how the plan names it
// (repo-relative, or ~/-relative), Abs where it is read.
type Target struct {
	Show string
	Abs  string
}

// PathState is one touched path and the digest of what stood there.
type PathState struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
}

// State is what a run read: the checkout's HEAD (empty for a verb that acts
// on no checkout, or a branch with no commit) and each touched path.
type State struct {
	Head  string      `json:"head,omitempty"`
	Paths []PathState `json:"paths"`
}

func (s State) key() string {
	b, _ := json.Marshal(s)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Targets names where each planned path is read: a ~/ path under home, an
// absolute one as it stands, any other under base, the root the plan's paths
// are relative to.
func Targets(base, home string, paths []string) []Target {
	out := make([]Target, 0, len(paths))
	for _, p := range paths {
		abs := filepath.Join(base, filepath.FromSlash(p))
		if rest, ok := strings.CutPrefix(p, "~/"); ok && home != "" {
			abs = filepath.Join(home, filepath.FromSlash(rest))
		} else if filepath.IsAbs(p) {
			abs = p
		}
		out = append(out, Target{Show: p, Abs: abs})
	}
	return out
}

// Previewed is the gate as a caller inside abcd's own flow meets it, a call
// no person types (the drive's landing, an embargo verdict): the caller has
// run the plan — whose refusal it returns before this — and this records the
// receipt that dry run leaves and consumes it at once, over the state read
// again, so the call passes the same gate a front door's does and a state
// that moved between the two reads refuses it.
func Previewed(s Store, c Call, plan func() State) error {
	if _, err := Record(s, c, plan()); err != nil {
		return err
	}
	return Consume(s, c, plan())
}

// Observe reads the state a plan acts on: head, and the digest of each target,
// in the order of their Show names, each named once.
func Observe(head string, targets []Target) State {
	st := State{Head: head, Paths: []PathState{}}
	seen := map[string]bool{}
	sorted := slices.Clone(targets)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Show < sorted[j].Show })
	for _, t := range sorted {
		if seen[t.Show] {
			continue
		}
		seen[t.Show] = true
		st.Paths = append(st.Paths, PathState{Path: t.Show, Digest: digest(t.Abs)})
	}
	return st
}

// digest names what stands at abs: a regular file's sha256, a directory's
// sorted entry names, absent, or the kind of anything else. It never follows a
// symlink.
func digest(abs string) string {
	fi, err := os.Lstat(abs)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "absent"
	case err != nil:
		return "unreadable"
	case fi.Mode().IsRegular():
		f, err := os.Open(abs)
		if err != nil {
			return "unreadable"
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return "unreadable"
		}
		return "sha256:" + hex.EncodeToString(h.Sum(nil))
	case fi.IsDir():
		entries, err := os.ReadDir(abs)
		if err != nil {
			return "unreadable"
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		sum := sha256.Sum256([]byte(strings.Join(names, "\n")))
		return "dir:" + hex.EncodeToString(sum[:])
	}
	return "other:" + fi.Mode().Type().String()
}

// Store is where receipts are kept: a checkout's local tier, or abcd's home.
type Store struct {
	repoRoot string
	home     string
}

// Checkout is the store in repoRoot's local tier.
func Checkout(repoRoot string) Store { return Store{repoRoot: repoRoot} }

// Home is the store in abcd's home, for a verb that acts on no checkout.
func Home() (Store, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return Store{}, fmt.Errorf("receipt: cannot resolve the caller's home directory: %v", err)
	}
	return Store{home: home}, nil
}

// HomeAt is the store in the abcd home under home, for a caller that already
// resolved the home it acts in (the embargo store's); "" is the caller's own.
func HomeAt(home string) (Store, error) {
	if home == "" {
		return Home()
	}
	return Store{home: home}, nil
}

// Display names the store as a message shows it, with no absolute path.
func (s Store) Display() string {
	if s.home != "" {
		return abcdhome.Display(HomeLeaf)
	}
	return LocalRelDir
}

// open opens the store's directory, creating it when create is set. An absent
// store opened without create is (nil, nil).
func (s Store) open(create bool) (*os.Root, error) {
	if s.home != "" {
		if create {
			return fsutil.EnsureHomeScope(s.home, abcdhome.Rel(HomeLeaf), abcdhome.DirMode)
		}
		r, err := fsutil.OpenHomeScope(s.home, abcdhome.Rel(HomeLeaf))
		if os.IsNotExist(err) {
			return nil, nil
		}
		return r, err
	}
	// Read only through real directories, as the store is written: every
	// level from the repository root down is probed, so a symlinked .abcd or
	// local tier is refused rather than followed.
	if create {
		if err := fsutil.EnsureRealDirAll(s.repoRoot, LocalRelDir, 0o755); err != nil {
			return nil, err
		}
	} else if ok, err := fsutil.ProbeRealDirAll(s.repoRoot, LocalRelDir); err != nil {
		return nil, err
	} else if !ok {
		return nil, nil
	}
	return os.OpenRoot(filepath.Join(s.repoRoot, filepath.FromSlash(LocalRelDir)))
}

// Receipt is one dry run's record.
type Receipt struct {
	SchemaVersion int         `json:"schema_version"`
	Command       string      `json:"command"`
	Call          string      `json:"call"`
	State         string      `json:"state"`
	Head          string      `json:"head,omitempty"`
	Paths         []PathState `json:"paths"`
	At            time.Time   `json:"at"`
}

// Record writes the receipt a dry run of c over st leaves, replacing an
// earlier one for the same call, and returns it.
func Record(s Store, c Call, st State) (Receipt, error) {
	r := Receipt{SchemaVersion: schemaVersion, Command: c.Command, Call: c.key(), State: st.key(),
		Head: st.Head, Paths: st.Paths, At: now().UTC()}
	if r.Paths == nil {
		r.Paths = []PathState{}
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return Receipt{}, err
	}
	root, err := s.open(true)
	if err != nil {
		return Receipt{}, fmt.Errorf("receipt: opening %s: %w", s.Display(), err)
	}
	defer root.Close()
	if err := fsutil.WriteFileAtomicInRoot(root, r.Call+".json", append(b, '\n'), abcdhome.FileMode); err != nil {
		return Receipt{}, fmt.Errorf("receipt: writing %s: %w", s.Display(), err)
	}
	return r, nil
}

// Reason is why a real run found no receipt to stand on.
type Reason string

const (
	// Missing is no dry run of this call on record.
	Missing Reason = "missing"
	// Stale is a dry run of this call older than Bound.
	Stale Reason = "stale"
	// Mismatch is a dry run of this call over a state that has changed since.
	Mismatch Reason = "mismatch"
	// Future is a dry run of this call dated more than a minute ahead of the
	// clock, whose age the gate cannot judge.
	Future Reason = "future"
)

// Refusal is a real run the gate refused. Changed names what moved under a
// mismatched receipt: "HEAD", or each touched path whose bytes differ or that
// one of the two runs touches and the other does not.
type Refusal struct {
	Reason  Reason
	Age     time.Duration
	Changed []string
}

func (r *Refusal) Error() string {
	switch r.Reason {
	case Stale:
		return fmt.Sprintf("the dry run of this call is older than %s (it ran %s ago)", BoundText, r.Age.Round(time.Second))
	case Mismatch:
		return "what the dry run read has changed since it ran (" + strings.Join(r.Changed, ", ") + "), so the plan it showed is not the run that would happen"
	case Future:
		return fmt.Sprintf("the dry run of this call is dated %s ahead of this machine's clock, so how long ago it ran cannot be told", (-r.Age).Round(time.Second))
	}
	return fmt.Sprintf("no dry run of this call is on record from within the last %s", BoundText)
}

// Consume admits the real run of c over st: it finds the receipt the dry run
// of c wrote, refuses one older than Bound or written over another state, and
// removes it. A refusal is a *Refusal carrying refusal.DryRunRequired. Two
// real runs racing for one receipt are settled by the removal: the one whose
// removal finds the receipt gone is refused as if it had none.
func Consume(s Store, c Call, st State) error {
	root, err := s.open(false)
	if err != nil {
		return fmt.Errorf("receipt: opening %s: %w", s.Display(), err)
	}
	if root == nil {
		return refuse(&Refusal{Reason: Missing})
	}
	defer root.Close()
	name := c.key() + ".json"
	b, err := fsutil.ReadGuardedInRoot(root, name, maxReceiptBytes)
	if errors.Is(err, os.ErrNotExist) {
		return refuse(&Refusal{Reason: Missing})
	}
	if err != nil {
		return fmt.Errorf("receipt: reading %s: %w", s.Display(), err)
	}
	var r Receipt
	if err := json.Unmarshal(b, &r); err != nil || r.SchemaVersion != schemaVersion || r.Call != c.key() {
		return refuse(&Refusal{Reason: Missing})
	}
	age := now().Sub(r.At)
	if age < -time.Minute {
		return refuse(&Refusal{Reason: Future, Age: age})
	}
	if age > Bound {
		return refuse(&Refusal{Reason: Stale, Age: age})
	}
	if r.State != st.key() {
		return refuse(&Refusal{Reason: Mismatch, Changed: changed(r, st)})
	}
	if err := root.Remove(name); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return refuse(&Refusal{Reason: Missing})
		}
		return fmt.Errorf("receipt: consuming %s: %w", s.Display(), err)
	}
	return nil
}

func refuse(r *Refusal) error { return refusal.Wrap(refusal.DryRunRequired, r) }

// changed names what differs between the receipt's state and st.
func changed(r Receipt, st State) []string {
	var out []string
	if r.Head != st.Head {
		out = append(out, "HEAD")
	}
	was := map[string]string{}
	for _, p := range r.Paths {
		was[p.Path] = p.Digest
	}
	now := map[string]string{}
	for _, p := range st.Paths {
		now[p.Path] = p.Digest
		if d, ok := was[p.Path]; !ok || d != p.Digest {
			out = append(out, p.Path)
		}
	}
	for _, p := range r.Paths {
		if _, ok := now[p.Path]; !ok {
			out = append(out, p.Path)
		}
	}
	if len(out) == 0 {
		out = append(out, "the state it read")
	}
	return out
}
