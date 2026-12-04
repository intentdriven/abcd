package afterupdate

import (
	"encoding/json"
	"errors"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/ahoy"
	"github.com/intentdriven/abcd/internal/core/releasedigest"
	"github.com/intentdriven/abcd/internal/textwidth"
)

// sgrRe is one SGR sequence the renderer composes.
var sgrRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

// plainOf is a rendered line with its styling taken off.
func plainOf(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = sgrRe.ReplaceAllString(l, "")
	}
	return out
}

// richDigest is v0.16.0 written the way abcd's own changelog is: paragraphs
// with a bold lead or none, code spans, a break, a fix, and more bold leads
// than the summary has room for as headlines.
func richDigest(t *testing.T) *releasedigest.Digest {
	t.Helper()
	entry := func(line string, recs ...string) map[string]any {
		var rs []map[string]string
		for i := 0; i < len(recs); i += 2 {
			rs = append(rs, map[string]string{"id": recs[i], "impact": recs[i+1]})
		}
		return map[string]any{"line": line, "records": rs}
	}
	entries := []map[string]any{
		entry("**A drive carries on from one command.** Typing `abcd drain --drive` again takes up the runs the interrupt left, with nothing else typed. It says so in one line.", "itd-11", "additive"),
		entry("A drive's start lets go a run that no drain lists, releasing its reservation. The drain's first move never opens a lane beside it.", "iss-12", "fix", "iss-22", "fix"),
		entry("**Verbs that move records now require a dry run first.** `capture resolve` takes `--dry-run`, which names what the run would move.", "itd-13", "breaking"),
		entry("**Head four.** Body four.", "itd-14", "additive"),
		entry("**Head five.** Body five.", "itd-15", "additive"),
		entry("**Head six.** Body six.", "itd-16", "additive"),
		entry("**Head seven.** Body seven.", "itd-17", "additive"),
		entry("**Head eight.** Body eight.", "itd-18", "additive"),
		entry("`abcd decide accept <adr-id>` sets a proposed ADR accepted. It refuses at exit 2.", "itd-19", "additive", "iss-29", "fix"),
	}
	doc := map[string]any{"schema_version": 1, "releases": []map[string]any{
		{"tag": "v0.16.0", "base_tag": "v0.15.0", "entries": entries},
		{"tag": "v0.15.0", "base_tag": "v0.14.2", "entries": []map[string]any{entry("Fixed one.", "iss-1", "fix")}},
		{"tag": "v0.14.2", "base_tag": "v0.14.1", "entries": []map[string]any{entry("Fixed three.", "iss-3", "fix")}},
	}}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	d, err := releasedigest.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// richWorld is the world with the rich digest and nothing waiting.
func richWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	digestRange = richDigest(t).Range
	w.waiting = ahoy.WaitingSet{Questions: []ahoy.WaitingItem{}, Defaults: []ahoy.WaitingItem{}}
	return w
}

// TestFullReadsAsASummaryThenAreas is the person's view of a release: what
// needs them first, then the few headline changes, then the rest under the
// area each falls in, every change on one line with its record id, the
// markdown taken as styling rather than printed, and the way to read one
// change whole.
func TestFullReadsAsASummaryThenAreas(t *testing.T) {
	richWorld(t)
	f, err := Full("", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"abcd v0.16.0 (after v0.15.0): 9 changes",
		"  To check yourself (1)",
		"    ? Verbs that move records now require a dry run first. (itd-13)",
		"  Headlines",
		"    * A drive carries on from one command. (itd-11)",
		"    * Head four. (itd-14)",
		"    * Head five. (itd-15)",
		"    * Head six. (itd-16)",
		"    * Head seven. (itd-17)",
		"  New (2)",
		"    - Head eight. (itd-18)",
		"    - abcd decide accept <adr-id> sets a proposed ADR accepted. (itd-19 and 1 more)",
		"  Fixed (1)",
		"    - A drive's start lets go a run that no drain lists, releasing its reservation. (iss-12 and 1 more)",
		"The whole text of one change: " + ChangeCommand,
	}
	if !slices.Equal(f.Lines, want) {
		t.Fatalf("full:\n%s\nwant:\n%s", strings.Join(f.Lines, "\n"), strings.Join(want, "\n"))
	}
	if got := RenderFull(f, Style{}); !slices.Equal(got, f.Lines) {
		t.Fatalf("the plain rendering is not the summary's lines:\n%s", strings.Join(got, "\n"))
	}
}

