package checklist

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// moved.go — the name the list goes by now, and how releases from before it
// are kept off it (iss-2612241040232726). Their saves have two steps: a new
// list is renamed onto checklist.json, then the last good copy is overwritten.
// Both ran even after the release failed to read the list it found, so what
// only that list held was lost from both names. The latest of them
// can move an unreadable list out of the way beforehand, yet none preserves
// the copy it overwrites.
//
// Hence FileRelPath for the list, and a directory at OldFileRelPath, where
// those releases still look. The operating system refuses to rename a file
// onto a directory, so their save ends there and the copy they can read stays
// as it was. This release creates the directory the first time it moves the
// list, during a write or a session start; before that, the old name is
// unguarded.

// OldFileRelPath is the name a released abcd knows the list by.
const OldFileRelPath = TierRelPath + "/checklist.json"

// noteName and note are what the folder holds, for a person who opens it.
const (
	noteName = "the-list-has-moved.txt"
	note     = "The checklist of this working copy is in checklist.live.json, beside this folder.\n" +
		"An earlier abcd looks for it under this folder's name, and the folder keeps it\n" +
		"from writing over the list. Update abcd to read and write the list, and leave\n" +
		"this folder where it is.\n"
)

// Beside is what a write kept next to the list rather than replace it.
type Beside struct {
	// Replaced is the file the reader could not use and the write set aside,
	// repo-relative.
	Replaced string
	// Aside is the name a second such file was set aside as.
	Aside []string
	// Files is the copies of the files whose version of an entry the write did
	// not take.
	Files []string
	// IDs is the entries two files held differently, and MoreIDs how many more
	// of them there was no room to record.
	IDs     []string
	MoreIDs int
	// Taken is the entries under which the write took a recorded commit out of
	// the drop tips' file, and TipCopies the copies of that file as it was.
	Taken, TipCopies []string
	// Held is the kept names of what a move took from the old name and the list
	// does not hold all of.
	Held []string
	// Before is the kept names of files as they were before a change, whether or
	// not that change was saved.
	Before []string
	// Records is the names a record of what was still to be told was set aside
	// under, where the reader would not take it.
	Records []string
	// Secrets is the names, of those set aside, whose file the reader passed
	// over for a secret it carries.
	Secrets []string
	// Earlier is the names an earlier write set files aside under without
	// saying so, and EarlierSecrets those of them that hold a secret.
	Earlier, EarlierSecrets []string
	// Older says more was kept than the record had room to name.
	Older bool
	// Unread is why checklist.untold.json was not taken, a clause that follows
	// its name, or "".
	Unread string
	// asided is every name this write set a file aside as, which saying the
	// write tells of.
	asided []string
	// renamed is, by the name it had, the name of each file set aside over its
	// mode (modeRemedy, Result.ReasonAfter).
	renamed map[string]string
	// relied is the files this write counts on to hold what it replaces: the
	// copies it keeps and the drop tips' file.
	relied []redundant
}

// SecretHeld is a sentence for each file a secret caused to be set aside, by
// name, and "" when there is none. It gives the reason and says nothing of the
// bytes there now, which a person may since have changed.
func (b Beside) SecretHeld() string {
	return secretSentences(b.Secrets)
}

// secretSentences is bounded as copyList is, so that a session
// start can carry the whole line, and carrying it is what ends the telling.
func secretSentences(names []string) string {
	older := max(len(names)-namedIDs, 0)
	says := make([]string, 0, len(names)-older)
	for _, name := range names[older:] {
		says = append(says, "A secret is why "+name+" was set aside; the file is the person's to read and remove.")
	}
	if older > 0 {
		says = append(says, fmt.Sprintf("A secret is why %d more files beside them were set aside too, and they are as much the person's.", older))
	}
	return strings.Join(says, " ")
}

// namedIDs is how many ids a sentence about differing files spells out; the
// rest it counts, so its length does not grow with the list.
const namedIDs = 5

func idList(ids []string, more int) string {
	shown := ids[:min(len(ids), namedIDs)]
	if rest := len(ids) - len(shown) + more; rest > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(shown, ", "), rest)
	}
	return strings.Join(shown, ", ")
}

// secretsSaid is err naming each file a secret made the write set aside that is
// still there: no later read mentions one.
func secretsSaid(root *os.Root, err error, b Beside) error {
	b.Secrets = slices.DeleteFunc(slices.Clone(b.Secrets), func(name string) bool { return gone(root, name) })
	if said := b.SecretHeld(); said != "" {
		return fmt.Errorf("%w. %s", err, strings.TrimSuffix(said, "."))
	}
	return err
}

