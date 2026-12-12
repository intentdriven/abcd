package statusline

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/mode"
	"github.com/intentdriven/abcd/internal/termsafe"
	"github.com/intentdriven/abcd/internal/textwidth"
)

var (
	textwidthColumns = textwidth.Columns
	termsafeHidden   = termsafe.IsHidden
)

// legacyTableJSON is a table that restores today's row: its order, its
// separator, its keys, and a model with no detail stage. The tests of today's
// elements run over it, so they hold the engine, not the bundled table, to
// today's row (spc-2611281205023617 step 1: the engine and not the fixture
// changed the row).
const legacyTableJSON = `{
  "schema_version": 1,
  "separator": " · ",
  "order": ["presence", "session", "repo", "branch", "merging", "model", "context", "five_hour", "seven_day", "intents", "issues"],
  "elements": {
    "presence": {"visible": true, "words": {}, "stages": []},
    "session": {"visible": true, "words": {}, "stages": [], "drop": 1},
    "repo": {"visible": true, "words": {}, "stages": [], "drop": 1},
    "branch": {"visible": true, "words": {}, "stages": [], "drop": 1},
    "merging": {"visible": true, "words": {}, "stages": [], "drop": 1},
    "model": {"visible": true, "words": {"fast": "fast"}, "stages": [], "drop": 1},
    "context": {"visible": true, "words": {"label": "ctx"}, "stages": [], "drop": 1},
    "five_hour": {"visible": true, "words": {"label": "5h"}, "stages": [], "drop": 1},
    "seven_day": {"visible": true, "words": {"label": "7d"}, "stages": [], "drop": 1},
    "intents": {"visible": true, "words": {"label": "itd"}, "stages": [], "drop": 1},
    "issues": {"visible": true, "words": {"label": "iss"}, "stages": [], "drop": 1}
  },
  "detail_order": ["lines_changed", "fast", "seven_day_reset", "lane_list", "pace", "effort", "five_hour_reset", "projection", "token_total"],
  "thresholds": {"reviews_count": 5, "reviews_age_hours": 24, "key_budget_pct": 80, "context_pct": 80, "usage_pct": 90, "margin": 6, "label_cut": 24}
}`

// legacySeparator is today's separator, which the legacy table restores.
const legacySeparator = " · "

// legacyTable is today's row as a table.
func legacyTable(t *testing.T) *Table {
	t.Helper()
	spec, err := parseTableSpec([]byte(legacyTableJSON), true)
	if err != nil {
		t.Fatal(err)
	}
	tab, err := resolveBundled(spec)
	if err != nil {
		t.Fatal(err)
	}
	return tab
}

// legacyOrder is today's element order.
func legacyOrder(t *testing.T) []ElementKey { return legacyTable(t).Order }

// approvedInput is fullInput over the bundled table: the row the person
// approved, in the parts step 1 renders.
func approvedInput(t *testing.T) Input {
	t.Helper()
	in := fullInput(t)
	in.Table = nil
	return in
}

// fullInput is the reference render input: the fixture payload, a repository,
// the record's counts and the quiet badge state, over today's table. Every
// render test of today's elements starts from it and removes exactly one
// thing, so a failure names what was removed.
func fullInput(t *testing.T) Input {
	t.Helper()
	p, err := ParsePayload([]byte(fullPayloadJSON))
	if err != nil {
		t.Fatalf("ParsePayload: %v", err)
	}
	return Input{
		State:   StateManaged,
		Repo:    Repo{Name: "abcd", Branch: "main"},
		Payload: p,
		Counts:  Counts{Intents: 12, Issues: 34},

		Merging: Merging{State: MergingAuto, Whose: WhoseProject},
		Table:   legacyTable(t),
	}
}

// wantFullRow is ac-11: the nine elements in the order itd-200 fixes, with
// the merging element after the branch (itd-2611252117557299), each separated
// the same way.
const wantFullRow = "abcd-managed · abcd · main · facilitator: auto (project) · Opus · ctx 8% · 5h 24% · 7d 41% · itd 12 · iss 34"

// TestRenderFullRow is ac-11 over today's table: a table that restores today's
// order, separator and keys renders today's row (spc-2611281205023617 step 1).
func TestRenderFullRow(t *testing.T) {
	row := renderRow(fullInput(t), Defaults())

	if got := row.Plain(); got != wantFullRow {
		t.Fatalf("row.Plain() =\n  %q\nwant\n  %q", got, wantFullRow)
	}
	wantKeys := []ElementKey{
		KeyPresence, KeyRepo, KeyBranch, KeyMerging, KeyModel,
		KeyContext, KeyFiveHour, KeySevenDay, KeyIntents, KeyIssues,
	}
	if len(row.Elements) != len(wantKeys) {
		t.Fatalf("row has %d elements, want %d: %+v", len(row.Elements), len(wantKeys), row.Elements)
	}
	for i, k := range wantKeys {
		if row.Elements[i].Key != k {
			t.Fatalf("element %d is %q, want %q", i, row.Elements[i].Key, k)
		}
	}
	if n := strings.Count(row.Plain(), legacySeparator); n != len(wantKeys)-1 {
		t.Fatalf("row carries %d separators, want %d", n, len(wantKeys)-1)
	}
}

