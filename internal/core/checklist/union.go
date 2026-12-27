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
	"strconv"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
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
	// seen is the look at the name before the file was read, nil where the
	// look failed or found nothing.
	seen os.FileInfo
}

func (s source) read() bool { return s.why == "" }

// failed says the file is there and cannot be used.
func (s source) failed() bool { return s.why != "" && s.why != absent }

// lists is one read of the three files. blocked says OldFileRelPath is the
// folder that keeps a released abcd from writing, which holds no list.
type lists struct {
	old, live, mirror source
	blocked           bool
	// sc judges the ids a join of these makes up; nil where none could be
	// built, and then nothing read.
	sc *scanner.Scanner
}

// readLists judges the three files. The old name is read first: a list being
// moved is at its new name before it leaves the old one, so a read that misses
// it there finds it at the new one. A move taken back puts the old name's file
// back before it takes the new one away, so where a read found none of the
// three it looks at the old name once more.
func readLists(root *os.Root, sc *scanner.Scanner, judge func(rel string) (Checklist, string)) lists {
	one := func(rel string) source {
		seen, err := lookKept(root, rel)
		c, why := judge(rel)
		// A file judged unusable with no look at which file it is gives a
		// write nothing to hold it to.
		if err != nil && !errors.Is(err, fs.ErrNotExist) && why != "" && why != absent {
			why = clauseUnread
		}
		return source{rel: rel, list: c, why: why, seen: seen}
	}
	l := lists{old: source{rel: OldFileRelPath, why: absent}, blocked: isDir(root, OldFileRelPath), sc: sc}
	if !l.blocked {
		l.old = one(OldFileRelPath)
		// The block can be made between the look and the read.
		if l.old.failed() && isDir(root, OldFileRelPath) {
			l.old, l.blocked = source{rel: OldFileRelPath, why: absent}, true
		}
	}
	_ = step(root.Name(), "read-between")
	l.live, l.mirror = one(FileRelPath), one(LastGoodRelPath)
	if l.old.why == absent && l.live.why == absent && l.mirror.why == absent && !isDir(root, OldFileRelPath) {
		l.old, l.blocked = one(OldFileRelPath), false
	}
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
	// carried is the drop commits of each entry of each file that read.
	carried []fileCommits
	// made is the ids this join made up, and madeFor the id each stands
	// beside.
	made, madeFor []string
}

