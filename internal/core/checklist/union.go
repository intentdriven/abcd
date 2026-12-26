package checklist

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"time"
)

// union.go — one list out of the files a working copy can hold it in
// (iss-2612241040232726). The list is at FileRelPath. A released abcd knows it
// as OldFileRelPath and writes there when nothing blocks that name, and both
// write the copy at LastGoodRelPath. A reader takes every entry any of the
// three holds, so no write of one program hides an entry only another wrote.

// source is one of the files as a read found it: its list when why is "", else
// why it cannot be used, as load's clause or absent.
type source struct {
	rel  string
	list Checklist
	why  string
}

func (s source) read() bool { return s.why == "" }

// failed says the file is there and cannot be used.
func (s source) failed() bool { return s.why != "" && s.why != absent }

// lists is one read of the three files. blocked says OldFileRelPath is the
// folder that keeps a released abcd from writing, which holds no list.
type lists struct {
	old, live, mirror source
	blocked           bool
}

// readLists judges the three files. The old name is read first: a list being
// moved is at its new name before it leaves the old one, so a read that misses
// it there finds it at the new one.
func readLists(root *os.Root, judge func(rel string) (Checklist, string)) lists {
	one := func(rel string) source {
		c, why := judge(rel)
		return source{rel: rel, list: c, why: why}
	}
	l := lists{old: source{rel: OldFileRelPath, why: absent}, blocked: isDir(root, OldFileRelPath)}
	if !l.blocked {
		l.old = one(OldFileRelPath)
		// The block can be made between the look and the read.
		if l.old.failed() && isDir(root, OldFileRelPath) {
			l.old, l.blocked = source{rel: OldFileRelPath, why: absent}, true
		}
	}
	_ = step("read-between")
	l.live, l.mirror = one(FileRelPath), one(LastGoodRelPath)
	return l
}

func isDir(root *os.Root, rel string) bool {
	fi, err := root.Lstat(rel)
	return err == nil && fi.IsDir()
}

// merged is the lists that read, made one.
type merged struct {
	// list has no drop commit on any item: they are in commits.
	list Checklist
	// commits is the drop commits any file holds inside an item, by the id the
	// result lists that work under and by branch name.
	commits map[string]map[string]string
	// other is the ids that in this result stand for another piece of work
	// than the one the drop tips' file knows them by, so no entry of that file
	// under them applies.
	other map[string]bool
	// differed is the ids two files hold differently, and losing the files
	// whose version of one of them the result does not take.
	differed, losing []string
}

// carrying is the list with each dropped item's commits back on it.
func (m merged) carrying() Checklist {
	c := m.list
	c.Items = slices.Clone(c.Items)
	for i := range c.Items {
		if c.Items[i].State == Dropped {
			c.Items[i].DroppedHeads = maps.Clone(m.commits[c.Items[i].ID])
		}
	}
	return c
}

// sameBesidesCommits says a and b differ at most in their drop commits, which
// the lists do not keep: every file's are carried to the drop tips' file.
func sameBesidesCommits(a, b Item) bool {
	a.DroppedHeads, b.DroppedHeads = nil, nil
	return reflect.DeepEqual(a, b)
}

// work is one piece of work as a file names it: an id and the title under it.
type work struct{ id, title string }

