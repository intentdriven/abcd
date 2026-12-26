package checklist

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// heads.go — the drop tips' file (iss-2612241552008275, dcn-2612241604318788):
// the tip each branch a dropped item names had at the drop, or when it was
// added to the dropped item, kept beside the list and never in it. The strict
// readers of v0.19.0 and v0.19.1 reject a list with any unfamiliar key, and so
// lost sight of every item once one carried a tip. In memory the tips are
// Item.DroppedHeads: a read joins the two files and a write parts them again.
// A list that still holds the field, as v0.19.2 writes it, reads as before,
// and the next write moves it here.
//
// The file has no last good copy. It is otherwise held to the list's checks:
// one that fails them leaves no tip holding, one the list still carries
// included, and a write refuses it rather than replace it. A write checks what
// it encoded as a read would before it writes a byte.
//
// Since a write saves the tips first, removal follows a single rule: keepNamed
// lets an entry go only if the saved list a write starts from no longer has
// the branch, however capitalised, on that item as a dropped one. Whether the
// item leaves dropped or lets the branch go, a writer killed before the list
// lands leaves the drop holding the file's tip, never a later one the list
// carries. The next write removes the entry, as it removes one an older
// release's write left behind. One entry is removed at once. When a drop knows
// the branch only by a new spelling, that spelling's tip replaces the old
// entry, since one JSON object cannot carry both; if the writer dies before
// saving the list, the old spelling is left owed.
//
// Removing an entry is ordinary only where the write starts from checklist.json
// and that list holds the item. A list that has been displaced may be restored
// later and would want its commits again. A write that would lose one in any
// less ordinary way therefore copies the tips' file next to itself beforehand
// (keepTips) and reports the copy's name to the caller.
//
// Two spellings of one branch are one branch where case does not count, so a
// read passes over the list's tip for a name the file holds under another
// spelling: v0.19.2 writes one without a drop.

// afterDroppedHeads runs between a write's two files, the drop tips and the
// list, so a test can kill a writer there.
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
const trackedClause = "is tracked by git, so it came with the checkout rather than from a checked write in it"

// trackedTips is a write's refusal where git tracks the tips' file and neither
// list file. It names that file, which the list's own refusal would not.
func trackedTips(tracked map[string]bool) error {
	if len(tracked) == 1 && tracked[DroppedHeadsRelPath] {
		return &DroppedHeadsError{Why: trackedClause}
	}
	return nil
}

// readDroppedHeads reads the drop tips and answers the join of them onto a
// result. A read takes them before the list, and holds no lock: a write puts the
// tips down first, so what lands between the two reads can leave a branch owed,
// or retired at a commit it was dropped at, and does not retire one no drop
// recorded. The join leaves a result with no list as it is, so its reason still
// tells a list that could not be read from one never written. A tips' file that
// is there and fails leaves no tip on any item, and the result says so.
func readDroppedHeads(root *os.Root, sc *scanner.Scanner, scanErr error, tracked bool) func(res *Result) {
	var tips map[string]map[string]string
	why := trackedClause
	if !tracked {
		tips, why = loadHeads(root, sc, scanErr)
	}
	betweenReads()
	return func(res *Result) { joinRead(tips, why, res) }
}

// joinRead is readDroppedHeads's join: tips and why as the file was read.
func joinRead(tips map[string]map[string]string, why string, res *Result) {
	if res.Source == FromNothing {
		return
	}
	switch why {
	case "":
		joinHeads(&res.Checklist, tips)
	case absent:
	default:
		// The list's own tip is no stand-in. It can be the later of the
		// two: v0.19.2 writes a tip into the list without a drop, while
		// the file holds the one of the real drop, and using the list's
		// would retire the commits made since.
		for i := range res.Checklist.Items {
			res.Checklist.Items[i].DroppedHeads = nil
		}
		res.TipsPassedOver = true
		res.Reason += " The drop tips in checklist.dropped-heads.json are passed over, because that file " + why +
			", so no tip holds, one the list itself carries included."
	}
}