// TestRenderOrderIsFixed pins the bundled order as a value, not as a property
// of one fixture: the approved parts chip, reviews, waiting, builds,
// decisions, checkout, pr, prs, model, agents, context, usage, spend, with
// each hidden element of decision 40 beside the part that replaces it.
func TestRenderOrderIsFixed(t *testing.T) {
	want := approvedOrder
	got := bundledOrder()
	if len(got) != len(want) {
		t.Fatalf("bundledOrder() has %d keys, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("bundledOrder()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if got[0] != KeyPresence {
		t.Fatal("the badge is not element one")
	}
	// bundledOrder() hands back a copy; mutating it must not move the badge.
	got[0] = KeyIssues
	if bundledOrder()[0] != KeyPresence {
		t.Fatal("bundledOrder() returned the package's own slice")
	}
}

// TestRenderDropsAnAbsentPayloadField is ac-12, walked field by field: an
// absent field drops its element outright — no placeholder, no empty slot, and
// no separator left where the element was.
func TestRenderDropsAnAbsentPayloadField(t *testing.T) {
	cases := []struct {
		name    string
		remove  func(in *Input)
		dropped ElementKey
	}{
		{name: "model", remove: func(in *Input) { in.Payload.Model = "" }, dropped: KeyModel},
		{name: "context", remove: func(in *Input) { in.Payload.ContextPct = nil }, dropped: KeyContext},
		{name: "five hour", remove: func(in *Input) { in.Payload.FiveHourPct = nil }, dropped: KeyFiveHour},
		{name: "seven day", remove: func(in *Input) { in.Payload.SevenDayPct = nil }, dropped: KeySevenDay},
		{name: "branch", remove: func(in *Input) { in.Repo.Branch = "" }, dropped: KeyBranch},
		{name: "repository name", remove: func(in *Input) { in.Repo.Name = "" }, dropped: KeyRepo},
	}
	full := renderRow(fullInput(t), Defaults())
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := fullInput(t)
			tc.remove(&in)
			row := renderRow(in, Defaults())

			if _, ok := row.Element(tc.dropped); ok {
				t.Fatalf("%q survived its field's absence", tc.dropped)
			}
			if len(row.Elements) != len(full.Elements)-1 {
				t.Fatalf("row has %d elements, want %d", len(row.Elements), len(full.Elements)-1)
			}
			assertNoPlaceholder(t, row)
			// Every other element is untouched and still in order.
			assertOrdered(t, row)
		})
	}
}

// TestRenderSwitchesEachElementOff walks the per-element switches one at a
// time. The badge is the exception and has its own test below.
func TestRenderSwitchesEachElementOff(t *testing.T) {
	full := renderRow(fullInput(t), Defaults())
	for _, k := range legacyOrder(t) {
		if k == KeyPresence || k == KeySession {
			continue // the badge has its own test; the fixture names no session
		}
		t.Run(string(k), func(t *testing.T) {
			set := Defaults()
			set.Elements[k] = false
			row := renderRow(fullInput(t), set)

			if _, ok := row.Element(k); ok {
				t.Fatalf("%q rendered although it is switched off", k)
			}
			if len(row.Elements) != len(full.Elements)-1 {
				t.Fatalf("row has %d elements, want %d", len(row.Elements), len(full.Elements)-1)
			}
			assertNoPlaceholder(t, row)
			assertOrdered(t, row)
		})
	}
}

// TestRenderNeverSwitchesTheBadgeOff: the badge is element one and is not
// switchable (itd-200's commitment). A settings file that names it is ignored,
// not honoured.
func TestRenderNeverSwitchesTheBadgeOff(t *testing.T) {
	set := Defaults()
	set.Elements[KeyPresence] = false
	row := renderRow(fullInput(t), set)
	if len(row.Elements) == 0 || row.Elements[0].Key != KeyPresence {
		t.Fatalf("the badge was switched off: %+v", row.Elements)
	}
	if !set.Enabled(KeyPresence) {
		t.Fatal("Settings.Enabled reports the badge as switchable")
	}
}

// TestRenderEverySwitchOffStillLeadsWithTheBadge: with every switchable
// element off the row is the badge alone, and nothing else.
func TestRenderEverySwitchOffStillLeadsWithTheBadge(t *testing.T) {
	set := Defaults()
	for _, k := range bundledOrder() {
		set.Elements[k] = false
	}
	row := renderRow(fullInput(t), set)
	if len(row.Elements) != 1 || row.Elements[0].Key != KeyPresence {
		t.Fatalf("row = %+v, want the badge alone", row.Elements)
	}
	if strings.Contains(row.Plain(), legacySeparator) {
		t.Fatalf("a one-element row carries a separator: %q", row.Plain())
	}
}

// TestRenderDisabledContributesNothing is ac-6: the off switch makes the
// render produce no row at all, badge included.
func TestRenderDisabledContributesNothing(t *testing.T) {
	set := Defaults()
	set.Disabled = true
	row := renderRow(fullInput(t), set)
	if len(row.Elements) != 0 {
		t.Fatalf("a disabled render produced %+v", row.Elements)
	}
	if row.Plain() != "" || row.String() != "" {
		t.Fatalf("a disabled render produced %q / %q", row.Plain(), row.String())
	}
	if !row.Empty() {
		t.Fatal("Row.Empty() is false for a disabled render")
	}
}

