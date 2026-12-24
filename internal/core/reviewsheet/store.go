package reviewsheet

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/fsutil"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// ErrNoSheet is a write that needs an open sheet and found none.
var ErrNoSheet = errors.New("reviewsheet: no open sheet holds this branch's rounds")

// ErrNoRound is a disposition set for a round the sheet does not hold.
var ErrNoRound = errors.New("reviewsheet: the sheet holds no such round")

// Store is the account's store of sheets for one repository, under abcd's
// home and keyed on the repository's root commit.
type Store struct {
	// Reached says whether the default branch, as last fetched, reaches a
	// commit: a sheet whose last reviewed head it reaches is closed, and the
	// next write on its branch opens a new one. A nil Reached closes nothing.
	Reached func(head string) bool

	home string
	root string
	now  func() time.Time

	mu   sync.Mutex
	last time.Time
}

// Open is the store of the repository at dir, under home, the person's home
// directory: the folder is keyed on the repository's root commit, so every
// worktree of the repository writes to one place. "" for home names no store
// and refuses. It makes nothing: the folder appears with the first write. The
// loop's writer (itd-2612181318193433, step 3) is its production caller.
func Open(home, dir string) (*Store, error) {
	root, err := gitutil.RootCommit(dir)
	if err != nil {
		return nil, fmt.Errorf("reviewsheet: reading the repository's root commit: %w", err)
	}
	s, err := openRoot(home, root)
	if err != nil {
		return nil, err
	}
	s.Reached = func(head string) bool {
		ref := gitutil.DefaultRef(dir)
		if ref == "" {
			return false
		}
		ok, err := gitutil.IsAncestor(dir, head, ref)
		return err == nil && ok
	}
	return s, nil
}

// openRoot is the store for the repository whose root commit is root, under
// home. It makes nothing: the folder appears with the first write.
func openRoot(home, root string) (*Store, error) {
	if home == "" {
		return nil, errors.New("reviewsheet: this process has no home for the store")
	}
	if !commitRe.MatchString(root) {
		return nil, errors.New("reviewsheet: no root commit names the repository")
	}
	return &Store{home: home, root: root, now: func() time.Time { return time.Now().UTC() }}, nil
}

// openStore opens the store's folder, making it when create is set.
func (s *Store) openStore(create bool) (*os.Root, error) {
	rel := abcdhome.Rel(StoreLeaf, s.root)
	if create {
		return fsutil.EnsureHomeScope(s.home, rel, abcdhome.DirMode)
	}
	return fsutil.OpenHomeScope(s.home, rel)
}

// openStoreIfAny opens the store's folder for a write that needs a sheet
// already in it, making nothing: a store that does not exist holds no sheet,
// so the write is refused with ErrNoSheet and leaves no empty folder behind.
func (s *Store) openStoreIfAny() (*os.Root, error) {
	root, err := s.openStore(false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err) {
			return nil, ErrNoSheet
		}
		return nil, err
	}
	return root, nil
}

// stamp is the moment of a write: the clock's, and strictly after the last
// this process stamped, so two writes of one process are ordered whatever the
// clock's grain.
func (s *Store) stamp() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.now().UTC().Truncate(time.Microsecond)
	if !t.After(s.last) {
		t = s.last.Add(time.Microsecond)
	}
	s.last = t
	return t
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the system's randomness failing is not a state to write through
	}
	return hex.EncodeToString(b)
}

func newSheetID(at time.Time) string {
	return fmt.Sprintf("sht-%s%06d-%s", at.Format("060102150405"), at.Nanosecond()/1000, randHex(4))
}

func fileName(kind string, at time.Time, w Route) string {
	return fmt.Sprintf("%s-%s-%s-%s.json", kind, at.Format(stampLayou), w, randHex(4))
}

// stale lists the sheets last written more than Keep ago, counted from the
// day of their last write (D1). A store that cannot be listed lists none: the
// bound only stops it growing. A write treats a stale sheet as gone (pick
// passes it over) and removes it only once the write has succeeded, so a
// refused call deletes nothing.
func (s *Store) stale(root *os.Root, now time.Time) map[string]bool {
	ids, err := listSheets(root)
	if err != nil {
		return nil
	}
	var out map[string]bool
	for _, id := range ids {
		last := sheetTime(id)
		sub, err := openSheet(root, id)
		if err != nil {
			continue
		}
		if names, err := listDir(sub); err == nil {
			for _, n := range names {
				if at, ok := stampOf(n); ok && at.After(last) {
					last = at
				}
			}
		}
		sub.Close()
		if now.Sub(last) > Keep {
			if out == nil {
				out = map[string]bool{}
			}
			out[id] = true
		}
	}
	return out
}

// prune removes the sheets stale found, after a write that succeeded.
func (s *Store) prune(root *os.Root, stale map[string]bool) {
	for id := range stale {
		_ = root.RemoveAll(id)
	}
}

// closed says whether a sheet has ended: the default branch, as last fetched,
// reaches the head it last reviewed. A landed event never closes one; the split
// at a squash or rebase merge is the reader's.
func (s *Store) closed(st *sheetState) bool {
	return st.LastHead != "" && s.Reached != nil && s.Reached(st.LastHead)
}

// pick finds the sheet a write belongs to: the newest open sheet of the
// branch (for a loop lane, of its run), or, with create, a new one.
func (s *Store) pick(root *os.Root, t Target, create bool, at time.Time, skip map[string]bool) (id string, st *sheetState, opened bool, notice string, err error) {
	if !t.NewSheet {
		ids, lerr := listSheets(root)
		if lerr != nil && !errors.Is(lerr, fs.ErrNotExist) {
			return "", nil, false, "", lerr
		}
		skipped := 0
		for _, cand := range slices.Backward(ids) {
			if skip[cand] {
				continue
			}
			m, merr := readMeta(root, cand)
			if merr != nil {
				skipped++
				continue
			}
			if m.Branch != t.Branch || t.Route == RouteLoop && m.Run != t.Run {
				continue
			}
			sh, rerr := readSheet(root, cand)
			if rerr != nil {
				skipped++
				continue
			}
			if skipped > 0 {
				notice = fmt.Sprintf("%d stored review sheet(s) could not be read and were passed over", skipped)
			}
			// Only the newest sheet of the branch (of the run, for a loop
			// lane) can take a write: when it has ended, an older one left
			// open by --new-sheet is an abandoned change, not this one.
			if s.closed(sh) {
				skipped = 0
				break
			}
			return cand, sh, false, notice, nil
		}
		if skipped > 0 {
			notice = fmt.Sprintf("%d stored review sheet(s) could not be read and were passed over", skipped)
		}
	}
	if !create {
		return "", nil, false, notice, ErrNoSheet
	}
	id = newSheetID(at)
	if err := root.Mkdir(id, abcdhome.DirMode); err != nil {
		return "", nil, false, notice, err
	}
	m := meta{Schema: SchemaVersion, ID: id, Branch: t.Branch, Route: t.Route, OpenedAt: at}
	if t.Route == RouteLoop {
		m.Run = t.Run
	}
	if err := putJSON(root, id+"/"+openFile, m); err != nil {
		_ = root.RemoveAll(id)
		return "", nil, false, notice, err
	}
	return id, &sheetState{Meta: m, Last: at}, true, notice, nil
}

// putJSON writes v as one new file, whole and atomically.
func putJSON(root *os.Root, rel string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) >= maxFile {
		return fmt.Errorf("the record is %d bytes, past the %d a sheet's file may hold", len(b), maxFile)
	}
	return fsutil.WriteFileAtomicInRoot(root, rel, append(b, '\n'), abcdhome.FileMode)
}
