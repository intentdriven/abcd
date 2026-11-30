package statusline

import (
	"context"
	"testing"
)

// The merging element (itd-2610150602547271, spc-2610161609350616 step 7).
// While the repository's facilitator.mode is auto, the row says merging is
// autonomous; under human, or where the mode cannot be read, it says nothing.
// The mode is read through MergingMode, which the front door sets to
// landing.KeptMerging: this package cannot import landing, so the
// reading itself — the kept reading of the default branch's committed
// .abcd/config.json beside the machine layer — is proved in landing's tests.
// What is proved here is the element's wiring: what the row does with the
// reader's answer, with no reader, and with the element switched off.

// withMergingMode sets MergingMode to read for the rest of the test, and
// restores whatever was there after it.
func withMergingMode(t *testing.T, read func(ctx context.Context, root string) (Merging, string)) {
	t.Helper()
	prev := MergingMode
	MergingMode = read
	t.Cleanup(func() { MergingMode = prev })
}

// mergingAnswer is a reader that gives m and note whatever it is asked,
// and counts the roots it was asked about.
func mergingAnswer(m MergingState, note string, asked *[]string) func(context.Context, string) (Merging, string) {
	return func(_ context.Context, root string) (Merging, string) {
		if asked != nil {
			*asked = append(*asked, root)
		}
		return Merging{State: m}, note
	}
}

func TestTheRowNamesTheModeAfterTheCheckout(t *testing.T) {
	root := composeRepo(t)
	showByRepo(t, root, KeyMerging)
	var asked []string
	withMergingMode(t, mergingAnswer(MergingAuto, "", &asked))
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if len(asked) != 1 || asked[0] != root {
		t.Errorf("the reader was asked about %q, want once about %q", asked, root)
	}
	if got := plainOf(t, res.Row, KeyMerging); got != "facilitator: auto" {
		t.Errorf("merging element = %q, want %q", got, "facilitator: auto")
	}
	if len(res.Notes) != 0 {
		t.Errorf("notes = %q, want none", res.Notes)
	}
	checkout, merging := -1, -1
	for i, el := range res.Row.Elements {
		switch el.Key {
		case KeyCheckout:
			checkout = i
		case KeyMerging:
			merging = i
		}
	}
	if checkout < 0 || merging != checkout+1 {
		t.Errorf("the merging element does not follow the checkout: %q", res.Row.Plain())
	}
}

// TestTheRowNamesHumanToo: human is named as auto is (itd-2611252117557299,
// replacing itd-2610150602547271's silence under human, dcn-2611252202181153).
func TestTheRowNamesHumanToo(t *testing.T) {
	root := composeRepo(t)
	showByRepo(t, root, KeyMerging)
	withMergingMode(t, mergingAnswer(MergingHuman, "", nil))
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if got := plainOf(t, res.Row, KeyMerging); got != "facilitator: human" {
		t.Errorf("merging element = %q, want %q", got, "facilitator: human")
	}
	if len(res.Notes) != 0 {
		t.Errorf("notes = %q, want none", res.Notes)
	}
}

// TestWithNoMergingReaderTheElementDropsSilently: a composition no front door
// handed a reader has nothing it failed to read, so the element drops with no
// note.
func TestWithNoMergingReaderTheElementDropsSilently(t *testing.T) {
	root := composeRepo(t)
	showByRepo(t, root, KeyMerging)
	withMergingMode(t, nil)
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if el, ok := res.Row.Element(KeyMerging); ok {
		t.Errorf("the row says %q with no reader: %q", el.Plain, res.Row.Plain())
	}
	if _, ok := res.Row.Element(KeyPresence); !ok {
		t.Errorf("the badge dropped: %q", res.Row.Plain())
	}
	if len(res.Notes) != 0 {
		t.Errorf("notes = %q, want none", res.Notes)
	}
}

func TestTheMergingElementIsSwitchable(t *testing.T) {
	// A mode that does not read would be a note: switched off, the mode is
	// not read at all, so there is none.
	root := composeRepo(t)
	showByRepo(t, root, KeyMerging)
	var asked []string
	withMergingMode(t, mergingAnswer(MergingUnknown, "statusline: facilitator.mode was not read (x)", &asked))
	set := Defaults()
	if !set.Enabled(KeyMerging) {
		t.Fatal("the merging element is off by default")
	}
	set.Elements[KeyMerging] = false
	res, err := ComposeContext(context.Background(), root, Payload{}, set)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Row.Element(KeyMerging); ok {
		t.Errorf("a switched-off element rendered: %q", res.Row.Plain())
	}
	if len(res.Notes) != 0 {
		t.Errorf("notes = %q, want none: a switched-off element reads nothing", res.Notes)
	}

	withMergingMode(t, mergingAnswer(MergingAuto, "", &asked))
	res, err = ComposeContext(context.Background(), root, Payload{}, set)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Row.Element(KeyMerging); ok {
		t.Errorf("a switched-off element rendered under auto: %q", res.Row.Plain())
	}
	if len(asked) != 0 {
		t.Errorf("a switched-off element asked its reader about %q", asked)
	}
}

// TestAReaderNoteSaysNotReadAndIsPassedOn: a reader that could not read the
// mode returns a note; the element says the mode was not read, the row keeps
// the rest, and the note is handed on, as it is, for the front door's stderr.
func TestAReaderNoteSaysNotReadAndIsPassedOn(t *testing.T) {
	root := composeRepo(t)
	showByRepo(t, root, KeyMerging)
	const note = "statusline: facilitator.mode was not read (a value that is not a mode)"
	withMergingMode(t, mergingAnswer(MergingUnknown, note, nil))
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if got := plainOf(t, res.Row, KeyMerging); got != "facilitator: not read" {
		t.Errorf("the row says %q over a mode that does not read", got)
	}
	if _, ok := res.Row.Element(KeyPresence); !ok {
		t.Errorf("the badge dropped: %q", res.Row.Plain())
	}
	if len(res.Notes) != 1 || res.Notes[0] != note {
		t.Fatalf("notes = %q, want exactly the reader's note", res.Notes)
	}
}

// TestTheBundledRowNeitherShowsNorReadsTheMode: the bundled table hides the
// merging element (decision 40), so its reader is not asked.
func TestTheBundledRowNeitherShowsNorReadsTheMode(t *testing.T) {
	root := composeRepo(t)
	var asked []string
	withMergingMode(t, mergingAnswer(MergingUnknown, "statusline: facilitator.mode was not read (x)", &asked))
	res, err := ComposeContext(context.Background(), root, Payload{}, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := res.Row.Element(KeyMerging); ok || len(asked) != 0 || len(res.Notes) != 0 {
		t.Errorf("the hidden element drew %q, asked %q, noted %q", res.Row.Plain(), asked, res.Notes)
	}
}
