package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/intent"
	"github.com/intentdriven/abcd/internal/core/spec"
	"github.com/intentdriven/abcd/internal/core/statusblock"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labBlock is the CLI output lab's Now / Next / Later block: the head
// itd-2610240823055889, 39 more ready, 4 planned and not ready, 264 drafts,
// and one issue's lane, which builds no intent.
func labBlock() *statusblock.Block {
	b := &statusblock.Block{Now: []statusblock.Row{
		{ID: "iss-9", Kind: statusblock.KindIssue, Lane: &statusblock.Lane{Stage: "land"}},
		{ID: "itd-2610240823055889", Title: "Setting abcd up is short, plain, and finishes", Bucket: intent.BucketPlanned, NextUp: true},
	}}
	for i := range 39 {
		b.Next = append(b.Next, statusblock.Row{ID: "itd-r" + summary.Count(i), Bucket: intent.BucketPlanned})
	}
	for i := range 4 {
		b.Later = append(b.Later, statusblock.Row{ID: "itd-p" + summary.Count(i), Bucket: intent.BucketPlanned})
	}
	for i := range 264 {
		b.Later = append(b.Later, statusblock.Row{ID: "itd-d" + summary.Count(i), Bucket: intent.BucketDrafts})
	}
	return b
}

// TestIntentSummaryIsTheMock: bare `abcd intent` at 52 is the lab's mock
// (Design labs, CLI output, intent), but for the shipped tree's count, which
// sits in the one count column every tree under the headlines shares; the
// same at 40, the share grey in colour; an issue's lane builds no intent.
func TestIntentSummaryIsTheMock(t *testing.T) {
	v := intent.StatusView{Buckets: map[string]int{intent.BucketShipped: 167}, ReviewsOwed: 11}
	m := intentSummary(v, labBlock())
	want := []string{
		"",
		"  abcd intent",
		"",
		"  ✓ Ready to build   40 (13%)",
		"  ✗ Parked          268 (87%)",
		"     ├─ Drafts, not yet planned    264",
		"     │  abcd intent plan <id>",
		"     └─ Planned, not yet ready       4",
		"        abcd intent ready <id>",
		"  ✓ Shipped         167",
		"     └─ Review owed                 11",
		"        abcd intent audit <id>",
		"",
		"  Run abcd build itd-2610240823055889",
	}
	sameLines(t, "intent at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	sameLines(t, "intent at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	if c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16}); c[4] != "  \x1b[33m✗ Parked\x1b[0m          \x1b[1m268\x1b[0m \x1b[2m(87%)\x1b[0m" {
		t.Errorf("the colour render: %q", c[4])
	}
	b := labBlock()
	b.Now = append(b.Now, statusblock.Row{ID: "itd-b", Lane: &statusblock.Lane{Stage: "implement"}})
	if m := intentSummary(v, b); m.Headlines[0].Label != "Building" || m.Headlines[0].Count != 1 {
		t.Errorf("an intent in a lane is not building: %+v", m.Headlines[0])
	}
	if m := intentSummary(v, nil); m.Warnings[0].Text != "Readiness not read" || m.Run.Command != "" {
		t.Errorf("with no block: %+v", m)
	}
}

// TestSpecSummaryGroupsByTheIntent: bare `abcd spec` counts the open specs
// by where each one's intent stands, with the command that moves it, and
// the closed ones beneath.
func TestSpecSummaryGroupsByTheIntent(t *testing.T) {
	var specs []spec.Spec
	add := func(n int, intentID string, status string) {
		for range n {
			specs = append(specs, spec.Spec{Intent: intentID, Status: status})
		}
	}
	add(1, "itd-2610240823055889", spec.StatusOpen)
	add(38, "itd-r1", spec.StatusOpen)
	add(3, "itd-p1", spec.StatusOpen)
	add(180, "itd-x", spec.StatusClosed)
	m := specSummary(specs, labBlock())
	want := []string{
		"",
		"  abcd spec",
		"",
		"  42 open specs",
		"     ├─ Intent ready to build        39",
		"     │  abcd build <itd-id>",
		"     └─ Intent planned, not ready     3",
		"        abcd intent ready <itd-id>",
		"  180 closed",
		"",
		"  Run abcd build itd-2610240823055889",
	}
	sameLines(t, "spec at 52", summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono}), want)
	narrow := summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono})
	sameLines(t, "spec at 40", narrow, want)
	if c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16}); c[3] != "  \x1b[1m42\x1b[0m open specs" {
		t.Errorf("the colour render: %q", c[3])
	}
}

// TestIntentAndSpecFront: through the front door bare intent and bare spec
// draw their summaries, and intent's help keeps the routing lines the bare
// form no longer prints.
func TestIntentAndSpecFront(t *testing.T) {
	t.Setenv("LC_ALL", "en_GB.UTF-8")
	t.Setenv("COLUMNS", "")
	intentTestRepo(t)
	runCLI(t, "intent", "a person sets abcd up in a few short steps")
	text := string(runCLI(t, "intent"))
	for _, want := range []string{"\n  abcd intent\n\n", "✗ Parked", "─ Drafts, not yet planned", "abcd intent plan <id>"} {
		if !strings.Contains(text, want) {
			t.Errorf("bare intent lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "which ledger?") || strings.Contains(text, "link:") {
		t.Errorf("bare intent carries prose or links:\n%s", text)
	}
	if help := string(runCLI(t, "explain", "intent")); !strings.Contains(help, "which ledger?") || !strings.Contains(help, "abcd ideate") {
		t.Errorf("intent --help lost the routing lines:\n%s", help)
	}
	if text := string(runCLI(t, "spec")); !strings.HasPrefix(text, "\n  abcd spec\n\n  0 open specs\n  0 closed\n") {
		t.Errorf("bare spec:\n%s", text)
	}
}
