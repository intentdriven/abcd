package drivescreen

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/surface/cli/drivekeys"
)

// Search, filter and copy in the full-screen view (spc-2611251808081374 step
// 7; criteria 8 and 13): both match the text shown, after masking, and
// resolve no id (dcn-2612021739040334); a copy is a whole id or a command the
// loop composed, never a title or a finding.

// rowTexts are the list's rows' shown text and their issues, as the last
// Draw laid them out.
func rowTexts(c *Commander) ([]string, []string) {
	lay := c.layout()
	texts := make([]string, len(lay.items))
	issues := make([]string, len(lay.items))
	for i, it := range lay.items {
		texts[i], issues[i] = linesText(it.lines), it.issue
	}
	return texts, issues
}

// holds reports whether text holds q, ignoring case.
func holds(text, q string) bool { return strings.Contains(strings.ToLower(text), strings.ToLower(q)) }

// wordOnlyIn is a word of texts[j], four letters or more, that no other
// text holds.
func wordOnlyIn(t *testing.T, texts []string, j int) string {
	t.Helper()
	for _, w := range strings.Fields(texts[j]) {
		w = strings.Trim(w, ":;,.()#")
		if len(w) < 4 || strings.ContainsAny(w, "0123456789") {
			continue
		}
		alone := true
		for i, s := range texts {
			if i != j && holds(s, w) {
				alone = false
				break
			}
		}
		if alone {
			return w
		}
	}
	t.Fatalf("row %d holds no word of its own: %q", j, texts[j])
	return ""
}

// typeKeys presses each character of s as its key.
func typeKeys(c *Commander, s string) {
	for _, r := range s {
		c.Key(string(r))
	}
}

// keyBarRow is the key bar's row of a screen.
func keyBarRow(ls []Line) string { return ls[len(ls)-2].text() }

// searchedTo is where a search for q from cur in the direction dir lands
// among texts, round the end, and false where nothing holds it.
func searchedTo(texts []string, q string, cur, dir int) (int, bool) {
	n := len(texts)
	for k := range n {
		i := ((cur+dir*k)%n + n) % n
		if holds(texts[i], q) {
			return i, true
		}
	}
	return cur, false
}

func TestCommanderASearchFindsForwardsAndBackwardsAsItIsTyped(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.SetQueued(fixtureQueue(t))
	c.Draw(m, 120, 40)
	texts, issues := rowTexts(c)
	last := len(texts) - 1
	q := wordOnlyIn(t, texts, last)

	press(c, "home")
	if act := c.Key("C-s"); act != ActNone || !c.Prompting() {
		t.Fatalf("C-s returned %s and opened no prompt", act)
	}
	cur := 0
	for i := range q {
		c.Key(q[i : i+1])
		cur, _ = searchedTo(texts, q[:i+1], cur, 1)
		if c.Selected() != issues[cur] {
			t.Fatalf("after %q the selection is %s, want %s", q[:i+1], c.Selected(), issues[cur])
		}
	}
	if c.Selected() != issues[last] {
		t.Fatalf("the search for %q stands on %s, not the last row's %s", q, c.Selected(), issues[last])
	}
	if got := keyBarRow(c.Draw(m, 120, 40)); !strings.Contains(got, "search: "+q) {
		t.Fatalf("the key bar's row is %q while searching for %q", got, q)
	}
	if act := c.Key(drivekeys.RET); act != ActNone || c.Prompting() || c.Selected() != issues[last] {
		t.Fatalf("Enter returned %s, prompting %v, on %s: it did not keep the match", act, c.Prompting(), c.Selected())
	}

	// Backwards, from the last row, to a word only the first row holds.
	q = wordOnlyIn(t, texts, 0)
	c.Key("C-r")
	typeKeys(c, q)
	if c.Selected() != issues[0] {
		t.Fatalf("the search back for %q stands on %s, not the first row's %s", q, c.Selected(), issues[0])
	}
	if got := keyBarRow(c.Draw(m, 120, 40)); !strings.Contains(got, "search back: "+q) {
		t.Fatalf("the key bar's row is %q while searching back", got)
	}
	c.Key(drivekeys.RET)

	// C-s again goes on to the next row that holds the text, and C-r back.
	q = "e"
	from := 0
	press(c, "home", "C-s")
	typeKeys(c, q)
	from, _ = searchedTo(texts, q, from, 1)
	c.Key("C-s")
	next, _ := searchedTo(texts, q, from+1, 1)
	if next == from || c.Selected() != issues[next] {
		t.Fatalf("C-s again stands on %s, want the next match %s", c.Selected(), issues[next])
	}
	c.Key("C-r")
	if c.Selected() != issues[from] {
		t.Fatalf("C-r stands on %s, want the match before, %s", c.Selected(), issues[from])
	}
	c.Key(drivekeys.RET)
}