// TestRenderBadgeStates is ac-1, ac-2 and ac-3 in one table: each of the three
// states renders its own badge, and the badge is element one in all three.
func TestRenderBadgeStates(t *testing.T) {
	cases := []struct {
		state     State
		wantPlain string
	}{
		{state: StateManaged, wantPlain: "abcd-managed"},
		{state: StateFacilitator, wantPlain: "technical facilitator"},
		{state: StateProductThinker, wantPlain: "product thinker"},
	}
	seen := map[string]State{}
	for _, tc := range cases {
		t.Run(string(tc.state), func(t *testing.T) {
			in := fullInput(t)
			in.State = tc.state
			row := renderRow(in, Defaults())

			badge, ok := row.Element(KeyPresence)
			if !ok {
				t.Fatal("no badge element")
			}
			if row.Elements[0].Key != KeyPresence {
				t.Fatalf("the badge is element %d, not element one", indexOf(row, KeyPresence))
			}
			if badge.Plain != tc.wantPlain {
				t.Fatalf("badge plain = %q, want %q", badge.Plain, tc.wantPlain)
			}
			if prev, dup := seen[badge.Plain]; dup {
				t.Fatalf("%s and %s render the same word %q", prev, tc.state, badge.Plain)
			}
			seen[badge.Plain] = tc.state
		})
	}
	if len(seen) != 3 {
		t.Fatalf("only %d distinct badge words across three states", len(seen))
	}
}

// TestRenderUnknownStateFallsBackToManaged: the badge state arrives from a
// stored file written by two writers, so an unreadable value must render the
// quiet state rather than an empty or an invented badge.
func TestRenderUnknownStateFallsBackToManaged(t *testing.T) {
	in := fullInput(t)
	in.State = State("nonsense")
	row := renderRow(in, Defaults())
	badge, ok := row.Element(KeyPresence)
	if !ok {
		t.Fatal("no badge element")
	}
	if badge.Plain != "abcd-managed" {
		t.Fatalf("badge plain = %q, want the managed word", badge.Plain)
	}
}

// TestBadgeNeverReadsABareTag is itd-2609212130146198 criterion 1: in a
// managed repository the chip reads exactly one of its labels, whatever
// the state that reaches the render, and never the bare tool name — a bare
// "abcd" says the tool is present but not that the repository is managed or
// that anybody is waiting (iss-2609170627427239).
func TestBadgeNeverReadsABareTag(t *testing.T) {
	labels := map[string]bool{
		"abcd-managed":          true,
		"building ...":          true,
		"product thinker":       true,
		"technical facilitator": true,
	}
	for _, st := range []State{StateManaged, StateFacilitator, StateProductThinker, State(""), State("nonsense")} {
		in := fullInput(t)
		in.State = st
		badge, ok := renderRow(in, Defaults()).Element(KeyPresence)
		if !ok {
			t.Fatalf("%q: no badge element", st)
		}
		if !labels[badge.Plain] {
			t.Errorf("state %q renders the chip %q, which is not one of its labels", st, badge.Plain)
		}
		if strings.TrimSpace(stripANSI(badge.Rendered)) != badge.Plain {
			t.Errorf("state %q: the rendered badge reads %q, not its label %q", st, stripANSI(badge.Rendered), badge.Plain)
		}
	}
}

// TestBadgeColourEndsAtTheBadge is criterion 5: the badge's colour ends at the
// badge. Its closing sequence restores exactly the two attributes it set —
// the default foreground (39) and background (49) — and nothing else, so no
// element after it is painted in abcd's colours and none loses the styling the
// host applies around the row. A full reset (SGR 0) would also cancel that
// host styling and leave every later element in the terminal's plain
// foreground, the observation iss-2609170709035405 records. Nothing after the
// badge opens a colour of its own.
func TestBadgeColourEndsAtTheBadge(t *testing.T) {
	for _, st := range []State{StateManaged, StateFacilitator, StateProductThinker} {
		in := fullInput(t)
		in.State = st
		row := renderRow(in, Defaults())
		badge, _ := row.Element(KeyPresence)
		if !strings.HasSuffix(badge.Rendered, "\x1b[39;49m") {
			t.Errorf("%s: the badge does not close its own colour: %q", st, badge.Rendered)
		}
		if strings.Contains(badge.Rendered, "\x1b[0m") || strings.Contains(badge.Rendered, "\x1b[m") {
			t.Errorf("%s: the badge closes with a full reset, which cancels the host's styling of the rest of the row: %q", st, badge.Rendered)
		}
		rest := strings.TrimPrefix(row.String(), badge.Rendered)
		if rest == row.String() {
			t.Fatalf("%s: the row does not begin with the badge: %q", st, row.String())
		}
		if strings.Contains(rest, "\x1b[") {
			t.Errorf("%s: an element after the badge carries an escape: %q", st, rest)
		}
	}
}

// TestBadgeMeaningSurvivesColourRemoval is the accessibility commitment made
// structural: strip every ANSI sequence from the rendered row and the three
// states are still told apart, because the word — not the colour — carries the
// meaning ("Word and inverse video carry the meaning; colour only reinforces
// and is never the sole signal").
func TestBadgeMeaningSurvivesColourRemoval(t *testing.T) {
	uncoloured := map[string]State{}
	for _, st := range mode.States() {
		in := fullInput(t)
		in.State = st
		row := renderRow(in, Defaults())

		stripped := stripANSI(row.String())
		if stripped == "" {
			t.Fatalf("%s: the row is nothing but escapes", st)
		}
		badge, _ := row.Element(KeyPresence)
		if !strings.Contains(stripped, badge.Plain) {
			t.Fatalf("%s: stripping colour from the rendered row gave %q, which does not carry the badge word %q", st, stripped, badge.Plain)
		}
		if !strings.Contains(stripANSI(badge.Rendered), badge.Plain) {
			t.Fatalf("%s: the badge's word does not survive colour removal: %q", st, badge.Rendered)
		}
		if prev, dup := uncoloured[stripped]; dup {
			t.Fatalf("%s and %s are indistinguishable without colour", prev, st)
		}
		uncoloured[stripped] = st
	}
}

