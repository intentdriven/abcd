package checklist

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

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
	Schema    string   `json:"schema"`
	IDs       []string `json:"ids"`
	Files     []string `json:"files"`
	Taken     []string `json:"taken,omitempty"`
	TipCopies []string `json:"tip_copies,omitempty"`
	Held      []string `json:"held,omitempty"`
	Records   []string `json:"records,omitempty"`
}

// keptName is the name keepCopy gives a copy.
var keptName = regexp.MustCompile(`^` + regexp.QuoteMeta(keptPrefix) + `[0-9]{8}T[0-9]{6}Z(-[0-9]{1,3})?\.json$`)

// unreadableName is the name keepUnreadable gives a file set aside.
var unreadableName = regexp.MustCompile(`^` + regexp.QuoteMeta(unreadablePrefix) + `[0-9]{8}T[0-9]{6}Z(-[0-9]{1,3})?\.json$`)

// readUntold is what is on record. The file is read through the reader's own
// gate, and a session's context may be given what it holds, so only ids of the
// schema's shape and names of the copies there now are taken from it.
func readUntold(root *os.Root) Beside {
	r, _, why := loadUntold(root)
	if why != "" {
		return Beside{}
	}
	ids := func(from []string) (out []string) {
		for _, id := range from {
			if len(id) <= maxIDLen && slugRe.MatchString(id) {
				out = append(out, id)
			}
		}
		return out
	}
	names := func(shape *regexp.Regexp, from []string) (out []string) {
		for _, f := range from {
			if path.Dir(f) == TierRelPath && shape.MatchString(path.Base(f)) && present(root, f) {
				out = append(out, f)
			}
		}
		return out
	}
	return Beside{IDs: ids(r.IDs), Files: names(keptName, r.Files), Taken: ids(r.Taken),
		TipCopies: names(keptName, r.TipCopies), Held: names(keptName, r.Held),
		Records: names(unreadableName, r.Records)}
}

// loadUntold is the record, its bytes, and why the reader will not take it:
// absent where there is none.
func loadUntold(root *os.Root) (untoldRecord, []byte, string) {
	data, why := readKept(root, UntoldRelPath)
	if why != "" {
		return untoldRecord{}, nil, why
	}
	var r untoldRecord
	if err := jsonstrict.Decode(data, &r); err != nil || r.Schema != untoldSchema {
		return untoldRecord{}, nil, "does not decode as one v1 record"
	}
	return r, data, ""
}

// pendingFor is what of the record c can be said about: the ids c holds, so
// nothing is said that the reader did not pass, and the copies.
func pendingFor(root *os.Root, c Checklist) Beside {
	b := readUntold(root)
	held := idSet(c)
	gone := func(id string) bool { return !held[id] }
	b.IDs, b.Taken = slices.DeleteFunc(b.IDs, gone), slices.DeleteFunc(b.Taken, gone)
	if len(b.IDs) == 0 || len(b.Files) == 0 {
		b.IDs, b.Files = nil, nil
	}
	if len(b.Taken) == 0 || len(b.TipCopies) == 0 {
		b.Taken, b.TipCopies = nil, nil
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
	b.Taken, b.TipCopies = union(b.Taken, o.Taken), union(b.TipCopies, o.TipCopies)
	b.Held, b.Records = union(b.Held, o.Held), union(b.Records, o.Records)
	return b
}

// named is every file b names, which is what telling b tells of.
func (b Beside) named() []string {
	return union(union(b.Files, b.TipCopies), union(b.Held, b.Records))
}

// recordUntold adds b to the record, before anything is replaced. A record the
// reader will not take is set aside first, as an unreadable list is, and listed
// in the new one; the answer is the name it went to, or "". Where m is a move,
// taking the move back puts the record back as it was.
func recordUntold(root *os.Root, b Beside, m *moving) (aside string, err error) {
	_, prev, why := loadUntold(root)
	if why != "" && why != absent {
		if aside, err = keepUnreadable(root, UntoldRelPath, time.Now()); err != nil {
			return "", err
		}
		if aside != "" {
			name := aside
			if m != nil {
				m.did(func() error { return root.Rename(name, UntoldRelPath) })
			}
			b.Records = append(b.Records, name)
		}
	}
	all := readUntold(root).And(b)
	data, err := json.Marshal(untoldRecord{Schema: untoldSchema, IDs: all.IDs, Files: all.Files,
		Taken: all.Taken, TipCopies: all.TipCopies, Held: all.Held, Records: all.Records})
	if err != nil {
		return "", fmt.Errorf("checklist: encoding: %w", err)
	}
	if err := writeFile(root, "write-untold", UntoldRelPath, append(data, '\n')); err != nil {
		if aside != "" && m == nil {
			_ = root.Rename(aside, UntoldRelPath)
		}
		return "", err
	}
	if m != nil {
		m.did(func() error {
			if why != "" {
				return removeIfThere(root, UntoldRelPath)
			}
			return fsutil.WriteFileAtomicInRoot(root, UntoldRelPath, prev, storePerm)
		})
	}
	return aside, nil
}

// Told records that b has been said to someone, so no later read says it again.
// The record stays where it names a file b does not, and where it cannot be
// removed now: saying it twice costs a line.
func Told(repoRoot string, b Beside) {
	told := b.named()
	if len(told) == 0 {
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
		// What a record the reader will not take holds has not been told.
		if _, _, why := loadUntold(root); why != "" {
			return nil
		}
		for _, f := range readUntold(root).named() {
			if !slices.Contains(told, f) {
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