// Differed is the sentences that say what is kept beside the list and why, and
// "" when there is none to say. The ids passed the reader's checks, and the
// names are abcd's own.
func (b Beside) Differed() string {
	var says []string
	if len(b.IDs) > 0 || len(b.Files) > 0 {
		s := "The checklist files differed"
		if len(b.IDs) > 0 {
			s += " on " + idList(b.IDs, b.MoreIDs)
		}
		if len(b.Files) > 0 {
			s += "; what the list did not take is kept as " + copyList(b.Files)
		}
		says = append(says, s+".")
	}
	if len(b.Taken) > 0 || len(b.TipCopies) > 0 {
		s := "Drop tips recorded in checklist.dropped-heads.json"
		if len(b.Taken) > 0 {
			s += " under " + idList(b.Taken, 0) + " no longer apply, since other work has that id now"
		} else {
			s += " no longer apply where other work has the id now"
		}
		if len(b.TipCopies) > 0 {
			s += "; the file as it was is kept as " + copyList(b.TipCopies)
		}
		says = append(says, s+".")
	}
	if len(b.Held) > 0 {
		says = append(says, "A move of the list kept what it had taken from checklist.json, which the list "+
			"may not hold all of, as "+copyList(b.Held)+".")
	}
	if len(b.Before) > 0 {
		says = append(says, "What a file held before a change to the list is kept as "+copyList(b.Before)+".")
	}
	if len(b.Earlier) > 0 {
		says = append(says, "An earlier write set aside, unchanged, what it could not use; it is kept as "+
			copyList(b.Earlier)+".")
		if held := secretSentences(b.EarlierSecrets); held != "" {
			says = append(says, held)
		}
	}
	if len(b.Records) > 0 {
		says = append(says, "What was on record as still to be told could not be read; it is kept as "+
			copyList(b.Records)+".")
	}
	if b.Older {
		says = append(says, "More is kept beside the list than is still on record, in the checklist.kept-, "+
			"checklist.taken- and checklist.unreadable- files.")
	}
	if b.Unread != "" {
		s := "checklist.untold.json, where abcd notes what it has yet to say, " + b.Unread + "."
		if b.Unread == clauseFolder {
			s += " Move that folder away; nothing in it is touched."
		}
		says = append(says, s)
	}
	return strings.Join(says, " ")
}

// copyList is the newest of the copies by name, and how many older there are.
func copyList(files []string) string {
	more := ""
	if len(files) > namedIDs {
		files, more = files[len(files)-namedIDs:], fmt.Sprintf(" and %d older copies beside them", len(files)-namedIDs)
	}
	return strings.Join(files, " and ") + more
}

// protectWait bounds Protect's wait for a writer, which blocks the old name
// itself. A var only so a test can shorten it.
var protectWait = time.Second

// confirm judges the files again, under the lock and before any of them is
// touched, and answers the judgement the write acts on. seen is the read c was
// built on. A file that read then must read the same now. One the read could
// not use keeps that verdict while it is the very file judged, so it is set
// aside whatever it reads as now, and refuses the write where another file
// stands at its name or it now holds an entry c lacks; where this look finds
// a secret in it, that finding is the verdict, so it is said. A transient
// cause (scannerDown, clauseUnread, clauseSwapped) left the read without any
// verdict on the file, so there is none to hold it to: the write is refused
// even if the file is sound by now. With no seen, the files are judged and
// nothing is compared.
func confirm(root *os.Root, sc *scanner.Scanner, seen *lists, c Checklist) (lists, error) {
	now := readLists(root, sc, func(rel string) (Checklist, string) { return load(root, sc, nil, rel) })
	if seen == nil {
		return now, nil
	}
	for _, f := range []struct {
		was source
		is  *source
	}{{seen.old, &now.old}, {seen.live, &now.live}, {seen.mirror, &now.mirror}} {
		// The files come in the order the read took them, and its scanner
		// checked nothing after its first error, so the first one unchecked
		// is where the check failed and the one to name.
		switch f.was.why {
		case scannerDown:
			return now, fmt.Errorf("%w: %s could not be checked, so no file was set aside and nothing was written. "+
				"Run the command again; if it is refused again, repair what `abcd lint` names, or move that one file aside "+
				"yourself, and what only it holds is then no longer in the list", ErrScannerUnavailable, path.Base(f.was.rel))
		case clauseUnread, clauseSwapped:
			return now, &unreadError{file: path.Base(f.was.rel), why: f.was.why}
		}
		var differs bool
		if f.was.failed() {
			// The verdict is on the file the read judged, and on no other. A
			// secret this look finds in another is that file's own verdict.
			another := f.is.why != absent && f.was.seen != f.is.seen && !unchanged(f.was.seen, f.is.seen)
			differs = another && !strings.HasPrefix(f.is.why, secretClause) ||
				f.is.read() && lacking(c, itemIDs(f.is.list)) != ""
		} else {
			differs = f.is.why != f.was.why || !reflect.DeepEqual(f.is.list, f.was.list)
		}
		if differs {
			// A second read that did not go through shows no change.
			switch {
			case f.is.why == f.was.why:
			case failedRead(f.is.why):
				return now, &unreadError{file: path.Base(f.is.rel), why: f.is.why}
			case f.is.why == scannerDown:
				return now, fmt.Errorf("%w: %s could not be checked, so no file was set aside and nothing was written. "+
					"Run the command again", ErrScannerUnavailable, path.Base(f.is.rel))
			}
			return now, &changedError{file: path.Base(f.is.rel)}
		}
		if f.was.failed() && f.is.why != absent && !strings.HasPrefix(f.is.why, secretClause) {
			f.is.list, f.is.why = Checklist{}, f.was.why
		}
	}
	return now, nil
}