// TestRenderedBadgeCarriesItsColourPair: colour reinforces, so it must
// actually be emitted, and it must be the pair the settings hold.
func TestRenderedBadgeCarriesItsColourPair(t *testing.T) {
	set := Defaults()
	row := renderRow(fullInput(t), set)
	badge, _ := row.Element(KeyPresence)
	fg, err := parseColor(set.Presence.Foreground)
	if err != nil {
		t.Fatal(err)
	}
	bg, err := parseColor(set.Presence.Background)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"38;2;232;232;232",
		"48;2;68;68;68",
		reset,
	} {
		if !strings.Contains(badge.Rendered, want) {
			t.Fatalf("badge.Rendered = %q, missing %q", badge.Rendered, want)
		}
	}
	if fg != (RGB{0xe8, 0xe8, 0xe8}) || bg != (RGB{0x44, 0x44, 0x44}) {
		t.Fatalf("the shipped default pair moved: %v on %v", fg, bg)
	}
	// A configured pair reaches the render.
	set.Presence = Pair{Foreground: "#ffffff", Background: "#000000"}
	row = renderRow(fullInput(t), set)
	badge, _ = row.Element(KeyPresence)
	if !strings.Contains(badge.Rendered, "38;2;255;255;255") || !strings.Contains(badge.Rendered, "48;2;0;0;0") {
		t.Fatalf("the configured pair did not reach the render: %q", badge.Rendered)
	}
}

// TestRoleBadgesIgnoreTheConfiguredPair: the presence pair is a setting and
// the role pairs are fixed constants (iss-168: "recognition without reading
// only works if it looks the same in every repository").
func TestRoleBadgesIgnoreTheConfiguredPair(t *testing.T) {
	set := Defaults()
	set.Presence = Pair{Foreground: "#ffffff", Background: "#000000"}
	for _, st := range []State{StateFacilitator, StateProductThinker} {
		in := fullInput(t)
		in.State = st
		row := renderRow(in, set)
		badge, _ := row.Element(KeyPresence)
		if strings.Contains(badge.Rendered, "48;2;0;0;0") {
			t.Fatalf("%s took the configured presence background: %q", st, badge.Rendered)
		}
		pair := fixedPair(st)
		bg, err := parseColor(pair.Background)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(badge.Rendered, bg.sgr(48)) {
			t.Fatalf("%s did not render its fixed background: %q", st, badge.Rendered)
		}
	}
}

// TestEveryPrefixOfTheRowBeginsWithTheBadge is ac-10 checked directly. A
// narrow host truncates from the right and hands the render no width, so the
// only truncation guarantee available is order: cut the row at any point and
// what is left is still the badge, or a prefix of it.
func TestEveryPrefixOfTheRowBeginsWithTheBadge(t *testing.T) {
	settings := []struct {
		name string
		set  Settings
	}{
		{name: "defaults", set: Defaults()},
		{name: "counts off", set: withOff(KeyIntents, KeyIssues)},
		{name: "repo and branch off", set: withOff(KeyRepo, KeyBranch)},
		{name: "everything switchable off", set: withOff(bundledOrder()...)},
		{name: "checkout and usage off", set: withOff(KeyCheckout, KeyUsage)},
	}
	inputs := map[string]func(*testing.T) Input{"today's table": fullInput, "the bundled table": approvedInput}
	for _, st := range mode.States() {
		for _, sc := range settings {
			for tn, input := range inputs {
				t.Run(string(st)+"/"+sc.name+"/"+tn, func(t *testing.T) {
					in := input(t)
					in.State = st
					row := renderRow(in, sc.set)

					badge, ok := row.Element(KeyPresence)
					if !ok {
						t.Fatal("no badge element")
					}
					plain := row.Plain()
					r := []rune(plain)
					word := []rune(badge.Plain)
					for n := 0; n <= len(r); n++ {
						prefix := string(r[:n])
						if n <= len(word) {
							if !strings.HasPrefix(badge.Plain, prefix) {
								t.Fatalf("the %d-rune prefix %q is not a prefix of the badge %q", n, prefix, badge.Plain)
							}
							continue
						}
						if !strings.HasPrefix(prefix, badge.Plain) {
							t.Fatalf("the %d-rune prefix %q does not begin with the badge %q", n, prefix, badge.Plain)
						}
					}
					// The rendered form leads with the badge too, escapes included.
					if !strings.HasPrefix(row.String(), badge.Rendered) {
						t.Fatalf("the rendered row does not open with the badge: %q", row.String())
					}
				})
			}
		}
	}
}

// TestRenderCountsAreAlwaysRendered: the counts come from the record rather
// than the payload, so zero is a fact about the record, not an absence, and it
// renders. A caller with no record switches the elements off instead.
func TestRenderCountsAreAlwaysRendered(t *testing.T) {
	in := fullInput(t)
	in.Counts = Counts{}
	row := renderRow(in, Defaults())
	for k, want := range map[ElementKey]string{KeyIntents: "itd 0", KeyIssues: "iss 0"} {
		el, ok := row.Element(k)
		if !ok {
			t.Fatalf("%q dropped at a zero count", k)
		}
		if el.Plain != want {
			t.Fatalf("%q = %q, want %q", k, el.Plain, want)
		}
	}
}

