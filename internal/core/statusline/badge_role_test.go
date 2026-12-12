package statusline

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/mode"
)

// The chip, `waiting` with its age, and the session's view
// (spc-2611281205023617 step 2; criteria 1, 2, 3, 5, 22 and 24's chip).

// chipNow is the fixture clock every chip test renders at.
var chipNow = time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

// chipInput is the approved row's input with the mode store holding store,
// written ago before chipNow, and facilitator.mode as m.
func chipInput(t *testing.T, store State, ago time.Duration, m MergingState) Input {
	t.Helper()
	in := approvedInput(t)
	in.Now = chipNow
	in.State = store
	if store != StateManaged {
		in.StateSince = chipNow.Add(-ago)
	}
	in.Merging = Merging{State: m}
	if m == MergingHuman || m == MergingAuto {
		in.Merging.Whose = WhoseProject
	}
	return in
}

// fg is the foreground SGR parameters of a colour, as paint writes them.
func fg(t *testing.T, hex string) string {
	t.Helper()
	c, err := parseColor(hex)
	if err != nil {
		t.Fatal(err)
	}
	return c.sgr(38)
}

func bg(t *testing.T, hex string) string {
	t.Helper()
	c, err := parseColor(hex)
	if err != nil {
		t.Fatal(err)
	}
	return c.sgr(48)
}

// waitingPlain is the row's waiting element, or "" where none renders.
func waitingPlain(row Row) string {
	el, ok := row.Element(KeyWaiting)
	if !ok {
		return ""
	}
	return el.Plain
}

// TestTheChipFollowsTheModeAndTheBlock is the table of stored mode ×
// resolved facilitator.mode × block age: the chip's word, `waiting` and its
// age, and the view. Under auto no `waiting` renders, whatever is owed, and
// the block's role still names the chip; with the mode not read, or no reader
// asked, the row reads as under human (criterion 22).
func TestTheChipFollowsTheModeAndTheBlock(t *testing.T) {
	cases := []struct {
		store   State
		ago     time.Duration
		mode    MergingState
		chip    string
		waiting string
		view    View
	}{
		{StateManaged, 0, MergingHuman, "abcd-managed", "", ViewFacilitatorHuman},
		{StateManaged, 0, MergingAuto, "abcd-managed", "", ViewFacilitatorAuto},
		{StateManaged, 0, MergingUnknown, "abcd-managed", "", ViewFacilitatorHuman},
		{StateFacilitator, 2 * time.Hour, MergingHuman, "technical facilitator", "waiting 2h", ViewFacilitatorHuman},
		{StateFacilitator, 2 * time.Hour, MergingAuto, "technical facilitator", "", ViewFacilitatorAuto},
		{StateFacilitator, 2 * time.Hour, MergingUnknown, "technical facilitator", "waiting 2h", ViewFacilitatorHuman},
		{StateFacilitator, 2 * time.Hour, MergingUnasked, "technical facilitator", "waiting 2h", ViewFacilitatorHuman},
		{StateProductThinker, 45 * time.Minute, MergingHuman, "product thinker", "waiting 45m", ViewProductThinker},
		{StateProductThinker, 3 * 24 * time.Hour, MergingAuto, "product thinker", "", ViewProductThinker},
		{StateProductThinker, 3 * 24 * time.Hour, MergingUnknown, "product thinker", "waiting 3d", ViewProductThinker},
	}
	for _, tc := range cases {
		t.Run(string(tc.store)+"/"+string(tc.mode), func(t *testing.T) {
			in := chipInput(t, tc.store, tc.ago, tc.mode)
			row := renderRow(in, Defaults())
			if got := row.Elements[0]; got.Key != KeyPresence || got.Plain != tc.chip {
				t.Errorf("chip = %+v, want %q", got, tc.chip)
			}
			if got := waitingPlain(row); got != tc.waiting {
				t.Errorf("waiting = %q, want %q (row %q)", got, tc.waiting, row.Plain())
			}
			if got := viewFor(chooseChip(in), in.Merging.State); got != tc.view {
				t.Errorf("view = %q, want %q", got, tc.view)
			}
			if tc.waiting != "" && indexOf(row, KeyWaiting) != 1 {
				t.Errorf("waiting is element %d, not the part after the chip (no review count yet): %q", indexOf(row, KeyWaiting), row.Plain())
			}
		})
	}
}