// prepared is what settle reads before it changes anything.
type prepared struct {
	all    merged
	rec    ledger
	copies []wanted
	// redundant is the taken files the list or a copy holds all of, and relied
	// the copies counted for one.
	redundant, relied []redundant
	// unread is the names of the taken files that could not be judged.
	unread []string
	// joined is the list a move puts at both names, nil where it moves none.
	joined []byte
}

// redundant is a file with the bytes it was judged by.
type redundant struct {
	rel  string
	data []byte
}

// wanted is a copy the write is to have beside the list: of these bytes, about
// these ids, and already there as have where an earlier write made it.
type wanted struct {
	kind string
	ids  []string
	data []byte
	have string
}

// prepare merges l, reads the record and judges what an earlier move took, and
// reads each file to be copied. It changes nothing that is kept, since settle
// may have stopped waiting for it.
func prepare(ctx context.Context, root *os.Root, l lists, tips tipsPlan) (prepared, error) {
	p := prepared{all: merge(l)}
	var err error
	if p.rec, err = openLedger(ctx, root); err != nil {
		return p, trackedRefusal(err)
	}
	// The list a move saves is held to what the reader takes before anything
	// is changed.
	if !l.blocked && l.old.read() {
		if p.joined, err = listBytes(l.sc, p.all.list); errors.Is(err, ErrScannerUnavailable) {
			return p, err
		} else if err != nil {
			return p, &JoinError{Cause: err}
		}
	}
	// A list is saved with no drop's commit in it, so what holds one is the
	// tips' file as this write leaves it.
	var planned map[string]map[string]string
	if tips.data != nil {
		planned, _, _ = decodeHeads(tips.data)
	}
	// What a move that stopped took from the old name is judged now.
	p.rec.files = slices.DeleteFunc(p.rec.files, func(f keptFile) bool {
		if f.Kind != kindTaken {
			return false
		}
		// One this write cannot read, or cannot look for a copy of, is not
		// judged: it stays on record as it is, for a later write.
		data, why := readKept(root, f.rel())
		if why != "" {
			p.unread = append(p.unread, f.Name)
			return false
		}
		if !listsAll(data, p.all.list, planned) {
			// A copy of the whole file holds it as well as the list would.
			have, err := keptAlready(ctx, root, data)
			if err != nil {
				p.unread = append(p.unread, f.Name)
			}
			if err != nil || have == "" {
				return false
			}
			p.relied = append(p.relied, redundant{have, data})
		}
		p.redundant = append(p.redundant, redundant{f.rel(), data})
		return true
	})
	want := func(kind string, ids []string, data []byte) error {
		// Two files of the same bytes need one copy.
		if slices.ContainsFunc(p.copies, func(w wanted) bool { return w.kind == kind && bytes.Equal(w.data, data) }) {
			return nil
		}
		have, err := keptAlready(ctx, root, data)
		if err != nil {
			return trackedRefusal(err)
		}
		p.copies = append(p.copies, wanted{kind, ids, data, have})
		return nil
	}
	// A file written over or taken away that has a commit the tips' file will not
	// hold is copied too.
	for _, f := range p.all.carried {
		for name, sha := range f.heads {
			if held, _ := commitFor(planned[f.id], name); held != sha {
				p.all.losing, p.all.differed = appendNew(p.all.losing, f.rel), appendNew(p.all.differed, f.id)
			}
		}
	}
	for _, rel := range p.all.losing {
		data, why := readKept(root, rel)
		if failedRead(why) {
			return p, unlookedAt(rel)
		}
		if why != "" {
			return p, fmt.Errorf("checklist: %s %s, so it could not be copied before the write", rel, why)
		}
		// Only what the merge read and the scan passed is copied.
		for _, s := range []source{l.live, l.old, l.mirror} {
			if s.rel == rel && !listIs(s.list)(data) {
				return p, changedAt(rel)
			}
		}
		if err := want(kindDiffered, p.all.differed, data); err != nil {
			return p, err
		}
	}
	// The tips' file is copied too where the write takes an entry out of it.
	if len(tips.replaced) > 0 {
		if err := want(kindTips, tips.replaced, tips.was); err != nil {
			return p, err
		}
	}
	return p, nil
}

