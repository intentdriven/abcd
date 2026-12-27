package checklist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// untold.go — the files a write keeps beside the list, on record until someone
// has been told of them (iss-2612241040232726). A write chooses the name of
// every file it will keep, records them all, and only then makes them, so a
// write that fails or is stopped part way leaves them to the next read, write or
// session start. A name on record with no file under it says nothing and goes
// with the next write. Whoever says the rest calls Told.

// UntoldRelPath is that record, beside the list.
const UntoldRelPath = TierRelPath + "/checklist.untold.json"

const untoldSchema = "abcd/checklist-untold/v1"

// The names a file is kept under start with these: a copy of a file the write
// did not take everything from, what a move took from the old name, and a file
// the reader could not use.
const (
	keptPrefix       = "checklist.kept-"
	takenPrefix      = "checklist.taken-"
	unreadablePrefix = "checklist.unreadable-"
)

// What a file on record is.
const (
	kindDiffered = "differed" // a list whose version of an entry was not taken
	kindBefore   = "before"   // a file a move replaced, as it was
	kindTips     = "tips"     // the drop tips' file as it was
	kindTaken    = "taken"    // what a move took from the old name, not yet judged
	kindSaved    = "saved"    // what a move took that holds more than the list
	kindAside    = "aside"    // a file that could not be read
	kindSecret   = "secret"   // one that could not be used because it holds a secret
	kindRecord   = "record"   // an earlier record that could not be read
)

// The record's bounds. Reading and clearing it cost no more than these, whatever
// is at its name.
const (
	maxRecordBytes = 128 << 10
	maxRecordFiles = 64
	maxRecordIDs   = 400
)

func nameShape(prefix string) *regexp.Regexp {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(prefix) + `[0-9]{8}T[0-9]{6}Z(-[0-9]{1,3})?\.json$`)
}

// kindName is the whole of a name abcd gives a file of each kind.
var kindName = func() map[string]*regexp.Regexp {
	kept, taken, unreadable := nameShape(keptPrefix), nameShape(takenPrefix), nameShape(unreadablePrefix)
	return map[string]*regexp.Regexp{kindDiffered: kept, kindBefore: kept, kindTips: kept, kindTaken: taken, kindSaved: taken,
		kindAside: unreadable, kindSecret: unreadable, kindRecord: unreadable}
}()

// keptFile is one file on record: its name in the tier, what it is, the entries
// it is about, and how many more of those the record has no room for.
type keptFile struct {
	Name string   `json:"name"`
	Kind string   `json:"kind"`
	IDs  []string `json:"ids,omitempty"`
	More int      `json:"more,omitempty"`
	// found marks a file met in the tier while the record could not be read.
	found bool
}

func (f keptFile) rel() string { return TierRelPath + "/" + f.Name }

// untoldRecord is the record. Older says files were kept that it no longer had
// room to name.
type untoldRecord struct {
	Schema string     `json:"schema"`
	Files  []keptFile `json:"files"`
	Older  bool       `json:"older,omitempty"`
}

// lookKept is the look at a file kept beside, held as a var so a test can
// fail one.
var lookKept = (*os.Root).Lstat

// there says whether a file is at rel. Only the answer that nothing is at the
// name counts as no: a look that errs otherwise says neither, and its error
// comes back.
func there(root *os.Root, rel string) (bool, error) {
	fi, err := lookKept(root, rel)
	switch {
	case err == nil:
		return !fi.IsDir(), nil
	case noSuchName(err):
		return false, nil
	}
	return false, err
}

// gone says rel is known to hold no file, which is what takes its name out of
// what is said or recorded.
func gone(root *os.Root, rel string) bool {
	here, err := there(root, rel)
	return err == nil && !here
}

// lookError refuses a write that cannot tell what is kept beside the list,
// since it would rewrite the record without what it could not see. It is
// ErrChanged: it passes when the command is run again, unless its cause lasts,
// and then says what to do.
type lookError struct {
	found, then string
	cause       error
}

func (e *lookError) Error() string {
	return fmt.Sprintf("checklist: %s, so what is kept beside the list cannot be told and nothing was written. "+
		"Run the command again; if it is refused again, %s", e.found, e.then)
}

// Is matches ErrChanged, as a write's other passing refusals do.
func (e *lookError) Is(target error) bool { return target == ErrChanged }