// TestTheOldestBlockWins: with blocks owed to both roles, from the mode store
// and from a source behind the block seam (a drive's need), the chip names
// the oldest block's role and `waiting` carries its age.
func TestTheOldestBlockWins(t *testing.T) {
	in := chipInput(t, StateProductThinker, time.Hour, MergingHuman)
	in.Blocks = []Block{{Role: StateFacilitator, Since: chipNow.Add(-3 * time.Hour)}}
	row := renderRow(in, Defaults())
	if got := row.Elements[0].Plain; got != "technical facilitator" {
		t.Errorf("chip = %q, want the older block's role", got)
	}
	if got := waitingPlain(row); got != "waiting 3h" {
		t.Errorf("waiting = %q, want the older block's age", got)
	}

	in.Blocks = []Block{{Role: StateFacilitator, Since: chipNow.Add(-10 * time.Minute)}}
	row = renderRow(in, Defaults())
	if got := row.Elements[0].Plain; got != "product thinker" {
		t.Errorf("chip = %q, want the mode store's older block", got)
	}
	if got := waitingPlain(row); got != "waiting 1h" {
		t.Errorf("waiting = %q, want 1h", got)
	}
}

// TestTheChipsRungsThroughTheSeams: with no block, a human review names its
// role (the facilitator's only under human or with the mode not read); with
// neither, a running build names `building ...`; with none, `abcd-managed`.
// None of them renders `waiting`.
func TestTheChipsRungsThroughTheSeams(t *testing.T) {
	review := func(r State) []Review { return []Review{{Role: r, Since: chipNow.Add(-time.Hour)}} }
	cases := []struct {
		name     string
		mode     MergingState
		reviews  []Review
		building bool
		chip     string
		view     View
	}{
		{"facilitator's review under human", MergingHuman, review(StateFacilitator), true, "technical facilitator", ViewFacilitatorHuman},
		{"facilitator's review with the mode unread", MergingUnknown, review(StateFacilitator), false, "technical facilitator", ViewFacilitatorHuman},
		{"facilitator's review under auto", MergingAuto, review(StateFacilitator), false, "abcd-managed", ViewFacilitatorAuto},
		{"facilitator's review under auto, building", MergingAuto, review(StateFacilitator), true, "building ...", ViewFacilitatorAuto},
		{"product thinker's review under auto", MergingAuto, review(StateProductThinker), true, "product thinker", ViewFacilitatorAuto},
		{"product thinker's review under human", MergingHuman, review(StateProductThinker), false, "product thinker", ViewFacilitatorHuman},
		{"the older of two reviews", MergingHuman, []Review{{Role: StateFacilitator, Since: chipNow.Add(-time.Hour)}, {Role: StateProductThinker, Since: chipNow.Add(-2 * time.Hour)}}, false, "product thinker", ViewFacilitatorHuman},
		{"a build alone", MergingHuman, nil, true, "building ...", ViewFacilitatorHuman},
		{"nothing owed", MergingHuman, nil, false, "abcd-managed", ViewFacilitatorHuman},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := chipInput(t, StateManaged, 0, tc.mode)
			in.Reviews = tc.reviews
			in.Building = tc.building
			row := renderRow(in, Defaults())
			if got := row.Elements[0].Plain; got != tc.chip {
				t.Errorf("chip = %q, want %q", got, tc.chip)
			}
			if got := waitingPlain(row); got != "" {
				t.Errorf("waiting = %q with no block", got)
			}
			if got := viewFor(chooseChip(in), in.Merging.State); got != tc.view {
				t.Errorf("view = %q, want %q", got, tc.view)
			}
		})
	}
}

