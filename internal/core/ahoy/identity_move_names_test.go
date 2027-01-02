package ahoy

import (
	"encoding/json"
	"os"
	"path/filepath"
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
