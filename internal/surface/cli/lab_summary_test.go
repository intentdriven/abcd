package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/lab"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labListing is a lab store shaped like the one the CLI output audit of 7
// Dec 2026 read, with one lab of each other state beside it: probed labs,
// unprobed ones, one halted by each gate, one whose home is gone, and a
// registry line that did not parse.
func labListing() lab.Listing {
	ls := lab.Listing{Store: abcdhome.Display("lab/488a0aa96ac5de805348635b27036addf15cddc2"), Unparsed: 1}
	add := func(id string, probes int, halted []string, missing bool) {
		ls.Labs = append(ls.Labs, lab.Summary{
			Entry:  lab.Entry{ID: id, Pin: "80eab32c0ffee0000000000000000000000000000", Question: "Which sandbox should abcd adopt for agent runs?"},
			Probes: probes, Halted: halted, Missing: missing,
		})
	}
	for range 5 {
		add("lab-261204165951-80eab32", 16, []string{}, false)
	}
	for range 2 {
		add("lab-261103171720-c0bdccf", 0, []string{}, false)
	}
	add("lab-261205163207-db84663", 3, []string{"preflight", "sweep"}, false)
	add("lab-261205170000-db84663", 2, []string{"sweep"}, false)
	add("lab-261001000000-0000000", 0, []string{}, true)
	return ls
}

// TestLabSummaryIsTheStyle: bare `abcd lab` counts the labs by what moves
// each on, largest first, warns of the registry line it could not read, and
// runs --list; the same at 40 columns, the Run line's command grey in colour.
func TestLabSummaryIsTheStyle(t *testing.T) {
	m := labSummary(labListing())
	want := []string{
		"",
		"  abcd lab",
		"",
		"  ! 1 registry line unreadable",
		"",
		"  10 labs",
		"     ├─ Probes recorded           5",
		"     ├─ No probe yet              2",
		"     ├─ Halted by preflight       1",
		"     ├─ Halted by sweep           1",
		"     └─ Home missing              1",
		"",
		"  Run abcd lab --list",
	}
	sameLines(t, "lab at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "lab at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16})
	if !strings.Contains(c[len(c)-1], "abcd lab --list") || !strings.Contains(c[len(c)-1], "\x1b[") {
		t.Errorf("the colour render:\n%q", c)
	}
	for _, l := range summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}) {
		if strings.Contains(l, "80eab32c0ffee") || strings.Contains(l, "sandbox") {
			t.Errorf("the summary prints a pin or a question: %q", l)
		}
	}
}

// TestLabRowsSummary: --list draws each lab's id and probe count, its
// question under it and the gates halting it in grey, a missing home in the
// probe count's place, then the store whole; an empty store counts zero and
// counts no lab.
func TestLabRowsSummary(t *testing.T) {
	got := summary.Render(labRowsSummary(labListing()), summary.Frame{Width: 52, Mode: term.Mono})
	for _, want := range []string{
		"  abcd lab list",
		"  lab-261204165951-80eab32 · 16 probes",
		"  Which sandbox should abcd adopt for agent runs?",
		"  lab-261205163207-db84663 · 3 probes",
		"  halted by its preflight and sweep",
		"  lab-261001000000-0000000 · home missing",
		"  Store · " + abcdhome.Display("lab/488a0aa96ac5de805348635b27036addf15cddc2"),
	} {
		if !strings.Contains(strings.Join(got, "\n")+"\n", "\n"+want+"\n") {
			t.Errorf("--list lacks %q:\n%s", want, strings.Join(got, "\n"))
		}
	}
	at40 := summary.Render(labRowsSummary(labListing()), summary.Frame{Width: 40, Mode: term.Mono})
	if !strings.Contains(strings.Join(at40, "\n"), "\n  Which sandbox should abcd adopt for…\n") {
		t.Errorf("--list at 40 does not cut the question at a word:\n%s", strings.Join(at40, "\n"))
	}
	sameLines(t, "an empty store", summary.Render(labRowsSummary(lab.Listing{}), summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd lab list",
		"",
		"  0 labs",
	})
}