// settle makes way for a write of the list, under the lock and after every
// refusal, acting on l, the files as they were last judged: a file the write
// replaces and the reader could not use is set aside, a file whose version of
// an entry the merge does not take is copied, and the old name is made the
// folder, the entries it held written to the list first. Every name it keeps a
// file under is on record before the file is there (untold.go).
// kept is the name the replaced file was set aside as; changed says something
// on disk stays changed, whatever err says.
//
// The drop tips (tips) are written here, before any list, so no commit leaves a
// list before the tips' file holds it. A move takes them back with the rest;
// with no move, untip takes them back should the caller's own write fail.
//
// Where the old name is not yet the folder this is a move, and every file is as
// it was after an err that reverses (takeback.go). The move is returned so the
// caller can reverse it when its own write fails, and call done once it has
// written. With no move, late is what an earlier move left for the caller to
// call done on, once it has written; it is nil where there is nothing. Where
// ctx ends before the first change, nothing is changed.
func settle(ctx context.Context, root *os.Root, l lists, beside *Beside, tips tipsPlan) (kept string, m, late *moving, untip func() error, changed bool, err error) {
	if !l.blocked {
		m = &moving{root: root, beside: beside, names: map[string]string{}, now: map[string][]byte{}}
		defer func() {
			if err == nil || m == nil {
				return
			}
			err = m.refused(err)
			if !Wrote(err) {
				kept, changed = "", false
			}
			m = nil
		}()
	}
	// Everything read before the first change is read within ctx, git's
	// answers among it. Once ctx ends the answer is its error, so no change
	// follows, however long what is still running takes.
	p, err := within(ctx, func() (prepared, error) { return prepare(ctx, root, l, tips) })
	if err != nil {
		return kept, m, nil, nil, changed, err
	}
	all, rec := p.all, p.rec
	// What an earlier write could not say is said with this one's.
	*beside = besideOf(rec.files, all.list, rec.older).And(*beside)
	beside.IDs, beside.Taken = union(beside.IDs, all.differed), union(beside.Taken, tips.replaced)

	for i, f := range rec.files {
		if f.Kind == kindTaken && !slices.Contains(p.unread, f.Name) {
			rec.files[i].Kind = kindSaved
			beside.Held = append(beside.Held, f.rel())
		}
	}
	// What an earlier move took and the list holds all of goes only once the
	// change is written, and stays on record, not yet judged, until then. A
	// write that makes no move takes it away through late.
	for _, r := range p.redundant {
		rec.files = append(rec.files, keptFile{Name: path.Base(r.rel), Kind: kindTaken})
	}
	if m != nil {
		m.redundant, m.unread = p.redundant, p.unread
	} else if len(p.redundant) > 0 {
		late = &moving{root: root, beside: beside, now: map[string][]byte{}, redundant: p.redundant,
			read: []source{l.live, l.old, l.mirror}}
	}

	// Every file this write will keep is named here, and recorded, before any
	// of them is made.
	names := newNamer(root, time.Now())
	record := func(prefix, kind string, ids []string) (string, error) {
		rel, err := names.next(prefix)
		if err != nil {
			return "", fmt.Errorf("checklist: naming what is kept beside: %w", err)
		}
		rec.files = append(rec.files, keptFile{Name: path.Base(rel), Kind: kind, IDs: ids})
		return rel, nil
	}
	type setAside struct {
		from   source
		to     string
		secret bool
	}
	var asides []setAside
	for _, s := range []source{l.live, l.old, l.mirror} {
		if !s.failed() {
			continue
		}
		ok, err := settable(root, s.rel)
		if err != nil {
			return kept, m, nil, nil, changed, fmt.Errorf("%w; for %s: %s", err, path.Base(s.rel), repair(s, goesAhead(l)))
		}
		if !ok {
			continue
		}
		a := setAside{from: s, secret: strings.HasPrefix(s.why, secretClause)}
		kind := kindAside
		if a.secret {
			kind = kindSecret
		}
		if a.to, err = record(unreadablePrefix, kind, nil); err != nil {
			return kept, m, nil, nil, changed, err
		}
		asides = append(asides, a)
	}
	type keep struct {
		to   string
		data []byte
		list *[]string
	}
	var copies []keep
	for _, c := range p.copies {
		list := &beside.Files
		if c.kind == kindTips {
			list = &beside.TipCopies
		}
		if c.have == "" {
			to, err := record(keptPrefix, c.kind, c.ids)
			if err != nil {
				return kept, m, nil, nil, changed, err
			}
			copies = append(copies, keep{to, c.data, list})
			continue
		}
		// A copy used again goes on record again, so a stopped write still
		// has it said.
		if !slices.ContainsFunc(rec.files, func(f keptFile) bool { return f.rel() == c.have }) {
			rec.files = append(rec.files, keptFile{Name: path.Base(c.have), Kind: c.kind, IDs: c.ids})
		}
		*list = union(*list, []string{c.have})
	}
	if m != nil && !l.old.failed() {
		fi, lerr := lookKept(root, OldFileRelPath)
		if lerr != nil && !errors.Is(lerr, fs.ErrNotExist) {
			return kept, m, nil, nil, changed, unlookedAt(OldFileRelPath)
		}
		if lerr == nil && fi.Mode().IsRegular() {
			if m.takenAs, err = record(takenPrefix, kindTaken, nil); err != nil {
				return kept, m, nil, nil, changed, err
			}
		}
	}

	// What the move replaces is copied under a kept name too.
	if m != nil {
		replaced := []string{FileRelPath, LastGoodRelPath}
		if tips.data != nil {
			replaced = append(replaced, DroppedHeadsRelPath)
		}
		for _, rel := range replaced {
			if m.names[rel], err = record(keptPrefix, kindBefore, nil); err != nil {
				return kept, m, nil, nil, changed, err
			}
		}
	}

	// A record the reader will not take is given a set-aside name first, and
	// named in the one that replaces it.
	spoiledAs, onlyRecord := "", false
	if rec.spoiled() {
		// A file found in the tier will be found again, so it alone is no
		// reason to need a record.
		// Nor are the copies a move would hold.
		onlyRecord = !slices.ContainsFunc(rec.files, func(f keptFile) bool {
			return !f.found && f.Kind != kindBefore &&
				!slices.ContainsFunc(p.redundant, func(r redundant) bool { return r.rel == f.rel() })
		})
		switch {
		case !isDir(root, UntoldRelPath):
			if spoiledAs = aliasOf(root, UntoldRelPath); spoiledAs == "" {
				if spoiledAs, err = names.next(unreadablePrefix); err != nil {
					return kept, m, nil, nil, changed, fmt.Errorf("checklist: naming what is kept beside: %w", err)
				}
			}
			rec.files = append(rec.files, keptFile{Name: path.Base(spoiledAs), Kind: kindRecord})
		case !onlyRecord:
			return kept, m, nil, nil, changed, fmt.Errorf("checklist: %s is a folder, so what this write keeps cannot be "+
				"recorded; move that folder away (nothing in it is touched), then run the command again", UntoldRelPath)
		}
	}
	var undoRecord func() error
	var recorded []byte
	if !rec.spoiled() || spoiledAs != "" {
		undoRecord, recorded, err = rec.save(root, spoiledAs)
	}
	switch {
	case errors.Is(err, ErrChanged):
		return kept, m, nil, nil, changed, err
	case onlyRecord && (spoiledAs == "" || errors.Is(err, errNotSetAside)):
		// Nothing needs recording, so what is there is left and said.
		beside.Unread, err = rec.why, nil
	case err != nil && len(asides) > 0:
		// Nothing has been touched: what cannot be done is setting aside.
		s := asides[0].from
		return kept, m, nil, nil, changed, fmt.Errorf("%w; for %s: %s", asideError(s.rel, err), path.Base(s.rel), repair(s, goesAhead(l)))
	case err != nil:
		return kept, m, nil, nil, changed, fmt.Errorf("checklist: what this write keeps beside the list could not be recorded, "+
			"so nothing was written: %w; this account must be able to add a name in %s/ (chmod u+w on it)", err, TierRelPath)
	case spoiledAs != "":
		beside.Records = append(beside.Records, spoiledAs)
	}
	// Past its bound the record names fewer files than this write has to say.
	// The write says that too, so that telling it clears the note with the rest.
	if toSay(rec.files) > maxRecordFiles {
		beside.Older = true
	}
	if m != nil {
		m.unrecord, m.files, m.recorded, m.older, m.list = undoRecord, rec.files, recorded, rec.older, all.list
		m.read = []source{l.live, l.old, l.mirror}
	} else {
		defer func() {
			if err != nil && !changed && undoRecord != nil {
				_ = undoRecord()
			}
		}()
	}

	for _, a := range asides {
		there, err := asideTo(root, a.from, a.to)
		if err != nil {
			if !errors.Is(err, ErrChanged) {
				err = fmt.Errorf("%w; for %s: %s", err, path.Base(a.from.rel), repair(a.from, goesAhead(l)))
			}
			if !there {
				return kept, m, nil, nil, changed, err
			}
		}
		changed = true
		if m != nil {
			m.aside = append(m.aside, a.to)
			m.did(func() error {
				// Where both names still hold it, the second one is all there is
				// to take back.
				switch err := stillOne(root, a.from.rel, a.to); {
				case err == nil:
					return remove(root, "put-back", a.to, want{moved: a.from.seen})
				case isUnlooked(err):
					return err
				}
				return rename(root, "put-back", a.to, a.from.rel, want{moved: a.from.seen}, want{})
			})
		}
		if kept == "" {
			kept, beside.Replaced = a.to, a.from.rel
		} else {
			beside.Aside = append(beside.Aside, a.to)
		}
		if a.secret {
			beside.Secrets = append(beside.Secrets, a.to)
		}
		beside.asided = append(beside.asided, a.to)
		if modeRemedy(a.from.why) != "" {
			if beside.renamed == nil {
				beside.renamed = map[string]string{}
			}
			beside.renamed[a.from.rel] = a.to
		}
		if err != nil {
			return kept, m, nil, nil, changed, err
		}
	}
	for _, c := range copies {
		if err := create(root, "keep", c.to, c.data, storePerm); err != nil {
			return kept, m, nil, nil, changed, fmt.Errorf("checklist: keeping the losing list beside: %w", err)
		}
		changed = true
		if m != nil {
			m.did(func() error {
				return remove(root, "put-back", c.to, holding(c.data).while(somewhere(root, c.data, m.takenAs)(c.to)))
			})
		}
		*c.list = append(*c.list, c.to)
		beside.relied = append(beside.relied, redundant{rel: c.to, data: c.data})
	}
	// A copy an earlier write made is relied on as one made now.
	for _, c := range p.copies {
		if c.have != "" {
			beside.relied = append(beside.relied, redundant{rel: c.have, data: c.data})
		}
	}
	beside.relied = append(beside.relied, p.relied...)
	untip, err = saveTips(root, m, beside, tips, []source{l.live, l.old, l.mirror})
	if err != nil {
		return kept, m, nil, nil, changed, err
	}
	if tips.data != nil {
		beside.relied = append(beside.relied, redundant{rel: DroppedHeadsRelPath, data: tips.data})
	}
	if l.blocked {
		return kept, nil, late, untip, changed, nil
	}

	if err := step(root.Name(), "block"); err != nil {
		return kept, m, nil, nil, changed, err
	}
	// A failed old name is set aside by now, so a regular file here reads.
	fi, lerr := lookKept(root, OldFileRelPath)
	if lerr != nil && !errors.Is(lerr, fs.ErrNotExist) {
		return kept, m, nil, nil, changed, unlookedAt(OldFileRelPath)
	}
	if lerr == nil {
		if fi.Mode().IsRegular() {
			if m.takenAs == "" || p.joined == nil {
				return kept, m, nil, nil, changed, &changedError{file: path.Base(OldFileRelPath)}
			}
			// The list holds every entry before the old name goes.
			data := p.joined
			if err := m.write("write-live", FileRelPath, data, asJudged(l.live)); err != nil {
				return kept, m, nil, nil, changed, err
			}
			changed = true
			if err := m.write("write-mirror", LastGoodRelPath, data, asJudged(l.mirror)); err != nil {
				return kept, m, nil, nil, changed, err
			}
			if why := fileGate(root, FileRelPath); why != "" {
				return kept, m, nil, nil, changed, &NotKeptError{Clause: why, File: FileRelPath}
			}
		}
		if err := m.take(listing(l.old.list)); err != nil {
			return kept, m, nil, nil, changed, err
		}
		changed = true
		// A save that landed since the last look is in the file just taken,
		// which done removes: it is read there, and a change refuses the move,
		// which puts the file back.
		if err := step(root.Name(), "read-taken"); err != nil {
			return kept, m, nil, nil, changed, err
		}
		data, why := readKept(root, m.takenAs)
		if failedRead(why) {
			return kept, m, nil, nil, changed, unlookedAt(OldFileRelPath)
		}
		if why != "" || !listIs(l.old.list)(data) {
			return kept, m, nil, nil, changed, &changedError{file: path.Base(OldFileRelPath)}
		}
		m.took = data
	}
	if err := block(root); err != nil {
		return kept, m, nil, nil, changed, err
	}
	m.did(func() error {
		// Only the folder this move made is taken away.
		switch fi, err := lookKept(root, OldFileRelPath); {
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			return unlookedAt(OldFileRelPath)
		case err != nil || !fi.IsDir():
			return changedAt(OldFileRelPath)
		}
		if err := remove(root, "put-back", OldFileRelPath+"/"+noteName, holding([]byte(note))); err != nil {
			return err
		}
		return remove(root, "put-back", OldFileRelPath, want{folder: true})
	})
	return kept, m, nil, nil, true, nil
}

