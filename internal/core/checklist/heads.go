package checklist

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"sort"
	"strings"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
)

// heads.go — the drop tips' file (iss-2612241552008275, dcn-2612241604318788):
// the tip each branch a dropped item names had at the drop, or when it was
// added to the dropped item, kept beside the list and never in it. The strict
// readers of v0.19.0 and v0.19.1 reject a list with any unfamiliar key, and so
// lost sight of every item once one carried a tip. In memory the tips are
// Item.DroppedHeads: a read joins the two files and a write parts them again.
// A list that still holds the field, as v0.19.2 writes it at the old name,
// reads as before, and the next write or move takes it here. Where several
// list files are read as one (union.go), what any of them holds in an item goes
// with that item, and lists that differ in nothing else do not differ.
//
// The file has no last good copy. It is otherwise held to the list's checks:
// one that fails them leaves no tip holding, one the list still carries
// included, and a write refuses it rather than replace it. A write checks what
// it encoded as a read would before it writes a byte.
//
// An entry is one item id's commit for one branch name, capitals aside, and a
// write keeps the ones it finds, save in the two cases below. A read honours
// one only on a dropped item that names the branch, so an entry that has stopped
// applying retires nothing, and a list that returns, put back by hand or written
// from an older copy, is read against what the file holds by then. A commit abcd
// reads from git replaces the earlier one: at a drop, and when a change gives a
// dropped item a branch it lacked, which includes one removed earlier and now
// named again. Where the branch cannot be found then, the earlier commit stands.
//
// Two writes take an entry out. A commit read under a new spelling takes the old
// entry's place, since one JSON object cannot carry both; a process that dies
// with the new entry on disk and the list not yet written leaves the branch
// owed in a list that keeps the earlier spelling. And where two lists give one
// id to two pieces of work, or an id is one the join made up, the entries under
// it are another item's (merged.other): no read applies them, and the write
// takes them out after copying the file beside.
//
// Two spellings of one branch are one branch where case does not count, so a
// read passes over the list's tip for a name the file holds under another
// spelling: v0.19.2 writes one without a drop.

// afterDroppedHeads runs once a write has saved the drop tips, before it saves
// the list, so a test can kill a writer there.
var afterDroppedHeads = func() {}

// betweenReads runs between a read's two files, so a test can write there.
var betweenReads = func() {}

// DroppedHeadsRelPath is the drop tips' file, beside the list.
const DroppedHeadsRelPath = TierRelPath + "/checklist.dropped-heads.json"

// droppedHeadsSchema is the schema's name, carried in the file's `schema`.
const droppedHeadsSchema = "abcd/checklist-dropped-heads/v1"

// droppedHeadsFile is the file: by item id, then by branch name, the full
// object name of the tip the branch had at the drop, or when it was added.
type droppedHeadsFile struct {
	Schema string                       `json:"schema"`
	Items  map[string]map[string]string `json:"items"`
}

// DroppedHeadsError is a write's refusal over a tips' file that is there and
// fails the reader's checks. Why is the reader's clause, fixed text that
// follows the file's name; nothing was written.
type DroppedHeadsError struct{ Why string }

// Is matches ErrTracked for a tips' file git tracks, so a caller tests for that
// as it does for the list.
func (e *DroppedHeadsError) Is(target error) bool {
	return target == ErrTracked && e.Why == trackedClause
}

func (e *DroppedHeadsError) Error() string {
	if e.Why == trackedClause {
		return "checklist: git tracks checklist.dropped-heads.json in this checkout; " +
			"untrack it with `git rm --cached " + DroppedHeadsRelPath + "` first"
	}
	return "checklist: checklist.dropped-heads.json " + e.Why + ", so nothing was written"
}

// sortedKeys is m's keys in order, the order a refusal and the scan index
// them by.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// trackedClause is a reader's clause for a file git's index holds.
const trackedClause = "is tracked by git" + cameWithCheckout

// cameWithCheckout ends the reader's clause for a file git's index holds.
const cameWithCheckout = ", so it came with the checkout rather than from a checked write in it"

// trackedTips is a write's refusal where the tips' file is the one file git
// tracks, under its own path. It names that path, which the list's own refusal
// would not; an entry spelt another way is named by that refusal.
func trackedTips(tracked map[string][]string) error {
	if entries := tracked[DroppedHeadsRelPath]; len(tracked) == 1 && len(entries) > 0 && !respelt(DroppedHeadsRelPath, entries) {
		return &DroppedHeadsError{Why: trackedClause}
	}
	return nil
}