// merge makes one list of the files that read, holding every id any of them
// holds. Where the new name and the old hold one id differently, the file
// written later wins, the new name on a tie: a released abcd writes the old one
// only while nothing blocks it. The copy ranks last: it gives the ids neither
// has, and of an id they hold under its title nothing, so a copy left behind by
// a stopped write brings no finished entry back.
//
// Where the two hold one id under two titles, the new name's keeps the id
// whichever was written later: the drop tips' file is keyed by id, and what it
// holds was recorded for that list's work.
func merge(l lists) merged {
	var ranked []source
	for _, s := range []source{l.live, l.old} {
		if s.read() {
			ranked = append(ranked, s)
		}
	}
	slices.SortStableFunc(ranked, func(a, b source) int { return stamped(b.list).Compare(stamped(a.list)) })
	if l.mirror.read() {
		ranked = append(ranked, l.mirror)
	}
	var m merged
	if len(ranked) == 0 {
		return m
	}
	m.list = ranked[0].list
	m.list.Items = slices.Clone(m.list.Items)
	at := map[string]int{}
	for i, it := range m.list.Items {
		at[it.ID] = i
	}
	add := func(it Item) {
		at[it.ID] = len(m.list.Items)
		m.list.Items = append(m.list.Items, it)
	}
	// second is the entries under another title than the one their id has, and
	// copied the same as the copy holds them.
	var second, copied []Item
	// A list may hold any number of entries, so every lookup below is by key.
	differed := map[string]bool{}
	differ := func(id, rel string) {
		if !differed[id] {
			differed[id] = true
			m.differed = append(m.differed, id)
		}
		m.losing = appendNew(m.losing, rel)
	}
	for _, s := range ranked[1:] {
		if stamped(s.list).After(stamped(m.list)) {
			m.list.UpdatedAt, m.list.UpdatedBy = s.list.UpdatedAt, s.list.UpdatedBy
		}
		for _, it := range s.list.Items {
			i, held := at[it.ID]
			switch {
			case !held:
				add(it)
			case sameBesidesCommits(m.list.Items[i], it):
			case s.rel == LastGoodRelPath:
				if m.list.Items[i].Title != it.Title {
					copied = append(copied, it)
				}
			case m.list.Items[i].Title != it.Title && s.rel == FileRelPath:
				// Only the old name ranks above the new, so it is its entry
				// that moves to another id.
				differ(it.ID, OldFileRelPath)
				second = append(second, m.list.Items[i])
				m.list.Items[i] = it
			default:
				differ(it.ID, s.rel)
				if m.list.Items[i].Title != it.Title {
					second = append(second, it)
				}
			}
		}
	}
	// Another title is another piece of work under one id, so both are listed,
	// the second under an id of its own. Every id any file holds is in the list
	// by now, so the one chosen is free in all of them.
	spare := spares{at: at, walked: map[spareKey]*walk{}}
	moved, given := map[work]string{}, map[string]bool{}
	for _, it := range second {
		id, free := spare.id(m.list.Items, it)
		moved[work{it.ID, it.Title}] = id
		if free {
			it.ID, given[id] = id, true
			add(it)
		}
	}
	// The copy's other title is never added from the copy. Where no entry of
	// the result has that title, the copy is kept beside before it is written
	// over.
	titles := make(map[string]bool, len(m.list.Items))
	for _, it := range m.list.Items {
		titles[it.Title] = true
	}
	for _, it := range copied {
		if !titles[it.Title] {
			differ(it.ID, LastGoodRelPath)
		}
	}
	// Each file's commits go with the work that file holds them on.
	for _, s := range ranked {
		for _, it := range s.list.Items {
			if len(it.DroppedHeads) == 0 {
				continue
			}
			id, renamed := moved[work{it.ID, it.Title}]
			if !renamed {
				if m.list.Items[at[it.ID]].Title != it.Title {
					continue
				}
				id = it.ID
			}
			m.record(id, it.DroppedHeads)
		}
	}
	// The drop tips' file knows an id by the work the new name has under it,
	// or else the copy, or else the old name.
	known := map[string]string{}
	for _, s := range []source{l.old, l.mirror, l.live} {
		if s.read() {
			for _, it := range s.list.Items {
				known[it.ID] = it.Title
			}
		}
	}
	m.other = map[string]bool{}
	for i, it := range m.list.Items {
		if given[it.ID] || known[it.ID] != it.Title {
			m.other[it.ID] = true
		}
		m.list.Items[i].DroppedHeads = nil
	}
	return m
}

// record adds heads to the commits of id. A branch already there, under this
// spelling or another, keeps the commit of the file that ranks above.
func (m *merged) record(id string, heads map[string]string) {
	if m.commits == nil {
		m.commits = map[string]map[string]string{}
	}
	if m.commits[id] == nil {
		m.commits[id] = maps.Clone(heads)
		return
	}
	for name, sha := range heads {
		if _, held := m.commits[id][name]; !held && !respells(m.commits[id], name) {
			m.commits[id][name] = sha
		}
	}
}

// stamped is when c says it was written. Validate takes any RFC 3339 spelling,
// an offset and a fraction among them, so two stamps are compared as times and
// not as text.
func stamped(c Checklist) time.Time {
	t, _ := time.Parse(time.RFC3339, c.UpdatedAt)
	return t
}

func appendNew(to []string, s string) []string {
	if slices.Contains(to, s) {
		return to
	}
	return append(to, s)
}

// spares hands out ids to entries listed a second time. Ids are only ever
// added to the list, so what one search passed stays taken, and the next one
// for the same base starts after it: long ids that are alike once cut to the
// length bound cost no more than ids that differ.
type spares struct {
	at     map[string]int
	walked map[spareKey]*walk
}

// spareKey is a base and how many digits follow it.
type spareKey struct {
	base   string
	digits int
}

// walk is one key's search so far: every number below next is taken, under one
// of titles, which maps each to an id that has it.
type walk struct {
	next   int
	titles map[string]string
}

// id is the first of it.ID-2, -3, … that no item holds, and true; or, where
// one of them already holds it's title, that id and false, so reading the same
// files again adds nothing.
func (s spares) id(items []Item, it Item) (string, bool) {
	for digits, low, high := 1, 2, 10; ; digits, low, high = digits+1, high, high*10 {
		base := it.ID
		if len(base)+1+digits > maxIDLen {
			base = strings.TrimRight(base[:maxIDLen-1-digits], "-")
		}
		key := spareKey{base, digits}
		w := s.walked[key]
		if w == nil {
			w = &walk{next: low, titles: map[string]string{}}
			s.walked[key] = w
		}
		if id, held := w.titles[it.Title]; held {
			return id, false
		}
		for ; w.next < high; w.next++ {
			id := fmt.Sprintf("%s-%d", base, w.next)
			i, taken := s.at[id]
			if !taken {
				return id, true
			}
			if items[i].Title == it.Title {
				return id, false
			}
			w.titles[items[i].Title] = id
		}
	}
}

