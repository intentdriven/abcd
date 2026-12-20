package reviewsheet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ret is a return whose Findings section holds body.
func ret(body string) string {
	return "### Analysis\n\nprose\n\n### Findings\n\n" + body + "\n\n### Verdict\n\n**FIX FIRST**\n"
}

// read1 reads the one finding of a return that holds exactly one.
func read1(t *testing.T, body string, role Role) ReadFinding {
	t.Helper()
	got := ReadFindings(ret(body), "/wt", role)
	if len(got) != 1 {
		t.Fatalf("%q read %d findings, want 1: %+v", body, len(got), got)
	}
	return got[0]
}

// TestSeverityIsReadFromEachBriefsOwnShape is the D5 table: a bracketed tag,
// a parenthesised label, a label opening the text and ending at each
// terminator, two different labels, a word in the statement, list place and a
// security tag; nothing is defaulted.
func TestSeverityIsReadFromEachBriefsOwnShape(t *testing.T) {
	cases := []struct {
		name     string
		body     string
		sev      Severity
		security bool
	}{
		{"tag", "- **a/b.go:12** [minor] — x", SeverityMinor, false},
		{"tag upper case", "- **a/b.go:12** [MAJOR] — x", SeverityMajor, false},
		{"tag critical", "- **a/b.go:12** [critical] — x", SeverityCritical, false},
		{"tag nitpick plain location", "- a/b.go:12 [nitpick] x", SeverityNitpick, false},
		{"security tag", "- **a/b.go:12** [security] — x", SeverityUnknown, true},
		{"unlisted bracket is no tag", "- **a/b.go:12** [blocking] — x", SeverityUnknown, false},
		{"parenthesised label", "- **a/b.go:12** (major) — x", SeverityMajor, false},
		{"parenthesised label with colon", "- a/b.go:12 (Nitpick): x", SeverityNitpick, false},
		{"label opening the text, colon", "- **a/b.go:12** — Critical: x", SeverityCritical, false},
		{"label opening the text, dash", "- a/b.go:12 - minor - x", SeverityMinor, false},
		{"label opening the text, em dash", "- a/b.go:12 — major — x", SeverityMajor, false},
		{"label in bold", "- **a/b.go:12** — **Major** x", SeverityMajor, false},
		{"label in italics", "- a/b.go:12 — _minor_ x", SeverityMinor, false},
		{"label closing paren", "- a/b.go:12 — major) x", SeverityMajor, false},
		{"a word opening a sentence is statement", "- a/b.go:12 — Major bug in the loop", SeverityUnknown, false},
		{"a word ending a sentence is statement", "- a/b.go:12 — major.", SeverityUnknown, false},
		{"a word before a comma is statement", "- a/b.go:12 — major, as in the brief", SeverityUnknown, false},
		{"a word inside a hyphenated word is statement", "- a/b.go:12 — major-version bump missing", SeverityUnknown, false},
		{"statement word", "- a/b.go:12 — this is a critical flaw", SeverityUnknown, false},
		{"statement tag", "- a/b.go:12 — see the [major] one", SeverityUnknown, false},
		{"tag beats label", "- a/b.go:12 [minor] (major) x", SeverityMinor, false},
		{"nothing is defaulted", "- a/b.go:12 — plain statement", SeverityUnknown, false},
		{"a different word is no label", "- a/b.go:12 (urgent) x", SeverityUnknown, false},
		{"label opening the text, ascii double dash", "- a/b.go:12 — major -- x", SeverityMajor, false},
		{"parenthesised label, ascii double dash", "- a/b.go:12 (minor) -- x", SeverityMinor, false},
		{"label then double dash at end", "- a/b.go:12 — major --", SeverityMajor, false},
		{"double dash inside a word is statement", "- a/b.go:12 — major--version", SeverityUnknown, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := read1(t, c.body, RoleRuthless)
			if f.Severity != c.sev || f.Security != c.security {
				t.Fatalf("read %s security=%v, want %s security=%v", f.Severity, f.Security, c.sev, c.security)
			}
			if f.Location != "a/b.go:12" || f.File != "a/b.go" || f.Line != 12 {
				t.Fatalf("location read as %q (%s:%d)", f.Location, f.File, f.Line)
			}
		})
	}
}