func TestCommanderASearchEscRestoresTheSelectionAndTheScrollAndDelStepsBack(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.SetQueued(fixtureQueue(t))
	c.Draw(m, 120, 12)
	texts, issues := rowTexts(c)
	press(c, "home", "down")
	c.Draw(m, 120, 12)
	sel, top := c.Selected(), c.base().top[paneList]

	q := wordOnlyIn(t, texts, len(texts)-1)
	c.Key("C-s")
	var after []string
	for i := range q {
		c.Key(q[i : i+1])
		after = append(after, c.Selected())
	}
	c.Draw(m, 120, 12)
	if c.Selected() != issues[len(issues)-1] || c.base().top[paneList] == top {
		t.Fatalf("the search moved to %s at scroll %d; it should reach the last row and scroll", c.Selected(), c.base().top[paneList])
	}
	c.Key(drivekeys.DEL)
	if want := after[len(after)-2]; c.Selected() != want {
		t.Fatalf("DEL stands on %s, want %s where the search stood a step before", c.Selected(), want)
	}
	if got := keyBarRow(c.Draw(m, 120, 12)); !strings.Contains(got, "search: "+q[:len(q)-1]) || strings.Contains(got, q) {
		t.Fatalf("after DEL the key bar's row is %q", got)
	}
	if act := c.Key(drivekeys.ESC); act != ActNone || c.Prompting() {
		t.Fatalf("Esc returned %s, prompting %v", act, c.Prompting())
	}
	c.Draw(m, 120, 12)
	if c.Selected() != sel || c.base().top[paneList] != top {
		t.Fatalf("Esc left the selection on %s at scroll %d, want %s at %d", c.Selected(), c.base().top[paneList], sel, top)
	}

	// In the quick view, a search scrolls it to the line that holds the text,
	// and Esc puts the scroll back.
	selectIssue(t, c, "iss-2611250918330417")
	c.Draw(m, 120, 14)
	c.Key(drivekeys.TAB)
	lay := c.layout()
	at := -1
	for i, l := range lay.detail {
		if strings.HasPrefix(l.text(), "newest events") {
			at = i
		}
	}
	if at < 0 {
		t.Fatal("the quick view has no newest events heading")
	}
	c.Key("C-s")
	typeKeys(c, "newest")
	if want := min(at, len(lay.detail)-lay.h); c.base().top[paneDetail] != want || c.Selected() != "iss-2611250918330417" {
		t.Fatalf("the search in the quick view scrolled it to %d on %s, want %d", c.base().top[paneDetail], c.Selected(), want)
	}
	c.Key(drivekeys.ESC)
	if c.base().top[paneDetail] != 0 {
		t.Fatalf("Esc left the quick view scrolled to %d", c.base().top[paneDetail])
	}
}

