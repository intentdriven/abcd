package checklist

import "os"

// held.go — what a move takes from the old name is the one file that can come to
// have something no other file has: a save that landed between the move's last
// look and its taking, or one written afterwards by a program that had the old
// name open. It goes straight to a kept name, on record before it goes, and is
// removed only where the list holds all of it; a move that stopped leaves the
// next write to judge it (iss-2612241040232726).

// listsAll says the list has every entry of the file data was read from, each at a place of
// its own, under its id or a second one for it, and every commit the file
// records is one the list's files or the drop tips' file hold. tips is that
// file as read where a commit was found in it and in no list. A file that
// cannot be read as a list holds more than the list, for all anyone knows.
func listsAll(root *os.Root, data []byte, all merged) (held bool, tips []byte) {
	c, err := decode(data)
	if err != nil {
		return false, nil
	}
	inFile, _, fileData, _ := readHeads(root)
	recorded := func(id string, it Item) bool {
		for name, sha := range it.DroppedHeads {
			inList, _ := commitFor(all.commits[id], name)
			if inList == sha {
				continue
			}
			if inTips, _ := commitFor(inFile[id], name); inTips != sha {
				return false
			}
			tips = fileData
		}
		return true
	}
	at := map[string]int{}
	for i, it := range all.list.Items {
		at[it.ID] = i
	}
	listed, taken := indexSpares(all.list.Items, fingerprint), map[int]bool{}
	var elsewhere []Item
	for _, it := range c.Items {
		if i, ok := at[it.ID]; ok && fingerprint(all.list.Items[i]) == fingerprint(it) && recorded(it.ID, it) {
			taken[i] = true
			continue
		}
		elsewhere = append(elsewhere, it)
	}
	for _, it := range elsewhere {
		i, ok := listed.take(it.ID, fingerprint(it), taken, func(i int) bool { return recorded(all.list.Items[i].ID, it) })
		if !ok {
			return false, nil
		}
		taken[i] = true
	}
	return true, tips
}

// heldStill is what r was counted as held by, looked at again as r goes: each
// list as it was read, and the drop tips' file where a commit was counted in
// it. A name this write has put something else at (wrote) is looked at as that
// by whoever asks.
func heldStill(root *os.Root, r redundant, read []source, wrote map[string][]byte) func() error {
	return func() error {
		for _, s := range read {
			if !s.read() || wrote[s.rel] != nil {
				continue
			}
			if _, fi, err := look(root, s.rel, asJudged(s)); err != nil || fi == nil {
				return changedAt(s.rel)
			}
		}
		if r.tips != nil && wrote[DroppedHeadsRelPath] == nil {
			return holds(root, redundant{rel: DroppedHeadsRelPath, data: r.tips})
		}
		return nil
	}
}