// readDroppedHeads reads the drop tips and answers the join of them onto a
// result. A read takes them from disk before the list, and holds no lock: a write puts the
// tips down first, so what lands between the two reads can leave a branch owed,
// or retired at a commit it was dropped at, and does not retire one no drop
// recorded. The join leaves a result with no list as it is, so its reason still
// tells a list that could not be read from one never written. A tips' file that
// is there and fails leaves no tip on any item of a list, and that result says
// so.
//
// The secret scan of the tips waits for the join, after the list's own verdict.
// Both files share one scanner, and once an augmenter run has errored it vouches
// for no further text: trouble met on the tips first would turn a good list into
// one that cannot be checked.
// replaced says the file has been written since it was read here: what was
// taken from it may then name an id that other work has in a list read later.
func readDroppedHeads(root *os.Root, sc *scanner.Scanner, scanErr error, tracked string) (join func(res *Result), replaced func() bool) {
	var tips map[string]map[string]string
	var fields []field
	why := tracked
	replaced = func() bool { return false }
	if why == "" {
		before, beforeErr := root.Lstat(DroppedHeadsRelPath)
		replaced = func() bool {
			now, err := root.Lstat(DroppedHeadsRelPath)
			if err != nil || beforeErr != nil {
				return (err == nil) != (beforeErr == nil)
			}
			return !os.SameFile(before, now) || !before.ModTime().Equal(now.ModTime()) || before.Size() != now.Size()
		}
		tips, fields, _, why = readHeads(root)
	}
	betweenReads()
	join = func(res *Result) {
		if res.Source == FromNothing {
			return
		}
		if why == "" {
			why = scanClause(sc, scanErr, fields)
		}
		joinRead(tips, why, res)
	}
	return join, replaced
}

// replacedClause is why a tips' file written between every read of it and of
// the lists is passed over.
const replacedClause = "was written again each time it was read"

// joinRead is readDroppedHeads's join onto a result that holds a list: tips,
// and why the file was passed over, if it was.
func joinRead(tips map[string]map[string]string, why string, res *Result) {
	switch why {
	case "":
		joinHeads(&res.Checklist, without(tips, res.otherWork))
	case absent:
	default:
		// The list's own tip is no stand-in. It can be the later of the
		// two: v0.19.2 writes a tip into the list without a drop, while
		// the file holds the one of the real drop, and using the list's
		// would retire the commits made since.
		for i := range res.Checklist.Items {
			res.Checklist.Items[i].DroppedHeads = nil
		}
		res.TipsPassedOver, res.tipsWhy = true, why
		res.Reason += " The drop tips in checklist.dropped-heads.json are passed over, because that file " + why +
			", so no tip holds, one the list itself carries included."
	}
}

// without is tips with no entry under any of ids.
func without(tips map[string]map[string]string, ids map[string]bool) map[string]map[string]string {
	if len(ids) == 0 {
		return tips
	}
	out := maps.Clone(tips)
	maps.DeleteFunc(out, func(id string, _ map[string]string) bool { return ids[id] })
	return out
}

// tipsPlan is what a write does to the tips' file, settled before any byte is
// written.
type tipsPlan struct {
	// data is the file to write, nil where there is nothing to hold and no
	// file is there; was is the file as it is, nil where there is none.
	data, was []byte
	// replaced is the ids under which the write takes a recorded commit out,
	// because the id now stands for another piece of work.
	replaced []string
}

// planDroppedHeads is the write's side of the tips' file, run before any byte
// is written. held is the lists on disk made one, zero for a write built on no
// read; c is the list to write, or nil for a move, which writes what a read
// shows. It answers c with no tip in it, as the list is saved, and what to do
// to the tips' file. carried is the commits the items of the list the write
// starts from held (carriedCommits). It refuses over a file the reader cannot
// use, and a file the reader would refuse.
func planDroppedHeads(root *os.Root, sc *scanner.Scanner, held merged, c *Checklist, carried map[string]map[string]string) (Checklist, tipsPlan, error) {
	var plan tipsPlan
	// A tips' file the reader cannot use is never replaced: what it holds, a
	// newer abcd's fields among it, would go with no trace.
	present := headsPresent(root)
	var old map[string]map[string]string
	if present {
		var why string
		if old, plan.was, why = loadHeads(root, sc, nil); why != "" && why != absent {
			return Checklist{}, tipsPlan{}, &DroppedHeadsError{Why: why}
		}
	}
	applies := without(old, held.other)
	if c == nil {
		shown := held.carrying()
		joinHeads(&shown, applies)
		c = &shown
	}
	list, tips := partHeads(*c)
	keepRecorded(tips, applies, carried, held.commits)
	for _, id := range sortedKeys(old) {
		for name, sha := range old[id] {
			if held.other[id] && tips.Items[id][name] != sha {
				plan.replaced = append(plan.replaced, id)
				break
			}
		}
	}
	// The items the caller holds are left as the two files will read back, so
	// what it answers is what is stored. list has its own items.
	for i := range c.Items {
		c.Items[i].DroppedHeads = nil
	}
	joinHeads(c, tips.Items)
	data, err := encodeJSON(tips)
	if err != nil {
		return Checklist{}, tipsPlan{}, fmt.Errorf("checklist: encoding the drop tips: %w", err)
	}
	// No file is made where there is nothing to hold and none is there.
	if !present && len(tips.Items) == 0 {
		return list, plan, nil
	}
	if _, _, why := decodeHeads(data); why != "" {
		return Checklist{}, tipsPlan{}, refuse("dropped_heads", "would make a drop-tips file the reader refuses, because it "+why)
	}
	plan.data = data
	return list, plan, nil
}

