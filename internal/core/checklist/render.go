package checklist

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// render.go — the injection text (spc-2610230805429429 step 3, "Re-injection"):
// the one render both `abcd checklist render` and the session-start hook print,
// so the two say the same thing for the same budget.

// renderIntro is the render's first line over a checklist it could show.
const renderIntro = "This working copy's checklist (`abcd checklist` lists every field):"

// Render is the checklist as the text a session's context is given, within
// budget bytes: the reader's reason first when it did not read the list clean,
// or read two files as one, then the open items (working, waiting), then the done and dropped
// ones, each group newest first, one line an item.
//
// "Newest" is file order read backwards: an item carries no time of its own,
// and the verbs append each new item to the end of the list.
//
// Over budget, the render keeps the reason and the newest open items, drops
// the rest from the end (the closed items before any open one), and ends with
// a line saying how many it left out and that `abcd checklist` shows them all.
// Each item is shown or counted: where the reason leaves no room for the
// count, the reason is cut, and then left out, before the count is. The render
// is empty only where not even the count fits. The budget is in bytes, which
// never undercounts a host that measures in characters. An empty list that does
// not fit renders as the reason alone, or as nothing; a FromNothing result
// renders as the reason line alone.
//
// Every field the reader passed is one line with no control character
// (Validate), so each prints as it stands.
//
// Where the drop tips were passed over and the reason, which says so, is not
// shown, TipsPassedOverLine stands before the items.
func Render(res Result, budget int) string {
	var head []string
	if res.Source != FromFile || res.Warn {
		head = append(head, res.Reason)
	}
	if res.Source == FromNothing {
		return fit(budget, head)
	}
	if res.TipsPassedOver && len(head) == 0 {
		head = append(head, TipsPassedOverLine)
	}
	head = append(head, renderIntro)
	if len(res.Checklist.Items) == 0 {
		// The reason is the line kept longest: the intro and "No items." go
		// first, as the list and its count do below.
		if text := fit(budget, append(head, "No items.")); text != "" {
			return text
		}
		return fit(budget, head[:len(head)-1])
	}

	var open, closed []string
	items := res.Checklist.Items
	for i := len(items) - 1; i >= 0; i-- {
		if line := itemLine(items[i]); items[i].State == Working || items[i].State == Waiting {
			open = append(open, line)
		} else {
			closed = append(closed, line)
		}
	}
	const openHeader, closedHeader = "Open:", "Done or dropped:"
	ordered := append(append([]string{}, open...), closed...)

	// size is the bytes of the render that shows the first k of ordered.
	headBytes := linesBytes(head)
	prefix := make([]int, len(ordered)+1)
	for i, l := range ordered {
		prefix[i+1] = prefix[i] + len(l) + 1
	}
	size := func(k int) int {
		n := headBytes + prefix[k]
		if k > 0 && len(open) > 0 {
			n += len(openHeader) + 1
		}
		if k > len(open) {
			n += len(closedHeader) + 1
		}
		if left := len(ordered) - k; left > 0 {
			n += len(omission(left)) + 1
		}
		return n
	}
	for k := len(ordered); k >= 0; k-- {
		if size(k) > budget {
			continue
		}
		lines := append([]string{}, head...)
		shownOpen := min(k, len(open))
		if shownOpen > 0 {
			lines = append(append(lines, openHeader), open[:shownOpen]...)
		}
		if k > len(open) {
			lines = append(append(lines, closedHeader), closed[:k-len(open)]...)
		}
		if left := len(ordered) - k; left > 0 {
			lines = append(lines, omission(left))
		}
		return strings.Join(lines, "\n") + "\n"
	}
	// Not even the head and the count fit. The count is kept whatever else is
	// said: the intro goes, then the reason is cut to what the count leaves,
	// and where that is next to nothing it goes too.
	count := omission(len(ordered))
	if len(head) > 1 {
		reason := head[0]
		if room := budget - len(count) - 2; len(reason) > room {
			reason = ""
			if room >= minReason {
				reason = cut(head[0], room)
			}
		}
		if reason != "" {
			return reason + "\n" + count + "\n"
		}
	}
	return fit(budget, []string{count})
}

// minReason is the fewest bytes of a reason worth printing cut.
const minReason = 24

// Unsaid is why res did not come from the list itself, where text holds none of
// that, not even cut short, or "": the front door says it elsewhere. A list that
// was read says the rest through its count of items.
func Unsaid(res Result, text string) string {
	if res.Source == FromFile || strings.HasPrefix(text, res.Reason[:min(len(res.Reason), minReason/2)]) {
		return ""
	}
	return res.Reason
}

// cut is s shortened to at most n bytes, between characters, its end marked.
func cut(s string, n int) string {
	const more = "..."
	n -= len(more)
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + more
}

// RenderWith is Render with line, which ends in a line break, after it, where
// that takes nothing but done and dropped items from what Render alone says:
// no open item, not the count of those left out, not the reason, and not the
// line on passed-over drop tips. placed says whether the line is in the text.
func RenderWith(res Result, budget int, line string) (text string, placed bool) {
	text = Render(res, budget)
	if len(text)+len(line) <= budget {
		return text + line, true
	}
	with := Render(res, budget-len(line))
	if with == "" || openLines(with) != openLines(text) ||
		lost(text, with, res.Reason) || lost(text, with, TipsPassedOverLine) {
		return text, false
	}
	return with + line, true
}

// lost says said is in was and not in now.
func lost(was, now, said string) bool {
	return strings.Contains(was, said) && !strings.Contains(now, said)
}

// openLines is how many open items a render shows.
func openLines(text string) int {
	return strings.Count(text, "\n- ["+string(Working)+"] ") + strings.Count(text, "\n- ["+string(Waiting)+"] ")
}

// itemLine is one item's line: its state, id and title, and what it waits on.
func itemLine(it Item) string {
	line := fmt.Sprintf("- [%s] %s: %s", it.State, it.ID, it.Title)
	if it.WaitsOn != "" {
		line += " (waits on " + it.WaitsOn + ")"
	}
	return line
}

// omission is the line that ends a cut render.
func omission(left int) string {
	noun := "items"
	if left == 1 {
		noun = "item"
	}
	return fmt.Sprintf("%d more %s left out; run `abcd checklist` to see them all.", left, noun)
}

// fit is lines as text when it fits budget, and empty otherwise.
func fit(budget int, lines []string) string {
	if len(lines) == 0 || linesBytes(lines) > budget {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

func linesBytes(lines []string) int {
	n := 0
	for _, l := range lines {
		n += len(l) + 1
	}
	return n
}