func (e *lookError) Unwrap() error { return e.cause }

// unseen is the lookError for a look or a listing that failed with err.
func unseen(err error) error {
	return &lookError{
		found: fmt.Sprintf("a look in %s/ failed (%v)", TierRelPath, err),
		then:  "make sure this account can list and search that folder",
		cause: err,
	}
}

// loadUntold is the record, its bytes, and why the reader will not take it:
// absent where there is none. It is read through the reader's own gate, and no
// larger than abcd writes it.
func loadUntold(root *os.Root) (untoldRecord, []byte, string) {
	none := untoldRecord{}
	if fi, err := root.Lstat(UntoldRelPath); err == nil && !fi.IsDir() && fi.Size() > maxRecordBytes {
		return none, nil, "is larger than abcd writes it"
	}
	data, why := readKept(root, UntoldRelPath)
	if why != "" {
		return none, nil, why
	}
	var r untoldRecord
	if len(data) > maxRecordBytes || jsonstrict.Decode(data, &r) != nil || r.Schema != untoldSchema || toSay(r.Files) > maxRecordFiles {
		return none, nil, "does not decode as one v1 record"
	}
	return r, data, ""
}

// oursThere is the files of from that may be said or acted on: each under a
// whole name abcd gives that kind, there now, and not one git tracks, which came
// with the checkout. A session's context may be given what the record holds, so
// only ids of the schema's shape are taken from it. Where git cannot say, none
// is known to be ours, and the error says so; so it does where a file cannot be
// looked at.
func oursThere(ctx context.Context, root *os.Root, from []keptFile) ([]keptFile, error) {
	var out []keptFile
	var rels []string
	seen := map[string]bool{}
	for _, f := range from {
		shape, known := kindName[f.Kind]
		if !known || !shape.MatchString(f.Name) || seen[f.Name] {
			continue
		}
		here, err := there(root, f.rel())
		if err != nil {
			return nil, unseen(err)
		}
		if !here {
			continue
		}
		seen[f.Name] = true
		ids := []string{}
		for _, id := range f.IDs {
			if len(id) <= maxIDLen && slugRe.MatchString(id) {
				ids = append(ids, id)
			}
		}
		f.IDs, f.More = ids, max(f.More, 0)
		out, rels = append(out, f), append(rels, f.rel())
	}
	if len(out) == 0 {
		return nil, nil
	}
	tracked, err := trackedOf(ctx, root.Name(), rels)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(out, func(f keptFile) bool { return len(tracked[f.rel()]) > 0 }), nil
}

// keptAlready is a copy beside that already holds data, or "": a write tried
// again over files nobody changed uses the copy its last try made.
func keptAlready(ctx context.Context, root *os.Root, data []byte) (string, error) {
	var same []keptFile
	// A tier that cannot be listed costs a second copy at worst.
	names, _ := namesLike(root, kindName[kindDiffered])
	for _, name := range names {
		rel := TierRelPath + "/" + name
		if fi, err := root.Lstat(rel); err != nil || fi.Size() != int64(len(data)) {
			continue
		}
		if held, why := readKept(root, rel); why == "" && bytes.Equal(held, data) {
			same = append(same, keptFile{Name: name, Kind: kindDiffered})
		}
	}
	ours, err := oursThere(ctx, root, same)
	if err != nil || len(ours) == 0 {
		return "", err
	}
	return ours[len(ours)-1].rel(), nil
}

// besideOf is what files on record say, the entries among them that c holds, so
// nothing is said of an entry the reader did not pass. What a move took and has
// not judged yet says nothing.
func besideOf(files []keptFile, c Checklist, older bool) Beside {
	held := idSet(c)
	b := Beside{Older: older}
	for _, f := range files {
		var ids []string
		for _, id := range f.IDs {
			if held[id] {
				ids = append(ids, id)
			}
		}
		rel := []string{f.rel()}
		switch f.Kind {
		case kindDiffered:
			b.Files, b.IDs, b.MoreIDs = union(b.Files, rel), union(b.IDs, ids), max(b.MoreIDs, moreOf(f, files))
		case kindTips:
			b.TipCopies, b.Taken = union(b.TipCopies, rel), union(b.Taken, ids)
		case kindSaved:
			b.Held = union(b.Held, rel)
		case kindBefore:
			b.Before = union(b.Before, rel)
		case kindAside:
			b.Earlier = union(b.Earlier, rel)
		case kindSecret:
			b.Earlier, b.EarlierSecrets = union(b.Earlier, rel), union(b.EarlierSecrets, rel)
		case kindRecord:
			b.Records = union(b.Records, rel)
		}
	}
	return b
}