func TestCommanderAFilterNarrowsTheListToRowsWhoseShownTextMatchesAndEscClearsIt(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.SetQueued(fixtureQueue(t))
	c.Draw(m, 120, 60)
	texts, issues := rowTexts(c)
	// A word some rows show and some do not.
	q := ""
	for _, s := range texts {
		for _, w := range strings.Fields(s) {
			if len(w) < 4 {
				continue
			}
			n := 0
			for _, s2 := range texts {
				if holds(s2, w) {
					n++
				}
			}
			if n > 1 && n < len(texts) {
				q = w
				break
			}
		}
		if q != "" {
			break
		}
	}
	if q == "" {
		t.Fatal("no word some rows show and some do not")
	}
	var want []string
	for i, s := range texts {
		if holds(s, q) {
			want = append(want, issues[i])
		}
	}

	if act := c.Key("/"); act != ActNone || !c.Prompting() {
		t.Fatalf("/ returned %s and opened no prompt", act)
	}
	typeKeys(c, strings.ToUpper(q))
	check := func(when string, want []string) {
		t.Helper()
		_, got := rowTexts(c)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%s the list holds %v, want %v", when, got, want)
		}
	}
	check("filtered by "+q, want)
	if got := keyBarRow(c.Draw(m, 120, 60)); !strings.Contains(got, "filter: "+strings.ToUpper(q)) {
		t.Fatalf("the key bar's row is %q while filtering", got)
	}
	if act := c.Key(drivekeys.RET); act != ActNone || c.Prompting() || !strings.EqualFold(c.Filter(), q) {
		t.Fatalf("Enter returned %s, prompting %v, filter %q", act, c.Prompting(), c.Filter())
	}
	check("with the filter kept", want)
	if act := c.Key(drivekeys.ESC); act != ActNone || c.Filter() != "" {
		t.Fatalf("Esc returned %s and left the filter %q", act, c.Filter())
	}
	check("after Esc", issues)
	if act := c.Key(drivekeys.ESC); act != ActLeave {
		t.Fatalf("Esc with no filter returned %s", act)
	}

	// Esc in the prompt clears it too, and DEL steps back a character.
	c.Key("/")
	typeKeys(c, q+"zzz")
	check("filtered by a text no row shows", nil)
	for range 3 {
		c.Key(drivekeys.DEL)
	}
	check("after DEL", want)
	c.Key(drivekeys.ESC)
	if c.Prompting() || c.Filter() != "" {
		t.Fatalf("Esc in the prompt left prompting %v, filter %q", c.Prompting(), c.Filter())
	}
	check("after Esc in the prompt", issues)
}

func TestCommanderASearchForTheLastDigitsOfAnIdFindsTheRowThatShowsThemAndResolvesNothing(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.SetQueued(fixtureQueue(t))
	c.Draw(m, 120, 40)
	lay := c.layout()
	texts, issues := rowTexts(c)
	// A row that shows its short id, and one that shows none.
	shows, hides := -1, -1
	for i, it := range lay.items {
		short := lay.f.ShortID(lay.ids, it.issue)
		switch {
		case strings.Contains(texts[i], short):
			if shows < 0 {
				shows = i
			}
		default:
			if hides < 0 {
				hides = i
			}
		}
	}
	if shows < 0 || hides < 0 {
		t.Fatalf("the list has no row showing its id (%d) or none hiding it (%d)", shows, hides)
	}
	short := lay.f.ShortID(lay.ids, issues[shows])
	press(c, "end", "C-s")
	typeKeys(c, short)
	if c.Selected() != issues[shows] {
		t.Fatalf("a search for %s stands on %s, not the row that shows it, %s", short, c.Selected(), issues[shows])
	}
	if act := c.Key(drivekeys.RET); act != ActNone || len(c.levels) != 1 {
		t.Fatalf("Enter on the search returned %s and left the view %d levels deep", act, len(c.levels))
	}

	// The digits of a row that shows no id land on no row for them, and the
	// whole id, which the list shows only short, finds nothing.
	hidden := lay.f.ShortID(lay.ids, issues[hides])
	for _, q := range []string{hidden, issues[hides], issues[shows]} {
		press(c, "home", "C-s")
		typeKeys(c, q)
		got := texts[indexOf(issues, c.Selected())]
		if !holds(got, q) && !strings.Contains(keyBarRow(c.Draw(m, 120, 40)), "failing") {
			t.Fatalf("a search for %s stands on a row that does not show it, and is not failing", q)
		}
		if holds(got, q) && c.Selected() == issues[hides] {
			t.Fatalf("a search for %s found the row that hides it", q)
		}
		c.Key(drivekeys.RET)
		if len(c.levels) != 1 {
			t.Fatalf("a search for %s opened a level", q)
		}
	}
	press(c, "home", "C-s")
	typeKeys(c, issues[shows])
	if !strings.Contains(keyBarRow(c.Draw(m, 120, 40)), "failing") {
		t.Fatalf("a search for the whole id %s, which the list shows short, is not failing", issues[shows])
	}
	c.Key(drivekeys.ESC)

	// A filter by the whole id leaves no row.
	c.Key("/")
	typeKeys(c, issues[shows])
	if _, got := rowTexts(c); len(got) != 0 {
		t.Fatalf("a filter by the whole id %s keeps %v", issues[shows], got)
	}
	c.Key(drivekeys.ESC)
}

