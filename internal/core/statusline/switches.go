package statusline

// The switches: whether an element shows, from the table's layers and the
// person's own setting (spc-2611251806215442 "Switches, the board and --json",
// built here in that spec's shape by spc-2611281205023617 step 1).
//
// An element shows in a view when the table shows it there AND the person's
// ~/.abcd.noindex/statusline.json does not switch it off. The table's own
// visibility is layered with OFF WINNING FROM ANY LAYER, as land.push is: a
// machine's or a repository's `visible: false`, for one view or for every
// view (`statusline.elements.<key>.visible`), hides the element whatever the
// other layer says, so a repository can take a part off its rows and cannot
// turn on one the person or the machine turned off. Only a `true` with no
// layer's `false` shows an element the bundled table hides.

// shownBy resolves one view's visibility from the bundled value and each
// layer's vote, lowest layer first (nil where a layer says nothing).
func shownBy(bundledVisible bool, votes []*bool) bool {
	said := false
	for _, v := range votes {
		if v == nil {
			continue
		}
		if !*v {
			return false
		}
		said = true
	}
	if said {
		return true
	}
	return bundledVisible
}

// isShown reports whether element k renders in view v: the table shows it there
// and the person's setting does not switch it off. The chip always shows.
func isShown(t *Table, set Settings, k ElementKey, v View) bool {
	if k == KeyPresence {
		return true
	}
	return t.Cell(k, v).Visible && set.Enabled(k)
}

// AskedKeys are the elements the install asks the person about: every part the
// bundled table shows in at least one view, after the chip, in the row's
// order. A key the bundled table hides in every view is not asked, since its
// answer would change nothing on the bundled row; its switch still parses.
func AskedKeys() []ElementKey {
	var out []ElementKey
	for _, k := range bundled.Order {
		if k == KeyPresence {
			continue
		}
		for _, v := range Views {
			if bundled.Cell(k, v).Visible {
				out = append(out, k)
				break
			}
		}
	}
	return out
}