// TestTheChipsColours: `abcd-managed` in the person's presence pair (white on
// grey by default), `building ...` yellow on grey, a role black on yellow,
// each word with one cell of its ground on each side; while `waiting` renders
// the role's word is red on its yellow ground.
func TestTheChipsColours(t *testing.T) {
	chipOf := func(in Input, set Settings) Element {
		t.Helper()
		el, _ := renderRow(in, set).Element(KeyPresence)
		return el
	}
	assertPair := func(t *testing.T, el Element, word, fgHex, bgHex string) {
		t.Helper()
		want := "\x1b[" + fg(t, fgHex) + ";" + bg(t, bgHex) + "m " + word + " " + reset
		if el.Rendered != want {
			t.Errorf("chip %q rendered %q, want %q", word, el.Rendered, want)
		}
	}
	managed := chipInput(t, StateManaged, 0, MergingHuman)
	assertPair(t, chipOf(managed, Defaults()), "abcd-managed", "#e8e8e8", "#444444")
	set := Defaults()
	set.Presence = Pair{Foreground: "#ffffff", Background: "#000000"}
	assertPair(t, chipOf(managed, set), "abcd-managed", "#ffffff", "#000000")

	building := managed
	building.Building = true
	assertPair(t, chipOf(building, set), "building ...", "#f0c052", "#444444")

	for _, st := range []State{StateFacilitator, StateProductThinker} {
		auto := chipInput(t, st, time.Hour, MergingAuto)
		assertPair(t, chipOf(auto, set), st.Addressee(), "#1c1f26", "#f0c052")
		human := chipInput(t, st, time.Hour, MergingHuman)
		assertPair(t, chipOf(human, set), st.Addressee(), "#b3261e", "#f0c052")
	}
}

// sgrForegrounds lists every 24-bit foreground an SGR sequence in s sets.
var sgrForeground = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

func redForegrounds(t *testing.T, s string) int {
	t.Helper()
	reds := map[string]bool{fg(t, "#ff6b6b"): true, fg(t, "#b3261e"): true}
	n := 0
	for _, m := range sgrForeground.FindAllStringSubmatch(s, -1) {
		for red := range reds {
			if strings.Contains(m[1], red) {
				n++
			}
		}
	}
	return n
}

// TestWaitingAndTheChipAreTheOnlyRed: while `waiting` renders it is the
// theme's red with no background, the chip's word is red on its ground, and
// those two are the only red foregrounds on the row; under auto, for a stored
// block and a drive's need through the seam alike, neither renders red and no
// `waiting` renders.
func TestWaitingAndTheChipAreTheOnlyRed(t *testing.T) {
	for theme, red := range map[string]string{ThemeDark: "#ff6b6b", ThemeLight: "#b3261e"} {
		set := Defaults()
		set.Theme = theme
		in := chipInput(t, StateFacilitator, 2*time.Hour, MergingHuman)
		row := renderRow(in, set)
		w, ok := row.Element(KeyWaiting)
		if !ok {
			t.Fatalf("%s: no waiting element: %q", theme, row.Plain())
		}
		if want := "\x1b[" + fg(t, red) + "mwaiting 2h\x1b[39m"; w.Rendered != want {
			t.Errorf("%s: waiting rendered %q, want %q", theme, w.Rendered, want)
		}
		if strings.Contains(w.Rendered, "48;") {
			t.Errorf("%s: waiting carries a background: %q", theme, w.Rendered)
		}
		if n := redForegrounds(t, row.String()); n != 2 {
			t.Errorf("%s: %d red foregrounds on the row, want exactly the chip's and waiting's: %q", theme, n, row.String())
		}
	}

	for name, in := range map[string]Input{
		"a stored block": chipInput(t, StateProductThinker, time.Hour, MergingAuto),
		"a drive's need": func() Input {
			in := chipInput(t, StateManaged, 0, MergingAuto)
			in.Blocks = []Block{{Role: StateProductThinker, Since: chipNow.Add(-time.Hour)}}
			return in
		}(),
	} {
		row := renderRow(in, Defaults())
		if got := waitingPlain(row); got != "" {
			t.Errorf("under auto, %s rendered %q", name, got)
		}
		if n := redForegrounds(t, row.String()); n != 0 {
			t.Errorf("under auto, %s rendered red: %q", name, row.String())
		}
		if got := row.Elements[0].Plain; got != "product thinker" {
			t.Errorf("under auto, %s: chip = %q, want the block's role", name, got)
		}
		if strings.Contains(row.Plain(), "waiting on") {
			t.Errorf("under auto, %s: a mode badge rendered: %q", name, row.Plain())
		}
	}
}

