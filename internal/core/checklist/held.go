package checklist

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// held.go — what a move took from the old name (heldOld) is the one held file
// that can have something no other file has: a save that landed between the
// move's last look and its taking, or one written afterwards by a program that
// had the old name open. A move that stops, or cannot put the file back, leaves
// it under a name no reader looks at. So it is removed only where the list
// holds all of it, and is kept beside otherwise, and said (iss-2612241040232726).

// listsAll says the list has every entry of the file at heldOld, each at a
// place of its own, under its id or a second one for it, and every commit the
// file records is one the list's files or the drop tips' file hold. A file that
// cannot be read as a list holds more than the list, for all anyone knows.
func listsAll(root *os.Root, all merged) bool {
	data, why := readKept(root, heldOld)
	if why != "" {
		return false
	}
	c, err := decode(data)
	if err != nil {
		return false
	}
	tips, _, _, _ := readHeads(root)
	recorded := func(id string, it Item) bool {
		for name, sha := range it.DroppedHeads {
			inList, _ := commitFor(all.commits[id], name)
			inTips, _ := commitFor(tips[id], name)
			if inList != sha && inTips != sha {
				return false
			}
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
			return false
		}
		taken[i] = true
	}
	return true
}

// keepHeld moves the file at heldOld to the name of a kept copy, which no write
// removes, and answers that name. A name already there is never replaced.
func keepHeld(root *os.Root, now time.Time) (string, error) {
	stamp := now.UTC().Format("20060102T150405Z")
	for n := 1; n <= 100; n++ {
		name := keptPrefix + stamp
		if n > 1 {
			name += fmt.Sprintf("-%d", n)
		}
		rel := TierRelPath + "/" + name + ".json"
		err := linkIn(root, heldOld, rel)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err == nil {
			if err = root.Remove(heldOld); err != nil {
				_ = root.Remove(rel)
			}
		}
		if err != nil {
			return "", fmt.Errorf("checklist: keeping what an earlier move took from %s: %w", OldFileRelPath, err)
		}
		return rel, nil
	}
	return "", errors.New("checklist: keeping what an earlier move took from the old name: every name for this second is taken")
}