// answer is the Read result for one read of the files.
func answer(l lists) Result {
	m := merge(l)
	res := Result{Checklist: m.carrying(), otherWork: m.other}
	primaries := []source{l.live, l.old}
	var readNames, faults []string
	for _, s := range primaries {
		switch {
		case s.read():
			readNames = append(readNames, path.Base(s.rel))
		case s.failed():
			faults = append(faults, path.Base(s.rel)+" "+s.why)
		}
	}
	switch {
	case len(readNames) > 0:
		if l.mirror.failed() {
			faults = append(faults, path.Base(l.mirror.rel)+" "+l.mirror.why)
		}
		res.Source = FromFile
		res.Reason = "Read " + strings.Join(readNames, " and ") + ", which validated and scanned clean."
		if len(faults) > 0 {
			res.Warn, res.PassedOver = true, true
			res.Reason = "Passed over, because " + strings.Join(faults, ", and ") + ". " + res.Reason +
				repairs(l.blocked, l.live, l.old, l.mirror)
		}
		if len(readNames) > 1 {
			res.Warn = true
			res.Reason += " An earlier abcd wrote checklist.json, so the list shown holds the entries of both."
			if len(m.differed) > 0 {
				res.Reason += " They differ on " + idList(m.differed) +
					": the next write keeps the losing file beside the list."
			}
		}
	case l.mirror.read():
		res.Source, res.PassedOver = FromLastGood, true
		if len(faults) == 0 {
			faults = []string{path.Base(FileRelPath) + " " + absent}
		}
		res.Reason = "Showing the last good copy, because " + strings.Join(faults, ", and ") +
			"; the copy was written by a checked write and validated and scanned clean again." +
			repairs(l.blocked, primaries...)
	case len(faults) == 0 && !l.mirror.failed():
		// The folder is made only on the way to writing a list, so beside it
		// "never written" would claim more than the read knows.
		if l.blocked {
			return Result{Source: FromNothing, Reason: "No checklist to show: " + path.Base(FileRelPath) + " and " +
				path.Base(LastGoodRelPath) + " are absent, though the folder checklist.json/ is there, so a list may have been kept here. " +
				"Leave the folder where it is."}
		}
		return Result{Source: FromNothing, Reason: "No checklist has been written in this working copy yet."}
	default:
		if len(faults) == 0 {
			faults = []string{path.Base(FileRelPath) + " " + absent}
		}
		return Result{Source: FromNothing, Reason: "No checklist to show: " + strings.Join(faults, ", ") +
			", and " + path.Base(LastGoodRelPath) + " " + l.mirror.why + "." +
			repairs(l.blocked, l.live, l.old, l.mirror)}
	}
	return res
}

// repairs says what puts each failed file right, and, where the old name is the
// folder, that it stays: no repair goes through taking the block away.
func repairs(blocked bool, sources ...source) string {
	var b strings.Builder
	for _, s := range sources {
		if !s.failed() {
			continue
		}
		if how := repair(s); how != "" {
			b.WriteString(" For " + path.Base(s.rel) + ": " + how + ".")
		}
	}
	if blocked && b.Len() > 0 {
		b.WriteString(" Leave the folder checklist.json/ where it is.")
	}
	return b.String()
}

// repair is what puts one failed file right, by the clause load gave.
func repair(s source) string {
	name := path.Base(s.rel)
	switch {
	case s.why == clauseFolder:
		return "move that folder away; nothing in it is touched"
	case s.why == clauseShared:
		return "as its owner, chmod 600 " + name
	case s.why == clauseOwner:
		return "its owner, or an administrator, gives it to this account (chown)"
	case s.why == clauseLinked:
		return "copy it to a new file and rename that over it, or remove its other name"
	case strings.HasPrefix(s.why, secretClause):
		return "remove the secret from it"
	case s.why == scannerDown:
		return "repair what `abcd lint` names"
	case strings.HasPrefix(s.why, trackedRespelt):
		return respeltRepair
	case strings.HasPrefix(s.why, "is tracked"):
		return "untrack it with `git rm --cached`"
	case strings.HasPrefix(s.why, "does not decode"), strings.HasPrefix(s.why, "fails the schema"):
		return "repair it, or update abcd if a newer abcd wrote it"
	}
	return "move that one file aside"
}

// lacking is the first id of had that c does not hold, or "".
func lacking(c Checklist, had []string) string {
	held := idSet(c)
	for _, id := range had {
		if !held[id] {
			return id
		}
	}
	return ""
}

func itemIDs(c Checklist) []string {
	ids := make([]string, len(c.Items))
	for i, it := range c.Items {
		ids[i] = it.ID
	}
	return ids
}

// idSet is the ids c holds.
func idSet(c Checklist) map[string]bool {
	ids := make(map[string]bool, len(c.Items))
	for _, it := range c.Items {
		ids[it.ID] = true
	}
	return ids
}

// present says rel names something in the checkout, a link included.
func present(root *os.Root, rel string) bool {
	_, err := root.Lstat(rel)
	return !errors.Is(err, fs.ErrNotExist)
}
