package cli

import (
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/banlist"
	"github.com/intentdriven/abcd/internal/surface/cli/summary"
	"github.com/intentdriven/abcd/internal/term"
)

// labBanlist is a banlist shaped like this repository's on 7 Dec 2026:
// keyed private entries, one line the guard cannot use and one it may read
// differently, and public entries of two severities, one verb-managed.
func labBanlist() banlist.Report {
	return banlist.Report{
		Private: banlist.PrivateReport{
			Path: banlist.PrivateRelPath, Present: true, Keyed: true,
			Entries:   []banlist.Entry{{Key: "widget-partner", Line: 3}, {Key: "lab-host", Line: 4}},
			Malformed: []int{5}, Inert: []int{6, 7},
		},
		Public: banlist.PublicReport{Path: banlist.PublicConfigRelPath, Present: true, Entries: []banlist.PublicEntry{
			{ID: "present_tense/previously", Pattern: `(?i)\bpreviously\b`, Severity: "blocker"},
			{ID: "harness/gemini", Pattern: `(?i)\bgemini\b`, Severity: "blocker"},
			{ID: "names/widgetworks", Pattern: `(?i)\bwidgetworks\b`, Severity: "warn", Managed: true},
		}},
	}
}

// TestBanlistSummaryIsTheStyle: bare `abcd banlist` warns of the private
// lines the guard cannot use or may read differently, counted, and of the
// private layer's reach, then counts the private keys and the public entries
// by severity, and runs `list`; the same at 40 columns, the warnings in
// colour, and no key, line number or pattern in it.
func TestBanlistSummaryIsTheStyle(t *testing.T) {
	m := banlistSummary(labBanlist())
	want := []string{
		"",
		"  abcd banlist",
		"",
		"  ! 1 private line blocks every commit",
		"    abcd banlist list --private",
		"  ! 2 private lines may match differently",
		"    abcd banlist list --private",
		"  ! CI cannot enforce the private layer",
		"    only hooked commits on opted-in machines",
		"",
		"  2 private keys",
		"  3 public entries",
		"  enforced in CI",
		"     ├─ Blocker                   2",
		"     └─ Warn                      1",
		"",
		"  Run abcd banlist list",
	}
	plain := summary.Render(m, summary.Frame{Width: 52, Mode: term.Mono})
	sameLines(t, "banlist at 52", plain, want)
	sameLines(t, "banlist at 40", summary.Render(m, summary.Frame{Width: 40, Mode: term.Mono}), want)
	if c := summary.Render(m, summary.Frame{Width: 52, Mode: term.Ansi16}); !strings.Contains(c[7], "CI cannot enforce the private layer\x1b[0m") || !strings.HasPrefix(c[7], "  \x1b[") {
		t.Errorf("the colour render:\n%q", c)
	}
	for _, l := range plain {
		for _, s := range []string{"widget-partner", "line 5", "previously", "gemini"} {
			if strings.Contains(l, s) {
				t.Errorf("the summary prints %q: %q", s, l)
			}
		}
	}
}

