package statusline

import (
	"context"
	"testing"
)

// The prompts element (iss-2611300053442453): the approval prompts the hooks
// recorded for the checkout as waiting or refused while nobody was at the
// terminal, counted. The record is read through PromptsRecorded, which the
// front door sets to its reader of the away store's prompt record: this
// package cannot import autonomy (autonomy reaches ahoy, which reads this
// package), so the reading itself is proved at the verb. What is proved here
// is the element: its words, its absence at zero, its switch, its place, and
// what the row does with the reader's answer.

// withPromptsRecorded sets PromptsRecorded to read for the rest of the test,
// and restores whatever was there after it.
func withPromptsRecorded(t *testing.T, read func(ctx context.Context, root string) (PromptCounts, string)) {
	t.Helper()
	prev := PromptsRecorded
	PromptsRecorded = read
	t.Cleanup(func() { PromptsRecorded = prev })
}

// promptsAnswer is a reader that gives c and note whatever it is asked, and
// counts the roots it was asked about.
func promptsAnswer(c PromptCounts, note string, asked *[]string) func(context.Context, string) (PromptCounts, string) {
	return func(_ context.Context, root string) (PromptCounts, string) {
		if asked != nil {
			*asked = append(*asked, root)
		}
		return c, note
	}
}

func TestThePromptsElementSaysWhatWasRecorded(t *testing.T) {
	for _, c := range []struct {
		counts PromptCounts
		want   string
	}{
		{PromptCounts{}, ""},
		{PromptCounts{Waiting: 1}, "1 prompt waited"},
		{PromptCounts{Waiting: 2}, "2 prompts waited"},
		{PromptCounts{Refused: 1}, "1 prompt refused"},
		{PromptCounts{Refused: 3}, "3 prompts refused"},
		{PromptCounts{Waiting: 2, Refused: 1}, "2 prompts waited, 1 refused"},
		{PromptCounts{Waiting: 1, Refused: 4}, "1 prompt waited, 4 refused"},
	} {
		in := approvedInput(t)
		in.Prompts = c.counts
		row := renderRow(in, Defaults())
		el, ok := row.Element(KeyPrompts)
		if c.want == "" {
			if ok {
				t.Errorf("%+v: the row says %q at zero, want nothing", c.counts, el.Plain)
			}
			continue
		}
		if !ok || el.Plain != c.want || el.Rendered != c.want {
			t.Errorf("%+v: prompts = %q (%q), want %q", c.counts, el.Plain, el.Rendered, c.want)
		}
	}
}

// TestThePromptsElementFollowsWaiting: it stands after the waiting part, in
// every view, and is never shed.
func TestThePromptsElementFollowsWaiting(t *testing.T) {
	tab := bundledTable()
	at := map[ElementKey]int{}
	for i, k := range tab.Order {
		at[k] = i
	}
	if i, ok := at[KeyPrompts]; !ok || i != at[KeyWaiting]+1 {
		t.Errorf("order = %v, want prompts straight after waiting", tab.Order)
	}
	for _, v := range Views {
		c := tab.Cell(KeyPrompts, v)
		if !c.Visible {
			t.Errorf("prompts is hidden in %s", v)
		}
		if c.Drop != 0 {
			t.Errorf("prompts carries the rank %d in %s; it is never shed", c.Drop, v)
		}
	}
	if on, named := Defaults().Elements[KeyPrompts]; !named || !on {
		t.Errorf("the bundled switch is named %t, on %t; want on", named, on)
	}
	if !containsKey(AskedKeys(), KeyPrompts) {
		t.Errorf("the install does not ask about prompts: %v", AskedKeys())
	}
}

func TestThePromptsElementIsSwitchable(t *testing.T) {
	in := approvedInput(t)
	in.Prompts = PromptCounts{Waiting: 2}
	if el, ok := renderRow(in, withOff(KeyPrompts)).Element(KeyPrompts); ok {
		t.Errorf("a switched-off prompts element rendered %q", el.Plain)
	}

	// Switched off, the record is not read at all, so a reader that would
	// note a refusal notes nothing.
	root := composeRepo(t)
	var asked []string
	withPromptsRecorded(t, promptsAnswer(PromptCounts{Waiting: 2}, "statusline: the prompt record was refused (x)", &asked))
	res, err := ComposeContext(context.Background(), root, Payload{}, withOff(KeyPrompts))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Row.Element(KeyPrompts); ok || len(asked) != 0 || len(res.Notes) != 0 {
		t.Errorf("switched off: row %q, asked %q, notes %q; want no element, no read, no note", res.Row.Plain(), asked, res.Notes)
	}
}

func TestComposeCountsThePromptsTheReaderGives(t *testing.T) {
	root := composeRepo(t)
	var asked []string
	withPromptsRecorded(t, promptsAnswer(PromptCounts{Waiting: 2, Refused: 1}, "", &asked))
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if len(asked) != 1 || asked[0] != root {
		t.Errorf("the reader was asked about %q, want once about %q", asked, root)
	}
	if got := plainOf(t, res.Row, KeyPrompts); got != "2 prompts waited, 1 refused" {
		t.Errorf("prompts = %q", got)
	}
	if len(res.Notes) != 0 {
		t.Errorf("notes = %q, want none", res.Notes)
	}
}

// TestAPromptRecordThatDoesNotReadShowsNothing: a reader that could not read
// the record gives no counts and a note; the element drops, the note reaches
// the front door, and the rest of the row renders.
func TestAPromptRecordThatDoesNotReadShowsNothing(t *testing.T) {
	root := composeRepo(t)
	const note = "statusline: the prompt record was not read (refused)"
	withPromptsRecorded(t, promptsAnswer(PromptCounts{}, note, nil))
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatalf("an unreadable record failed the row: %v", err)
	}
	if el, ok := res.Row.Element(KeyPrompts); ok {
		t.Errorf("the row says %q over an unreadable record", el.Plain)
	}
	if _, ok := res.Row.Element(KeyPresence); !ok {
		t.Errorf("the badge dropped: %q", res.Row.Plain())
	}
	if len(res.Notes) != 1 || res.Notes[0] != note {
		t.Errorf("notes = %q, want the reader's one note", res.Notes)
	}

	// With no reader at all the element drops silently.
	withPromptsRecorded(t, nil)
	res, err = ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Row.Element(KeyPrompts); ok || len(res.Notes) != 0 {
		t.Errorf("no reader: row %q notes %q, want no element and no note", res.Row.Plain(), res.Notes)
	}
}

func containsKey(keys []ElementKey, k ElementKey) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}