// TestTheAgeReadsInItsThreeForms: minutes under an hour (at least 1m), hours
// under two days, then days.
func TestTheAgeReadsInItsThreeForms(t *testing.T) {
	for ago, want := range map[time.Duration]string{
		10 * time.Second:    "1m",
		45 * time.Minute:    "45m",
		59 * time.Minute:    "59m",
		time.Hour:           "1h",
		2 * time.Hour:       "2h",
		47 * time.Hour:      "47h",
		48 * time.Hour:      "2d",
		3*24*time.Hour + 5:  "3d",
		-5 * time.Minute:    "1m",
		90 * 24 * time.Hour: "90d",
	} {
		in := chipInput(t, StateFacilitator, ago, MergingHuman)
		if got := waitingPlain(renderRow(in, Defaults())); got != "waiting "+want {
			t.Errorf("%v ago: %q, want %q", ago, got, "waiting "+want)
		}
	}
	// A block with no time known renders `waiting` alone.
	in := chipInput(t, StateFacilitator, time.Hour, MergingHuman)
	in.StateSince = time.Time{}
	if got := waitingPlain(renderRow(in, Defaults())); got != "waiting" {
		t.Errorf("an undated block: %q, want \"waiting\"", got)
	}
}

// TestEveryChipStateSurvivesColourRemoval extends
// TestBadgeMeaningSurvivesColourRemoval to the chip: with every escape
// stripped, each state still reads differently, and every prefix of each row
// begins with the chip.
func TestEveryChipStateSurvivesColourRemoval(t *testing.T) {
	states := map[string]Input{
		"managed":  chipInput(t, StateManaged, 0, MergingHuman),
		"building": func() Input { in := chipInput(t, StateManaged, 0, MergingHuman); in.Building = true; return in }(),
		"tf waits": chipInput(t, StateFacilitator, time.Hour, MergingHuman),
		"pt waits": chipInput(t, StateProductThinker, time.Hour, MergingHuman),
		"tf named": chipInput(t, StateFacilitator, time.Hour, MergingAuto),
		"pt named": chipInput(t, StateProductThinker, time.Hour, MergingAuto),
	}
	seen := map[string]string{}
	for name, in := range states {
		row := renderRow(in, Defaults())
		stripped := stripANSI(row.String())
		if prev, dup := seen[stripped]; dup {
			t.Errorf("%s and %s read the same without colour: %q", prev, name, stripped)
		}
		seen[stripped] = name
		chip := row.Elements[0].Plain
		plain := row.Plain()
		for i := 1; i <= len(plain); i++ {
			if p := plain[:i]; !strings.HasPrefix(p, chip) && !strings.HasPrefix(chip, p) {
				t.Fatalf("%s: prefix %q does not begin with the chip %q", name, p, chip)
			}
		}
	}
}

// TestTheChipsPlainIsItsWordAlone: the chip's plain form is a role,
// `building ...` or `abcd-managed`, with `waiting` its own element beside it,
// and never the old `waiting on the …` phrase (decision 30: the JSON state,
// the keys and the switch are unchanged).
func TestTheChipsPlainIsItsWordAlone(t *testing.T) {
	for _, st := range mode.States() {
		in := chipInput(t, st, time.Hour, MergingHuman)
		row := renderRow(in, Defaults())
		if strings.Contains(row.Plain(), "waiting on") {
			t.Errorf("%s: the row still reads the old phrase: %q", st, row.Plain())
		}
		want := st.Addressee()
		if want == "" {
			want = "abcd-managed"
		}
		if got := row.Elements[0].Plain; got != want {
			t.Errorf("%s: chip = %q, want %q", st, got, want)
		}
	}
}

