package loop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/capture"
	"github.com/intentdriven/abcd/internal/core/recordid"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/gitutil"
)

// A drive keeps its hand-back records outside the checkout
// (spc-2611251808377435 step 3): one note per hand-back in the account's own
// abcd folder, keyed on the root commit, taken in by a later `abcd drain` a
// person runs, and cleared once the ledger no longer needs it. Each test here
// runs under a home of its own.

// noteClock is the time every note here is routed at.
var noteClock = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

// notesRepo is the reserving drain fixture, its ledger on origin, with HOME
// pointed at a directory of the test's own; it returns the repository, the
// bare origin, the home and the view of origin's default branch.
func notesRepo(t *testing.T) (*gittest.Repo, string, string, *DrainOrigin) {
	t.Helper()
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	home := t.TempDir()
	t.Setenv("HOME", home)
	return repo, bare, home, originNow(t, repo)
}

// originNow is origin's default branch as repo last fetched it.
func originNow(t *testing.T, repo *gittest.Repo) *DrainOrigin {
	t.Helper()
	v, kind, why := lastFetchedOrigin(repo.Root())
	if kind != "" {
		t.Fatalf("the fixture names no default branch of origin: %s", why)
	}
	return &DrainOrigin{Ref: gitutil.ShortRef(v.ref), Commit: v.commit}
}

// planOrigin is the plan a move reads from origin's default branch now.
func planOrigin(t *testing.T, repo *gittest.Repo) (capture.DrainPlan, *DrainOrigin) {
	t.Helper()
	v, kind, why := lastFetchedOrigin(repo.Root())
	if kind != "" {
		t.Fatalf("the fixture names no default branch of origin: %s", why)
	}
	plan, origin, err := planFromOrigin(context.Background(), repo.Root(), v, noteClock, "")
	if err != nil {
		t.Fatal(err)
	}
	return plan, origin
}

// storeDir is the store of repo's notes under home.
func storeDir(t *testing.T, home string, repo *gittest.Repo) string {
	t.Helper()
	return abcdhome.Path(home, "handbacks", gittest.RootCommit(t, repo.Root()))
}

// notePathOf is issue's note in the store of repo's notes under home.
func notePathOf(t *testing.T, home string, repo *gittest.Repo, issue string) string {
	t.Helper()
	return filepath.Join(storeDir(t, home, repo), issue+".json")
}

// noteFields is issue's note as the JSON it was written as.
func noteFields(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the note is not there: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("the note does not parse: %v\n%s", err, data)
	}
	return m
}

// checkoutSnapshot is what a drive's notes must leave as it is in the
// checkout: git's status, and every file under the intent drafts and the
// issue ledger with its content.
func checkoutSnapshot(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(gitIn(t, root, "status", "--porcelain", "--untracked-files=all"))
	for _, rel := range []string{".abcd/development/intents/drafts", ".abcd/work/issues"} {
		var files []string
		_ = filepath.WalkDir(filepath.Join(root, filepath.FromSlash(rel)), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				files = append(files, p)
			}
			return nil
		})
		sort.Strings(files)
		for _, f := range files {
			data, _ := os.ReadFile(f)
			b.WriteString("\n" + f + "\n" + string(data))
		}
	}
	return b.String()
}

// noteRecordOf is the path of issue's open record in root.
func noteRecordOf(t *testing.T, root, issue string) string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(root, ".abcd", "work", "issues", "open", issue+"-*.md"))
	if len(m) != 1 {
		t.Fatalf("the checkout holds %d open records of %s", len(m), issue)
	}
	return m[0]
}

// openIssueOf is issue as the checkout's ledger reads it.
func openIssueOf(t *testing.T, root, issue string) capture.Issue {
	t.Helper()
	lr, err := capture.List(capture.ListRequest{RepoRoot: root, State: capture.StateOpen})
	if err != nil {
		t.Fatal(err)
	}
	for _, iss := range lr.Issues {
		if iss.ID == issue {
			return iss
		}
	}
	t.Fatalf("%s is not open in the checkout", issue)
	return capture.Issue{}
}

// pushed commits everything in repo and pushes it to origin's main.
func pushed(t *testing.T, repo *gittest.Repo, msg string) {
	t.Helper()
	repo.Commit(msg)
	repo.Git("push", "-q", "origin", "main")
	repo.Git("fetch", "-q", "origin")
}

// TestADrivesUserMomentIsANoteOutsideTheCheckout: with its records kept
// outside, a user moment's hand-back writes one note under
// handbacks/<root-sha>/, mode 0600 in a directory of mode 0700, carrying its
// version, the issue, the kind, the reason, the judged blob and origin's
// commit, routes home naming the way in, and writes nothing in the checkout.
func TestADrivesUserMomentIsANoteOutsideTheCheckout(t *testing.T) {
	repo, bare, home, origin := notesRepo(t)
	before := checkoutSnapshot(t, repo.Root())
	r, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the page gains a flag a person sees"}, nil, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if r.Route != RouteHome || r.Wrote != "a note in the account's abcd folder; nothing in this checkout" ||
		!strings.Contains(r.Home, "the next `abcd drain` a person runs outside a drive") || strings.Contains(r.Home, "capture promote") || r.Draft != "" {
		t.Fatalf("the route reads home and names the way in: %+v", r)
	}
	path := notePathOf(t, home, repo, secondIssue)
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the note is a regular file of mode 0600: %v %v", fi, err)
	}
	di, err := os.Lstat(filepath.Dir(path))
	if err != nil || !di.IsDir() || di.Mode().Perm() != 0o700 {
		t.Fatalf("the note's directory is a directory of mode 0700: %v %v", di, err)
	}
	m := noteFields(t, path)
	for k, want := range map[string]any{"version": float64(handBackNoteVersion), "issue": secondIssue, "kind": HandBackUserVisible,
		"reason": "the page gains a flag a person sees", "from": "lane", "judged_blob": originBlob(t, bare, secondIssue), "origin_commit": origin.Commit} {
		if m[k] != want {
			t.Fatalf("the note's %s is %v; want %v (%v)", k, m[k], want, m)
		}
	}
	if _, ok := m["question"]; ok {
		t.Fatalf("a user moment's note holds a question: %v", m)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the note wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
}

// TestADrivesTrustRuleNoteHoldsTheQuestion: a trust rule's hand-back is a note
// too, holding its question, routed home to the next drain run outside a
// drive, and the checkout's record carries no marker.
func TestADrivesTrustRuleNoteHoldsTheQuestion(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	before := checkoutSnapshot(t, repo.Root())
	r, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "may the page name a token?"}, nil, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if r.Route != RouteHome || r.Question != "may the page name a token?" || !strings.Contains(r.Home, "`abcd drain`") || !strings.Contains(r.Home, "outside a drive") {
		t.Fatalf("the route reads home with the question: %+v", r)
	}
	m := noteFields(t, notePathOf(t, home, repo, secondIssue))
	if m["question"] != "may the page name a token?" || m["kind"] != HandBackTrustRule || m["from"] != DrainFromJudgement {
		t.Fatalf("the note holds the question: %v", m)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the note wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); iss.DecisionNeeded != "" {
		t.Fatalf("the checkout's record carries a marker: %q", iss.DecisionNeeded)
	}
}

// TestANoteSaysWhetherALaneOrTheJudgementHandedItBack: a hand-back from a lane
// and one from the judgement are both kept as notes, each read back naming
// where it came from; a hand-back of a kind that writes nothing in the
// checkout is no note's.
func TestANoteSaysWhetherALaneOrTheJudgementHandedItBack(t *testing.T) {
	repo, _, _, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), eligibleIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a lane found a user moment"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	if _, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackUserVisible, Reason: "the judgement found one"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(left) != 0 || len(notes) != 2 {
		t.Fatalf("both notes are read back: %+v %q", notes, left)
	}
	got := map[string]string{notes[0].Issue: notes[0].From, notes[1].Issue: notes[1].From}
	if got[eligibleIssue] != "lane" || got[secondIssue] != DrainFromJudgement {
		t.Fatalf("each note names where it came from: %v", got)
	}
	if _, err := noteHandBack(repo.Root(), eligibleIssue, "lane", HandBack{Kind: HandBackDesignFinding, Reason: "x", Home: "the brief"}, nil, origin, noteClock); err == nil {
		t.Fatal("a design finding's hand-back is kept as a note")
	}
}

// TestANoteMasksAControlCodeAndAHomePath: the reason a lane or the forge wrote
// reaches the note with its control and bidi runes masked and the home
// directory redacted.
func TestANoteMasksAControlCodeAndAHomePath(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	reason := "see " + home + "/notes.txt \x1b[31mred‮ and   more"
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackTrustRule, Reason: reason}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	m := noteFields(t, notePathOf(t, home, repo, secondIssue))
	for _, k := range []string{"reason", "question"} {
		s, _ := m[k].(string)
		if strings.Contains(s, home) || !strings.Contains(s, "~/notes.txt") || strings.ContainsAny(s, "\x1b‮ ") {
			t.Fatalf("the note's %s is masked: %q", k, s)
		}
	}
}

