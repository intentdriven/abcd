package checklist

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// untold.go — the entries a write took one version of and not another, kept on
// disk until someone has been told (iss-2612241040232726). The write that
// copies a losing file records the entries and the copy here before it replaces
// anything, so a write that fails or is stopped part way leaves them to the next
// read, write or session start. Whoever says them calls Told.

// UntoldRelPath is that record, beside the list.
const UntoldRelPath = TierRelPath + "/checklist.untold.json"

const untoldSchema = "abcd/checklist-untold/v1"

type untoldRecord struct {
	Schema string   `json:"schema"`
	IDs    []string `json:"ids"`
	Files  []string `json:"files"`
}

// keptName is the name keepCopy gives a copy.
var keptName = regexp.MustCompile(`^` + regexp.QuoteMeta(keptPrefix) + `[0-9]{8}T[0-9]{6}Z(-[0-9]{1,3})?\.json$`)

// readUntold is what is on record. The file is read through the reader's own
// gate, and a session's context may be given what it holds, so only ids of the
// schema's shape and names of the copies there now are taken from it.
func readUntold(root *os.Root) Beside {
	data, why := readKept(root, UntoldRelPath)
	if why != "" {
		return Beside{}
	}
	var r untoldRecord
	if err := jsonstrict.Decode(data, &r); err != nil || r.Schema != untoldSchema {
		return Beside{}
	}
	var b Beside
	for _, id := range r.IDs {
		if len(id) <= maxIDLen && slugRe.MatchString(id) {
			b.IDs = append(b.IDs, id)
		}
	}
	for _, f := range r.Files {
		if path.Dir(f) == TierRelPath && keptName.MatchString(path.Base(f)) && present(root, f) {
			b.Files = append(b.Files, f)
		}
	}
	return b
}

// pendingFor is what of the record c can be said about: the ids c holds, so
// nothing is said that the reader did not pass, and the copies.
func pendingFor(root *os.Root, c Checklist) Beside {
	b := readUntold(root)
	held := idSet(c)
	b.IDs = slices.DeleteFunc(b.IDs, func(id string) bool { return !held[id] })
	if len(b.IDs) == 0 || len(b.Files) == 0 {
		return Beside{}
	}
	return b
}

// union is a's values and then those of b it lacks.
func union(a, b []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, v := range slices.Concat(a, b) {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// And is b with what o names as well.
func (b Beside) And(o Beside) Beside {
	b.IDs, b.Files = union(b.IDs, o.IDs), union(b.Files, o.Files)
	return b
}

// recordUntold adds b to the record, before anything is replaced. Where m is a
// move, taking the move back puts the record back as it was.
func recordUntold(root *os.Root, b Beside, m *moving) error {
	prev, why := readKept(root, UntoldRelPath)
	all := readUntold(root).And(b)
	data, err := json.Marshal(untoldRecord{Schema: untoldSchema, IDs: all.IDs, Files: all.Files})
	if err != nil {
		return fmt.Errorf("checklist: encoding: %w", err)
	}
	if err := writeFile(root, "write-untold", UntoldRelPath, append(data, '\n')); err != nil {
		return err
	}
	if m != nil {
		m.did(func() error {
			if why != "" {
				return removeIfThere(root, UntoldRelPath)
			}
			return fsutil.WriteFileAtomicInRoot(root, UntoldRelPath, prev, storePerm)
		})
	}
	return nil
}

// Told records that b has been said to someone, so no later read says it again.
// The record stays where it names a copy b does not, and where it cannot be
// removed now: saying it twice costs a line.
func Told(repoRoot string, b Beside) {
	if len(b.Files) == 0 {
		return
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return
	}
	defer root.Close()
	if tierState(root) != tierPlain || !present(root, UntoldRelPath) {
		return
	}
	_ = fsutil.WithFileLockIn(root, LockRelPath, protectWait, func() error {
		for _, f := range readUntold(root).Files {
			if !slices.Contains(b.Files, f) {
				return nil
			}
		}
		return removeIfThere(root, UntoldRelPath)
	})
}

// tell adds to the read the sentence about what is on record.
func (r *Result) tell(b Beside) {
	said := b.Differed()
	if said == "" {
		return
	}
	r.Untold, r.plainReason, r.plainWarn = b, r.Reason, r.Warn
	r.Reason, r.Warn = strings.TrimSpace(r.Reason+" "+said), true
}

// Apart is r without the sentence about entries still to be told of, and what
// that sentence names, for a caller that places it itself.
func (r Result) Apart() (Result, Beside) {
	b := r.Untold
	if b.Differed() == "" {
		return r, Beside{}
	}
	r.Reason, r.Warn, r.Untold = r.plainReason, r.plainWarn, Beside{}
	return r, b
}