// TestTwoDifferentLabelsAreReadByPlace: a finding carrying two different
// labels is read by its place in a list, and by none a severity unknown.
func TestTwoDifferentLabelsAreReadByPlace(t *testing.T) {
	two := "- a/b.go:12 (major) — minor: x"
	if f := read1(t, two, RoleRuthless); f.Severity != SeverityUnknown {
		t.Fatalf("two labels outside a list read %s, want unknown", f.Severity)
	}
	if f := read1(t, "**FIX FIRST**\n\n"+two, RoleRuthless); f.Severity != SeverityBlocking {
		t.Fatalf("two labels in FIX FIRST read %s, want blocking", f.Severity)
	}
	if f := read1(t, "**NOTES**\n\n"+two, RoleRuthless); f.Severity != SeverityNote {
		t.Fatalf("two labels in NOTES read %s, want note", f.Severity)
	}
	same := "- a/b.go:12 (major) — Major: x"
	if f := read1(t, same, RoleRuthless); f.Severity != SeverityMajor {
		t.Fatalf("one label said twice read %s, want major", f.Severity)
	}
}

// TestAFindingIsReadByItsPlaceInAFixFirstOrNotesList covers the ruthless
// reviewer's binary lists, in each spelling the labels take.
func TestAFindingIsReadByItsPlaceInAFixFirstOrNotesList(t *testing.T) {
	for _, tc := range []struct{ fix, notes string }{
		{"**FIX FIRST**", "**NOTES**"},
		{"#### FIX-FIRST", "#### Notes"},
		{"FIX FIRST:", "NOTES:"},
		{"**Fix first:**", "**Note:**"},
	} {
		body := tc.fix + "\n\n- **a/b.go:1** — one\n- **a/b.go:2** — two\n\n" + tc.notes + "\n\n- **c/d.go:3** — three\n"
		got := ReadFindings(ret(body), "/wt", RoleRuthless)
		want := []Severity{SeverityBlocking, SeverityBlocking, SeverityNote}
		if len(got) != 3 {
			t.Fatalf("%q read %d findings, want 3", tc.fix, len(got))
		}
		for i, f := range got {
			if f.Severity != want[i] {
				t.Errorf("%q: finding %d read %s, want %s", tc.fix, i+1, f.Severity, want[i])
			}
		}
	}
	// A finding before any list label has no place.
	body := "- **a/b.go:1** — before\n\n**NOTES**\n\n- **a/b.go:2** — after"
	got := ReadFindings(ret(body), "/wt", RoleRuthless)
	if len(got) != 2 || got[0].Severity != SeverityUnknown || got[1].Severity != SeverityNote {
		t.Fatalf("place read as %+v", got)
	}
}