// listIs says the bytes are the list c.
func listIs(c Checklist) func([]byte) bool {
	return func(data []byte) bool {
		now, err := decode(data)
		return err == nil && reflect.DeepEqual(now, c)
	}
}

// block makes the old name the folder and writes the note into it. The note is
// for a reader of the folder, so a note that cannot be written fails nothing.
func block(root *os.Root) error {
	if err := mkdir(root, "mkdir", OldFileRelPath); err != nil {
		return blockRefusal(err)
	}
	_ = create(root, "note", OldFileRelPath+"/"+noteName, []byte(note), storePerm)
	return nil
}

func blockRefusal(err error) error {
	return fmt.Errorf("checklist: the folder %s/, which keeps an earlier abcd off the list, could not be made: %w; "+
		"it needs this account to be able to add and remove names in %s/, on a disk with room", OldFileRelPath, err, TierRelPath)
}

// OpenError is Protect's answer where a file of the list left the old name
// open. Its words are abcd's own and the reader's fixed clauses, so a session's
// context can carry them.
type OpenError struct{ File, Why string }

func (e *OpenError) Error() string { return "checklist: not moved, because " + e.File + " " + e.Why }

// Sentence is what an OpenError says, as one sentence.
func (e *OpenError) Sentence() string {
	return "The list was not moved, so an earlier abcd may still overwrite it: " + e.File + " " + e.Why + "."
}