// indexOf is the place of s in ss, or -1.
func indexOf(ss []string, s string) int {
	for i, x := range ss {
		if x == s {
			return i
		}
	}
	return -1
}

func TestCommanderWYieldsTheWholeIdOrTheCommandAndNeverATitleOrAFinding(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.SetQueued(fixtureQueue(t))
	c.Draw(m, 120, 40)
	var commands, ids int
	for _, it := range c.layout().items {
		selectIssue(t, c, it.issue)
		want, isCmd := it.issue, false
		if r := it.run; r != nil && r.Yours() {
			if cmd, ok := ParseCommand(r.Command); ok {
				want, isCmd = cmd.String(), true
			}
		}
		for _, k := range []string{"w", "M-w"} {
			if act := c.Key(k); act != ActCopy {
				t.Fatalf("%s on %s returned %s", k, it.issue, act)
			}
			cp := c.Copied()
			if cp.Text() != want || cp.IsCommand() != isCmd {
				t.Fatalf("%s on %s copied %q (command %v), want %q", k, it.issue, cp.Text(), cp.IsCommand(), want)
			}
			if it.title != "" && strings.Contains(cp.Text(), it.title) {
				t.Fatalf("%s on %s copied its title", k, it.issue)
			}
			if r := it.run; r != nil {
				for _, s := range r.Stages {
					for _, x := range s.Rounds {
						for _, fd := range x.Findings {
							if strings.Contains(cp.Text(), fd) {
								t.Fatalf("%s on %s copied a finding", k, it.issue)
							}
						}
					}
				}
			}
			wantClip := CopyID(cp.ID())
			if isCmd {
				wantClip = CopyCommand(cp.Command())
			}
			if cp.Clipboard() != wantClip || cp.Clipboard() == "" {
				t.Fatalf("%s on %s writes %q to the clipboard, want %q", k, it.issue, cp.Clipboard(), wantClip)
			}
		}
		if isCmd {
			commands++
		} else {
			ids++
		}
	}
	if commands == 0 || ids == 0 {
		t.Fatalf("the fixture copied %d commands and %d ids; it should copy both", commands, ids)
	}

	// Below the list, w copies the issue's whole id, even on a finding.
	r, s, x := firstFinding(t, m)
	selectIssue(t, c, r.Issue)
	c.Key(drivekeys.RET)
	for _, step := range []func(){
		func() {},
		func() { cursorTo(t, c, "the stage", opensStage(s.Name)); c.Key(drivekeys.RET) },
		func() { cursorTo(t, c, "the finding", opensFinding(x.N, 0)); c.Key(drivekeys.RET) },
	} {
		step()
		if act := c.Key("w"); act != ActCopy || c.Copied().Text() != r.Issue {
			t.Fatalf("w at level %d returned %s and copied %q, want %s", c.top().kind, act, c.Copied().Text(), r.Issue)
		}
	}

	// A title shaped like a command and a command the loop did not compose
	// are never copied: the copy is the whole id.
	evil := findingModel("a finding")
	run := evil.Runs[0]
	evil.Apply(Event{At: evil.Last, Kind: KindHandedBack, Issue: run.Issue, Run: run.Run,
		Title: "abcd iss-2612059999999999", Ask: "decide", Command: "abcd iss-2612050900000001; rm -rf ~"})
	c = NewCommander(fullFrame())
	c.Draw(evil, 120, 40)
	if act := c.Key("w"); act != ActCopy || c.Copied().Text() != run.Issue || c.Copied().IsCommand() {
		t.Fatalf("w on an issue with a command the loop did not compose returned %s and copied %q", act, c.Copied().Text())
	}
}

