package checklist

import "os"

// held.go — what a move takes from the old name is the one file that can come to
// have something no other file has: a save that landed between the move's last
// look and its taking, or one written afterwards by a program that had the old
// name open. It goes straight to a kept name, on record before it goes, and is
// removed only where the list holds all of it; a move that stopped leaves the
// next write to judge it (iss-2612241040232726).

// listsAll says list has every entry of the file data was read from, each at a
// place of its own, under its id or a second one for it, and tips, the drop
// tips' file as this write leaves it, every commit the file records. A list is
// saved with no commit in it, so one that another list carries counts for
// nothing. A file that cannot be read as a list holds more than the list, for
// all anyone knows.
func listsAll(data []byte, list Checklist, tips map[string]map[string]string) bool {
	c, err := decode(data)
	if err != nil {
		return false
	}
	recorded := func(id string, it Item) bool {
		for name, sha := range it.DroppedHeads {
			if held, _ := commitFor(tips[id], name); held != sha {
				return false
			}
		}
		return true
	}
	at := map[string]int{}
	for i, it := range list.Items {
		at[it.ID] = i
	}
	listed, taken := indexSpares(list.Items, fingerprint), map[int]bool{}
	var elsewhere []Item
	for _, it := range c.Items {
		if i, ok := at[it.ID]; ok && fingerprint(list.Items[i]) == fingerprint(it) && recorded(it.ID, it) {
			taken[i] = true
			continue
		}
		elsewhere = append(elsewhere, it)
	}
	for _, it := range elsewhere {
		i, ok := listed.take(it.ID, fingerprint(it), taken, func(i int) bool { return recorded(list.Items[i].ID, it) })
		if !ok {
			return false
		}
		taken[i] = true
	}
	return true
}

// heldStill is the lists a taken file was counted as held by, looked at again as
// it goes, each as it was read. A name this write has put something else at
// (wrote), the drop tips' file among them, is looked at as that by whoever asks.
func heldStill(root *os.Root, read []source, wrote map[string][]byte) func() error {
	return func() error {
		for _, s := range read {
			if !s.read() || wrote[s.rel] != nil {
				continue
			}
			if _, fi, err := look(root, s.rel, asJudged(s)); err != nil || fi == nil {
				return changedAt(s.rel)
			}
		}
		return nil
	}
}