// TestRenderPercentageRounding pins how a fractional usage percentage reaches
// the row: rounded to a whole percent, never truncated, and never clamped —
// a rate-limit window can read above 100 and the row says so.
func TestRenderPercentageRounding(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{in: 0, want: "ctx 0%"},
		{in: 8, want: "ctx 8%"},
		{in: 23.4, want: "ctx 23%"},
		{in: 23.5, want: "ctx 24%"},
		{in: 99.9, want: "ctx 100%"},
		{in: 104.2, want: "ctx 104%"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			in := fullInput(t)
			v := tc.in
			in.Payload.ContextPct = &v
			row := renderRow(in, Defaults())
			el, ok := row.Element(KeyContext)
			if !ok {
				t.Fatal("the context element dropped")
			}
			if el.Plain != tc.want {
				t.Fatalf("context = %q, want %q", el.Plain, tc.want)
			}
		})
	}
}

// TestRenderDropsAnImplausiblePercentage: this package may not truncate, so no
// single element may be allowed to decide the row's width. A percentage far
// outside anything the three windows can report is dropped the way an absent
// field is — and so is a NEGATIVE one, which no usage window can report and
// which would otherwise render as "-7%" or "-0%".
func TestRenderDropsAnImplausiblePercentage(t *testing.T) {
	for _, v := range []float64{1e300, -1e300, math.NaN(), math.Inf(1), math.Inf(-1), maxPercent + 1, -7, math.Copysign(0, -1)} {
		in := fullInput(t)
		x := v
		in.Payload.ContextPct = &x
		row := renderRow(in, Defaults())
		if el, ok := row.Element(KeyContext); ok {
			t.Fatalf("a context percentage of %v rendered as %q", v, el.Plain)
		}
		assertNoPlaceholder(t, row)
	}
	// The boundary itself is plausible and renders.
	in := fullInput(t)
	x := float64(maxPercent)
	in.Payload.ContextPct = &x
	if _, ok := renderRow(in, Defaults()).Element(KeyContext); !ok {
		t.Fatalf("a context percentage of %v was dropped at the boundary", maxPercent)
	}
}

// TestRenderIsPure: the same input renders the same row, and the render does
// not reach back into its inputs.
func TestRenderIsPure(t *testing.T) {
	in := fullInput(t)
	set := Defaults()
	first := renderRow(in, set)
	second := renderRow(in, set)
	if first.Plain() != second.Plain() || first.String() != second.String() {
		t.Fatal("two renders of one input disagree")
	}
	if in.Repo.Name != "abcd" || in.Repo.Branch != "main" || in.Payload.Model != "Opus" {
		t.Fatalf("Render mutated its input: %+v", in)
	}
	if *in.Payload.ContextPct != 8 {
		t.Fatal("Render mutated the payload behind its pointer")
	}
}

// TestRenderSanitizesRepositoryText: the repository name and the branch are
// attacker-influenceable strings (a branch name is whatever was pushed), so
// they go through the same sanitiser the model name does.
func TestRenderSanitizesRepositoryText(t *testing.T) {
	in := fullInput(t)
	in.Repo = Repo{Name: "re\x1b[31mpo", Branch: "ma\x1b[0min"}
	row := renderRow(in, Defaults())
	for _, k := range []ElementKey{KeyRepo, KeyBranch} {
		el, ok := row.Element(k)
		if !ok {
			t.Fatalf("%q dropped", k)
		}
		if strings.ContainsRune(el.Plain, 0x1b) || strings.ContainsRune(el.Rendered, 0x1b) {
			t.Fatalf("%q carries a raw escape: %q", k, el.Plain)
		}
	}
}

// --- helpers -------------------------------------------------------------

func withOff(keys ...ElementKey) Settings {
	set := Defaults()
	for _, k := range keys {
		set.Elements[k] = false
	}
	return set
}

func indexOf(row Row, k ElementKey) int {
	for i, el := range row.Elements {
		if el.Key == k {
			return i
		}
	}
	return -1
}

func assertOrdered(t *testing.T, row Row) {
	t.Helper()
	pos := map[ElementKey]int{}
	for i, k := range bundledOrder() {
		pos[k] = i
	}
	last := -1
	for _, el := range row.Elements {
		p, ok := pos[el.Key]
		if !ok {
			t.Fatalf("row carries an element outside the fixed order: %q", el.Key)
		}
		if p <= last {
			t.Fatalf("element %q is out of order", el.Key)
		}
		last = p
	}
}

// assertNoPlaceholder is ac-12's negative half: a dropped element leaves no
// empty text, no repeated separator and no trailing or leading one.
func assertNoPlaceholder(t *testing.T, row Row) {
	t.Helper()
	for _, el := range row.Elements {
		if strings.TrimSpace(el.Plain) == "" {
			t.Fatalf("element %q rendered an empty plain form", el.Key)
		}
	}
	plain := row.Plain()
	sep := row.sep
	if sep == "" {
		sep = Separator
	}
	if strings.Contains(plain, sep+sep) {
		t.Fatalf("row carries a doubled separator: %q", plain)
	}
	if strings.HasPrefix(plain, sep) || strings.HasSuffix(plain, sep) {
		t.Fatalf("row carries a dangling separator: %q", plain)
	}
	for _, bad := range []string{"-", "n/a", "?%", "%%"} {
		for _, el := range row.Elements {
			if el.Plain == bad {
				t.Fatalf("element %q rendered the placeholder %q", el.Key, bad)
			}
		}
	}
}