// TestFullInColourIsThePlainFormStyled: at a terminal the same lines are
// drawn with colour and emphasis, and taking the styling off gives the plain
// form exactly, so the structure does not depend on colour.
func TestFullInColourIsThePlainFormStyled(t *testing.T) {
	richWorld(t)
	f, err := Full("", "")
	if err != nil {
		t.Fatal(err)
	}
	colour := RenderFull(f, Style{Colour: true})
	if !slices.Equal(plainOf(colour), f.Lines) {
		t.Fatalf("the coloured form, unstyled:\n%s\nwant:\n%s", strings.Join(plainOf(colour), "\n"), strings.Join(f.Lines, "\n"))
	}
	joined := strings.Join(colour, "\n")
	for _, want := range []string{"\x1b[1mabcd v0.16.0", "\x1b[1;33mTo check yourself (1)", "\x1b[36mabcd decide accept <adr-id>\x1b[0m"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the coloured form lacks %q:\n%q", want, joined)
		}
	}
	if strings.Contains(joined, "**") {
		t.Errorf("markdown emphasis printed raw:\n%s", joined)
	}
}

// TestFullMasksEveryChangelogLine: a changelog line is untrusted text, so an
// escape or a C1 control in one is masked before any styling is composed,
// and the only escapes drawn are the renderer's own.
func TestFullMasksEveryChangelogLine(t *testing.T) {
	f := FullSummary{Summary: releasedigest.Summary{To: "v0.16.0", Releases: []releasedigest.Release{{
		Tag: "v0.16.0",
		Entries: []releasedigest.Entry{
			{Line: "Clears \x1b[2Jthe screen\u009b31m here. More.", Records: []releasedigest.Record{{ID: "iss-1", Impact: releasedigest.ImpactFix}}},
			{Line: "**Lead \x1b]0;title\x07 here.** Body.", Records: []releasedigest.Record{{ID: "itd-2", Impact: releasedigest.ImpactAdditive}}},
		},
	}}}}
	for _, st := range []Style{{}, {Colour: true}, {Colour: true, Width: 40}} {
		lines := RenderFull(f, st)
		for _, l := range plainOf(lines) {
			if strings.ContainsAny(l, "\x1b\u009b\x07") {
				t.Errorf("%+v: an untrusted control reached a line: %q", st, l)
			}
		}
		joined := strings.Join(lines, "\n")
		if !strings.Contains(joined, "Clears ?[2Jthe screen?31m") {
			t.Errorf("%+v: the masked line is not shown masked:\n%q", st, joined)
		}
	}
	d := RenderChange(ChangeDetail{ID: "iss-1", Changes: []CitedChange{{Release: "v0.16.0", Entry: f.Summary.Releases[0].Entries[0]}}}, Style{Colour: true, Width: 30})
	for _, l := range plainOf(d) {
		if strings.ContainsAny(l, "\x1b\u009b") {
			t.Errorf("an untrusted control reached the whole text: %q", l)
		}
	}
}

// TestFullFitsTheWindow: at a terminal each change takes one line that fits
// the window, cut with an ellipsis where its summary is longer.
func TestFullFitsTheWindow(t *testing.T) {
	richWorld(t)
	f, err := Full("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []Style{{Colour: true, Width: 50}, {Width: 50, ASCII: true}} {
		lines := plainOf(RenderFull(f, st))
		cut := false
		for _, l := range lines {
			if strings.HasPrefix(l, "The whole text") {
				continue
			}
			if c := textwidth.Columns(l); c > 50 {
				t.Errorf("%+v: %d columns: %q", st, c, l)
			}
			if strings.Contains(l, "(iss-12 and 1 more)") && (strings.Contains(l, "…") || strings.Contains(l, "...")) {
				cut = true
			}
		}
		if !cut {
			t.Errorf("%+v: the long summary was not cut to the window:\n%s", st, strings.Join(lines, "\n"))
		}
	}
}