// planDroppedHeads is the write's side of the tips' file, run before any byte
// is written: it answers c with no tip in it, as the list is saved, and a save
// for the tips. The save answers how to take itself back (unsaveTips), nil when
// it wrote nothing. from is the list the write starts from, whose dropped items'
// tips stay (keepNamed). It refuses over a file the reader cannot use, and a
// file the reader would refuse.
func planDroppedHeads(root *os.Root, sc *scanner.Scanner, c Checklist, from savedList) (Checklist, func() (func() error, error), error) {
	// A tips' file the reader cannot use is never replaced: what it holds, a
	// newer abcd's fields among it, would go with no trace.
	present := headsPresent(root)
	var old map[string]map[string]string
	var was []byte
	if present {
		var why string
		if old, why = loadHeads(root, sc, nil); why != "" && why != absent {
			return Checklist{}, nil, &DroppedHeadsError{Why: why}
		}
		if was, why = readKept(root, DroppedHeadsRelPath); why != "" && why != absent {
			return Checklist{}, nil, &DroppedHeadsError{Why: why}
		}
	}
	list, tips := partHeads(c)
	keepNamed(tips, old, from.dropped)
	// The items the caller holds are left as the two files will read back, so
	// what it answers is what is stored. list has its own items.
	for i := range c.Items {
		c.Items[i].DroppedHeads = nil
	}
	joinHeads(&c, tips.Items)
	data, err := encodeJSON(tips)
	if err != nil {
		return Checklist{}, nil, fmt.Errorf("checklist: encoding the drop tips: %w", err)
	}
	// No file is made where there is nothing to hold and none is there.
	if !present && len(tips.Items) == 0 {
		return list, func() (func() error, error) { return nil, nil }, nil
	}
	if _, _, why := decodeHeads(data); why != "" {
		return Checklist{}, nil, refuse("dropped_heads", "would make a drop-tips file the reader refuses, because it "+why)
	}
	// The tips go to disk before the list, so a writer killed between the two
	// never takes a tip out of the list before the file holds it.
	kept := ""
	undo := func() error {
		if was == nil {
			return root.Remove(DroppedHeadsRelPath)
		}
		if err := fsutil.WriteFileAtomicInRoot(root, DroppedHeadsRelPath, was, storePerm); err != nil {
			return err
		}
		// The file is as it was, so its copy has nothing more to hold.
		if kept != "" && root.Remove(kept) == nil {
			from.tellKept("")
		}
		return nil
	}
	save := func() (func() error, error) {
		if was != nil && forgets(old, tips, from) {
			name, err := keepTips(root, was, time.Now())
			if err != nil {
				return nil, err
			}
			kept = name
			from.tellKept(kept)
		}
		if err := fsutil.WriteFileAtomicInRoot(root, DroppedHeadsRelPath, data, storePerm); err != nil {
			return nil, fmt.Errorf("checklist: writing %s: %w", DroppedHeadsRelPath, err)
		}
		afterDroppedHeads()
		return undo, nil
	}
	return list, save, nil
}

// TipsKept is the copy of the tips' file that the write starting from r made,
// as a path relative to the checkout, or "". UpdateKept's caller asks it of the
// result its change was handed, once UpdateKept has returned.
func (r Result) TipsKept() string {
	if r.tipsKept == nil {
		return ""
	}
	return *r.tipsKept
}

// savedList is what a write knows of the list it starts from, for the tips'
// file.
type savedList struct {
	// dropped is the branches each dropped item names, by item id.
	dropped map[string][]string
	// ids is the items the list holds.
	ids map[string]bool
	// fromList says the write starts from checklist.json itself.
	fromList bool
	// kept receives the name of the copy of the tips' file the write made.
	kept *string
}

// savedFrom is res as a write starts from it, taken before the items change.
func savedFrom(res Result) savedList {
	ids := map[string]bool{}
	for _, it := range res.Checklist.Items {
		ids[it.ID] = true
	}
	return savedList{dropped: droppedNames(res.Checklist), ids: ids,
		fromList: res.Source == FromFile, kept: new(string)}
}