// moreOf is how many of the entries f had no room for are named under no other
// file. The record's room runs out part way through a later file of one write,
// whose ids are then some of an earlier file's: what that one names beyond them
// is not counted again.
func moreOf(f keptFile, files []keptFile) int {
	named := 0
	for _, g := range files {
		if g.Kind == kindDiffered && !slices.ContainsFunc(f.IDs, func(id string) bool { return !slices.Contains(g.IDs, id) }) {
			named = max(named, len(g.IDs)-len(f.IDs))
		}
	}
	return max(f.More-named, 0)
}

// pendingFor is what of the record a read of c can say, a record the reader will
// not take among it.
func pendingFor(ctx context.Context, root *os.Root, c Checklist) Beside {
	r, _, why := loadUntold(root)
	switch why {
	case "":
		files, err := oursThere(ctx, root, r.Files)
		if err != nil {
			return Beside{}
		}
		return besideOf(files, c, r.Older)
	case absent:
		return Beside{}
	}
	return Beside{Unread: why}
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
	b.Before = union(b.Before, o.Before)
	b.Earlier, b.EarlierSecrets = union(b.Earlier, o.Earlier), union(b.EarlierSecrets, o.EarlierSecrets)
	b.asided = union(b.asided, o.asided)
	b.MoreIDs, b.Older = max(b.MoreIDs, o.MoreIDs), b.Older || o.Older
	if b.Unread == "" {
		b.Unread = o.Unread
	}
	return b
}

// onlyThere is b without the names that have no file under them. An undo takes
// away copies and renames set-aside files, so what follows one is filtered.
func (b Beside) onlyThere(root *os.Root) Beside {
	none := func(name string) bool { return gone(root, name) }
	for _, names := range []*[]string{&b.Aside, &b.Files, &b.TipCopies, &b.Held, &b.Before, &b.Records,
		&b.Secrets, &b.Earlier, &b.EarlierSecrets, &b.asided} {
		*names = slices.DeleteFunc(slices.Clone(*names), none)
	}
	return b
}

// named is every file b names, which is what telling b tells of.
func (b Beside) named() []string {
	return slices.Concat(b.Files, b.TipCopies, b.Held, b.Before, b.Records, b.Earlier, b.asided)
}

// ledger is the record as one write holds it, under the lock: the files still to
// be told of, and what was at the record's name before.
type ledger struct {
	files []keptFile
	older bool
	// prev is the record's bytes, why is why they were not taken, and seen is
	// what was at the record's name.
	prev []byte
	why  string
	seen fs.FileInfo
}

// openLedger reads the record for a write. It leaves behind a name with no file
// and a file git tracks; where git cannot say which files those are, or a look
// fails, the write is not to go on, since it would rewrite the record without
// them. So it is where the record itself went unread over something passing.
// Where there is a record the reader will not take, what a move may still have
// to judge is looked for in the tier, and held to the same conditions.
func openLedger(ctx context.Context, root *os.Root) (ledger, error) {
	seen, serr := lookKept(root, UntoldRelPath)
	r, prev, why := loadUntold(root)
	l := ledger{prev: prev, why: why, seen: seen}
	if serr != nil && !errors.Is(serr, fs.ErrNotExist) {
		return l, unseen(serr)
	}
	from, older := r.Files, r.Older
	switch {
	case why == absent:
		return l, nil
	case why == clauseUnread || why == clauseSwapped:
		return l, &lookError{found: path.Base(UntoldRelPath) + " " + why, then: "move that one file aside yourself"}
	case why != "":
		var err error
		if from, older, err = takenThere(root); err != nil {
			return l, unseen(err)
		}
	}
	files, err := oursThere(ctx, root, from)
	l.files, l.older = files, older
	return l, err
}