// saveTips writes the planned tips' file. Under a move, the move takes it back
// with its other steps; with none, the answer takes it back, nil where nothing
// was written.
func saveTips(root *os.Root, m *moving, p tipsPlan) (undo func() error, err error) {
	if p.data == nil {
		return nil, nil
	}
	if m != nil {
		same := func(data []byte) bool { return bytes.Equal(data, p.was) }
		if err := m.remember(DroppedHeadsRelPath, heldTips, same); err != nil {
			return nil, err
		}
	}
	// A move looked as it copied the file; with none, the write looks.
	var over *standing
	if m == nil {
		over = &standing{}
		if p.was != nil {
			over.holds = func(data []byte) bool { return bytes.Equal(data, p.was) }
		}
	}
	if _, err := writeFile(root, "write-tips", DroppedHeadsRelPath, p.data, over); err != nil {
		return nil, err
	}
	afterDroppedHeads()
	if m != nil {
		return nil, nil
	}
	return func() error { return takeBack(root, DroppedHeadsRelPath, p.data, p.was) }, nil
}

// unsaveTips takes a saved tips' file back after the list's write failed with
// cause, so the commits recorded before it stay in force. Where it cannot, the
// error says what the file now holds, and changed is true.
func unsaveTips(undo func() error, cause error) (changed bool, err error) {
	if undo == nil {
		return false, cause
	}
	uerr := undo()
	if errors.Is(uerr, errStays) {
		return true, alsoStays(cause, fmt.Errorf("%w; it may hold commits of this change that the list does not", uerr))
	}
	if uerr != nil {
		return true, fmt.Errorf("%w; checklist.dropped-heads.json already holds the commits of this change, "+
			"although the list does not, and could not be put back: %w", cause, uerr)
	}
	return false, cause
}

// loadHeads reads the tips' file as load reads the list: the same file gate,
// strict decode, schema and secret scan. why is "" for a file that passed,
// absent for none, and otherwise the clause that follows the file's name. It
// answers the bytes it checked as well, which a write puts back if it must.
func loadHeads(root *os.Root, sc *scanner.Scanner, scanErr error) (map[string]map[string]string, []byte, string) {
	tips, fields, data, why := readHeads(root)
	if why != "" {
		return nil, nil, why
	}
	if clause := scanClause(sc, scanErr, fields); clause != "" {
		return nil, nil, clause
	}
	return tips, data, ""
}

// readHeads is loadHeads without the scan: it answers the strings still to be
// scanned.
func readHeads(root *os.Root) (map[string]map[string]string, []field, []byte, string) {
	data, why := readKept(root, DroppedHeadsRelPath)
	if why != "" {
		return nil, nil, nil, why
	}
	tips, fields, why := decodeHeads(data)
	if why != "" {
		return nil, nil, nil, why
	}
	return tips, fields, data, ""
}