// TestComposeDatesTheStoresBlockAndReadsTheKeptMode: the mode store's block
// is dated by the file's modification time; the chip reads the kept mode
// whether or not the merging element shows; and a working-tree
// facilitator.mode that differs from the kept reading changes neither the
// chip nor `waiting` (criterion 3).
func TestComposeDatesTheStoresBlockAndReadsTheKeptMode(t *testing.T) {
	prevNow := composeNow
	composeNow = func() time.Time { return chipNow }
	t.Cleanup(func() { composeNow = prevNow })

	for _, tc := range []struct {
		kept, tree MergingState
		waiting    string
	}{
		{MergingHuman, MergingAuto, "waiting 2h"},
		{MergingAuto, MergingHuman, ""},
		{MergingUnknown, MergingAuto, "waiting 2h"},
	} {
		t.Run(string(tc.kept), func(t *testing.T) {
			root := composeRepo(t)
			if err := mode.SetAt(root, mode.Facilitator); err != nil {
				t.Fatal(err)
			}
			at := chipNow.Add(-2 * time.Hour)
			if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(mode.FileRelPath)), at, at); err != nil {
				t.Fatal(err)
			}
			writeRepoConfig(t, root, `{"schema_version":1,"facilitator":{"mode":"`+string(tc.tree)+`"}}`)
			kept := func(context.Context, string) (Merging, string) { return Merging{State: tc.kept}, "" }
			res, err := Compose(context.Background(), root, Payload{}, Defaults(), kept)
			if err != nil {
				t.Fatal(err)
			}
			if _, shown := res.Row.Element(KeyMerging); shown {
				t.Fatalf("precondition: the bundled table hides the merging element: %q", res.Row.Plain())
			}
			if got := res.Row.Elements[0].Plain; got != "technical facilitator" {
				t.Errorf("chip = %q", got)
			}
			if got := waitingPlain(res.Row); got != tc.waiting {
				t.Errorf("waiting = %q, want %q (the kept reading's, never the tree's)", got, tc.waiting)
			}
		})
	}
}

// TestABlockSourceThatCannotBeReadTakesNoPart: a source behind the block seam
// that fails is left out of the choice and named in a note, and one that
// answers takes part.
func TestABlockSourceThatCannotBeReadTakesNoPart(t *testing.T) {
	prevNow, prevSources := composeNow, BlockSources
	composeNow = func() time.Time { return chipNow }
	t.Cleanup(func() { composeNow, BlockSources = prevNow, prevSources })

	root := composeRepo(t)
	human := func(context.Context, string) (Merging, string) { return Merging{State: MergingHuman}, "" }
	BlockSources = []BlockSource{
		func(context.Context, string) ([]Block, error) { return nil, errors.New("the drive state is refused") },
	}
	res, err := Compose(context.Background(), root, Payload{}, Defaults(), human)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Row.Elements[0].Plain; got != "abcd-managed" {
		t.Errorf("chip = %q, want abcd-managed with the only source unread", got)
	}
	if len(res.Notes) != 1 || !strings.Contains(res.Notes[0], "the drive state is refused") {
		t.Errorf("notes = %q, want the unread source named", res.Notes)
	}

	BlockSources = append(BlockSources, func(context.Context, string) ([]Block, error) {
		return []Block{{Role: StateProductThinker, Since: chipNow.Add(-5 * time.Minute)}}, nil
	})
	res, err = Compose(context.Background(), root, Payload{}, Defaults(), human)
	if err != nil {
		t.Fatal(err)
	}
	if got, w := res.Row.Elements[0].Plain, waitingPlain(res.Row); got != "product thinker" || w != "waiting 5m" {
		t.Errorf("chip %q, waiting %q; want the readable source's block", got, w)
	}
}