// TestALaterHandBackReplacesTheNoteByRename: a second hand-back of the issue
// replaces its note whole, as a new file renamed over the old one, and leaves
// no other file in the store.
func TestALaterHandBackReplacesTheNoteByRename(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the first reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	path := notePathOf(t, home, repo, secondIssue)
	first, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "the second question?"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	second, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(first, second) {
		t.Fatal("the later note was written into the earlier one's file, not renamed over it")
	}
	if m := noteFields(t, path); m["reason"] != "the second question?" || m["kind"] != HandBackTrustRule {
		t.Fatalf("the later hand-back's note stands: %v", m)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("the store holds the one note: %v %v", entries, err)
	}
}

// TestASymlinkedStoreTakesNoNote: a store whose folder is a symbolic link is
// refused on the write, and nothing is written through the link.
func TestASymlinkedStoreTakesNoNote(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	elsewhere := t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, abcdhome.Path(home, "handbacks")); err != nil {
		t.Fatal(err)
	}
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err == nil {
		t.Fatal("a note was written through a symlinked store")
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Fatalf("the write went through the link: %v", entries)
	}
}

// TestTakingInAUserMomentsNoteWritesWhatToLookAt: a move outside a drive, in a
// checkout that holds the record as origin does at the judged blob, writes
// what to look at onto the open issue as its handed_back:, mints no intent
// draft and names no intent in related_intents (dcn-2612161143490004, dcn-2612161203110730),
// returns the route for the move to name, and removes the note.
func TestTakingInAUserMomentsNoteWritesWhatToLookAt(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the page gains a flag"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(left) != 0 || len(notes) != 1 {
		t.Fatalf("the note is read: %+v %q", notes, left)
	}
	draftsBefore, _ := os.ReadDir(filepath.Join(repo.Root(), ".abcd", "development", "intents", "drafts"))
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 || len(taken) != 1 || taken[0].Issue != secondIssue || taken[0].Route != RouteHome || taken[0].Draft != "" {
		t.Fatalf("the note is taken in as a route home, with no draft: taken %+v kept %+v", taken, kept)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); len(iss.RelatedIntents) != 0 || iss.HandedBack != "a user-visible change for a person to look at: the page gains a flag" {
		t.Fatalf("the issue names no intent and carries what to look at as its handed_back: %v %q", iss.RelatedIntents, iss.HandedBack)
	}
	if draftsAfter, _ := os.ReadDir(filepath.Join(repo.Root(), ".abcd", "development", "intents", "drafts")); len(draftsAfter) != len(draftsBefore) {
		t.Fatalf("no draft is written: %d before, %d after", len(draftsBefore), len(draftsAfter))
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); !os.IsNotExist(err) {
		t.Fatalf("the note taken in is removed: %v", err)
	}
}

// TestTakingInATrustRulesNoteWritesItsQuestion: a trust rule's note taken in
// writes decision_needed: holding the note's question onto the open record,
// and removes the note.
func TestTakingInATrustRulesNoteWritesItsQuestion(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "may the page name a token?"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 || len(taken) != 1 || taken[0].Route != RouteDecisionRecord || taken[0].Question != "may the page name a token?" {
		t.Fatalf("the note is taken in as a decision record: taken %+v kept %+v", taken, kept)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); iss.DecisionNeeded != "may the page name a token?" {
		t.Fatalf("the record holds the note's question: %q", iss.DecisionNeeded)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); !os.IsNotExist(err) {
		t.Fatalf("the note taken in is removed: %v", err)
	}
}