// changedError is ErrChanged naming the file.
type changedError struct {
	file string
	// unlooked says a look or a read of the file did not go through, so
	// nothing is known of what is there: it is no other program's save, and a
	// way back stops at it.
	unlooked bool
	// left is what the write saved and did not take back (alsoStays), so it
	// cannot say that nothing was written.
	left []string
}

func (e *changedError) Error() string {
	what := fmt.Sprintf("%v (%s)", ErrChanged, e.file)
	if e.unlooked {
		what = fmt.Sprintf("checklist: %s could not be examined", e.file)
	}
	if len(e.left) > 0 {
		return fmt.Sprintf("%s. %s. Look at what is there, then run the command again", what, strings.Join(e.left, ". "))
	}
	return what + ", so nothing was written; run the command again"
}

// Is matches ErrChanged, so a caller tests for that: a failed look too is one
// the command run again settles.
func (e *changedError) Is(target error) bool { return target == ErrChanged }

// unreadError is ErrChanged for a list file that a transient cause hid from
// the read: abcd does not know its content, so it neither moves nor replaces
// it.
type unreadError struct{ file, why string }

func (e *unreadError) Error() string {
	return fmt.Sprintf("checklist: %s %s, so no file was set aside and nothing was written. Run the command again; "+
		"if it is refused again, stop whatever is writing that file, or move it aside yourself, and what only it holds "+
		"is then no longer in the list", e.file, e.why)
}