// decodeHeads checks the tips' bytes as a reader must (length limit, then
// strict JSON decoding, then schema) and returns the strings to be scanned for
// secrets. A write puts what it encoded through it too, so it makes no file a
// read refuses.
func decodeHeads(data []byte) (map[string]map[string]string, []field, string) {
	if int64(len(data)) > maxReadBytes {
		return nil, nil, fmt.Sprintf("is larger than the %d-byte read cap", maxReadBytes)
	}
	var f droppedHeadsFile
	if err := jsonstrict.Decode(data, &f); err != nil {
		return nil, nil, "does not decode as one v1 drop-tips file (malformed JSON, or an unknown or repeated key)"
	}
	if f.Schema != droppedHeadsSchema {
		return nil, nil, "fails the schema: schema must be " + droppedHeadsSchema
	}
	var fields []field
	for i, id := range sortedKeys(f.Items) {
		at := fmt.Sprintf("items[%d]", i)
		if len(id) > maxIDLen || !slugRe.MatchString(id) {
			return nil, nil, "fails the schema: " + at + " must be keyed by an item id"
		}
		fields = append(fields, field{at, id})
		for j, name := range sortedKeys(f.Items[id]) {
			at := fmt.Sprintf("%s.dropped_heads[%d]", at, j)
			if !validBranch(name) || !headRe.MatchString(f.Items[id][name]) {
				// A token is a valid branch name, so a secret there falls to
				// the scan below; one that is no branch name stops here.
				return nil, nil, "fails the schema: " + at + " must map a branch name to the full object name of its tip"
			}
			fields = append(fields, field{at, name}, field{at, f.Items[id][name]})
		}
	}
	return f.Items, fields, ""
}

// unclashed is heads without the names that differ from another of them only in
// case, nil when none is left. The strict decode reads two such keys of one
// object as one key repeated, so neither gets a tip and both branches count as
// owed. An item id needs no such care: the schema holds it to lower case.
func unclashed(heads map[string]string) map[string]string {
	spelt := map[string]int{}
	for name := range heads {
		spelt[strings.ToLower(name)]++
	}
	var out map[string]string
	for name, sha := range heads {
		if spelt[strings.ToLower(name)] > 1 {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[name] = sha
	}
	return out
}

// branchNames is the branches it names as `branch:<name>`.
func branchNames(it Item) []string {
	var names []string
	for _, ref := range it.OwnerRefs {
		if name, ok := strings.CutPrefix(ref, "branch:"); ok {
			names = append(names, name)
		}
	}
	return names
}

// carriedCommits answers, by item id, the commits that c's dropped items hold;
// it is called ahead of a change, which alters the items where they sit.
func carriedCommits(c Checklist) map[string]map[string]string {
	carried := map[string]map[string]string{}
	for _, it := range c.Items {
		if it.State == Dropped && len(it.DroppedHeads) > 0 {
			carried[it.ID] = maps.Clone(it.DroppedHeads)
		}
	}
	return carried
}

// keepRecorded gives tips every commit recorded before the write that it has
// none for, from each of sources in turn: the tips' file first, then what the
// lists held in their items. An entry whose branch tips holds under another
// spelling is not put back.
func keepRecorded(tips droppedHeadsFile, sources ...map[string]map[string]string) {
	for _, recorded := range sources {
		for id, heads := range recorded {
			for name, sha := range heads {
				if _, held := tips.Items[id][name]; held || respells(tips.Items[id], name) {
					continue
				}
				if tips.Items[id] == nil {
					tips.Items[id] = map[string]string{}
				}
				tips.Items[id][name] = sha
			}
		}
	}
}

// joinHeads copies the file's tips onto c's dropped items. It skips any entry
// whose item has another state or no longer lists the branch. Where the list
// also has a tip for that branch, in either spelling, the list's is discarded
// in favour of the file.
func joinHeads(c *Checklist, tips map[string]map[string]string) {
	for i := range c.Items {
		it := &c.Items[i]
		if it.State != Dropped {
			continue
		}
		it.DroppedHeads = maps.Clone(it.DroppedHeads)
		for name := range it.DroppedHeads {
			if respells(tips[it.ID], name) {
				delete(it.DroppedHeads, name)
			}
		}
		for _, name := range branchNames(*it) {
			sha, held := tips[it.ID][name]
			if !held {
				continue
			}
			if it.DroppedHeads == nil {
				it.DroppedHeads = map[string]string{}
			}
			it.DroppedHeads[name] = sha
		}
	}
}

// partHeads is c as its two files hold it: the list with no tip in it, and the
// tips by item id. c itself is not changed.
func partHeads(c Checklist) (Checklist, droppedHeadsFile) {
	tips := droppedHeadsFile{Schema: droppedHeadsSchema, Items: map[string]map[string]string{}}
	items := make([]Item, len(c.Items))
	for i, it := range c.Items {
		if heads := unclashed(it.DroppedHeads); heads != nil {
			tips.Items[it.ID] = heads
		}
		it.DroppedHeads = nil
		items[i] = it
	}
	c.Items = items
	return c, tips
}

// headsPresent is whether anything is at the tips' path, failing towards yes,
// so a write never passes over a file it could not look at.
func headsPresent(root *os.Root) bool {
	_, err := root.Lstat(DroppedHeadsRelPath)
	return !errors.Is(err, fs.ErrNotExist)
}
