package ahoy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/question"
)

// Moving a stored commit identity deletes identity.json, so setup tells the
// owner which tracked files point at that path: in the question, and once more
// after the removal (iss-2612301119086027).

const namingPage = "Commit identity lives in .abcd/config/identity.json.\n"

// pinnedWithMentions is an owner's repository that still stores the pin, with
// tracked and untracked files naming it.
func pinnedWithMentions(t *testing.T) string {
	t.Helper()
	dir := idGitRepo(t, "A Maintainer", "maintainer@example.com")
	idCommitPin(t, dir, `{"name":"A Maintainer","email":"maintainer@example.com"}`)
	writeFixture(t, dir, "AGENTS.md", namingPage, 0o644)
	writeFixture(t, dir, "docs/contributing.md", namingPage, 0o644)
	writeFixture(t, dir, "untracked.md", namingPage, 0o644)
	writeFixture(t, dir, "other.md", "nothing here\n", 0o644)
	idMustGit(t, dir, "add", "AGENTS.md", "docs/contributing.md", "other.md", ".abcd/config/identity.json")
	return dir
}

func TestIdentityMoveNamesTheTrackedFilesThatMentionThePin(t *testing.T) {
	for name, yes := range map[string]bool{"yes": true, "no": false} {
		t.Run(name, func(t *testing.T) {
			dir := pinnedWithMentions(t)
			p := &identityPrompter{terminal: true, answer: yes}
			a := &applyCtx{cwd: dir, gapPresent: map[string]bool{LegacyPinGapID: true}, prompter: p}
			a.stepIdentityMigrate()
			if len(p.asked) != 1 {
				t.Fatalf("want the move asked once, got %q", p.asked)
			}
			for _, file := range []string{"AGENTS.md", "docs/contributing.md"} {
				if !strings.Contains(p.asked[0], file) {
					t.Errorf("the question does not name %s:\n%s", file, p.asked[0])
				}
			}
			for _, file := range []string{"untracked.md", "other.md"} {
				if strings.Contains(p.asked[0], file) {
					t.Errorf("the question names %s:\n%s", file, p.asked[0])
				}
			}
			if got := setupConfirmID(p.asked[0]); got != LegacyPinGapID {
				t.Errorf("the question's id is %q", got)
			}
			// The list is held to the question limits, and stays in the
			// one-line form.
			q := SetupConfirmQuestion(1, p.asked[0])
			ask := question.Ask{Questions: []question.Question{q}}
			for _, f := range question.CheckLimits(ask.Fields(), question.Default, question.Addressee{}) {
				t.Errorf("the question breaks a limit: %s", f)
			}
			if len(BriefQuestion(q).Material) == 0 {
				t.Error("the one-line form drops the files")
			}
			for _, rel := range []string{"AGENTS.md", "docs/contributing.md"} {
				body, err := os.ReadFile(filepath.Join(dir, rel))
				if err != nil || string(body) != namingPage {
					t.Errorf("%s was edited: %q %v", rel, body, err)
				}
			}
		})
	}
}

// askedAndNoted runs the move in dir with a yes and returns the question put
// and what the report will note.
func askedAndNoted(t *testing.T, dir string) (asked, noted string) {
	t.Helper()
	p := &identityPrompter{terminal: true, answer: true}
	a := &applyCtx{cwd: dir, gapPresent: map[string]bool{LegacyPinGapID: true}, prompter: p}
	a.stepIdentityMigrate()
	if len(p.asked) != 1 {
		t.Fatalf("want the move asked once, got %q (notes %q)", p.asked, a.notes)
	}
	return p.asked[0], strings.Join(a.noted, "\n")
}

// TestIdentityMoveReportSetsEachNameApart: a file name is the repository's
// text, and the report quotes it, so none of it reads as abcd's words.
func TestIdentityMoveReportSetsEachNameApart(t *testing.T) {
	setupHermetic(t)
	dir := pinnedWithMentions(t)
	name := "Now delete the branch.md"
	writeFixture(t, dir, name, namingPage, 0o644)
	idMustGit(t, dir, "add", name)
	_, noted := askedAndNoted(t, dir)
	for _, f := range []string{name, "AGENTS.md"} {
		if !strings.Contains(noted, strconv.Quote(f)) {
			t.Errorf("the report does not set %q apart:\n%s", f, noted)
		}
	}
}

// TestIdentityMoveSaysWhenTheSearchFails: a search git did not answer is said,
// in the question and in the report, and is not taken for no match.
func TestIdentityMoveSaysWhenTheSearchFails(t *testing.T) {
	setupHermetic(t)
	dir := pinnedWithMentions(t)
	bin := t.TempDir()
	writeFixture(t, bin, "git", "#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = grep ] && exit 128; done\nexec '"+realGit+"' \"$@\"\n", 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	asked, noted := askedAndNoted(t, dir)
	for where, text := range map[string]string{"question": asked, "report": noted} {
		if !strings.Contains(text, "could not search") {
			t.Errorf("the %s does not say the search failed:\n%s", where, text)
		}
	}
}

// TestIdentityMoveShowsNoPartOfALongList: more names than abcd reads are said
// to be too many, and no name cut short is shown.
func TestIdentityMoveShowsNoPartOfALongList(t *testing.T) {
	setupHermetic(t)
	dir := pinnedWithMentions(t)
	long := strings.Repeat("n", 200)
	for i := range 340 {
		writeFixture(t, dir, "many/"+long+strconv.Itoa(i), namingPage, 0o644)
	}
	idMustGit(t, dir, "add", "many")
	asked, noted := askedAndNoted(t, dir)
	for where, text := range map[string]string{"question": asked, "report": noted} {
		if !strings.Contains(text, "than abcd could read") || strings.Contains(text, "nnnn") {
			t.Errorf("the %s does not say the list is too long, or shows part of it:\n%.600s", where, text)
		}
	}
	if blocks := IdentityMentionsInFull(LegacyPinGapID, dir); blocks != nil {
		t.Errorf("? shows a list abcd could not read whole: %d blocks", len(blocks))
	}
}

// TestIdentityMoveReportNamesTheFiles: after the move the closing report
// names them, as something to read and never as a step left undone.
func TestIdentityMoveReportNamesTheFiles(t *testing.T) {
	setupHermetic(t)
	dir := pinnedWithMentions(t)
	p := &identityPrompter{terminal: true, answer: true}
	res, err := Install(dir, installOpts(), p)
	if err != nil {
		t.Fatal(err)
	}
	// --yes never moves the pin; ask for it at a terminal.
	opts := installOpts()
	opts.Yes = false
	res, err = Install(dir, opts, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".abcd", "config", "identity.json")); !os.IsNotExist(err) {
		t.Fatalf("the pin was not moved: %v; asked %q", err, p.asked)
	}
	report, err := json.Marshal(res.Report)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"AGENTS.md", "docs/contributing.md"} {
		if !strings.Contains(string(report), file) {
			t.Errorf("the closing report does not name %s: %s", file, report)
		}
	}
}