// TestChangeShowsOneChangeWhole: the whole paragraph is shown only on
// request, for the change citing a named record, wrapped to the window; a
// record no change in the range cites, and a word that is no record id, are
// refused.
func TestChangeShowsOneChangeWhole(t *testing.T) {
	richWorld(t)
	c, err := Change("", "iss-22")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"abcd v0.16.0: iss-12 (fix), iss-22 (fix)",
		"  A drive's start lets go a run that no drain lists, releasing its reservation. The drain's first move never opens a lane beside it.",
	}
	if !slices.Equal(c.Lines, want) {
		t.Fatalf("change:\n%s\nwant:\n%s", strings.Join(c.Lines, "\n"), strings.Join(want, "\n"))
	}
	narrow := plainOf(RenderChange(c, Style{Colour: true, Width: 40}))
	if len(narrow) < 4 {
		t.Fatalf("the whole text was not wrapped:\n%s", strings.Join(narrow, "\n"))
	}
	for _, l := range narrow[1:] {
		if textwidth.Columns(l) > 40 {
			t.Errorf("wrapped line of %d columns: %q", textwidth.Columns(l), l)
		}
	}
	lead, err := Change("", "itd-11")
	if err != nil {
		t.Fatal(err)
	}
	styled := strings.Join(RenderChange(lead, Style{Colour: true, Width: 200}), "\n")
	if !strings.Contains(styled, "\x1b[1mA\x1b[0m") || !strings.Contains(styled, "\x1b[36mabcd drain --drive\x1b[0m") || strings.Contains(styled, "**") {
		t.Errorf("the whole text's markdown is not drawn as styling:\n%q", styled)
	}
	if _, err := Change("", "iss-999"); !errors.Is(err, ErrNoSuchChange) {
		t.Errorf("a record no change cites: %v", err)
	}
	if _, err := Change("", "drop table"); !errors.Is(err, ErrNotRecordID) {
		t.Errorf("a word that is no record id: %v", err)
	}
}