// TestALabelLineWithTrailingTextIsStillALabel: the labels as returns write
// them, with text after the word, and an unrecognised heading never leaves the
// previous list's reading in force.
func TestALabelLineWithTrailingTextIsStillALabel(t *testing.T) {
	notes := []string{
		"NOTES (the diff ships without them):",
		"NOTES (true; the diff ships without them)",
		"**Notes (true; the diff ships without them)**",
		"NOTES, none blocking:",
		"**NOTES** (non-blocking)",
		"**NOTES** - none blocking",
		"NOTES -- none blocking",
		"NOTES \u2014 true, but the diff ships without them",
		"#### NOTES (the diff ships without them)",
		"**NOTES:** none blocking",
	}
	fixes := []string{
		"**FIX FIRST** (must change before merge):",
		"FIX FIRST, before merge:",
		"FIX-FIRST: all blocking",
		"**Fix first** \u2013 these block",
		"#### FIX FIRST (blocking)",
	}
	for _, n := range notes {
		body := "**FIX FIRST**\n\n- **a/b.go:1** — one\n\n" + n + "\n\n- **c/d.go:3** — three"
		got := ReadFindings(ret(body), "/wt", RoleRuthless)
		if len(got) != 2 || got[0].Severity != SeverityBlocking || got[1].Severity != SeverityNote {
			t.Errorf("%q after FIX FIRST read %+v, want blocking then note", n, got)
		}
		if f := read1(t, n+"\n\n- c/d.go:3 — x", RoleRuthless); f.Severity != SeverityNote {
			t.Errorf("%q alone read %s, want note", n, f.Severity)
		}
	}
	for _, fx := range fixes {
		body := "**NOTES**\n\n- **a/b.go:1** — one\n\n" + fx + "\n\n- **c/d.go:3** — three"
		got := ReadFindings(ret(body), "/wt", RoleRuthless)
		if len(got) != 2 || got[0].Severity != SeverityNote || got[1].Severity != SeverityBlocking {
			t.Errorf("%q after NOTES read %+v, want note then blocking", fx, got)
		}
	}
	// A heading no label names ends the list before it: nothing is carried.
	body := "**FIX FIRST**\n\n- a/b.go:1 — one\n\n#### Observations\n\n- c/d.go:3 — three"
	got := ReadFindings(ret(body), "/wt", RoleRuthless)
	if len(got) != 2 || got[0].Severity != SeverityBlocking || got[1].Severity != SeverityUnknown {
		t.Fatalf("findings under an unrecognised heading read %+v, want blocking then unknown", got)
	}
	// A word that merely starts a bullet-less sentence is no label.
	body = "**FIX FIRST**\n\n- a/b.go:1 — one\n\nNotebooks are fine.\n\n- c/d.go:3 — three"
	got = ReadFindings(ret(body), "/wt", RoleRuthless)
	if len(got) != 2 || got[1].Severity != SeverityBlocking {
		t.Fatalf("prose starting with a longer word read %+v", got)
	}
}

// TestATagOrALabelBeatsPlace: place is read last.
func TestATagOrALabelBeatsPlace(t *testing.T) {
	if f := read1(t, "**NOTES**\n\n- a/b.go:1 [major] — x", RoleRuthless); f.Severity != SeverityMajor {
		t.Fatalf("a tag under NOTES read %s", f.Severity)
	}
	if f := read1(t, "**FIX FIRST**\n\n- a/b.go:1 (minor) — x", RoleRuthless); f.Severity != SeverityMinor {
		t.Fatalf("a label under FIX FIRST read %s", f.Severity)
	}
	// A security tag stands in the severity's place: place does not fill it.
	f := read1(t, "**FIX FIRST**\n\n- a/b.go:1 [security] — x", RoleRuthless)
	if f.Severity != SeverityUnknown || !f.Security {
		t.Fatalf("a security tag under FIX FIRST read %s security=%v", f.Severity, f.Security)
	}
}

// TestEveryFindingOfASecurityReviewerTakesTheSecurityMark: whatever its
// severity, and never defaulted.
func TestEveryFindingOfASecurityReviewerTakesTheSecurityMark(t *testing.T) {
	body := "- a/b.go:1 [major] — x\n- a/b.go:2 — y\n- a/b.go:3 [security] — z"
	got := ReadFindings(ret(body), "/wt", RoleSecurity)
	want := []Severity{SeverityMajor, SeverityUnknown, SeverityUnknown}
	if len(got) != 3 {
		t.Fatalf("read %d findings, want 3", len(got))
	}
	for i, f := range got {
		if !f.Security || f.Severity != want[i] {
			t.Errorf("finding %d: severity %s security=%v, want %s true", i+1, f.Severity, f.Security, want[i])
		}
	}
	for _, f := range ReadFindings(ret(body), "/wt", RoleRuthless) {
		if f.Security && f.Location != "a/b.go:3" {
			t.Errorf("a ruthless finding at %s took the security mark", f.Location)
		}
	}
}