// TestBanlistSummaryFaults: an absent private store warns it is inactive and
// names the opt-in; a store git does not ignore, one git cannot answer for,
// and a legacy one each warn; a linked worktree counts the keys it inherits;
// an absent public config says so.
func TestBanlistSummaryFaults(t *testing.T) {
	f := summary.Frame{Width: 52, Mode: term.Mono}
	absent := banlist.Report{Private: banlist.PrivateReport{Path: banlist.PrivateRelPath}, Public: banlist.PublicReport{Path: banlist.PublicConfigRelPath}}
	sameLines(t, "nothing present", summary.Render(banlistSummary(absent), f), []string{
		"",
		"  abcd banlist",
		"",
		"  ! Private layer inactive",
		"    nothing is checked on this machine",
		"  ! CI cannot enforce the private layer",
		"    only hooked commits on opted-in machines",
		"",
		"  0 private keys",
		"  0 public entries",
		"  no docs-lint config",
		"",
		"  Run abcd banlist list",
	})
	faulty := labBanlist()
	faulty.Private.Malformed, faulty.Private.Inert = nil, nil
	faulty.Private.NotIgnored, faulty.Private.IgnoreUnanswerable, faulty.Private.Keyed = true, true, false
	faulty.Inherited = &banlist.InheritedReport{Private: banlist.PrivateReport{Path: banlist.PrivateRelPath, Present: true, Keyed: true,
		Entries: []banlist.Entry{{Key: "codename", Line: 2}}, Malformed: []int{9}}}
	got := strings.Join(summary.Render(banlistSummary(faulty), f), "\n")
	for _, want := range []string{
		"\n  ! 1 inherited line blocks every commit\n    fix it in the primary checkout\n",
		"\n  ! Private store not gitignored\n    " + banlist.PrivateDirRelPath + "/ belongs in .gitignore\n",
		"\n  ! Git cannot say the store is ignored\n",
		"\n  ! Private store in legacy format\n    add and remove refuse until migrated\n",
		"\n  1 inherited key\n  from the primary checkout\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the faults lack %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "codename") {
		t.Errorf("the summary prints an inherited key:\n%s", got)
	}
}

// TestBanlistRowsSummary: `list` names each layer's store, the private
// entries by key and line, each fault line by its number, and the public
// entries by id, severity and owner with the pattern whole beneath; scoped,
// it draws one layer and only that layer's warnings.
func TestBanlistRowsSummary(t *testing.T) {
	rep := labBanlist()
	l := banlistLayers{Private: &rep.Private, Public: &rep.Public}
	sameLines(t, "list", summary.Render(banlistRowsSummary(l, "list"), summary.Frame{Width: 52, Mode: term.Mono}), []string{
		"",
		"  abcd banlist list",
		"",
		"  ! Private line 5 blocks every commit",
		"  ! Private line 6 may match differently",
		"  ! Private line 7 may match differently",
		"  ! CI cannot enforce the private layer",
		"    only hooked commits on opted-in machines",
		"",
		"  Private · " + banlist.PrivateRelPath,
		"  widget-partner · line 3",
		"  lab-host · line 4",
		"",
		"  Public · " + banlist.PublicConfigRelPath,
		"  enforced in CI",
		"  present_tense/previously · blocker · hand-curated",
		`  (?i)\bpreviously\b`,
		"  harness/gemini · blocker · hand-curated",
		`  (?i)\bgemini\b`,
		"  names/widgetworks · warn · verb-managed",
		`  (?i)\bwidgetworks\b`,
	})
	public := strings.Join(summary.Render(banlistRowsSummary(banlistLayers{Public: &rep.Public}, "public"), summary.Frame{Width: 52, Mode: term.Mono}), "\n")
	if !strings.HasPrefix(public, "\n  abcd banlist public\n\n  Public · ") || strings.Contains(public, "!") || strings.Contains(public, "widget-partner") {
		t.Errorf("list --public:\n%s", public)
	}
	empty := banlistLayers{Private: &banlist.PrivateReport{Path: banlist.PrivateRelPath, Present: true, Keyed: true},
		Inherited: &banlist.InheritedReport{Private: banlist.PrivateReport{Path: banlist.PrivateRelPath, Present: true, Keyed: true, Entries: []banlist.Entry{{Key: "codename", Line: 2}}}}}
	private := strings.Join(summary.Render(banlistRowsSummary(empty, "private"), summary.Frame{Width: 52, Mode: term.Mono}), "\n")
	for _, want := range []string{"\n  Private · " + banlist.PrivateRelPath + "\n  No entries\n", "\n  Inherited · " + banlist.PrivateRelPath + "\n  enforced here, edited in the primary checkout\n  codename · line 2"} {
		if !strings.Contains(private, want) {
			t.Errorf("list --private lacks %q:\n%s", want, private)
		}
	}
}