func (e *unreadError) Is(target error) bool { return target == ErrChanged }

// Protect blocks the old name where a released abcd could still write over the
// list: a list not yet moved, or a block taken away. A session start calls it.
// It moves an intact list only: where any file fails its checks, whatever the
// cause, it changes nothing and answers an *OpenError naming the file. Where
// there is no checklist it makes nothing. Its scans, its merges, its questions
// to git and its reading of what an earlier move took stop being waited for at
// ctx's deadline, and no move is begun after it: a move not made for that
// reason is ErrLate. A move already begun is finished or taken back.
func Protect(ctx context.Context, repoRoot string) (beside Beside, err error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return beside, fmt.Errorf("checklist: opening the checkout: %w", err)
	}
	defer root.Close()
	if tierState(root) != tierPlain || isDir(root, OldFileRelPath) {
		return beside, nil
	}
	if !present(root, OldFileRelPath) && !present(root, FileRelPath) && !present(root, LastGoodRelPath) {
		return beside, nil
	}
	// Whatever else went wrong once the time ran out, git stopped or a scan
	// cut short, the answer is that the time ran out. A change that stays on
	// disk is told as it is.
	defer func() {
		if err != nil && ctx.Err() != nil && !Wrote(err) && !isDir(root, OldFileRelPath) {
			err = fmt.Errorf("%w: %w", ErrLate, ctx.Err())
		}
	}()
	tracked, err := trackedFiles(ctx, repoRoot)
	if err != nil {
		return beside, trackedRefusal(err)
	}
	if len(tracked) > 0 {
		for _, rel := range askedPaths {
			if entries := tracked[rel]; len(entries) > 0 {
				why := "is tracked by git; " + trackedRepair
				if respelt(rel, entries) {
					why = trackedRespelt + "; " + respeltRepair
				}
				return beside, &OpenError{File: path.Base(rel), Why: why}
			}
		}
		return beside, nil
	}
	err = fsutil.WithFileLockIn(root, LockRelPath, protectWait, func() error {
		if isDir(root, OldFileRelPath) {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !present(root, OldFileRelPath) {
			return block(root)
		}
		// Everything read before the move, under the deadline: the scans
		// and the merge take as long as the lists are large.
		judged, err := within(ctx, func() (judgement, error) { return judgeForMove(ctx, root, repoRoot) })
		if err != nil {
			return err
		}
		_, m, _, _, _, err := settle(ctx, root, judged.lists, &beside, judged.tips)
		var unjoined *JoinError
		if errors.As(err, &unjoined) && !Wrote(err) {
			return &OpenError{File: path.Base(OldFileRelPath), Why: "and the files beside it, joined, would give what no later read accepts (" +
				unjoined.clause() + "); " + joinClears}
		}
		var saved *changedError
		if errors.As(err, &saved) && !Wrote(err) {
			why := "did not read the same a second time"
			if saved.unlooked {
				why = "could not be examined"
			}
			return &OpenError{File: saved.file, Why: why}
		}
		if err != nil {
			return secretsSaid(root, err, beside)
		}
		m.done()
		return nil
	})
	// A writer holding the lock blocks the old name itself.
	if errors.Is(err, fsutil.ErrLockContention) {
		return beside, nil
	}
	return beside, err
}