// stripANSI removes every CSI sequence, which is what a colour-blind reading
// of the row amounts to.
func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j < len(s) {
				j++
			}
			i = j
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// TestRoleBadgeWordsAreTheModeVocabulary (iss-2609260100396332): the role
// chips carry mode's own role names rather than a copy of them, so the chip
// and every other front door that names the owed person cannot drift apart;
// `waiting` is a part of its own beside the chip (spc-2611281205023617
// step 2), where the old badge read mode's "waiting on …" phrase.
func TestRoleBadgeWordsAreTheModeVocabulary(t *testing.T) {
	for _, st := range []State{StateFacilitator, StateProductThinker} {
		want := st.Addressee()
		if want == "" {
			t.Fatalf("%s.Addressee() is empty; a role state owes somebody an answer", st)
		}
		if got := renderChip(Chip{Kind: ChipRole, Role: st}, Pair{}, false).Plain; got != want {
			t.Errorf("chip for %s = %q, want mode's %q", st, got, want)
		}
	}
	if got := StateManaged.WaitingOn(); got != "" {
		t.Errorf("managed owes nobody, yet WaitingOn() = %q", got)
	}
}

// TestRenderShowsTheSessionNameAfterTheBadge is C1's status line: a session
// name in the payload renders as the first element after the badge, which
// keeps the badge leading every prefix of the row (ac-1, ac-10); an absent
// name drops the element, so the row is exactly the row without naming.
func TestRenderShowsTheSessionNameAfterTheBadge(t *testing.T) {
	in := fullInput(t)
	in.Payload.SessionName = "Alice"
	row := renderRow(in, Defaults())
	want := "abcd-managed · Alice · abcd · main · facilitator: auto (project) · Opus · ctx 8% · 5h 24% · 7d 41% · itd 12 · iss 34"
	if got := row.Plain(); got != want {
		t.Fatalf("row.Plain() =\n  %q\nwant\n  %q", got, want)
	}
	if row.Elements[0].Key != KeyPresence || row.Elements[1].Key != KeySession {
		t.Fatalf("elements begin %q, %q; want the badge, then the session name", row.Elements[0].Key, row.Elements[1].Key)
	}
	// Every other element off still shows the name. The name has a switch of
	// its own since the bundled table hides it (decision 40), so a person's
	// switch for it parses and is honoured.
	var others []ElementKey
	for _, k := range bundledOrder() {
		if k != KeySession {
			others = append(others, k)
		}
	}
	if got := renderRow(in, withOff(others...)).Plain(); got != "abcd-managed · Alice" {
		t.Fatalf("everything else switched off renders %q, want the badge and the name", got)
	}
	if got := renderRow(in, withOff(KeySession)); got.Plain() != wantFullRow {
		t.Fatalf("the session switched off renders %q, want %q", got.Plain(), wantFullRow)
	}
	if got := renderRow(in, Settings{Disabled: true}); !got.Empty() {
		t.Fatalf("a disabled row renders %+v", got)
	}
	in.Payload.SessionName = ""
	if got := renderRow(in, Defaults()).Plain(); got != wantFullRow {
		t.Fatalf("an absent name renders %q, want %q", got, wantFullRow)
	}
}

// TestTheMergingElementNamesTheModeInEveryState pins the element's words: the
// mode in both values and whose setting it is, the time a reading was made
// where the default branch may have moved since, and `not read` with no mode
// beside it, saying so where the computer's file could not be read. Unasked
// draws nothing.
func TestTheMergingElementNamesTheModeInEveryState(t *testing.T) {
	for _, c := range []struct {
		m    Merging
		want string
	}{
		{Merging{State: MergingAuto, Whose: WhoseProject}, "facilitator: auto (project)"},
		{Merging{State: MergingHuman, Whose: WhoseProject}, "facilitator: human (project)"},
		{Merging{State: MergingHuman, Whose: WhoseComputer}, "facilitator: human (computer)"},
		{Merging{State: MergingAuto, Whose: WhoseComputer}, "facilitator: auto (computer)"},
		{Merging{State: MergingHuman, Whose: WhoseUnset}, "facilitator: human (not set)"},
		{Merging{State: MergingHuman, Whose: WhoseNotYourHome}, "facilitator: human (not your home)"},
		{Merging{State: MergingHuman, Whose: WhoseComputerUnread}, "facilitator: human (computer's file not read)"},
		{Merging{State: MergingAuto, Whose: WhoseProject, Read: "14:02"}, "facilitator: auto (project, read 14:02)"},
		{Merging{State: MergingHuman, Whose: WhoseComputer, Read: "2026-11-24 14:02"}, "facilitator: human (computer, read 2026-11-24 14:02)"},
		{Merging{State: MergingUnknown}, "facilitator: not read"},
		{Merging{State: MergingUnknown, Read: "14:02"}, "facilitator: not read"},
		{Merging{State: MergingUnknown, Whose: WhoseComputerUnread}, "facilitator: not read (computer's file not read)"},
		{Merging{State: MergingUnknown, Whose: WhoseComputerUnread, Read: "14:02"}, "facilitator: not read (computer's file not read)"},
		{Merging{State: MergingUnknown, Whose: WhoseProject}, "facilitator: not read"},
		{Merging{State: "\x1b[31mauto"}, "facilitator: not read"},
		{Merging{}, ""},
	} {
		in := fullInput(t)
		in.Merging = c.m
		el, ok := renderRow(in, Defaults()).Element(KeyMerging)
		if got := el.Plain; got != c.want || ok != (c.want != "") {
			t.Errorf("%+v renders %q (drawn %t), want %q", c.m, got, ok, c.want)
		}
	}
}

// --- the approved row (spc-2611281205023617 step 1; criteria 10, 20, 24) ---