// TestFullDegradesInANarrowWindow: in a window too narrow for a summary and
// its record id beside it, a change's line drops the id and is cut, so it
// still fits the window.
func TestFullDegradesInANarrowWindow(t *testing.T) {
	richWorld(t)
	f, err := Full("", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{12, 20, 28} {
		for _, l := range plainOf(RenderFull(f, Style{Colour: true, Width: width})) {
			if strings.HasPrefix(l, "    ") && textwidth.Columns(l) > width {
				t.Errorf("width %d: a change line of %d columns: %q", width, textwidth.Columns(l), l)
			}
		}
	}
}

// TestInlineIsLinearInStrongEmphasis: reading a line with many ** pairs
// before a code span does not copy the rest of the line at each opener, so
// its cost stays in line with the line's length.
func TestInlineIsLinearInStrongEmphasis(t *testing.T) {
	line := strings.Repeat("**a**b", 10000) + " `x`"
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	spans := inline(line)
	runtime.ReadMemStats(&after)
	if len(spans) != 20001 || !spans[0].bold || spans[1].bold || !spans[20000].code {
		t.Fatalf("read %d spans, first %+v", len(spans), spans[:min(2, len(spans))])
	}
	if got := after.TotalAlloc - before.TotalAlloc; got > 32<<20 {
		t.Fatalf("reading a %d-byte line allocated %d bytes", len(line), got)
	}
}

// TestFullGroupsByTheCheckNotTheImpact: --full says what needs the person
// from the same checked items the short lines count, never from a record's
// breaking impact alone. A breaking change the check found fine here is drawn
// with the other changes; one it found something to do for needs the person,
// with the action and where; one it could not check is to check yourself.
// The counts in --full are the ones newsLines states for the same summary.
func TestFullGroupsByTheCheckNotTheImpact(t *testing.T) {
	rec := func(id string, impact releasedigest.Impact) []releasedigest.Record {
		return []releasedigest.Record{{ID: id, Impact: impact}}
	}
	sum := releasedigest.Summary{To: "v0.18.0", Releases: []releasedigest.Release{{
		Tag: "v0.18.0",
		Entries: []releasedigest.Entry{
			{Line: "**A breaking change already fine here.** Body.", Records: rec("itd-21", releasedigest.ImpactBreaking)},
			{Line: "**A breaking change that needs you.** Body.", Records: rec("iss-22", releasedigest.ImpactBreaking)},
			{Line: "A breaking change abcd cannot check. More.", Records: rec("itd-23", releasedigest.ImpactBreaking)},
			{Line: "Added a thing. More.", Records: rec("itd-24", releasedigest.ImpactAdditive)},
			{Line: "Fixed a thing. More.", Records: rec("iss-25", releasedigest.ImpactFix)},
		},
	}}}
	fine := ActItem{Release: "v0.18.0", Records: []string{"itd-21"}, State: ActFineHere, Action: "do nothing",
		Line: "  - already fine here: a change: nothing here uses it (itd-21)"}
	needs := ActItem{Release: "v0.18.0", Records: []string{"iss-22"}, State: ActNeedsYou,
		Action: "run the same command with --dry-run first in Makefile", Where: []string{"Makefile"},
		Line: "  - needs you: run the same command with --dry-run first in Makefile (iss-22)"}
	unchecked := ActItem{Release: "v0.18.0", Records: []string{"itd-23"}, State: ActUnchecked,
		Line: "  - abcd has no check for this change, so read it with " + FullCommand + " (itd-23)"}

	// The review's scenario: the one breaking change was checked and is fine.
	onlyFine := RenderFull(FullSummary{Summary: releasedigest.Summary{To: "v0.18.0", Releases: []releasedigest.Release{{
		Tag: "v0.18.0", Entries: sum.Releases[0].Entries[:1],
	}}}, Act: []ActItem{fine}}, Style{})
	if joined := strings.Join(onlyFine, "\n"); strings.Contains(joined, "Needs you") || strings.Contains(joined, "To check yourself") {
		t.Errorf("a breaking change checked fine here is drawn as needing the person:\n%s", joined)
	}

	items := []ActItem{fine, needs, unchecked}
	f := FullSummary{Summary: sum, Act: items}
	got := RenderFull(f, Style{})
	want := []string{
		"abcd v0.18.0: 5 changes",
		"  Needs you (1)",
		"    ! run the same command with --dry-run first in Makefile (iss-22)",
		"  To check yourself (1)",
		"    ? A breaking change abcd cannot check. (itd-23)",
		"  Headlines",
		"    * A breaking change already fine here. (itd-21)",
		"  New (1)",
		"    - Added a thing. (itd-24)",
		"  Fixed (1)",
		"    - Fixed a thing. (iss-25)",
		"The whole text of one change: " + ChangeCommand,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("full:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if colour := RenderFull(f, Style{Colour: true}); !slices.Equal(plainOf(colour), got) ||
		!strings.Contains(strings.Join(colour, "\n"), "\x1b[1;31mNeeds you (1)") {
		t.Errorf("the coloured form is not the plain form styled:\n%q", colour)
	}

	// The counts --full states are the ones the short line states.
	short := newsLines(sum, items)
	countOf := func(lines []string, re string) string {
		for _, l := range lines {
			if m := regexp.MustCompile(re).FindStringSubmatch(l); m != nil {
				return m[1]
			}
		}
		return "0"
	}
	if n, s := countOf(got, `^  Needs you \((\d+)\)$`), countOf(short, `, (\d+) needs? you here`); n != s || n != "1" {
		t.Errorf("--full says %s need you, the short line %s:\n%s", n, s, strings.Join(short, "\n"))
	}
	if n, s := countOf(got, `^  To check yourself \((\d+)\)$`), countOf(short, `, (\d+) to check yourself`); n != s || n != "1" {
		t.Errorf("--full says %s to check yourself, the short line %s:\n%s", n, s, strings.Join(short, "\n"))
	}
}