// judgement is what a move acts on: the lists as judged, and the drop tips it
// writes.
type judgement struct {
	lists lists
	tips  tipsPlan
}

// judgeForMove is the files as a move acts on them, the lists read and scanned
// twice and the drop tips once, or why they are not to be moved. It changes
// nothing.
func judgeForMove(ctx context.Context, root *os.Root, repoRoot string) (judgement, error) {
	none := judgement{}
	sc, err := newScannerContext(ctx, repoRoot)
	if err != nil {
		return none, err
	}
	l := readLists(root, sc, func(rel string) (Checklist, string) { return load(root, sc, nil, rel) })
	for _, s := range []source{l.old, l.live, l.mirror} {
		if s.failed() {
			return none, &OpenError{File: path.Base(s.rel), Why: s.why + "; " + repair(s, goesAhead(l))}
		}
	}
	if err := ctx.Err(); err != nil {
		return none, err
	}
	// The move acts on these judgements and no others: a file that no
	// longer reads as it just did refuses it, before anything is touched.
	judged, err := confirm(root, sc, &l, merge(l).list)
	var moved *changedError
	if errors.As(err, &moved) {
		return none, &OpenError{File: moved.file, Why: "did not read the same a second time"}
	}
	if err != nil {
		return none, err
	}
	// The move takes the commits out of an earlier abcd's list, so it needs a
	// tips' file it can write them to.
	_, tips, err := planDroppedHeads(root, sc, merge(judged), nil, nil)
	var bad *DroppedHeadsError
	if errors.As(err, &bad) {
		s := source{rel: DroppedHeadsRelPath, why: bad.Why}
		return none, &OpenError{File: path.Base(s.rel), Why: s.why + "; " + repair(s, true)}
	}
	return judgement{lists: judged, tips: tips}, err
}
