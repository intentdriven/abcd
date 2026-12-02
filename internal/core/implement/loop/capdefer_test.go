package loop

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/gittest"
)

// The fix-round cap's ruling of 2 December 2026 (iss-2612021201375528): five
// rounds when nothing sets the cap, and at the cap a lane is handed back only
// while a security finding or a major or critical one stands; otherwise each
// finding left, minor or nitpick, is filed as an open issue and the lane lands.

// capReviewerModel is the model a cap test's reviewer names: one the records
// commit can disclose, and not the fixtures' writer.
const capReviewerModel = "claude-sonnet-9"

// capReturn is a ruthless reviewer's return naming capReviewerModel, with
// findings under its Findings heading.
func capReturn(verdict, findings string) string {
	return ReviewerModelPrefix + " " + capReviewerModel + "\n\n### Analysis\n\nRead the lane's diff.\n\n### Findings\n\n" + findings +
		"\n### Verdict\n\n- **" + verdict + "** — as stated.\n"
}

// minorFinding is a finding bullet at one.txt:1 tagged minor, with its remedy.
const minorFinding = "- **one.txt:1** [minor] — the line ends without a newline.\n" +
	"  - *Failure scenario:* a reader concatenating files joins two lines.\n" +
	"  - *Remedy:* end the file with a newline.\n"

// TestTheBundledFixRoundCapIsFive is the ruling's default: a run on nothing
// set takes five fix rounds before the cap is judged.
func TestTheBundledFixRoundCapIsFive(t *testing.T) {
	if BundledFixRounds != 5 {
		t.Fatalf("the bundled fix-round cap is 5, not %d", BundledFixRounds)
	}
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	res, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := ReadState(repo.Root(), res.RunID)
	if f := st.Pace.FixRounds; f.Value != 5 || f.Layer != "bundled" {
		t.Fatalf("a run on nothing set holds its lanes to 5 fix rounds: %+v", f)
	}
}

// atTheCap starts a run on itd-10 with no fix round allowed and implements its
// lane, so its first round that does not pass is judged at the cap.
func atTheCap(t *testing.T) (*gittest.Repo, string, Stages) {
	t.Helper()
	repo := briefRepo(t, agentsMarked)
	start, err := Start(repo.Root(), "itd-10", Options{FixRounds: strp("0")})
	if err != nil {
		t.Fatal(err)
	}
	implemented(t, repo, start.RunID, DefaultStages(), "one.txt")
	return repo, start.RunID, DefaultStages()
}

// TestAtTheCapARoundLeavingOnlyMinorFindingsGoesToItsLanding: a ruthless
// reviewer whose every finding is tagged minor or nitpick does not hand the
// lane back at the cap; the lane goes to its landing, naming the findings it
// will file, and no fix brief is written.
func TestAtTheCapARoundLeavingOnlyMinorFindingsGoesToItsLanding(t *testing.T) {
	repo, id, stages := atTheCap(t)
	handBack(t, repo, id, stages, RoleRuthless, capReturn("FIX FIRST", minorFinding+
		"- **one.txt:2** [nitpick] — a word is misspelt.\n"))
	passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HandBack != nil || res.Awaiting != nil {
		t.Fatalf("a round leaving only minor findings at the cap neither hands the lane back nor starts a fix round: %+v", res)
	}
	l := currentLane(t, repo, id)
	if l.Stage != StageLand || l.HandBack != nil {
		t.Fatalf("the lane goes to its landing: %+v", l)
	}
	st, _ := ReadState(repo.Root(), id)
	var record strings.Builder
	for _, e := range st.Record {
		record.WriteString(e.Note + "\n")
	}
	for _, want := range []string{"minor or nitpick", "2 findings", "open issues"} {
		if !strings.Contains(record.String(), want) {
			t.Fatalf("the run record says why the lane lands and what it files (%q):\n%s", want, record.String())
		}
	}
	if _, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, l.ID, "validate", "round-1", FixDirName)); !os.IsNotExist(err) {
		t.Fatalf("no fix brief is written past the cap: %v", err)
	}
}