// sgrDim opens the de-emphasised colour, #737880.
const sgrDim = "\x1b[38;2;115;120;128m"

// wantApprovedPlain is the bundled row over the reference fixtures: the chip
// in today's badge word (until step 2), the checkout, the model with its
// effort, and the context and the two windows as today's percentages under
// `ctx` and `use` (until step 5), one space between parts; no session name,
// `facilitator:` element or record count.
const wantApprovedPlain = "abcd-managed abcd:main Opus[high] ctx 8% use 24%/41%"

// TestTheApprovedGoldenRow is the full-width golden row: the row the person
// approved, in the parts this step renders.
func TestTheApprovedGoldenRow(t *testing.T) {
	in := approvedInput(t)
	in.Payload.SessionName = "Alice"
	for _, theme := range []string{ThemeDark, ThemeLight} {
		set := Defaults()
		set.Theme = theme
		row := renderRow(in, set)
		if got := row.Plain(); got != wantApprovedPlain {
			t.Fatalf("%s: Plain =\n  %q\nwant\n  %q", theme, got, wantApprovedPlain)
		}
		want := "\x1b[38;2;232;232;232;48;2;68;68;68m abcd-managed \x1b[39;49m" +
			" " + sgrDim + "abcd:main\x1b[39m" +
			" Opus" + sgrDim + "[high]\x1b[39m" +
			" ctx 8% use 24%/41%"
		if got := row.String(); got != want {
			t.Fatalf("%s: String =\n  %q\nwant\n  %q", theme, got, want)
		}
		// The chip's word stands two cells from the next part: its own fill
		// cell and the separator.
		if !strings.HasPrefix(stripANSI(row.String()), " abcd-managed  abcd:main ") {
			t.Fatalf("%s: the chip is not two cells from the checkout: %q", theme, stripANSI(row.String()))
		}
		var keys []ElementKey
		for _, el := range row.Elements {
			keys = append(keys, el.Key)
		}
		if want := []ElementKey{KeyPresence, KeyCheckout, KeyModel, KeyContext, KeyUsage}; !equalKeys(keys, want) {
			t.Fatalf("%s: keys = %v, want %v", theme, keys, want)
		}
	}
	// Fast mode adds its word before the effort's bracket.
	in.Payload.Fast = true
	if got := renderRow(in, Defaults()).Plain(); !strings.Contains(got, " Opus fast[high] ") {
		t.Fatalf("fast mode: Plain = %q, want Opus fast[high]", got)
	}
	// An absent effort drops its bracket alone.
	in.Payload.Fast, in.Payload.Effort = false, ""
	if got := renderRow(in, Defaults()).Plain(); !strings.Contains(got, " Opus ctx ") {
		t.Fatalf("no effort: Plain = %q, want the model alone", got)
	}
}

// TestTodaysTableRendersTodaysRowByteForByte: a table that restores today's
// order, separator and keys renders today's row, colours and all, so the
// engine and not the fixture changed the row.
func TestTodaysTableRendersTodaysRowByteForByte(t *testing.T) {
	set := Defaults()
	set.Presence = Pair{Foreground: "#f0c052", Background: "#444444"} // today's default
	row := renderRow(fullInput(t), set)
	want := "\x1b[38;2;240;192;82;48;2;68;68;68m abcd-managed \x1b[39;49m · abcd · main · facilitator: auto (project) · Opus · ctx 8% · 5h 24% · 7d 41% · itd 12 · iss 34"
	if got := row.String(); got != want {
		t.Fatalf("String =\n  %q\nwant\n  %q", got, want)
	}
	if got := row.Plain(); got != wantFullRow {
		t.Fatalf("Plain = %q, want %q", got, wantFullRow)
	}
}

// TestEachHiddenElementShowsFromALayer: with visible: true in the machine's or
// the repository's config.json, each element decision 40 hides renders again,
// in its place in the order.
func TestEachHiddenElementShowsFromALayer(t *testing.T) {
	wants := map[ElementKey]string{
		KeySession: "Alice", KeyRepo: "abcd", KeyBranch: "main", KeyMerging: "facilitator: auto (project)",
		KeyFiveHour: "5h 24%", KeySevenDay: "7d 41%", KeyIntents: "itd 12", KeyIssues: "iss 34",
	}
	for _, k := range hiddenByDecision40 {
		for _, layer := range []string{"machine", "repo"} {
			doc := elementsDoc(t, k, map[string]any{"visible": true})
			m, r := doc, ""
			if layer == "repo" {
				m, r = "", doc
			}
			root, home := tableLayers(t, m, r)
			tab, notes := loadTable(context.Background(), root, home)
			if len(notes) != 0 {
				t.Fatalf("notes = %v", notes)
			}
			in := approvedInput(t)
			in.Payload.SessionName = "Alice"
			in.Table = tab
			row := renderRow(in, Defaults())
			if got := plainOf(t, row, k); got != wants[k] {
				t.Errorf("%s from the %s layer = %q, want %q", k, layer, got, wants[k])
			}
			assertOrdered(t, row)
		}
	}
}