// TestFindingsAreReadByTheLoopsLocationRules holds what moved here: a bullet
// leading with its file:line under a Findings heading is one finding, once; a
// path under the worktree is read relative to it; a range or column is its
// first line; fenced text and a bullet that leads with no location are none.
func TestFindingsAreReadByTheLoopsLocationRules(t *testing.T) {
	text := "### Findings\n\n" +
		"- **/wt/a/b.go:12-20** [minor] — range\n" +
		"- **a/b.go:12** [major] — the same location again\n" +
		"- **c/d.go:3:5** — column\n" +
		"- prose naming e/f.go:9 later\n" +
		"```\n- **g/h.go:1** [major] — in a fence\n```\n" +
		"  - **i/j.go:1** — nested\n" +
		"\n### Verdict\n\n- **k/l.go:2** — after\n"
	got := ReadFindings(text, "/wt", RoleRuthless)
	if len(got) != 2 {
		t.Fatalf("read %d findings, want 2: %+v", len(got), got)
	}
	if got[0].Location != "a/b.go:12" || got[0].Severity != SeverityMinor {
		t.Errorf("first finding: %+v (the first reading of a location stands)", got[0])
	}
	if got[1].Location != "c/d.go:3" || got[1].Severity != SeverityUnknown {
		t.Errorf("second finding: %+v", got[1])
	}
	if got := ReadFindings("no findings here", "/wt", RoleRuthless); len(got) != 0 {
		t.Errorf("a return with no Findings section read %d findings", len(got))
	}
}

// TestNoBriefFileChangesForTheSheet: D5 changes no review brief, so no brief
// names the sheet or the shape it reads.
func TestNoBriefFileChangesForTheSheet(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"agents/ruthless-reviewer.md", "agents/security-reviewer.md"} {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if s := strings.ToLower(string(b)); strings.Contains(s, "fact sheet") || strings.Contains(s, "reviewsheet") {
			t.Errorf("%s was changed to speak of the sheet", rel)
		}
	}
}

// TestAWorktreeSpellingNoPatternCompilesLeavesTheTextAsWritten: a worktree
// spelling that is no valid UTF-8 leaves the text unchanged rather than
// stopping the verifier.
func TestAWorktreeSpellingNoPatternCompilesLeavesTheTextAsWritten(t *testing.T) {
	const text = "- **/wt\xff/a.go:1** — x"
	if got := RelativeTo(text, "/wt\xff"); got != text {
		t.Fatalf("the text is read as written: %q", got)
	}
}

// TestAFindingBulletIsNeverTakenForALabel: a line that reads as a finding is
// one, whatever its path begins with.
func TestAFindingBulletIsNeverTakenForALabel(t *testing.T) {
	for _, b := range []string{
		"* notes_x.go:1 — x",
		"* fix-first_y.go:2 — y",
		"- note_z.go:3 — z",
		"- **notes_x.go:1** — x",
	} {
		if f := read1(t, b, RoleRuthless); f.File == "" {
			t.Errorf("%q read %+v", b, f)
		}
	}
	// A label closing its emphasis ahead of a path character is no label.
	if _, ok := listLabel("**NOTES**x.go"); ok {
		t.Error("emphasis closing straight ahead of a path character read as a label")
	}
}

// TestAWrappedBulletsContinuationIsNoLabel: a label line follows a blank line
// or a heading.
func TestAWrappedBulletsContinuationIsNoLabel(t *testing.T) {
	body := "**FIX FIRST**\n\n- **a/b.go:1** — the reader drops the third field when the\n  note, which the caller keeps, is empty.\n- **c/d.go:2** — y\n  notes: more wrapped text\n- **e/f.go:3** — z"
	got := ReadFindings(ret(body), "/wt", RoleRuthless)
	if len(got) != 3 {
		t.Fatalf("read %+v", got)
	}
	for _, f := range got {
		if f.Severity != SeverityBlocking {
			t.Errorf("%s read %s, want blocking", f.Location, f.Severity)
		}
	}
	// A label straight under a heading still reads.
	body = "#### Observations\nNOTES:\n\n- a/b.go:1 — x"
	if f := read1(t, body, RoleRuthless); f.Severity != SeverityNote {
		t.Errorf("label after a heading read %s", f.Severity)
	}
}