// tellKept records name as the copy of the tips' file.
func (s savedList) tellKept(name string) {
	if s.kept != nil {
		*s.kept = name
	}
}

// forgets says tips lacks a commit old holds, other than by an ordinary
// removal: one from an item of the list the write starts from, that list being
// checklist.json.
func forgets(old map[string]map[string]string, tips droppedHeadsFile, from savedList) bool {
	for id, heads := range old {
		if from.fromList && from.ids[id] {
			continue
		}
		for name, sha := range heads {
			held := false
			for other, now := range tips.Items[id] {
				held = held || now == sha && strings.EqualFold(other, name)
			}
			if !held {
				return true
			}
		}
	}
	return false
}

// keepTips writes data, the tips' file as it stands, beside it under a name no
// file holds, and answers that name. A write it cannot do this for writes
// nothing.
func keepTips(root *os.Root, data []byte, now time.Time) (string, error) {
	stem := TierRelPath + "/checklist.dropped-heads.replaced-" + now.UTC().Format("20060102T150405Z")
	var err error
	for n := 1; n <= 100; n++ {
		name := stem + ".json"
		if n > 1 {
			name = fmt.Sprintf("%s-%d.json", stem, n)
		}
		var f *os.File
		f, err = root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, storePerm)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			break
		}
		_, err = f.Write(data)
		if err == nil {
			err = fsutil.Flush(f)
		}
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			return name, nil
		}
		_ = root.Remove(name)
		break
	}
	return "", fmt.Errorf("checklist: %s could not be copied before the write, so nothing was written: %w", DroppedHeadsRelPath, err)
}

// unsaveTips takes a saved tips' file back after the list's write failed with
// cause, so the commits recorded before it stay in force. Where it cannot, the
// error says what the file now holds, and changed is true.
func unsaveTips(undo func() error, cause error) (changed bool, err error) {
	if undo == nil {
		return false, cause
	}
	if uerr := undo(); uerr != nil {
		return true, fmt.Errorf("%w; checklist.dropped-heads.json already holds the commits of this change, "+
			"although the list does not, and could not be put back: %w", cause, uerr)
	}
	return false, cause
}

// loadHeads reads the tips' file as load reads the list: the same file gate,
// strict decode, schema and secret scan. why is "" for a file that passed,
// absent for none, and otherwise the clause that follows the file's name.
func loadHeads(root *os.Root, sc *scanner.Scanner, scanErr error) (map[string]map[string]string, string) {
	data, why := readKept(root, DroppedHeadsRelPath)
	if why != "" {
		return nil, why
	}
	tips, fields, why := decodeHeads(data)
	if why != "" {
		return nil, why
	}
	if clause := scanClause(sc, scanErr, fields); clause != "" {
		return nil, clause
	}
	return tips, ""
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

// droppedNames is the branches each dropped item of c names, by item id.
func droppedNames(c Checklist) map[string][]string {
	names := map[string][]string{}
	for _, it := range c.Items {
		if it.State == Dropped {
			names[it.ID] = branchNames(it)
		}
	}
	return names
}

// keepNamed puts back into tips each entry old holds for a branch the list on
// disk names on a dropped item (onDisk), under any spelling: another release
// may have replaced the name and written the new spelling's tip into the list,
// and the entry is what keeps that tip from counting (joinHeads). An entry the
// write holds a tip for, under any spelling, is not put back. A write that
// holds a tip for another capitalisation of a listed branch can have got it
// only from a drop, since no other change looks up a second spelling of a
// branch the item already listed, and a read skips the list's tip wherever the
// file has the branch. That tip therefore wins.
func keepNamed(tips droppedHeadsFile, old map[string]map[string]string, onDisk map[string][]string) {
	for id, names := range onDisk {
		for name, sha := range old[id] {
			if !slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, name) }) {
				continue
			}
			if _, written := tips.Items[id][name]; written || respells(tips.Items[id], name) {
				continue
			}
			if tips.Items[id] == nil {
				tips.Items[id] = map[string]string{}
			}
			tips.Items[id][name] = sha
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