// TestHostileLayersLeaveTheRowClean: with each hostile string set in both
// config.json files, the coloured row carries no escape but abcd's own SGR, no
// OSC at all, no other C0 or C1 byte and no hidden rune, and its plain form
// none of them. The strings sit in words alone, the text the row draws: a
// hostile stage is also an unknown one, which the structural check refuses
// with the whole layer, so a stage here would keep the words from ever
// reaching the row and the test could not fail (TestHostileTableTextIsRefused
// covers stages).
func TestHostileLayersLeaveTheRowClean(t *testing.T) {
	for name, s := range hostileText {
		doc := statuslineDoc(t, map[string]any{"elements": map[string]any{
			"context": map[string]any{"words": map[string]any{"label": s}},
			"usage":   map[string]any{"words": map[string]any{"label": s}},
			"model":   map[string]any{"words": map[string]any{"fast": s}},
		}})
		root, home := tableLayers(t, doc, doc)
		tab, notes := loadTable(context.Background(), root, home)
		for _, n := range notes {
			if strings.Contains(n, "IGNORED") {
				t.Fatalf("%s: the whole layer was left out, so its words never reached the row: %q", name, n)
			}
		}
		in := approvedInput(t)
		in.Payload.Fast = true
		in.Table = tab
		row := renderRow(in, Defaults())
		assertOnlyOwnSGR(t, name, row.String())
		assertNoControl(t, name, row.Plain())
	}
}

// TestRenderSanitizesCheckoutText is TestRenderSanitizesRepositoryText carried
// over to the checkout part: a repository and a branch name carrying ESC (an
// OSC 8 sequence, a cursor move), U+009B, U+202E and a zero-width rune render
// none of them in either form, the hidden runes removed rather than shown as
// '?', and a label over 24 columns is cut after sanitising.
func TestRenderSanitizesCheckoutText(t *testing.T) {
	in := approvedInput(t)
	in.Repo = Repo{Name: "re\x1b[2Apo‮​", Branch: "ma\u009bin​"}
	row := renderRow(in, Defaults())
	el, ok := row.Element(KeyCheckout)
	if !ok {
		t.Fatalf("the checkout dropped: %q", row.Plain())
	}
	if el.Plain != "re?[2Apo:ma?in" {
		t.Errorf("checkout = %q, want the escapes masked and the hidden runes removed", el.Plain)
	}
	assertNoControl(t, "checkout", el.Plain)
	assertOnlyOwnSGR(t, "checkout", el.Rendered)

	in.Repo = Repo{Name: "re\x1b]8;;https://evil.example/\x1b\\po", Branch: "main"}
	el, _ = renderRow(in, Defaults()).Element(KeyCheckout)
	assertNoControl(t, "osc 8", el.Plain)
	assertOnlyOwnSGR(t, "osc 8", el.Rendered)

	// The cut runs after the strip and the mask: the zero-width rune is gone
	// before the label is measured, and the cut text is whole.
	in.Repo = Repo{Name: "abcdefghijk​lmnopqrstuvwxyz", Branch: "feature/a-very-long-branch"}
	el, _ = renderRow(in, Defaults()).Element(KeyCheckout)
	if el.Plain != "abcdefghijkl…long-branch" {
		t.Errorf("cut = %q, want the middle of the sanitised label cut to 24 columns", el.Plain)
	}
	if n := textwidthColumns(el.Plain); n != 24 {
		t.Errorf("the cut label is %d columns, want 24", n)
	}
	// An escape at the cut is masked first, so the cut splits no sequence.
	in.Repo = Repo{Name: "abcdefghij\x1b[31mklmnop", Branch: "qrstuvwxyz0123"}
	el, _ = renderRow(in, Defaults()).Element(KeyCheckout)
	assertNoControl(t, "cut", el.Plain)
	if !strings.HasPrefix(el.Plain, "abcdefghij?[") {
		t.Errorf("cut = %q, want the masked escape kept whole before the cut", el.Plain)
	}
}

// TestCheckoutRendersDeEmphasised: the checkout's text is #737880 in both
// themes, and a bracket is the de-emphasised colour too.
func TestCheckoutRendersDeEmphasised(t *testing.T) {
	for _, theme := range []string{ThemeDark, ThemeLight} {
		set := Defaults()
		set.Theme = theme
		row := renderRow(approvedInput(t), set)
		co, _ := row.Element(KeyCheckout)
		if co.Rendered != sgrDim+"abcd:main\x1b[39m" {
			t.Errorf("%s: checkout = %q", theme, co.Rendered)
		}
		model, _ := row.Element(KeyModel)
		if model.Rendered != "Opus"+sgrDim+"[high]\x1b[39m" {
			t.Errorf("%s: model = %q", theme, model.Rendered)
		}
	}
}

// assertOnlyOwnSGR fails where s carries an ESC that does not open an SGR
// sequence (ESC [ digits and semicolons m), an OSC, or any other C0 or C1
// byte, DEL or hidden rune.
func assertOnlyOwnSGR(t *testing.T, name, s string) {
	t.Helper()
	for i := 0; i < len(s); i++ {
		if s[i] != 0x1b {
			continue
		}
		j := i + 1
		if j >= len(s) || s[j] != '[' {
			t.Errorf("%s: an escape that is not an SGR at byte %d: %q", name, i, s)
			return
		}
		j++
		for j < len(s) && (s[j] == ';' || (s[j] >= '0' && s[j] <= '9')) {
			j++
		}
		if j >= len(s) || s[j] != 'm' {
			t.Errorf("%s: an escape that is not an SGR at byte %d: %q", name, i, s)
			return
		}
	}
	assertNoControl(t, name, stripANSI(s))
}

// assertNoControl fails where s carries a C0 or C1 control, DEL, an OSC
// introducer or a hidden rune.
func assertNoControl(t *testing.T, name, s string) {
	t.Helper()
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == 0x2028 || r == 0x2029 || termsafeHidden(r) {
			t.Errorf("%s: %q carries U+%04X", name, s, r)
			return
		}
	}
}

func equalKeys(a, b []ElementKey) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