// fileCommits is the drop commits an entry of the file rel carries, under the id
// the result lists its work under.
type fileCommits struct {
	rel, id string
	heads   map[string]string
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
//
// A second id built here can be caught by a secret pattern although neither
// source id is; it is then built on spareWord instead.
func merge(l lists) merged {
	m := mergeOnce(l, nil)
	barred := map[string]bool{}
	for _, i := range matched(l.sc, m.made) {
		barred[m.madeFor[i]] = true
	}
	if len(barred) > 0 {
		m = mergeOnce(l, barred)
	}
	return m
}

// mergeOnce is merge's one pass. barred is the ids whose second id is built on
// spareWord.
func mergeOnce(l lists, barred map[string]bool) merged {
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
	// from is, for each entry of the result, the stamp of the file it came
	// from. Where the copy's is the newer of the two, the copy was not left by a
	// stopped write, which leaves it no newer than its list, so what the result
	// does not take from it is kept beside before it is written over.
	at, from := map[string]int{}, make([]time.Time, len(m.list.Items))
	for i, it := range m.list.Items {
		at[it.ID], from[i] = i, stamped(ranked[0].list)
	}
	later := func(i int) bool { return l.mirror.read() && stamped(l.mirror.list).After(from[i]) }
	add := func(it Item, stamp time.Time) {
		at[it.ID] = len(m.list.Items)
		m.list.Items, from = append(m.list.Items, it), append(from, stamp)
	}
	// One entry of the result stands for at most one entry of any one file, or a
	// file with two entries of one title would have both taken for one and the
	// other left out. byOld and byCopy are the places that stand for an entry of
	// the old name and of the copy already.
	byOld, byCopy := map[int]bool{}, map[int]bool{}
	claim := func(rel string, i int) {
		switch rel {
		case OldFileRelPath:
			byOld[i] = true
		case LastGoodRelPath:
			byCopy[i] = true
		}
	}
	for i := range m.list.Items {
		claim(ranked[0].rel, i)
	}
	// second is the old name's entries under another title than the one their id
	// has, and copied the same as the copy holds them.
	var second, copied []Item
	secondFrom := map[string]time.Time{}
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
		for _, it := range s.list.Items {
			i, held := at[it.ID]
			switch {
			case !held:
				add(it, stamped(s.list))
				claim(s.rel, at[it.ID])
			case sameBesidesCommits(m.list.Items[i], it):
				claim(s.rel, i)
			case s.rel == LastGoodRelPath:
				if m.list.Items[i].Title != it.Title {
					copied = append(copied, it)
				} else {
					if later(i) {
						differ(it.ID, s.rel)
					}
					claim(s.rel, i)
				}
			case m.list.Items[i].Title != it.Title && s.rel == FileRelPath:
				// Only the old name ranks above the new, so it is its entry
				// that moves to another id.
				differ(it.ID, OldFileRelPath)
				second = append(second, m.list.Items[i])
				secondFrom[it.ID] = from[i]
				delete(byOld, i)
				m.list.Items[i], from[i] = it, stamped(s.list)
			default:
				differ(it.ID, s.rel)
				if m.list.Items[i].Title != it.Title {
					second = append(second, it)
					secondFrom[it.ID] = stamped(s.list)
				} else {
					claim(s.rel, i)
				}
			}
		}
	}
	// Another title is another piece of work under one id, so both are listed,
	// the second under an id of its own. Every id any file holds is in the list
	// by now, so the one chosen is free in all of them. An entry a join before
	// this one listed under such an id, unchanged in all but that id, is this
	// one, which keeps a second join of unchanged files from growing the list.
	listed := indexSpares(m.list.Items, fingerprint)
	spare := spares{at: at, next: map[spareKey]int{}}
	oldAt, given := map[string]string{}, map[string]bool{}
	for _, it := range second {
		was := it.ID
		i, ok := listed.take(was, fingerprint(it), byOld, func(i int) bool { return agree(m.list.Items[i], it) })
		if !ok {
			base := was
			if barred[was] {
				base = spareWord
			}
			it.ID = spare.free(base)
			m.made, m.madeFor = append(m.made, it.ID), append(m.madeFor, was)
			given[it.ID] = true
			add(it, secondFrom[was])
			i = at[it.ID]
		}
		byOld[i] = true
		oldAt[was] = m.list.Items[i].ID
	}
	// The copy's other title is never added from the copy. Where no entry of the
	// result under such an id has that title and stands for no other entry of the
	// copy, the copy is kept beside before it is written over.
	titled := indexSpares(m.list.Items, func(it Item) string { return it.Title })
	copyAt := map[string]string{}
	for _, it := range copied {
		i, ok := titled.take(it.ID, it.Title, byCopy, func(int) bool { return true })
		if !ok || later(i) && fingerprint(m.list.Items[i]) != fingerprint(it) {
			differ(it.ID, LastGoodRelPath)
		}
		if !ok {
			continue
		}
		byCopy[i] = true
		copyAt[it.ID] = m.list.Items[i].ID
	}
	// Each file's commits go with the entry that file's entry is listed as.
	for _, s := range ranked {
		for _, it := range s.list.Items {
			if len(it.DroppedHeads) == 0 {
				continue
			}
			id := it.ID
			switch {
			case s.rel == OldFileRelPath:
				if to, moved := oldAt[id]; moved {
					id = to
				}
			case s.rel == LastGoodRelPath && m.list.Items[at[id]].Title != it.Title:
				to, ok := copyAt[id]
				if !ok {
					continue
				}
				id = to
			}
			m.carried = append(m.carried, fileCommits{s.rel, id, it.DroppedHeads})
			// Of two lists' commits for one branch only the higher ranked
			// stands, so the other file is kept and the entry named.
			if m.record(id, it.DroppedHeads) && (s.rel != LastGoodRelPath || later(at[id])) {
				differ(id, s.rel)
			}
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
// spelling or another, keeps the commit of the file that ranks above, and the
// answer says whether that left out a different commit.
func (m *merged) record(id string, heads map[string]string) (outranked bool) {
	if m.commits == nil {
		m.commits = map[string]map[string]string{}
	}
	if m.commits[id] == nil {
		m.commits[id] = maps.Clone(heads)
		return false
	}
	for name, sha := range heads {
		if was, held := commitFor(m.commits[id], name); !held {
			m.commits[id][name] = sha
		} else if was != sha {
			outranked = true
		}
	}
	return outranked
}

// commitFor is the commit heads holds for the branch name, under its own
// spelling or another.
func commitFor(heads map[string]string, name string) (string, bool) {
	if sha, held := heads[name]; held {
		return sha, true
	}
	for other, sha := range heads {
		if strings.EqualFold(other, name) {
			return sha, true
		}
	}
	return "", false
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

// spareWord is what a second id is built on where one built on the entry's
// own id cannot be saved.
const spareWord = "listed-again"

// spareBase is what stands before the dash in a second id for id whose number
// has so many digits, within the length bound.
func spareBase(id string, digits int) string {
	if len(id)+1+digits > maxIDLen {
		return strings.TrimRight(id[:maxIDLen-1-digits], "-")
	}
	return id
}

// spares hands out ids to entries listed a second time. Ids are only ever
// added to the list, so what one search passed stays taken, and the next one
// for the same base starts after it: long ids that are alike once cut to the
// length bound cost no more than ids that differ.
type spares struct {
	at   map[string]int
	next map[spareKey]int
}

// spareKey is a base and how many digits follow it.
type spareKey struct {
	base   string
	digits int
}

// free is the first of id-2, -3, ... that no entry holds.
func (s spares) free(id string) string {
	for digits, low, high := 1, 2, 10; ; digits, low, high = digits+1, high, high*10 {
		key := spareKey{spareBase(id, digits), digits}
		n, begun := s.next[key]
		if !begun {
			n = low
		}
		for ; n < high; n++ {
			candidate := fmt.Sprintf("%s-%d", key.base, n)
			if _, taken := s.at[candidate]; !taken {
				s.next[key] = n
				return candidate
			}
		}
		s.next[key] = n
	}
}

// spareIndex is the places of the entries whose id has the shape of a second
// id, by that id's base and digits and by what the caller matches them on.
type spareIndex map[spareMatch][]int

type spareMatch struct {
	spareKey
	what string
}

func indexSpares(items []Item, what func(Item) string) spareIndex {
	x := spareIndex{}
	for i, it := range items {
		cut := strings.LastIndexByte(it.ID, '-')
		if cut < 0 {
			continue
		}
		digits := it.ID[cut+1:]
		if n, err := strconv.Atoi(digits); err != nil || n < 2 || digits[0] == '0' {
			continue
		}
		k := spareMatch{spareKey{it.ID[:cut], len(digits)}, what(it)}
		x[k] = append(x[k], i)
	}
	return x
}

// take is a place holding what under a second id for id, or one built on
// spareWord, that taken does not hold and ok accepts. A place once taken stays
// so, so it is passed only once.
func (x spareIndex) take(id, what string, taken map[int]bool, ok func(int) bool) (int, bool) {
	for _, base := range []string{id, spareWord} {
		for digits := 1; digits < maxIDLen-1; digits++ {
			k := spareMatch{spareKey{spareBase(base, digits), digits}, what}
			// A key looked for and not there is not put there: a join asks for
			// far more keys than it has entries.
			at, there := x[k]
			if !there {
				continue
			}
			for len(at) > 0 && taken[at[0]] {
				at = at[1:]
			}
			x[k] = at
			for _, i := range at {
				if !taken[i] && ok(i) {
					return i, true
				}
			}
		}
	}
	return 0, false
}

// fingerprint is an entry but for its id and its drop commits.
func fingerprint(it Item) string {
	it.ID, it.DroppedHeads = "", nil
	data, err := encodeJSON(it)
	if err != nil {
		// An Item holds only text, which always encodes.
		panic(err)
	}
	return string(data)
}

// agree says a and b record no two commits for one branch.
func agree(a, b Item) bool {
	for name, sha := range a.DroppedHeads {
		if other, held := commitFor(b.DroppedHeads, name); held && other != sha {
			return false
		}
	}
	return true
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
				repairs(l.blocked, goesAhead(l), l.live, l.old, l.mirror)
		}
		if len(readNames) > 1 {
			res.Warn = true
			res.Reason += " An earlier abcd wrote checklist.json, so the list shown holds the entries of both."
			if len(m.differed) > 0 {
				res.Reason += " They differ on " + idList(m.differed, 0) +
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
			repairs(l.blocked, goesAhead(l), primaries...)
	case len(faults) == 0 && !l.mirror.failed():
		// The folder is made only on the way to writing a list, so beside it
		// "never written" would claim more than the read knows.
		if l.blocked {
			return Result{Source: FromNothing, Unread: true, Reason: "No checklist to show: " + path.Base(FileRelPath) + " and " +
				path.Base(LastGoodRelPath) + " are absent, though the folder checklist.json/ is there, so a list may have been kept here. " +
				"Leave the folder where it is."}
		}
		return Result{Source: FromNothing, Reason: "No checklist has been written in this working copy yet."}
	default:
		if len(faults) == 0 {
			faults = []string{path.Base(FileRelPath) + " " + absent}
		}
		return Result{Source: FromNothing, Unread: true, Reason: "No checklist to show: " + strings.Join(faults, ", ") +
			", and " + path.Base(LastGoodRelPath) + " " + l.mirror.why + "." +
			repairs(l.blocked, goesAhead(l), l.live, l.old, l.mirror)}
	}
	return res
}

// repairs says what puts each failed file right, and, where the old name is the
// folder, that it stays: no repair goes through taking the block away.
func repairs(blocked, ahead bool, sources ...source) string {
	var b strings.Builder
	for _, s := range sources {
		if !s.failed() {
			continue
		}
		if how := repair(s, ahead); how != "" {
			b.WriteString(" For " + path.Base(s.rel) + ": " + how + ".")
		}
	}
	if blocked && b.Len() > 0 {
		b.WriteString(" Leave the folder checklist.json/ where it is.")
	}
	return b.String()
}

// ReasonAfter is r's reason as it stands once the write b tells of is made.
// A remedy that changes a file's mode names it as the read found it, and the
// write may have renamed it since, so that remedy is said again of the name the
// file has now.
func (r Result) ReasonAfter(b Beside) string {
	reason := r.Reason
	if r.read == nil {
		return reason
	}
	for _, s := range []source{r.read.live, r.read.old, r.read.mirror} {
		to, renamed := b.renamed[s.rel]
		if !renamed {
			continue
		}
		name, now := path.Base(s.rel), path.Base(to)
		reason = strings.Replace(reason, " For "+name+": "+repair(s, true)+".",
			" For "+name+": it is now "+now+", unchanged, and an entry or a later state only it holds is not "+
				"in the list: as its owner, "+modeRemedy(s.why)+now+", and check against it what the list "+
				"shows as done or dropped.", 1)
	}
	return reason
}

// modeRemedy is the chmod that mends the mode cause why names, up to the file's
// name, and "" for a cause that is not one of mode. A person can act on such a
// text after a write has put the folder at the old name, so it names the bits
// to change and never a whole mode: each of these leaves a folder of mode 700
// as it is, where a mode of 600 would leave one nobody can enter.
func modeRemedy(why string) string {
	switch why {
	case clauseShared:
		return "chmod u+r,go-rwx "
	case clauseDenied:
		return "chmod u+r "
	}
	return ""
}

// goesAhead reports whether a write over the files l holds is made: one of them
// read, and neither list is one the write refuses over (fileGate).
func goesAhead(l lists) bool {
	for _, s := range []source{l.live, l.old} {
		switch s.why {
		case clauseShared, clauseOwner, clauseLinked:
			return false
		}
	}
	return l.live.read() || l.old.read() || l.mirror.read()
}

// repair is what puts one failed file right, by the clause load gave. ahead is
// goesAhead: a remedy tells what a write does with the file only where one is
// made.
func repair(s source, ahead bool) string {
	name := path.Base(s.rel)
	switch {
	case s.why == clauseFolder:
		return "move that folder away; nothing in it is touched"
	// The next two can end by themselves, so another look comes first.
	case s.why == clauseSwapped:
		return "read it again, and if it stays so, stop whatever keeps writing it"
	case s.why == clauseUnread:
		return "read it again, and if it stays so, move that one file aside"
	case s.why == clauseShared:
		how := "as its owner, " + modeRemedy(s.why) + name
		// A write refuses over a list or a tips' file with this cause, and
		// sets only a last good copy aside.
		if s.rel != LastGoodRelPath || !ahead {
			return how
		}
		return how + ". A write made before that renames it, unchanged, to a checklist.unreadable- file " +
			"beside it, and says which; an entry or a later state only it holds is then not in the list: " +
			modeRemedy(s.why) + "that file instead, and check against it what the list shows as done or dropped"
	case s.why == clauseOwner:
		return "its owner, or an administrator, gives it to this account (chown)"
	case s.why == clauseLinked:
		return "copy it to a new file and rename that over it, or remove its other name"
	case strings.HasPrefix(s.why, secretClause):
		return "remove the secret from it"
	case s.why == scannerDown:
		return "repair what `abcd lint` names"
	case s.why == clauseDenied:
		how := "as its owner, " + modeRemedy(s.why) + name
		// No write sets the drop tips' file aside.
		if s.rel == DroppedHeadsRelPath {
			return how
		}
		how += " so that it is read"
		if !ahead {
			return how
		}
		return how + ". A write made before that renames it, unchanged, to a " +
			"checklist.unreadable- file beside it, and says which; an entry or a later state only it holds " +
			"is then not in the list: " + modeRemedy(s.why) + "that file instead, and check against it what " +
			"the list shows as done or dropped"
	case strings.HasPrefix(s.why, trackedRespelt):
		return respeltRepair
	case strings.HasPrefix(s.why, "is tracked"):
		return trackedRepair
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