// TestADeeperHeadingKeepsAHeadingLabelsReading: a heading deeper than a
// heading-form label stays under it; one at its depth or above resets.
func TestADeeperHeadingKeepsAHeadingLabelsReading(t *testing.T) {
	body := "#### FIX FIRST\n\n##### Concurrency\n\n- **a/b.go:1** — x"
	if f := read1(t, body, RoleRuthless); f.Severity != SeverityBlocking {
		t.Errorf("under a deeper heading read %s, want blocking", f.Severity)
	}
	for _, h := range []string{"#### Other"} {
		body = "#### FIX FIRST\n\n" + h + "\n\n- **a/b.go:1** — x"
		got := ReadFindings("### Findings\n\n"+body+"\n", "/wt", RoleRuthless)
		if len(got) != 1 || got[0].Severity != SeverityUnknown {
			t.Errorf("after %q read %+v, want unknown", h, got)
		}
	}
	// A plain-line label is ended by any heading.
	body = "**FIX FIRST**\n\n##### Sub\n\n- **a/b.go:1** — x"
	if f := read1(t, body, RoleRuthless); f.Severity != SeverityUnknown {
		t.Errorf("plain label then heading read %s, want unknown", f.Severity)
	}
}

// TestAnIndentedLabelLineIsNoLabel: a label written as a line stands at column
// 0. An indented "Note:" paragraph under a finding, or a nested "* Note:" item,
// is that finding's own text and sets no list's place (step 2's third review).
func TestAnIndentedLabelLineIsNoLabel(t *testing.T) {
	for name, body := range map[string]string{
		"an indented paragraph": "**FIX FIRST**\n\n- **a/b.go:1** — one\n\n  Note: the caller guards it.\n\n- **c/d.go:2** — two",
		"a nested item":         "**FIX FIRST**\n\n- **a/b.go:1** — one\n  * Note: the caller guards it.\n\n- **c/d.go:2** — two",
		"a tab":                 "**FIX FIRST**\n\n- **a/b.go:1** — one\n\n\tnotes: the caller guards it.\n\n- **c/d.go:2** — two",
	} {
		got := ReadFindings(ret(body), "/wt", RoleRuthless)
		if len(got) != 2 {
			t.Fatalf("%s: read %+v", name, got)
		}
		for _, f := range got {
			if f.Severity != SeverityBlocking {
				t.Errorf("%s: %s read %s, want blocking: an indented line moved the place", name, f.Location, f.Severity)
			}
		}
	}
	// the same label at column 0 still reads
	body := "**FIX FIRST**\n\n- **a/b.go:1** — one\n\nNote: below.\n\n- **c/d.go:2** — two"
	if got := ReadFindings(ret(body), "/wt", RoleRuthless); len(got) != 2 || got[1].Severity != SeverityNote {
		t.Errorf("a label at column 0 reads: %+v", got)
	}
}

// TestAnIndentedHeadingDoesNotEndTheFindingsSection: the count takes the
// fix-round cap's rule (iss-2612191313450933): a heading indented one to three
// columns is a line of the section, so a finding after it is read, and one at
// column 0 still ends it.
func TestAnIndentedHeadingDoesNotEndTheFindingsSection(t *testing.T) {
	body := "- **a/b.go:1** — before\n  ## Notes\n- **c/d.go:2** — after an indented heading"
	if got := ReadFindings(ret(body), "/wt", RoleRuthless); len(got) != 2 {
		t.Fatalf("a finding after an indented heading is read: %+v", got)
	}
	got := ReadFindings("### Findings\n\n- **a/b.go:1** — before\n\n## Notes\n\n- **c/d.go:2** — outside\n", "/wt", RoleRuthless)
	if len(got) != 1 {
		t.Fatalf("a heading at column 0 and at or above the section's depth ends it: %+v", got)
	}
}