// listKept is the listing of the tier, held as a var so a test can fail it.
var listKept = func(root *os.Root) ([]fs.DirEntry, error) { return fs.ReadDir(root.FS(), TierRelPath) }

// namesLike is the names in the tier of the shape given, in order.
func namesLike(root *os.Root, shape *regexp.Regexp) ([]string, error) {
	entries, err := listKept(root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if shape.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// takenThere is the files under a name a move gives what it takes, the latest
// of them up to the record's bound, each as not yet judged, and whether there
// were more.
func takenThere(root *os.Root) ([]keptFile, bool, error) {
	names, err := namesLike(root, kindName[kindTaken])
	if err != nil {
		return nil, false, err
	}
	older := len(names) > maxRecordFiles
	if older {
		names = names[len(names)-maxRecordFiles:]
	}
	var files []keptFile
	for _, name := range names {
		files = append(files, keptFile{Name: name, Kind: kindTaken, found: true})
	}
	return files, older, nil
}

// spoiled says something is at the record's name that is not a record.
func (l ledger) spoiled() bool { return l.why != "" && l.why != absent }

// toSay is how many of files there is something to say of, which is what the
// record's bound on files counts. What a move has still to judge is outside it:
// no write may drop one to make room, so there can be more than the bound.
func toSay(files []keptFile) int {
	n := 0
	for _, f := range files {
		if f.Kind != kindTaken {
			n++
		}
	}
	return n
}

// encodeUntold is the record holding files, kept within what a read takes: of
// those there is something to say of the oldest go first, and ids past the room
// for them are counted. Where the whole is then still too long for a read, the
// oldest leave it, judged or not.
func encodeUntold(files []keptFile, older bool) ([]byte, error) {
	files = slices.Clone(files)
	for i := 0; toSay(files) > maxRecordFiles; {
		if files[i].Kind == kindTaken {
			i++
			continue
		}
		files, older = slices.Delete(files, i, i+1), true
	}
	room := maxRecordIDs
	for i := range files {
		if n := len(files[i].IDs); n > room {
			files[i].IDs, files[i].More = files[i].IDs[:room], files[i].More+n-room
		}
		room -= len(files[i].IDs)
	}
	for {
		data, err := json.Marshal(untoldRecord{Schema: untoldSchema, Files: files, Older: older})
		if err != nil {
			return nil, fmt.Errorf("checklist: encoding: %w", err)
		}
		data = append(data, '\n')
		if len(data) <= maxRecordBytes || len(files) == 0 {
			return data, nil
		}
		// As many as the excess is worth at the files' average length.
		n := min((len(data)-maxRecordBytes)*len(files)/len(data)+1, len(files))
		files, older = files[n:], true
	}
}

// storeUntold writes the record holding files, or removes it when there is
// nothing left to hold. w is what was read at its name.
func storeUntold(root *os.Root, files []keptFile, older bool, w want) error {
	if len(files) == 0 && !older {
		return remove(root, "write-untold", UntoldRelPath, w)
	}
	data, err := encodeUntold(files, older)
	if err != nil {
		return err
	}
	_, err = put(root, "write-untold", UntoldRelPath, data, w)
	return err
}

// save writes l as the record, before anything it names is made. spoiledAs is
// the name a record the reader would not take is given first, so it is never
// without one. written is the bytes now there, nil where nothing was written,
// and undo, nil then too, puts the record's name back as it was.
func (l ledger) save(root *os.Root, spoiledAs string) (undo func() error, written []byte, err error) {
	if l.why == absent && len(l.files) == 0 && !l.older {
		return nil, nil, nil
	}
	written, err = encodeUntold(l.files, l.older)
	if err != nil || l.why == "" && len(l.files) > 0 && string(written) == string(l.prev) {
		return nil, nil, err
	}
	if len(l.files) == 0 && !l.older {
		written = nil
	}
	var read want
	switch {
	case l.spoiled():
		read = want{file: l.seen}
	case l.why == "":
		read = holding(l.prev)
	}
	linked := false
	if spoiledAs != "" {
		// An earlier write may have given the record that name already.
		switch err := stillOne(root, UntoldRelPath, spoiledAs); {
		case err == nil:
		case isUnlooked(err):
			return nil, nil, err
		default:
			if err := link(root, "set-aside-record", UntoldRelPath, spoiledAs, read); err != nil {
				if errors.Is(err, ErrChanged) {
					return nil, nil, err
				}
				return nil, nil, asideError(UntoldRelPath, err)
			}
			linked = true
		}
	}
	if err := storeUntold(root, l.files, l.older, read); err != nil {
		// The new name goes only while the record still has the file; another
		// saved over the record leaves spoiledAs the only name it has.
		if linked && remove(root, "aside-unlink", spoiledAs, want{moved: l.seen}.while(func() error {
			return stillOne(root, UntoldRelPath, spoiledAs)
		})) != nil && !gone(root, spoiledAs) {
			err = &writtenError{err: fmt.Errorf("%w; the record as it was is kept as %s", err, spoiledAs)}
		}
		return nil, nil, err
	}
	ours := holding(written)
	return func() error {
		switch {
		case spoiledAs != "":
			return rename(root, "put-back", spoiledAs, UntoldRelPath, want{moved: l.seen}, ours)
		case l.why == absent:
			return remove(root, "put-back", UntoldRelPath, ours)
		}
		_, err := put(root, "put-back", UntoldRelPath, l.prev, ours)
		return err
	}, written, nil
}

func sameFile(root *os.Root, a, b string) bool {
	fa, aerr := root.Lstat(a)
	fb, berr := root.Lstat(b)
	return aerr == nil && berr == nil && os.SameFile(fa, fb)
}

// aliasOf is the set-aside name the file at rel already has, or "": a write
// stopped between giving it that name and replacing it leaves both.
func aliasOf(root *os.Root, rel string) string {
	dir, err := root.Open(TierRelPath)
	if err != nil {
		return ""
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return ""
	}
	shape := kindName[kindRecord]
	for _, e := range entries {
		if name := TierRelPath + "/" + e.Name(); shape.MatchString(e.Name()) && sameFile(root, rel, name) {
			return name
		}
	}
	return ""
}

// namer hands out names for the files one write keeps, none with anything at it.
type namer struct {
	root  *os.Root
	stamp string
	given map[string]bool
}

func newNamer(root *os.Root, now time.Time) *namer {
	return &namer{root: root, stamp: now.UTC().Format("20060102T150405Z"), given: map[string]bool{}}
}

func (n *namer) next(prefix string) (string, error) {
	for i := 1; i <= 100; i++ {
		name := prefix + n.stamp
		if i > 1 {
			name += fmt.Sprintf("-%d", i)
		}
		rel := TierRelPath + "/" + name + ".json"
		if n.given[rel] {
			continue
		}
		_, err := n.root.Lstat(rel)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			n.given[rel] = true
			return rel, nil
		case err != nil:
			return "", err
		}
	}
	return "", errors.New("every name for this second is taken")
}

// Told records that b has been said to someone, so no later read says it again.
// What b does not name stays on record, and so does all of it where the record
// cannot be rewritten now: saying it twice costs a line.
func Told(repoRoot string, b Beside) {
	named := b.named()
	// The note that more was kept is told too, and may be all there is.
	if len(named) == 0 && !b.Older {
		return
	}
	told := map[string]bool{}
	for _, name := range named {
		told[name] = true
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return
	}
	defer root.Close()
	if tierState(root) != tierPlain || gone(root, UntoldRelPath) {
		return
	}
	_ = fsutil.WithFileLockIn(root, LockRelPath, protectWait, func() error {
		// What a record the reader will not take holds has not been told.
		r, data, why := loadUntold(root)
		if why != "" {
			return nil
		}
		rest := slices.DeleteFunc(slices.Clone(r.Files), func(f keptFile) bool {
			shape, known := kindName[f.Kind]
			return !known || !shape.MatchString(f.Name) || told[f.rel()] || gone(root, f.rel())
		})
		older := r.Older && !b.Older
		if len(rest) == len(r.Files) && older == r.Older {
			return nil
		}
		return storeUntold(root, rest, older, holding(data))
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

// Apart is r without the sentence about what is on record, and what that
// sentence names, for a caller that places it itself.
func (r Result) Apart() (Result, Beside) {
	b := r.Untold
	if b.Differed() == "" {
		return r, Beside{}
	}
	r.Reason, r.Warn, r.Untold = r.plainReason, r.plainWarn, Beside{}
	return r, b
}