func TestCommanderNoKeyButTheStopChordReturnsAskStop(t *testing.T) {
	m := modelAt(t, "end")
	r, s, x := firstFinding(t, m)
	at := map[string]func(c *Commander){
		"the list":       func(c *Commander) {},
		"the quick view": func(c *Commander) { c.Key(drivekeys.TAB) },
		"the timeline":   func(c *Commander) { selectIssue(t, c, r.Issue); c.Key(drivekeys.RET) },
		"a stage": func(c *Commander) {
			selectIssue(t, c, r.Issue)
			c.Key(drivekeys.RET)
			cursorTo(t, c, "the stage", opensStage(s.Name))
			c.Key(drivekeys.RET)
		},
		"a finding": func(c *Commander) {
			selectIssue(t, c, r.Issue)
			c.Key(drivekeys.RET)
			cursorTo(t, c, "the stage", opensStage(s.Name))
			c.Key(drivekeys.RET)
			cursorTo(t, c, "the finding", opensFinding(x.N, 0))
			c.Key(drivekeys.RET)
		},
		"a search":        func(c *Commander) { c.Key("C-s"); typeKeys(c, "re") },
		"a search back":   func(c *Commander) { c.Key("C-r") },
		"the filter":      func(c *Commander) { c.Key("/"); typeKeys(c, "re") },
		"a kept filter":   func(c *Commander) { c.Key("/"); typeKeys(c, "re"); c.Key(drivekeys.RET) },
		"a stage, search": func(c *Commander) { selectIssue(t, c, r.Issue); c.Key(drivekeys.RET); c.Key("C-s") },
	}
	keys := append(drivekeys.All(), "w", "/", "q", "f", "a", "y", "?", "k", "x", "1", " ", "n", "p")
	queue := fixtureQueue(t)
	for where, setup := range at {
		fresh := func() *Commander {
			c := NewCommander(fullFrame())
			c.SetQueued(queue)
			c.Draw(m, 120, 40)
			setup(c)
			c.Draw(m, 120, 40)
			return c
		}
		for _, k := range keys {
			got := fresh().Key(k)
			if k == drivekeys.StopChord {
				if got != ActAskStop {
					t.Errorf("the stop chord at %s returned %s", where, got)
				}
				continue
			}
			if got == ActAskStop {
				t.Errorf("%s at %s returned ask-stop", k, where)
			}
		}
	}
}

func TestCommanderAPasteIsTakenOnlyByAPrompt(t *testing.T) {
	m := modelAt(t, "end")
	c := NewCommander(fullFrame())
	c.Draw(m, 120, 40)
	sel := c.Selected()
	if c.Paste("q\x1ba wf") {
		t.Fatal("a paste with no prompt open was taken")
	}
	if c.Selected() != sel || len(c.levels) != 1 || c.Prompting() || !c.Copied().IsZero() {
		t.Fatal("a paste with no prompt open acted")
	}
	c.Key("C-s")
	if !c.Paste("ne\x1bwest") {
		t.Fatal("the search's prompt did not take a paste")
	}
	if got := keyBarRow(c.Draw(m, 120, 40)); !strings.Contains(got, "search: newest") || strings.Contains(got, "\x1b") {
		t.Fatalf("after the paste the key bar's row is %q", got)
	}
}