// TestAtTheCapASecurityOrMajorFindingHandsTheLaneBack: at the cap, a security
// reviewer that did not pass, a finding tagged major or critical, an untagged
// finding and a return that locates nothing each hand the lane back as before.
func TestAtTheCapASecurityOrMajorFindingHandsTheLaneBack(t *testing.T) {
	for name, tc := range map[string]struct{ ruthless, security string }{
		"security":  {capReturn("SHIP", ""), capReturn("BLOCK", minorFinding)},
		"major":     {capReturn("FIX FIRST", minorFinding+"- **one.txt:3** [major] — the file is truncated.\n"), ""},
		"critical":  {capReturn("FIX FIRST", "- **one.txt:3** [critical] — the file is lost.\n"), ""},
		"untagged":  {capReturn("FIX FIRST", "- **one.txt:3** — the file is truncated.\n"), ""},
		"unlocated": {capReturn("FIX FIRST", "- the file is truncated somewhere.\n"), ""},
		"unheld":    {capReturn("FIX FIRST", "- **gone.txt:3** [minor] — a file no tree holds.\n"), ""},
	} {
		t.Run(name, func(t *testing.T) {
			repo, id, stages := atTheCap(t)
			handBack(t, repo, id, stages, RoleRuthless, tc.ruthless)
			if tc.security != "" {
				handBack(t, repo, id, stages, RoleSecurity, tc.security)
				passRound(t, repo, id, stages, RoleAuditor)
			} else {
				passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
			}
			res, err := advance(repo.Root(), id, stages, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if res.HandBack == nil || res.Stage != StageHandedBack || res.HandBack.Verdict != VerdictUnachievable {
				t.Fatalf("the lane is handed back at the cap: %+v", res)
			}
		})
	}
}

// TestTheReviewerBriefAsksForEachFindingsSeverity: the ruthless reviewer's
// brief asks for the severity tag and the remedy the cap reads.
func TestTheReviewerBriefAsksForEachFindingsSeverity(t *testing.T) {
	repo, id, stages := atTheCap(t)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil || res.Awaiting == nil || res.Awaiting.Role != RoleRuthless {
		t.Fatalf("want the ruthless reviewer handed out: %+v %v", res, err)
	}
	brief, err := os.ReadFile(filepath.Join(repo.Root(), filepath.FromSlash(res.Awaiting.Brief)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(brief), findingSeverityLine) {
		t.Fatalf("the ruthless reviewer's brief asks for each finding's severity and remedy:\n%s", brief)
	}
}

// TestALandingAtTheCapFilesEachFindingAsAnOpenIssue: the landing of a lane
// that reached it at the cap files each finding left as an open issue in its
// records commit, through the ledger's capture: found at the finding's
// location, with its severity and remedy, naming the lane, the run, the round
// and the head it judged; the commit discloses the reviewer whose words the
// records carry, and the pull request's body says what was filed.
func TestALandingAtTheCapFilesEachFindingAsAnOpenIssue(t *testing.T) {
	f := newLandFixture(t, queueRuleset("MERGE"))
	repo, id := f.repo, f.runID
	// No fix round allowed: the first round that does not pass is at the cap.
	path := filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(id)))
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	st.Pace.FixRounds = PaceValue{Value: 0, Layer: "flag", Origin: "--fix-rounds 0"}
	out, _ := json.Marshal(st)
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}

	stepTo(t, repo, id, f.stages, StageImplement)
	if res, err := advance(repo.Root(), id, f.stages, Options{}); err != nil || res.Awaiting == nil {
		t.Fatalf("the implement stage awaits an implementer: %+v %v", res, err)
	}
	l := currentLane(t, repo, id)
	dir := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, l.ID)
	sha := laneCommit(t, repo, l, "one.txt")
	rc := goodReceipt(t, id, l, dir, sha)
	receipt := writeReceipt(t, dir, map[string]any{
		"schema_version": rc.SchemaVersion, "run_id": rc.RunID, "lane": rc.Lane, "branch": rc.Branch,
		"commits": rc.Commits, "definition_of_done": rc.DefinitionOfDone, "report": rc.Report, "model": f.model,
	})
	if _, err := Receipt(repo.Root(), id, receipt, f.stages, Options{}); err != nil {
		t.Fatalf("the receipt verifies: %v", err)
	}
	handBack(t, repo, id, f.stages, RoleRuthless, capReturn("FIX FIRST", minorFinding))
	passRound(t, repo, id, f.stages, RoleSecurity, RoleAuditor)
	l = stepTo(t, repo, id, f.stages, StageLand)
	judged := l.HeadSHA

	for range 2 {
		if res := f.step(t); res.Stage != StageLand {
			t.Fatalf("a landing step leaves the lane at land: %+v", res)
		}
	}
	l = currentLane(t, repo, id)
	if l.HeadSHA == judged || l.Landing == nil || !l.Landing.RecordsDone {
		t.Fatalf("the landing's records are committed on the lane: %+v", l.Landing)
	}
	files := repo.Git("-C", l.Worktree, "diff-tree", "-r", "--name-status", "--no-renames", judged, l.HeadSHA)
	var filed []string
	for _, ln := range strings.Split(files, "\n") {
		if p, ok := strings.CutPrefix(ln, "A\t.abcd/work/issues/open/"); ok {
			filed = append(filed, p)
		}
	}
	if len(filed) != 1 {
		t.Fatalf("the records commit files the one finding left as an open issue:\n%s", files)
	}
	record := repo.Git("-C", l.Worktree, "show", l.HeadSHA+":.abcd/work/issues/open/"+filed[0])
	for _, field := range []string{`(?m)^severity: "?minor"?$`, `(?m)^found_at: "?one\.txt:1"?$`, `(?m)^remedy: "?end the file with a newline\.?"?$`} {
		if !regexp.MustCompile(field).MatchString(record) {
			t.Fatalf("the filed record's frontmatter matches %s:\n%s", field, record)
		}
	}
	for _, want := range []string{"the line ends without a newline",
		l.ID, id, "round 1", judged} {
		if !strings.Contains(record, want) {
			t.Fatalf("the filed record carries %q:\n%s", want, record)
		}
	}
	msg := repo.Git("-C", l.Worktree, "log", "-1", "--format=%B", l.HeadSHA)
	for _, want := range []string{"Assisted-by: Claude:" + capReviewerModel, "Assisted-by: Claude:" + f.model, "1 finding"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("the records commit says what it filed and discloses the reviewer (%q):\n%s", want, msg)
		}
	}
}