// TestANoteTheCheckoutDoesNotHoldAsOriginIsKept: a checkout whose record of
// the issue is not origin's keeps the note and writes nothing.
func TestANoteTheCheckoutDoesNotHoldAsOriginIsKept(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the page gains a flag"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	rec := noteRecordOf(t, repo.Root(), secondIssue)
	data, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, append(data, []byte("\nA line this checkout added.\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	before := checkoutSnapshot(t, repo.Root())
	notes, _ := readHandBackNotes(repo.Root())
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(taken) != 0 || len(kept) != 1 {
		t.Fatalf("the note is kept: taken %+v kept %+v", taken, kept)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the take-in wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); err != nil {
		t.Fatalf("the note is kept: %v", err)
	}
}

// TestANoteThatCannotBeTrustedIsLeftAndNamed: a note of a newer version, one
// that does not parse, a symbolic link, one past the size bound, one whose
// name is not its issue's id, one whose id is not an issue id's shape (a path,
// a flag), and one of a kind a drive does not write are each left where they
// are and named in a line, and nothing is written in the checkout for any.
func TestANoteThatCannotBeTrustedIsLeftAndNamed(t *testing.T) {
	repo, bare, _, origin := notesRepo(t)
	good := func(issue string) map[string]any {
		return map[string]any{"version": 1, "issue": issue, "kind": HandBackUserVisible, "reason": "a reason", "from": "lane",
			"judged_blob": originBlob(t, bare, secondIssue), "origin_commit": origin.Commit, "at": noteClock}
	}
	encode := func(m map[string]any) string {
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	with := func(k string, v any) string {
		m := good(secondIssue)
		m[k] = v
		return encode(m)
	}
	cases := []struct {
		name, file, content, why string
		link                     bool
	}{
		{"a newer version", secondIssue + ".json", with("version", handBackNoteVersion+1), "a newer abcd wrote", false},
		{"one that does not parse", secondIssue + ".json", "{not a note", "does not parse", false},
		{"an unknown field", secondIssue + ".json", with("path", "/etc/passwd"), "does not parse", false},
		{"a symbolic link", secondIssue + ".json", encode(good(secondIssue)), "not a regular file", true},
		{"past the bound", secondIssue + ".json", encode(good(secondIssue)) + strings.Repeat(" ", 64<<10), "past the 64 KiB", false},
		{"a name not its issue's", eligibleIssue + ".json", encode(good(secondIssue)), "its name is not its issue's id", false},
		{"a path for its id", secondIssue + ".json", with("issue", "../../work/issues/open/x"), "its issue is not an issue id", false},
		{"a flag for its name", "--force.json", encode(good("--force")), "its name is not an issue's id", false},
		{"a kind a drive does not write", secondIssue + ".json", with("kind", HandBackDesignFinding), "its kind is not one", false},
		{"a control code in its question", secondIssue + ".json", func() string {
			m := good(secondIssue)
			m["kind"], m["reason"], m["question"] = HandBackTrustRule, "may it?", "may it\x07?"
			return encode(m)
		}(), "its question is not one plain line", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			dir := storeDir(t, home, repo)
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, c.file)
			if c.link {
				target := filepath.Join(t.TempDir(), "note.json")
				if err := os.WriteFile(target, []byte(c.content), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte(c.content), 0o600); err != nil {
				t.Fatal(err)
			}
			before := checkoutSnapshot(t, repo.Root())
			notes, left := readHandBackNotes(repo.Root())
			if len(notes) != 0 || len(left) != 1 || !strings.Contains(left[0], c.why) || !strings.Contains(left[0], "left where it is") {
				t.Fatalf("the note is left and named: notes %+v left %q", notes, left)
			}
			if strings.Contains(left[0], "--force") || strings.Contains(left[0], home) {
				t.Fatalf("the line quotes what it refused: %q", left[0])
			}
			if _, _, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock); err != nil {
				t.Fatal(err)
			}
			if after := checkoutSnapshot(t, repo.Root()); after != before {
				t.Fatalf("something was written in the checkout:\nbefore %s\nafter %s", before, after)
			}
			if iss := openIssueOf(t, repo.Root(), secondIssue); iss.DecisionNeeded != "" || len(iss.RelatedIntents) != 0 {
				t.Fatalf("the record was written: %+v", iss)
			}
			if _, err := os.Lstat(path); err != nil {
				t.Fatalf("the note is left where it is: %v", err)
			}
		})
	}
}

// TestAStoreDirectoryThatIsASymlinkIsNotRead: a store whose folder is a
// symbolic link is named in one line and nothing in it is read or taken in.
func TestAStoreDirectoryThatIsASymlinkIsNotRead(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	dir := storeDir(t, home, repo)
	moved := filepath.Join(t.TempDir(), "notes")
	if err := os.Rename(dir, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(moved, dir); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 0 || len(left) != 1 || !strings.Contains(left[0], "symlink") || strings.Contains(left[0], home) {
		t.Fatalf("the store behind a link is named and not read: notes %+v left %q", notes, left)
	}
	if _, err := os.Lstat(filepath.Join(moved, secondIssue+".json")); err != nil {
		t.Fatalf("the note behind the link is left: %v", err)
	}
}

// TestClearingRemovesANoteWhoseIssueIsResolvedOnOrigin: a note whose issue
// origin's default branch holds resolved is removed by the next planning move,
// with one line.
func TestClearingRemovesANoteWhoseIssueIsResolvedOnOrigin(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	rec := noteRecordOf(t, repo.Root(), secondIssue)
	if err := os.MkdirAll(filepath.Join(repo.Root(), ".abcd", "work", "issues", "resolved"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo.Git("mv", rec, filepath.Join(repo.Root(), ".abcd", "work", "issues", "resolved", filepath.Base(rec)))
	pushed(t, repo, "resolve the second issue")
	assertCleared(t, repo, home, secondIssue, "no longer open on origin/main")
}

// TestClearingRemovesANoteWhoseRecordChangedOnOrigin: a note whose issue's
// record on origin is no longer the blob judged is removed.
func TestClearingRemovesANoteWhoseRecordChangedOnOrigin(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	rec := noteRecordOf(t, repo.Root(), secondIssue)
	data, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, append(data, []byte("\nA line a person added.\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	pushed(t, repo, "edit the second issue")
	assertCleared(t, repo, home, secondIssue, "its record on origin/main changed since it was judged")
}

// TestClearingRemovesANoteOriginShowsPromoted: a note whose issue origin's
// default branch shows promoted, at the very blob judged, is removed.
func TestClearingRemovesANoteOriginShowsPromoted(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	if _, err := capture.Promote(capture.PromoteRequest{RepoRoot: repo.Root(), ID: secondIssue}); err != nil {
		t.Fatal(err)
	}
	pushed(t, repo, "promote the second issue")
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, originNow(t, repo), noteClock); err != nil {
		t.Fatal(err)
	}
	assertCleared(t, repo, home, secondIssue, "already promoted")
}

// TestClearingKeepsANoteTheLedgerStillNeeds: a note whose issue is open on
// origin at the judged blob, neither promoted nor marked, is kept, and the
// move says nothing of it.
func TestClearingKeepsANoteTheLedgerStillNeeds(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	plan, at := planOrigin(t, repo)
	line, kept, err := clearHandBackNotes(repo.Root(), notes, plan, at)
	if err != nil {
		t.Fatal(err)
	}
	if line != "" || len(kept) != 1 {
		t.Fatalf("the note is kept: %q %+v", line, kept)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); err != nil {
		t.Fatalf("the note is kept: %v", err)
	}
}

// assertCleared reads the store of repo's notes, plans from origin and clears
// it, and holds that issue's note is removed with one line naming why.
func assertCleared(t *testing.T, repo *gittest.Repo, home, issue, why string) {
	t.Helper()
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 {
		t.Fatalf("the note is read: %+v %q", notes, left)
	}
	plan, at := planOrigin(t, repo)
	line, kept, err := clearHandBackNotes(repo.Root(), notes, plan, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 || !strings.Contains(line, "removed 1 hand-back note") || !strings.Contains(line, issue+" ("+why) || strings.Contains(line, "\n") {
		t.Fatalf("the note is removed with one line naming why: %q kept %+v", line, kept)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, issue)); !os.IsNotExist(err) {
		t.Fatalf("the note is removed: %v", err)
	}
}

// TestANoteJudgedOverAnotherBlobIsNotTakenIn: where the issue's record on
// origin has changed since the judgement, and this checkout holds the new one
// as origin does, the note is not taken in: nothing is written, and the note
// waits for the clearing.
func TestANoteJudgedOverAnotherBlobIsNotTakenIn(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	rec := noteRecordOf(t, repo.Root(), secondIssue)
	data, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, append(data, []byte("\nA line a person added.\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	pushed(t, repo, "edit the second issue")
	before := checkoutSnapshot(t, repo.Root())
	notes, _ := readHandBackNotes(repo.Root())
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, originNow(t, repo), noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(taken) != 0 || len(kept) != 1 {
		t.Fatalf("the note is kept: taken %+v kept %+v", taken, kept)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the take-in wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); err != nil {
		t.Fatalf("the note is kept: %v", err)
	}
}

// TestANoteOfAForgeSizedReasonIsKeptWhereverTheCutLands: a reason past the
// bound, from forge or agent text, is cut at the bound and kept, whether the
// cut lands just after a space, after a wide space, inside a multi-byte rune,
// or inside one that follows a space: the text the writer keeps is the text
// its own reader takes back.
func TestANoteOfAForgeSizedReasonIsKeptWhereverTheCutLands(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	tail := strings.Repeat("forge text, ", 600)
	for name, reason := range map[string]string{
		"on a space":                     strings.Repeat("a", 4095) + " b" + tail,
		"on an ideographic space":        strings.Repeat("a", 4093) + "　b" + tail,
		"inside a multi-byte rune":       strings.Repeat("a", 4095) + "é" + tail,
		"inside a rune after a space":    strings.Repeat("a", 4094) + " é" + tail,
		"on a tab the mask makes space":  strings.Repeat("a", 4095) + "\tb" + tail,
		"on a no-break space, then more": strings.Repeat("a", 4094) + " " + tail,
		// The home is followed by more text, so the first pass leaves it, and
		// the cut then ends the text on it.
		"on the home directory, at the cut": strings.Repeat("a", 4096-len(home)-1) + " " + home + "zzz" + tail,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackTrustRule, Reason: reason}, nil, origin, noteClock); err != nil {
				t.Fatalf("the hand-back is not kept: %v", err)
			}
			notes, left := readHandBackNotes(repo.Root())
			if len(notes) != 1 || len(left) != 0 {
				t.Fatalf("the note is read back: %+v %q", notes, left)
			}
			got := notes[0].Reason
			if len(got) > 4096 || !utf8.ValidString(got) || got != strings.TrimSpace(got) || maskNoteText(got) != got {
				t.Fatalf("the kept reason is cut cleanly within the bound (%d bytes): %q", len(got), got[max(0, len(got)-16):])
			}
			if m := noteFields(t, notePathOf(t, home, repo, secondIssue)); m["question"] != got {
				t.Fatalf("the question is the kept reason: %v", m["question"])
			}
		})
	}
}

// swapForLink replaces the note at path by a symbolic link to a copy of it.
func swapForLink(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(t.TempDir(), "note.json")
	if err := os.WriteFile(copyPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(copyPath, path); err != nil {
		t.Fatal(err)
	}
}

// TestANoteChangedBetweenItsReadAndItsRemovalIsKept: a later hand-back's note
// written after the take-in read the earlier one stands after the take-in,
// and the route says the note was kept.
func TestANoteChangedBetweenItsReadAndItsRemovalIsKept(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the earlier reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	if _, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "the later question?"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	taken, _, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(taken) != 1 || !strings.Contains(taken[0].Wrote, "kept") {
		t.Fatalf("the route says the note was kept: %+v", taken)
	}
	if m := noteFields(t, notePathOf(t, home, repo, secondIssue)); m["reason"] != "the later question?" {
		t.Fatalf("the later note stands: %v", m)
	}
}

// TestANoteThatCannotBeReadAgainAtItsRemovalIsKept: a note that is no longer
// a regular file when the take-in or the clearing comes to remove it is left
// where it is, and the route or the line says so.
func TestANoteThatCannotBeReadAgainAtItsRemovalIsKept(t *testing.T) {
	t.Run("taking in", func(t *testing.T) {
		repo, _, home, origin := notesRepo(t)
		if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
			t.Fatal(err)
		}
		notes, _ := readHandBackNotes(repo.Root())
		path := notePathOf(t, home, repo, secondIssue)
		swapForLink(t, path)
		taken, _, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
		if err != nil {
			t.Fatal(err)
		}
		if len(taken) != 1 || !strings.Contains(taken[0].Wrote, "kept") {
			t.Fatalf("the route says the note was kept: %+v", taken)
		}
		if fi, err := os.Lstat(path); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("the entry is left where it is: %v %v", fi, err)
		}
	})
	t.Run("clearing", func(t *testing.T) {
		repo, _, home, origin := notesRepo(t)
		if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
			t.Fatal(err)
		}
		notes, _ := readHandBackNotes(repo.Root())
		rec := noteRecordOf(t, repo.Root(), secondIssue)
		data, _ := os.ReadFile(rec)
		if err := os.WriteFile(rec, append(data, []byte("\nA line a person added.\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		pushed(t, repo, "edit the second issue")
		path := notePathOf(t, home, repo, secondIssue)
		swapForLink(t, path)
		plan, at := planOrigin(t, repo)
		line, kept, err := clearHandBackNotes(repo.Root(), notes, plan, at)
		if err != nil {
			t.Fatal(err)
		}
		if len(kept) != 1 || !strings.Contains(line, "kept") || strings.Contains(line, "removed 1") || strings.Contains(line, "\n") {
			t.Fatalf("the line says the note was kept: %q %+v", line, kept)
		}
		if fi, err := os.Lstat(path); err != nil || fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("the entry is left where it is: %v %v", fi, err)
		}
	})
}

// TestTakingInStopsAtTheFirstError: a write the take-in cannot make ends it
// with the error; that note and every note after it are kept, unread, and
// nothing is written for the ones after it. The write is a user moment's one
// write, handed_back: onto the issue's open record, made to fail by putting a
// directory where the ledger's lock file goes.
func TestTakingInStopsAtTheFirstError(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	for _, id := range []string{eligibleIssue, secondIssue} {
		if _, err := noteHandBack(repo.Root(), id, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
			t.Fatal(err)
		}
	}
	lock := filepath.Join(repo.Root(), filepath.FromSlash(recordid.IssuesRelDir), ".iss-alloc.lock")
	if err := os.RemoveAll(lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lock, 0o755); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
	if err == nil {
		t.Fatalf("the take-in ends at the write it cannot make: taken %+v", taken)
	}
	if len(taken) != 0 || len(kept) != 2 || kept[0].Issue != eligibleIssue || kept[1].Issue != secondIssue {
		t.Fatalf("that note and the one after it are kept: taken %+v kept %+v", taken, kept)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{eligibleIssue, secondIssue} {
		if iss := openIssueOf(t, repo.Root(), id); iss.HandedBack != "" {
			t.Fatalf("%s's handed_back: was written: %q", id, iss.HandedBack)
		}
	}
	for _, id := range []string{eligibleIssue, secondIssue} {
		if _, err := os.Lstat(notePathOf(t, home, repo, id)); err != nil {
			t.Fatalf("%s's note is kept: %v", id, err)
		}
	}
}

// TestANilOriginTakesInNothing: a move with no view of origin keeps every
// note and writes nothing in the checkout.
func TestANilOriginTakesInNothing(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	before := checkoutSnapshot(t, repo.Root())
	notes, _ := readHandBackNotes(repo.Root())
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, nil, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(taken) != 0 || len(kept) != 1 {
		t.Fatalf("the note is kept: taken %+v kept %+v", taken, kept)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the take-in wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); err != nil {
		t.Fatalf("the note is kept: %v", err)
	}
}

// TestANilOriginClearsNothing: a move with no view of origin, which plans from
// the rule alone during an outage, removes no note and says why in one line.
func TestANilOriginClearsNothing(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	line, kept, err := clearHandBackNotes(repo.Root(), notes, capture.DrainPlan{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || !strings.Contains(line, "not cleared") || !strings.Contains(line, "origin") || strings.Contains(line, "\n") {
		t.Fatalf("nothing is cleared, and one line says why: %q %+v", line, kept)
	}
	if !strings.Contains(line, "the 1 hand-back note kept outside this checkout was not cleared") || !strings.Contains(line, "judge it by") {
		t.Fatalf("one note is named in the singular: %q", line)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); err != nil {
		t.Fatalf("the note is kept: %v", err)
	}
}

// TestClearingRemovesANoteOriginShowsMarked: a note whose issue origin's
// default branch shows marked decision_needed:, at the very blob judged, is
// removed.
func TestClearingRemovesANoteOriginShowsMarked(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	if _, err := capture.MarkDecisionNeeded(capture.DecisionNeededRequest{RepoRoot: repo.Root(), ID: secondIssue, Question: "may the page name a token?"}); err != nil {
		t.Fatal(err)
	}
	pushed(t, repo, "mark the second issue")
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackTrustRule, Reason: "may the page name a token?"}, nil, originNow(t, repo), noteClock); err != nil {
		t.Fatal(err)
	}
	assertCleared(t, repo, home, secondIssue, "already marked decision_needed:")
}

// driveJudgedYes makes a drive's first move over repo, which asks the
// judgement over the documentation issue, and answers it yes as kind, with
// the drive's records kept outside the checkout; it returns the answered move.
func driveJudgedYes(t *testing.T, repo *gittest.Repo, kind, reason string) DrainResult {
	t.Helper()
	first, err := Drain(repo.Root(), Options{}, DrainOptions{RecordsOutside: true})
	if err != nil {
		t.Fatal(err)
	}
	if first.Judging == nil || first.Judging.Issue != secondIssue {
		t.Fatalf("the drive's move asks over %s: %+v", secondIssue, first.Judging)
	}
	path := writeAnswer(t, repo, first.Judging, judgementAnswer(first.Judging, JudgementYes, kind, reason))
	next, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: path, RecordsOutside: true})
	if err != nil {
		t.Fatalf("the drive's yes: %v", err)
	}
	return next
}

// TestADrivesJudgementKeepsItsUserMomentAsANote: a drive's move, its records
// kept outside, routes a yes of kind user-visible home as a note, writes no
// draft and no related_intents in the checkout, and still publishes the
// hand-back on origin.
func TestADrivesJudgementKeepsItsUserMomentAsANote(t *testing.T) {
	repo, bare, home, _ := notesRepo(t)
	before := checkoutSnapshot(t, repo.Root())
	next := driveJudgedYes(t, repo, HandBackUserVisible, "the page gains a flag users read")
	r := routeOf(t, next.Routed, secondIssue)
	if r.Route != RouteHome || r.Draft != "" || !strings.HasPrefix(r.Wrote, handBackNoteWrote) || !strings.Contains(r.Wrote, "marking it handed back as user-visible") {
		t.Fatalf("the yes is routed home as a note, its hand-back published: %+v", r)
	}
	if m := noteFields(t, notePathOf(t, home, repo, secondIssue)); m["kind"] != HandBackUserVisible || m["from"] != DrainFromJudgement {
		t.Fatalf("the note is the judgement's user moment: %v", m)
	}
	if kind, blob := tombstoneTrailers(t, bare, secondIssue); kind != HandBackUserVisible || blob != originBlob(t, bare, secondIssue) {
		t.Fatalf("the tombstone names %q over %q; want user-visible over origin's record", kind, blob)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the drive wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
}

// TestADrivesLaneKeepsItsTrustRuleAsANote: a lane's trust-rule hand-back, read
// by a drive's move, is a note holding its question, and the checkout's record
// carries no decision_needed: marker.
func TestADrivesLaneKeepsItsTrustRuleAsANote(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	before := checkoutSnapshot(t, repo.Root())
	first := drainToLane(t, repo, Options{}, DrainOptions{RecordsOutside: true})
	if first.Start == nil || first.Lane == nil || first.Lane.Issue != secondIssue {
		t.Fatalf("the drive opens the documentation issue's lane: %+v", first)
	}
	handBackLaneOf(t, repo, first.Start.RunID, Options{}, LaneHandBack{Kind: HandBackTrustRule, Reason: "may the page name a token?"})
	res, err := Drain(repo.Root(), Options{}, DrainOptions{RecordsOutside: true})
	if err != nil {
		t.Fatal(err)
	}
	if r := routeOf(t, res.Routed, secondIssue); r.Route != RouteHome || r.Question != "may the page name a token?" || !strings.HasPrefix(r.Wrote, handBackNoteWrote) {
		t.Fatalf("the lane's hand-back is routed home as a note: %+v", r)
	}
	if m := noteFields(t, notePathOf(t, home, repo, secondIssue)); m["question"] != "may the page name a token?" || m["from"] != "lane" {
		t.Fatalf("the note holds the lane's question: %v", m)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); iss.DecisionNeeded != "" {
		t.Fatalf("the checkout's record carries a marker: %q", iss.DecisionNeeded)
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("the drive wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}
}

// TestTheNextDrainAPersonRunsTakesTheDrivesNoteIn: a move made without the
// option takes the drive's note in before anything else: what to look at is
// written as the issue's handed_back:, no draft is minted, the route is named
// among the move's routes and taken in, and the note is removed.
func TestTheNextDrainAPersonRunsTakesTheDrivesNoteIn(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	driveJudgedYes(t, repo, HandBackUserVisible, "the page gains a flag users read")
	res, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.TakenIn) != 1 || res.TakenIn[0].Issue != secondIssue || res.TakenIn[0].Route != RouteHome || res.TakenIn[0].Draft != "" {
		t.Fatalf("the note is taken in as a route home, with no draft: %+v", res.TakenIn)
	}
	if r := routeOf(t, res.Routed, secondIssue); r.Draft != "" || !strings.Contains(r.Wrote, "taken in from the drive's note") {
		t.Fatalf("the move names the hand-back among its routes: %+v", r)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); len(iss.RelatedIntents) != 0 || !strings.HasPrefix(iss.HandedBack, "a user-visible change for a person to look at: ") {
		t.Fatalf("the issue names no draft and carries its handed_back: %v %q", iss.RelatedIntents, iss.HandedBack)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); !os.IsNotExist(err) {
		t.Fatalf("the note is removed: %v", err)
	}
}

// TestADrivesMoveClearsANoteTheLedgerNoLongerNeeds: a drive's own move, which
// takes nothing in, still removes a note whose issue is resolved on origin, in
// one line of its next step.
func TestADrivesMoveClearsANoteTheLedgerNoLongerNeeds(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	rec := noteRecordOf(t, repo.Root(), secondIssue)
	if err := os.MkdirAll(filepath.Join(repo.Root(), ".abcd", "work", "issues", "resolved"), 0o755); err != nil {
		t.Fatal(err)
	}
	repo.Git("mv", rec, filepath.Join(repo.Root(), ".abcd", "work", "issues", "resolved", filepath.Base(rec)))
	pushed(t, repo, "resolve the second issue")
	res, err := Drain(repo.Root(), Options{}, DrainOptions{RecordsOutside: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Next, "removed 1 hand-back note the ledger no longer needs: "+secondIssue) || len(res.TakenIn) != 0 {
		t.Fatalf("the drive's move clears the note in one line: %q", res.Next)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); !os.IsNotExist(err) {
		t.Fatalf("the note is removed: %v", err)
	}
}

// TestAMoveNamesANoteItLeavesForStderr: an entry of the store that is not a
// note is left where it is, and the move hands its line to the front door for
// stderr rather than its next step.
func TestAMoveNamesANoteItLeavesForStderr(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	junk := filepath.Join(storeDir(t, home, repo), eligibleIssue+".json")
	if err := os.WriteFile(junk, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Drain(repo.Root(), Options{}, DrainOptions{RecordsOutside: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.NotesLeft) != 1 || !strings.Contains(res.NotesLeft[0], eligibleIssue+".json") || !strings.Contains(res.NotesLeft[0], "left where it is") ||
		strings.Contains(res.Next, "left where it is") {
		t.Fatalf("the entry is named once, for stderr: %q next %q", res.NotesLeft, res.Next)
	}
	if _, err := os.Lstat(junk); err != nil {
		t.Fatalf("the entry is left where it is: %v", err)
	}
}

// TestATakeInThatFailsIsSaidAndTheMoveGoesOn: a handed_back: line the take-in
// cannot write does not refuse the person's move: the move says so, keeps the
// notes, and goes on to plan.
func TestATakeInThatFailsIsSaidAndTheMoveGoesOn(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes through the read-only modes this test sets")
	}
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	open := filepath.Join(repo.Root(), ".abcd", "work", "issues", "open")
	records, err := filepath.Glob(filepath.Join(open, secondIssue+"-*.md"))
	if err != nil || len(records) != 1 {
		t.Fatalf("the issue's open record: %v %v", records, err)
	}
	if err := os.Chmod(records[0], 0o444); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(open, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(open, 0o755)
		_ = os.Chmod(records[0], 0o644)
	})
	res, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatalf("a take-in that fails refuses the move: %v", err)
	}
	if len(res.TakenIn) != 0 || !strings.Contains(res.Next, "taking in the hand-back notes kept outside this checkout stopped") || strings.Contains(res.Next, home) {
		t.Fatalf("the move says the take-in stopped: %q", res.Next)
	}
	if res.Judging == nil {
		t.Fatalf("the move goes on to plan and ask: %+v", res)
	}
	if _, err := os.Lstat(notePathOf(t, home, repo, secondIssue)); err != nil {
		t.Fatalf("the note is kept: %v", err)
	}
}

// TestANoViewLineIsSaidOnceADrain: in a checkout with no remote named origin,
// where no note can be judged, the move that begins the drain says so in one
// line, with one note named in the singular, and a later move of that drain
// does not say it again.
func TestANoViewLineIsSaidOnceADrain(t *testing.T) {
	repo := drainRepo(t)
	t.Setenv("HOME", t.TempDir())
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, nil, noteClock); err != nil {
		t.Fatal(err)
	}
	first, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !first.Started || !strings.Contains(first.Next, "the 1 hand-back note kept outside this checkout was not cleared") {
		t.Fatalf("the drain's first move says once that the note is not cleared: %q", first.Next)
	}
	again, err := Drain(repo.Root(), Options{}, DrainOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if again.Started || strings.Contains(again.Next, "hand-back note") {
		t.Fatalf("a later move of the drain says it again: %q", again.Next)
	}
}

// TestARemovalThatFailsNamesNoHome: a note the take-in or the clearing judged
// and could not remove, its store's folder no longer a folder, is kept, and
// the words saying why name no home directory.
func TestARemovalThatFailsNamesNoHome(t *testing.T) {
	for _, step := range []string{"taking in", "clearing"} {
		t.Run(step, func(t *testing.T) {
			repo, _, home, origin := notesRepo(t)
			if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
				t.Fatal(err)
			}
			notes, _ := readHandBackNotes(repo.Root())
			if step == "clearing" {
				rec := noteRecordOf(t, repo.Root(), secondIssue)
				data, _ := os.ReadFile(rec)
				if err := os.WriteFile(rec, append(data, []byte("\nA line a person added.\n")...), 0o644); err != nil {
					t.Fatal(err)
				}
				pushed(t, repo, "edit the second issue")
			}
			// The store's folder is a file by the time of the removal: no note
			// is removed through it, and the refusal names its full path.
			dir := storeDir(t, home, repo)
			if err := os.Rename(dir, dir+".away"); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dir, []byte("not a folder\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			var said string
			if step == "taking in" {
				taken, _, err := takeInHandBackNotes(repo.Root(), notes, originNow(t, repo), noteClock)
				if err != nil || len(taken) != 1 {
					t.Fatalf("the note is taken in: %+v %v", taken, err)
				}
				said = taken[0].Wrote
			} else {
				plan, at := planOrigin(t, repo)
				line, kept, err := clearHandBackNotes(repo.Root(), notes, plan, at)
				if err != nil || len(kept) != 1 {
					t.Fatalf("the note is kept: %+v %v", kept, err)
				}
				said = line
			}
			if !strings.Contains(said, "not removed") && !strings.Contains(said, "kept") {
				t.Fatalf("the words say the note was kept: %q", said)
			}
			if strings.Contains(said, home) {
				t.Fatalf("the words name the home directory: %q", said)
			}
		})
	}
}

// TestAJudgementRefusedAfterTheTakeInNamesIt: a person's move that takes a
// drive's note in and is then refused at the judgement answer it was given
// names, in the refusal, the note it took in and the record it wrote, and still
// hands the front door the entries it left unread.
func TestAJudgementRefusedAfterTheTakeInNamesIt(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	next := driveJudgedYes(t, repo, HandBackUserVisible, "the page gains a flag users read")
	if next.Judging == nil {
		t.Fatalf("the drain goes on to await a judgement: %+v", next)
	}
	if err := os.WriteFile(filepath.Join(storeDir(t, home, repo), "stray.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: filepath.Join(repo.Root(), "no", "such", "answer.json")})
	if err == nil {
		t.Fatalf("an answer at a path the request did not name is taken: %+v", res)
	}
	if msg := err.Error(); !strings.Contains(msg, "before refusing, this move took in 1 hand-back note") || !strings.Contains(msg, secondIssue) ||
		!strings.Contains(msg, "and removed the note") {
		t.Fatalf("the refusal names what the take-in wrote: %v", err)
	}
	if r, ok := AsRefusal(err); !ok || !strings.Contains(r.Wrote, "took in the hand-back note of "+secondIssue) || !strings.Contains(r.Wrote, "stands in this checkout") {
		t.Fatalf("the refusal says what it wrote: %+v", r)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); len(iss.RelatedIntents) != 0 || iss.HandedBack == "" {
		t.Fatalf("the take-in's handed_back: line stands and nothing was promoted: %+v", iss)
	}
	if len(res.NotesLeft) != 1 || !strings.Contains(res.NotesLeft[0], "left where it is") {
		t.Fatalf("the refused move still names the entry it left: %q", res.NotesLeft)
	}
}

// TestARefusalSaysWhichTakenInNotesWereKept: a refused move never says a
// note was removed where the take-in could not remove it.
func TestARefusalSaysWhichTakenInNotesWereKept(t *testing.T) {
	removed := DrainRoute{Issue: eligibleIssue, Wrote: "intent draft itd-1" + noteRemovedWrote}
	kept := DrainRoute{Issue: secondIssue, Wrote: "intent draft itd-2" + noteKeptWrote + "it changed since it was read"}
	if s := takenInClause([]DrainRoute{kept}); strings.Contains(s, "removed the note") || !strings.Contains(s, "could not be removed and is kept") {
		t.Fatalf("a note not removed is said kept: %q", s)
	}
	if s := takenInClause([]DrainRoute{removed, kept}); !strings.Contains(s, "the note of "+eligibleIssue+" is removed") ||
		!strings.Contains(s, "that of "+secondIssue+" could not be and is kept") {
		t.Fatalf("each note is said removed or kept: %q", s)
	}
	if s := takenInClause([]DrainRoute{removed}); !strings.Contains(s, "and removed the note") {
		t.Fatalf("a removed note is said removed: %q", s)
	}
}

// TestADriveWithNoOriginWritesItsHandBackInThePlace: in a checkout with no
// remote named origin, where no later move could judge a note, a drive's
// user moment's handed_back: is written in the checkout, no draft minted, and
// no note is kept.
func TestADriveWithNoOriginWritesItsHandBackInThePlace(t *testing.T) {
	repo := drainRepo(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	first, err := Drain(repo.Root(), Options{}, DrainOptions{RecordsOutside: true})
	if err != nil {
		t.Fatal(err)
	}
	if first.Judging == nil || first.Origin != nil {
		t.Fatalf("the drive's move, with no origin, asks a judgement: %+v", first)
	}
	path := writeAnswer(t, repo, first.Judging, judgementAnswer(first.Judging, JudgementYes, HandBackUserVisible, "the page gains a flag users read"))
	next, err := Drain(repo.Root(), Options{}, DrainOptions{Judgement: path, RecordsOutside: true})
	if err != nil {
		t.Fatal(err)
	}
	r := routeOf(t, next.Routed, first.Judging.Issue)
	if r.Route != RouteHome || r.Draft != "" || !strings.HasPrefix(r.Wrote, "handed_back: on "+first.Judging.Issue) {
		t.Fatalf("the user moment's handed_back: is written in the checkout, with no draft: %+v", r)
	}
	if _, err := os.Lstat(storeDir(t, home, repo)); !os.IsNotExist(err) {
		t.Fatalf("a note was kept that no move could judge: %v", err)
	}
}

// TestAMoveRefusedLaterAfterTheTakeInSaysWhatItWrote: a person's move that
// takes a drive's note in and is refused further on, through the refusal that
// writes the drain's state first (refuseMoved), names the record the take-in
// wrote in the refusal's wrote, as a refusal at the judgement does.
func TestAMoveRefusedLaterAfterTheTakeInSaysWhatItWrote(t *testing.T) {
	repo, _, _, _ := notesRepo(t)
	driveJudgedYes(t, repo, HandBackUserVisible, "the page gains a flag users read")
	was := drainFinish
	drainFinish = func(string, []DrainLane, time.Time, Options, []string) ([]DrainFinished, []DrainParked, error) {
		return nil, nil, refuse(StageDrain, "", "", "the lanes' pull requests could not be read", "run `abcd drain` again")
	}
	t.Cleanup(func() { drainFinish = was })
	_, err := Drain(repo.Root(), Options{}, DrainOptions{})
	r, ok := AsRefusal(err)
	if !ok || !strings.Contains(r.Reason, "the lanes' pull requests could not be read") {
		t.Fatalf("the move is refused at the finish: %v", err)
	}
	if !strings.Contains(r.Reason, "before refusing, this move took in 1 hand-back note") ||
		!strings.Contains(r.Wrote, "took in the hand-back note of "+secondIssue) || !strings.Contains(r.Wrote, "stands in this checkout") {
		t.Fatalf("the refusal says what the take-in wrote: %+v", r)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); len(iss.RelatedIntents) != 0 || iss.HandedBack == "" {
		t.Fatalf("the take-in's handed_back: line stands and nothing was promoted: %+v", iss)
	}
}

// TestARepositoryWithNoCommitHasNoNotesToRead: a repository with no commit
// yet has no root commit to key a store on, so none was ever written there;
// the take-in reads none and says nothing, which keeps a --json move's stderr
// clean.
func TestARepositoryWithNoCommitHasNoNotesToRead(t *testing.T) {
	repo := gittest.NewRepo(t)
	t.Setenv("HOME", t.TempDir())
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 0 || len(left) != 0 {
		t.Fatalf("a repository with no commit reads no notes and says nothing: notes %v, left %q", notes, left)
	}
}

// TestANoteRenamedInWhileOneIsTakenInIsKept: a later hand-back's note that
// another drive renames into the note's name after the remover proved the
// earlier one unchanged, and before it removed it, stands after the removal;
// the earlier note is gone and no other file is left in the store.
func TestANoteRenamedInWhileOneIsTakenInIsKept(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the earlier reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 {
		t.Fatalf("the one note is read: %+v %v", notes, left)
	}
	renamedIn := false
	handBackNoteRemoving = func() {
		if renamedIn {
			return
		}
		renamedIn = true
		if _, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "the later question?"}, nil, origin, noteClock); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { handBackNoteRemoving = nil })
	if err := removeHandBackNote(repo.Root(), notes[0]); err != nil {
		t.Fatalf("the earlier note is removed: %v", err)
	}
	if !renamedIn {
		t.Fatal("the later note was never renamed in")
	}
	if m := noteFields(t, notePathOf(t, home, repo, secondIssue)); m["reason"] != "the later question?" {
		t.Fatalf("the later note stands: %v", m)
	}
	entries, err := os.ReadDir(storeDir(t, home, repo))
	if err != nil || len(entries) != 1 {
		t.Fatalf("the store holds the later note alone: %v %v", entries, err)
	}
}

// TestTakingAnUnchangedNoteRemovesIt: a note that still holds the bytes it
// was read from is removed, and the store is left empty, with no file of the
// removal's own left behind.
func TestTakingAnUnchangedNoteRemovesIt(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	if len(notes) != 1 {
		t.Fatalf("the one note is read: %+v", notes)
	}
	if err := removeHandBackNote(repo.Root(), notes[0]); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(storeDir(t, home, repo))
	if err != nil || len(entries) != 0 {
		t.Fatalf("the store is empty: %v %v", entries, err)
	}
	if err := removeHandBackNote(repo.Root(), notes[0]); err != nil {
		t.Fatalf("removing a note already gone is no error: %v", err)
	}
}

// TestANoteChangedAtItsRemovalIsPutBack: a later note found in the file the
// remover took is put back under the note's name, whole, and the removal says
// it was kept.
func TestANoteChangedAtItsRemovalIsPutBack(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the earlier reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	notes, _ := readHandBackNotes(repo.Root())
	if _, err := noteHandBack(repo.Root(), secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "the later question?"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	err := removeHandBackNote(repo.Root(), notes[0])
	if err == nil || !strings.Contains(err.Error(), "it changed since it was read, a later hand-back's note, so it is kept") {
		t.Fatalf("the removal says the later note is kept: %v", err)
	}
	if m := noteFields(t, notePathOf(t, home, repo, secondIssue)); m["reason"] != "the later question?" {
		t.Fatalf("the later note stands: %v", m)
	}
	entries, rerr := os.ReadDir(storeDir(t, home, repo))
	if rerr != nil || len(entries) != 1 {
		t.Fatalf("the store holds the later note alone: %v %v", entries, rerr)
	}
	again, left := readHandBackNotes(repo.Root())
	if len(again) != 1 || len(left) != 0 || again[0].Reason != "the later question?" {
		t.Fatalf("the later note reads as a note: %+v %v", again, left)
	}
}

// noteClaimOf is the name a removal of issue's note claimed it under at, with a
// fixed random part.
func noteClaimOf(issue string, at time.Time) string {
	return issue + ".json.taking-" + strconv.FormatInt(at.Unix(), 10) + "-0123456789abcdef"
}

// TestALeftoverClaimIsNotReadAsANote: a file a removal claimed a note under
// and is still holding, claimed within the hour, holding a note's bytes, is
// neither taken as a note nor named as one left, and stays.
func TestALeftoverClaimIsNotReadAsANote(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	dir := storeDir(t, home, repo)
	note := notePathOf(t, home, repo, secondIssue)
	data, err := os.ReadFile(note)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(note); err != nil {
		t.Fatal(err)
	}
	young := filepath.Join(dir, noteClaimOf(secondIssue, time.Now().Add(-time.Minute)))
	if err := os.WriteFile(young, data, 0o600); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 0 || len(left) != 0 {
		t.Fatalf("no claim is read as a note or named: %+v %v", notes, left)
	}
	if _, err := os.Lstat(young); err != nil {
		t.Fatalf("a claim made within the hour stays: %v", err)
	}
}

// TestAClaimPutBackNeverReplacesAStillLaterNote: a claim being put back under
// a name a still later note has taken since is dropped, and the later note
// stands; under a free name it is put back whole, and no claim is left.
func TestAClaimPutBackNeverReplacesAStillLaterNote(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	name := secondIssue + ".json"
	claimed := noteClaimOf(secondIssue, time.Now())
	write := func(rel, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	write(claimed, "the later note")
	write(name, "the still later note")
	if put, err := putBackNoteClaim(root, claimed, name); err != nil || put {
		t.Fatalf("the claim is dropped, not put back: %v %v", put, err)
	}
	if got := read(name); got != "the still later note" {
		t.Fatalf("the still later note stands: %q", got)
	}
	if _, err := os.Lstat(filepath.Join(dir, claimed)); !os.IsNotExist(err) {
		t.Fatalf("the claim is dropped: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	write(claimed, "the later note")
	if put, err := putBackNoteClaim(root, claimed, name); err != nil || !put {
		t.Fatalf("the claim is put back: %v %v", put, err)
	}
	if got := read(name); got != "the later note" {
		t.Fatalf("the claim is put back under the free name: %q", got)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("no claim is left: %v %v", entries, err)
	}
}

// leftClaim turns issue's note in repo's store under home into a claim a
// removal made at and never finished with, as a crash leaves it, and returns
// the claim's path and the note's bytes.
func leftClaim(t *testing.T, home string, repo *gittest.Repo, issue string, at time.Time) (string, []byte) {
	t.Helper()
	note := notePathOf(t, home, repo, issue)
	data, err := os.ReadFile(note)
	if err != nil {
		t.Fatal(err)
	}
	claimed := filepath.Join(storeDir(t, home, repo), noteClaimOf(issue, at))
	if err := os.Rename(note, claimed); err != nil {
		t.Fatal(err)
	}
	return claimed, data
}

// TestAStaleClaimIsPutBackUnderAFreeName: a claim a removal left over an hour
// ago, under a name no note holds, is put back as the note it was and read in
// the same listing, and no claim is left.
func TestAStaleClaimIsPutBackUnderAFreeName(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the claimed reason"}, nil, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	claimed, data := leftClaim(t, home, repo, secondIssue, time.Now().Add(-2*time.Hour))
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 || notes[0].Reason != "the claimed reason" {
		t.Fatalf("the stale claim is read as the note it was: %+v %v", notes, left)
	}
	if got, err := os.ReadFile(notePathOf(t, home, repo, secondIssue)); err != nil || string(got) != string(data) {
		t.Fatalf("the note is back under its name, whole: %q %v", got, err)
	}
	if _, err := os.Lstat(claimed); !os.IsNotExist(err) {
		t.Fatalf("no claim is left: %v", err)
	}
}

// TestAStaleClaimIsDroppedWhereANewerNoteHoldsTheName: a claim a removal left
// over an hour ago is dropped when a note written since holds its name, and
// that note stands and is read; of two stale claims of one note, the newer is
// put back and the older dropped.
func TestAStaleClaimIsDroppedWhereANewerNoteHoldsTheName(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	write := func(reason string) {
		t.Helper()
		if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: reason}, nil, origin, noteClock); err != nil {
			t.Fatal(err)
		}
	}
	write("the claimed reason")
	claimed, _ := leftClaim(t, home, repo, secondIssue, time.Now().Add(-3*time.Hour))
	write("the newer reason")
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 || notes[0].Reason != "the newer reason" {
		t.Fatalf("the newer note stands and is read: %+v %v", notes, left)
	}
	if _, err := os.Lstat(claimed); !os.IsNotExist(err) {
		t.Fatalf("the stale claim is dropped: %v", err)
	}

	older, _ := leftClaim(t, home, repo, secondIssue, time.Now().Add(-5*time.Hour))
	write("the newest reason")
	newer, _ := leftClaim(t, home, repo, secondIssue, time.Now().Add(-2*time.Hour))
	notes, left = readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 || notes[0].Reason != "the newest reason" {
		t.Fatalf("the newer of two stale claims is put back: %+v %v", notes, left)
	}
	for _, p := range []string{older, newer} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("no claim is left: %s %v", filepath.Base(p), err)
		}
	}
}

// TestAClaimDatedADayAheadIsStale: a claim whose name dates it more than a day
// ahead of now is treated as stale and put back; one dated a minute ahead
// stays a claim.
func TestAClaimDatedADayAheadIsStale(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	for _, issue := range []string{secondIssue, eligibleIssue} {
		if _, err := noteHandBack(repo.Root(), issue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "a reason"}, nil, origin, noteClock); err != nil {
			t.Fatal(err)
		}
	}
	ahead, _ := leftClaim(t, home, repo, secondIssue, time.Now().Add(25*time.Hour))
	near, _ := leftClaim(t, home, repo, eligibleIssue, time.Now().Add(time.Minute))
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 || notes[0].Issue != secondIssue {
		t.Fatalf("the claim dated a day ahead is put back and read, the other is not: %+v %v", notes, left)
	}
	if _, err := os.Lstat(ahead); !os.IsNotExist(err) {
		t.Fatalf("the claim dated a day ahead is not left: %v", err)
	}
	if _, err := os.Lstat(near); err != nil {
		t.Fatalf("a claim dated a minute ahead stays: %v", err)
	}
}

// TestASymlinkedHomeFolderWithNoStoreSaysNothing: an abcd folder that is a
// symbolic link, holding no store of this repository's notes, reads as no
// notes and no line, as the rules loader reads a symlinked folder with no
// rules file; once a store is there behind the link, it is named and not read.
func TestASymlinkedHomeFolderWithNoStoreSaysNothing(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	elsewhere := t.TempDir()
	if err := os.Symlink(elsewhere, abcdhome.Path(home)); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 0 || len(left) != 0 {
		t.Fatalf("a symlinked folder with no store says nothing: %+v %v", notes, left)
	}
	store := filepath.Join(elsewhere, "handbacks", gittest.RootCommit(t, repo.Root()))
	if err := os.MkdirAll(store, 0o700); err != nil {
		t.Fatal(err)
	}
	notes, left = readHandBackNotes(repo.Root())
	if len(notes) != 0 || len(left) != 1 || !strings.Contains(left[0], "symlink") || strings.Contains(left[0], home) {
		t.Fatalf("a store behind the link is named and not read: %+v %v", notes, left)
	}
}

// TestAClaimIsPutBackWhereHardLinksCannotBeMade: where the store's filesystem
// refuses a hard link, a claim is renamed back under a free name and dropped
// where a later note holds the name, which stands.
func TestAClaimIsPutBackWhereHardLinksCannotBeMade(t *testing.T) {
	handBackNoteLink = func(_ *os.Root, oldname, newname string) error {
		return &os.LinkError{Op: "link", Old: oldname, New: newname, Err: syscall.ENOTSUP}
	}
	t.Cleanup(func() { handBackNoteLink = (*os.Root).Link })
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	name := secondIssue + ".json"
	claimed := noteClaimOf(secondIssue, time.Now())
	write := func(rel, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(rel string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	write(claimed, "the claimed note")
	if put, err := putBackNoteClaim(root, claimed, name); err != nil || !put {
		t.Fatalf("the claim is renamed back under the free name: %v %v", put, err)
	}
	if got := read(name); got != "the claimed note" {
		t.Fatalf("the name holds the claimed note: %q", got)
	}
	write(claimed, "the claimed note")
	write(name, "the later note")
	if put, err := putBackNoteClaim(root, claimed, name); err != nil || put {
		t.Fatalf("the claim is dropped under a taken name: %v %v", put, err)
	}
	if got := read(name); got != "the later note" {
		t.Fatalf("the later note stands: %q", got)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Fatalf("no claim is left: %v %v", entries, err)
	}
}

// TestAStaleClaimDatedAheadGoesAfterOneDatedInThePast: of two stale claims of
// one note, one dated more than a day ahead and one dated over an hour ago,
// the one dated in the past is put back, though the date ahead is the later,
// and the one dated ahead is dropped.
func TestAStaleClaimDatedAheadGoesAfterOneDatedInThePast(t *testing.T) {
	repo, _, home, origin := notesRepo(t)
	write := func(reason string) {
		t.Helper()
		if _, err := noteHandBack(repo.Root(), secondIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: reason}, nil, origin, noteClock); err != nil {
			t.Fatal(err)
		}
	}
	write("the reason claimed ahead")
	ahead, _ := leftClaim(t, home, repo, secondIssue, time.Now().Add(48*time.Hour))
	write("the reason claimed in the past")
	past, _ := leftClaim(t, home, repo, secondIssue, time.Now().Add(-2*time.Hour))
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 || notes[0].Reason != "the reason claimed in the past" {
		t.Fatalf("the claim dated in the past is put back: %+v %v", notes, left)
	}
	for _, p := range []string{ahead, past} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("no claim is left: %s %v", filepath.Base(p), err)
		}
	}
}

// stoppedLaneRun is a run whose one lane was handed back as kind with reason,
// its last refusal ref (nil for none), and whose pull request was pr.
func stoppedLaneRun(runID, kind, reason string, ref *LaneRefused, pr int) State {
	hb := HandBack{Kind: kind, Reason: reason, At: noteClock,
		Home: "a person: the issue stays open, and the lane's run " + runID + " keeps its worktree and branch until `abcd implement step --run " +
			runID + " --discard lane-1` discards them"}
	return State{RunID: runID, Lanes: []Lane{{ID: "lane-1", Stage: StageHandedBack, HandBack: &hb, Refused: ref, PR: pr}}}
}

// TestEveryKindADriveHandsBackIsANoteFoldedIntoItsRecord
// (iss-2612100701545475; dcn-2612100722567241): a drive that keeps its records
// outside the checkout hands back one issue of each kind, a judgement's trust
// rule, a lane's user moment, a stuck lane and a closed one; each is kept as a
// note in the account's store and nothing is written in the checkout. The
// stuck and closed notes carry the stage the lane stopped at, the refusal in
// the drive's own words and the run. A person's next drain takes every note
// in: the trust rule's question as decision_needed:, the user moment unpromoted
// with what to look at as handed_back: and no marker, and each lane's stage,
// refusal and the run's log command as handed_back:.
func TestEveryKindADriveHandsBackIsANoteFoldedIntoItsRecord(t *testing.T) {
	repo, _, home, _ := notesRepo(t)
	const stuckIssue, closedIssue = "iss-2612100000000001", "iss-2612100000000002"
	const stuckRun, closedRun = "run-2612100000000011", "run-2612100000000012"
	fileIssueAt(t, repo, stuckIssue, capture.SeverityMinor, capture.Category("bug"), issueRemedy, "AGENTS.md:3")
	fileIssueAt(t, repo, closedIssue, capture.SeverityMinor, capture.Category("bug"), issueRemedy, "AGENTS.md:3")
	pushed(t, repo, "two more issues")
	origin := originNow(t, repo)
	before := checkoutSnapshot(t, repo.Root())

	refusal := "its preflight failed: exit 2 in go vet"
	stuck := stoppedLaneRun(stuckRun, HandBackStuck, "its step was refused the same way 3 times in a row at validate: "+refusal,
		&LaneRefused{Stage: "validate", Check: "preflight", Reason: refusal, Count: 3, Since: noteClock.Add(-time.Hour), Last: noteClock}, 0)
	closed := stoppedLaneRun(closedRun, HandBackClosed, "pull request #7 was closed without merging", nil, 7)
	hr := handBackRouter{outside: true}
	for _, c := range []struct {
		issue, from string
		hb          HandBack
		run         *State
	}{
		{secondIssue, DrainFromJudgement, HandBack{Kind: HandBackTrustRule, Reason: "may the page name a token?"}, nil},
		{eligibleIssue, "lane", HandBack{Kind: HandBackUserVisible, Reason: "the page gains a flag a person sees"}, &State{RunID: "run-2612100000000010"}},
		{stuckIssue, "lane", *stuck.Lanes[0].HandBack, &stuck},
		{closedIssue, "lane", *closed.Lanes[0].HandBack, &closed},
	} {
		r, err := hr.route(repo.Root(), c.issue, c.from, c.hb, c.run, origin, noteClock)
		if err != nil {
			t.Fatalf("routing %s's %s hand-back: %v", c.issue, c.hb.Kind, err)
		}
		if r.Route != RouteHome || r.Wrote != handBackNoteWrote {
			t.Fatalf("%s's %s hand-back is kept as a note and routed home: %+v", c.issue, c.hb.Kind, r)
		}
	}
	if after := checkoutSnapshot(t, repo.Root()); after != before {
		t.Fatalf("a note wrote in the checkout:\nbefore %s\nafter %s", before, after)
	}

	m := noteFields(t, notePathOf(t, home, repo, stuckIssue))
	if m["kind"] != HandBackStuck || m["stage"] != "validate (preflight)" || m["run"] != stuckRun ||
		!strings.Contains(m["reason"].(string), "it was stopped at its preflight 3 times in a row at validate") ||
		!strings.Contains(m["reason"].(string), "exit 2 in go vet") {
		t.Fatalf("the stuck lane's note carries its stage, its refusal in the drive's words and its run: %v", m)
	}
	m = noteFields(t, notePathOf(t, home, repo, closedIssue))
	if m["kind"] != HandBackClosed || m["stage"] != string(StageLand) || m["run"] != closedRun ||
		!strings.Contains(m["reason"].(string), "pull request #7 was closed without merging") {
		t.Fatalf("the closed lane's note carries its stage, its reason and its run: %v", m)
	}
	for _, id := range []string{secondIssue, eligibleIssue} {
		if m := noteFields(t, notePathOf(t, home, repo, id)); m["stage"] != nil || m["run"] != nil {
			t.Fatalf("%s's note names a stage or a run, which only a stopped lane's does: %v", id, m)
		}
	}

	notes, left := readHandBackNotes(repo.Root())
	if len(left) != 0 || len(notes) != 4 {
		t.Fatalf("the four notes are read back: %+v %q", notes, left)
	}
	taken, kept, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 0 || len(taken) != 4 {
		t.Fatalf("every note is taken in: taken %+v kept %+v", taken, kept)
	}
	for _, id := range []string{secondIssue, eligibleIssue, stuckIssue, closedIssue} {
		if _, err := os.Lstat(notePathOf(t, home, repo, id)); !os.IsNotExist(err) {
			t.Fatalf("%s's note taken in is removed: %v", id, err)
		}
	}

	if iss := openIssueOf(t, repo.Root(), secondIssue); iss.DecisionNeeded != "may the page name a token?" || iss.HandedBack != "" {
		t.Fatalf("the judgement's record holds its question as decision_needed: alone: %+v", iss)
	}
	if iss := openIssueOf(t, repo.Root(), eligibleIssue); iss.DecisionNeeded != "" || len(iss.RelatedIntents) != 0 ||
		!strings.Contains(iss.HandedBack, "the page gains a flag a person sees") {
		t.Fatalf("the user moment's record says what to look at, unpromoted and with no marker: %+v", iss)
	}
	iss := openIssueOf(t, repo.Root(), stuckIssue)
	for _, want := range []string{"stuck", "validate (preflight)", "it was stopped at its preflight 3 times in a row", "exit 2 in go vet", "abcd implement status --run " + stuckRun} {
		if !strings.Contains(iss.HandedBack, want) {
			t.Errorf("the stuck lane's record does not say %q: %q", want, iss.HandedBack)
		}
	}
	if iss.DecisionNeeded != "" || len(iss.RelatedIntents) != 0 {
		t.Errorf("the stuck lane's record gains only its handed_back: %+v", iss)
	}
	iss = openIssueOf(t, repo.Root(), closedIssue)
	for _, want := range []string{"closed", "at land", "pull request #7 was closed without merging", "abcd implement status --run " + closedRun} {
		if !strings.Contains(iss.HandedBack, want) {
			t.Errorf("the closed lane's record does not say %q: %q", want, iss.HandedBack)
		}
	}
	if iss.DecisionNeeded != "" || len(iss.RelatedIntents) != 0 {
		t.Errorf("the closed lane's record gains only its handed_back: %+v", iss)
	}
}

// TestAStoppedLanesNoteNamesItsRun: a stuck or closed lane's note without the
// run it was handed back in, or naming a stage or a run on a kind that names
// neither, is left and named, and nothing is written for it.
func TestAStoppedLanesNoteNamesItsRun(t *testing.T) {
	repo, bare, _, origin := notesRepo(t)
	note := func(kind, stage, run string) string {
		data, err := json.Marshal(map[string]any{"version": handBackNoteVersion, "issue": secondIssue, "kind": kind, "reason": "a reason",
			"stage": stage, "run": run, "from": "lane", "judged_blob": originBlob(t, bare, secondIssue), "origin_commit": origin.Commit, "at": noteClock})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, c := range []struct{ name, content, why string }{
		{"a stuck note with no run", note(HandBackStuck, "validate", ""), "names no run"},
		{"a closed note naming a path for its run", note(HandBackClosed, "land", "../../x"), "names no run"},
		{"a user moment naming a run", note(HandBackUserVisible, "", "run-2612100000000011"), "only a stuck or closed lane's note"},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			dir := storeDir(t, home, repo)
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, secondIssue+".json"), []byte(c.content), 0o600); err != nil {
				t.Fatal(err)
			}
			notes, left := readHandBackNotes(repo.Root())
			if len(notes) != 0 || len(left) != 1 || !strings.Contains(left[0], c.why) {
				t.Fatalf("the note is left and named: notes %+v left %q", notes, left)
			}
		})
	}
}

// TestAVersionOneNoteIsStillTakenIn: a note an earlier abcd wrote, of version
// 1, is read and taken in as before.
func TestAVersionOneNoteIsStillTakenIn(t *testing.T) {
	repo, bare, home, origin := notesRepo(t)
	data, err := json.Marshal(map[string]any{"version": 1, "issue": secondIssue, "kind": HandBackTrustRule, "reason": "may it?", "question": "may it?",
		"from": "lane", "judged_blob": originBlob(t, bare, secondIssue), "origin_commit": origin.Commit, "at": noteClock})
	if err != nil {
		t.Fatal(err)
	}
	dir := storeDir(t, home, repo)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, secondIssue+".json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	notes, left := readHandBackNotes(repo.Root())
	if len(notes) != 1 || len(left) != 0 {
		t.Fatalf("the version 1 note is read: %+v %q", notes, left)
	}
	if _, _, err := takeInHandBackNotes(repo.Root(), notes, origin, noteClock); err != nil {
		t.Fatal(err)
	}
	if iss := openIssueOf(t, repo.Root(), secondIssue); iss.DecisionNeeded != "may it?" {
		t.Fatalf("the version 1 note is taken in: %+v", iss)
	}
}
