package loop

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/core/capture"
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
	f, judged := capLandingAt(t, minorFinding)
	repo, id := f.repo, f.runID

	for range 2 {
		if res := f.step(t); res.Stage != StageLand {
			t.Fatalf("a landing step leaves the lane at land: %+v", res)
		}
	}
	l := currentLane(t, repo, id)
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

// capLandingAt drives a land fixture with no fix round allowed through its
// implementer and a round whose ruthless reviewer returns FIX FIRST with
// findings, to the first step of its landing, and returns the head judged.
func capLandingAt(t *testing.T, findings string) (*landFixture, string) {
	t.Helper()
	return capLandingIn(t, newLandFixture(t, queueRuleset("MERGE")), findings)
}

// capLandingIn is capLandingAt on the land fixture f.
func capLandingIn(t *testing.T, f *landFixture, findings string) (*landFixture, string) {
	t.Helper()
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
	handBack(t, repo, id, f.stages, RoleRuthless, capReturn("FIX FIRST", findings))
	passRound(t, repo, id, f.stages, RoleSecurity, RoleAuditor)
	l = stepTo(t, repo, id, f.stages, StageLand)
	return f, l.HeadSHA

}

// handedBackAtTheCap judges a round at the cap whose ruthless reviewer returns
// FIX FIRST with findings while the other reviewers pass, and fails unless the
// lane is handed back.
func handedBackAtTheCap(t *testing.T, findings string) (*gittest.Repo, string) {
	t.Helper()
	repo, id, stages := atTheCap(t)
	handBack(t, repo, id, stages, RoleRuthless, capReturn("FIX FIRST", findings))
	passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HandBack == nil || res.Stage != StageHandedBack || res.HandBack.Verdict != VerdictUnachievable {
		t.Fatalf("the lane is handed back at the cap: %+v", res)
	}
	return repo, id
}

// TestAtTheCapAFindingBulletTheCapCannotReadHoldsTheLane: beside a minor
// finding the cap reads, a finding bullet it cannot read (one with no
// location, its tag first, a directory, a file with no line, indented under
// nothing, or hidden by a fence left open) holds the lane as a major finding
// would, rather than being passed over.
func TestAtTheCapAFindingBulletTheCapCannotReadHoldsTheLane(t *testing.T) {
	for name, extra := range map[string]string{
		"no location":                       "- [critical] nothing calls the new check.\n",
		"tag first":                         "- [major] **one.txt:3** — the file is truncated.\n",
		"directory":                         "- **internal/x/** [critical] — the verb is never wired.\n",
		"no line":                           "- **one.txt** [critical] — the file is truncated.\n",
		"indented":                          "\n  - **one.txt:3** [critical] — the file is truncated.\n",
		"indented tag":                      "  - [critical] the file is truncated.\n",
		"indented heading":                  "- **one.txt:2** [minor] — the comment is stale:\n  # the old comment\n- **one.txt:3** [critical] — the write is lost on error.\n",
		"plain location after a heading":    "- **one.txt:2** [minor] — x.\n# the old comment\n- one.txt:3 [critical] — the write is lost on error.\n",
		"backtick location after a heading": "- **one.txt:2** [minor] — x.\n# the old comment\n- `one.txt:3` [critical] — the write is lost on error.\n",
		"column-0 heading":                  "- **one.txt:2** [minor] — the comment is stale:\n# the old comment\n- **one.txt:3** [critical] — the write is lost on error.\n",
		"hidden plain bullet":               "- **one.txt:2** [nitpick] — x.\n```\nquoted\n- nothing calls the new check.\n```go\nz\n```\n",
		"indented tag line":                 "- **one.txt:2** [minor] — a word.\n  [critical] the file is lost too.\n",
		"paragraph":                         "\nThe file is also truncated.\n",
		"sub-heading":                       "#### One more\n",
		"continued tag":                     "- **one.txt:2** [minor] — a word\n[critical] the file is lost.\n",
		"refenced nested":                   "- **one.txt:2** [nitpick] — x.\n  ```\n  quoted\n- **one.txt:3** [critical] — the file is lost.\n  ```go\n  z\n  ```\n",
		"refenced top":                      "- **one.txt:2** [nitpick] — x.\n```\nquoted\n- **one.txt:3** [critical] — the file is lost.\n```go\nz\n```\n",
		"open fence":                        "- **one.txt:2** [nitpick] — a word.\n  ```\n  quoted\n- **one.txt:3** [critical] — the file is truncated.\n",
	} {
		t.Run(name, func(t *testing.T) { handedBackAtTheCap(t, minorFinding+extra) })
	}
}

// TestAtTheCapTheWorstSeverityAtALocationHoldsTheLane: two findings at one
// location are each read, and the worse of their tags decides, in either
// order.
func TestAtTheCapTheWorstSeverityAtALocationHoldsTheLane(t *testing.T) {
	for name, findings := range map[string]string{
		"minor then critical": minorFinding + "- **one.txt:1** [critical] — the file is lost.\n",
		"nitpick then major":  "- **one.txt:1** [nitpick] — a word.\n- **one.txt:1** [major] — the file is truncated.\n",
		"untagged after":      minorFinding + "- **one.txt:1** — the file is truncated.\n",
	} {
		t.Run(name, func(t *testing.T) { handedBackAtTheCap(t, findings) })
	}
}

// TestAtTheCapARuthlessFindingOnSecurityHoldsTheLane: a ruthless reviewer's
// finding tagged security, or worded on security in its bullet or a line
// under it, holds the lane as a security reviewer that did not pass does, and
// the hand-back names neither the finding nor its place.
func TestAtTheCapARuthlessFindingOnSecurityHoldsTheLane(t *testing.T) {
	cases := map[string]string{
		"tagged":       "- **one.txt:1** [security] — see the analysis.\n",
		"nested words": "- **one.txt:1** [minor] — see below.\n  - *Failure scenario:* a credential reaches the log.\n",
		"wrapped line": "- **one.txt:1** [minor] — the name is joined unchecked,\nso a crafted one is a traversal out of the root.\n",
	}
	for _, word := range []string{"security", "vulnerab", "injection", "traversal", "secret", "credential", "token", "privilege", "bypass", "CWE",
		"attacker", "exploit", "leak", "symlink", "untrusted", "sanitiz", "escape", "overflow", "password", "auth",
		"authentication", "authorization", "unauthenticated", "unauthorized", "bypassed", "leaked", "leaking", "privileged", "unprivileged",
		"injected", "symlinked", "escapes", "unescaped", "unsanitized",
		"access_token", "auth_token", "api_secret", "user_password", "accessToken", "oauth"} {
		cases["word "+word] = fmt.Sprintf("- **one.txt:1** [minor] — the line reads %s here.\n", strings.ToUpper(word[:1])+word[1:])
	}
	for name, findings := range cases {
		t.Run(name, func(t *testing.T) {
			repo, id := handedBackAtTheCap(t, findings)
			st, _ := ReadState(repo.Root(), id)
			for _, e := range st.Record {
				if strings.Contains(e.Note, "one.txt") && strings.Contains(e.Note, "security") {
					t.Fatalf("the hand-back's note names the place of a finding on security: %s", e.Note)
				}
			}
		})
	}
}

// TestAtTheCapAFindingCitingNoRecordHoldsTheLane: a finding whose words cite
// a record id the lane's tree does not hold would be refused by record-lint
// once filed, so it holds the lane at the cap instead.
func TestAtTheCapAFindingCitingNoRecordHoldsTheLane(t *testing.T) {
	handedBackAtTheCap(t, "- **one.txt:1** [minor] — the line repeats iss-1.\n  - *Remedy:* drop it.\n")
}

// capSynced is a sync fixture whose lane went to its landing at the cap and
// whose landing's sync merged a moved default branch, the fresh round over the
// merge head yet to be judged, and the head the cap round judged.
type capSynced struct {
	*landFixture
	judged string
}

// capSyncFixture walks a sync fixture with no fix round allowed through a cap
// round leaving one minor finding, to its landing's sync over a moved default
// branch.
func capSyncFixture(t *testing.T) capSynced {
	t.Helper()
	f := syncFixture(t)
	repo := f.repo
	path := filepath.Join(repo.Root(), filepath.FromSlash(StateRelPath(f.runID)))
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
	stepTo(t, repo, f.runID, f.stages, StageImplement)
	if res, err := advance(repo.Root(), f.runID, f.stages, Options{}); err != nil || res.Awaiting == nil {
		t.Fatalf("the implement stage awaits an implementer: %+v %v", res, err)
	}
	l := currentLane(t, repo, f.runID)
	dir := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), f.runID, l.ID)
	sha := commitIn(t, repo, l, "fix.txt")
	rc := goodReceipt(t, f.runID, l, dir, sha)
	rc.Model = "claude-mythos-5"
	rc.Resolves = []Resolution{{Issue: f.issue, Commit: sha, Note: "the page names the flag", Impact: "fix",
		Grounds: "pursued: the page names the flag; shown wrong if it still does not"}}
	if _, err := Receipt(repo.Root(), f.runID, writeReceipt(t, dir, rc), f.stages, Options{}); err != nil {
		t.Fatal(err)
	}
	handBack(t, repo, f.runID, f.stages, RoleRuthless, capReturn("FIX FIRST", "- **fix.txt:1** [minor] — the line ends without a newline.\n  - *Remedy:* end the file with a newline.\n"))
	passRound(t, repo, f.runID, f.stages, RoleSecurity)
	judged := stepTo(t, repo, f.runID, f.stages, StageLand).HeadSHA
	f.moveMain(t, "another account's file\n", "other.txt")

	f.step(t)
	if l := currentLane(t, repo, f.runID); l.Stage != StageValidate || len(l.Syncs) != 1 {
		t.Fatalf("the sync merges the default branch and sends the lane to a fresh round: %+v", l)
	}
	return capSynced{f, judged}
}

// TestAPassingSyncRoundAfterTheCapStillFilesItsFindings: a lane that went to
// its landing at the cap and whose landing's sync merged a moved default
// branch, the fresh round over the merge head passing, still files what the
// cap round left: the sync changed none of the lane's own work.
func TestAPassingSyncRoundAfterTheCapStillFilesItsFindings(t *testing.T) {
	f := capSyncFixture(t)
	repo, judged := f.repo, f.judged
	passRound(t, repo, f.runID, f.stages, RoleRuthless, RoleSecurity)
	l := stepTo(t, repo, f.runID, f.stages, StageLand)
	if r := l.capRound(); r == nil || r.HeadSHA != judged {
		t.Fatalf("the cap round still names what the landing files after a passing sync round: %+v", r)
	}
	for range 3 {
		if l = currentLane(t, repo, f.runID); l.Landing != nil && l.Landing.RecordsDone {
			break
		}
		f.step(t)
	}
	l = currentLane(t, repo, f.runID)
	if l.Landing == nil || !l.Landing.RecordsDone {
		t.Fatalf("the landing's records are committed: %+v", l.Landing)
	}
	files := repo.Git("-C", l.Worktree, "diff-tree", "-r", "--name-status", "--no-renames", "HEAD~1", "HEAD")
	if !strings.Contains(files, "A\t.abcd/work/issues/open/") {
		t.Fatalf("the records commit files the cap round's finding:\n%s", files)
	}
}

// stubCaptureAtCap stands fn in for the cap's capture for the test.
func stubCaptureAtCap(t *testing.T, fn func(capture.CaptureRequest) (capture.CaptureResult, error)) {
	t.Helper()
	was := captureAtCap
	captureAtCap = fn
	t.Cleanup(func() { captureAtCap = was })
}

// TestALandingAtTheCapRecordsWhatTheCaptureSaysOfItsRedaction: what the
// ledger's capture says of a record it filed (spans redacted, a redactor
// running degraded) reaches the run's record rather than being dropped.
func TestALandingAtTheCapRecordsWhatTheCaptureSaysOfItsRedaction(t *testing.T) {
	stubCaptureAtCap(t, func(req capture.CaptureRequest) (capture.CaptureResult, error) {
		res, err := capture.Capture(req)
		res.Redacted, res.Degraded = 1, "the scanner could not be made"
		return res, err
	})
	f, _ := capLandingAt(t, minorFinding)
	for range 2 {
		f.step(t)
	}
	st, _ := ReadState(f.repo.Root(), f.runID)
	var record strings.Builder
	for _, e := range st.Record {
		record.WriteString(e.Note + "\n")
	}
	for _, want := range []string{"redaction degraded: the scanner could not be made", "1 span(s) redacted"} {
		if !strings.Contains(record.String(), want) {
			t.Fatalf("the run's record keeps what the capture said (%q):\n%s", want, record.String())
		}
	}
}

// TestACaptureRefusingForGoodHandsTheLandingBack: a capture refusal that a
// later call would meet again hands the lane back at its landing, taking back
// any record the call filed first and committing nothing; a refusal that may
// pass later leaves the lane at land to be stepped again.
func TestACaptureRefusingForGoodHandsTheLandingBack(t *testing.T) {
	two := minorFinding + "- **one.txt:2** [nitpick] — a word is misspelt.\n"
	t.Run("for good", func(t *testing.T) {
		stubCaptureAtCap(t, func(req capture.CaptureRequest) (capture.CaptureResult, error) {
			if req.FoundAt == "one.txt:2" {
				return capture.CaptureResult{}, fmt.Errorf("%w: a span", capture.ErrRedactionResidual)
			}
			return capture.Capture(req)
		})
		f, judged := capLandingAt(t, two)
		var res StepResult
		for range 2 {
			if res = f.step(t); res.HandBack != nil {
				break
			}
		}
		if res.HandBack == nil || res.Stage != StageHandedBack {
			t.Fatalf("a capture refusing for good hands the landing back: %+v", res)
		}
		l := currentLane(t, f.repo, f.runID)
		if tip := strings.TrimSpace(f.repo.Git("-C", l.Worktree, "rev-parse", "HEAD")); tip != judged {
			t.Fatalf("nothing is committed: %s, judged %s", tip, judged)
		}
		if left := f.repo.Git("-C", l.Worktree, "status", "--porcelain", "--untracked-files=all", "--", ".abcd/work/issues/open"); strings.TrimSpace(left) != "" {
			t.Fatalf("the record filed first is taken back:\n%s", left)
		}
	})
	t.Run("for now", func(t *testing.T) {
		stubCaptureAtCap(t, func(capture.CaptureRequest) (capture.CaptureResult, error) {
			return capture.CaptureResult{}, errors.New("the ledger's lock is held")
		})
		f, _ := capLandingAt(t, two)
		f.step(t)
		if _, err := advance(f.repo.Root(), f.runID, f.stages, Options{}); err == nil {
			t.Fatal("a capture that may pass later refuses the step")
		}
		if l := currentLane(t, f.repo, f.runID); l.Stage != StageLand || l.HandBack != nil {
			t.Fatalf("the lane stays at land to be stepped again: %+v", l)
		}
	})
}

// TestAClosedFenceUnderAFindingLeavesItReadable: evidence quoted in a closed
// fence under a minor finding leaves the return wholly read, while the same
// fence left open does not.
func TestAClosedFenceUnderAFindingLeavesItReadable(t *testing.T) {
	quoted := minorFinding + "  ```go\n  x := 1\n  ```\n- **one.txt:2** [nitpick] — a word.\n"
	found, unread := readCapFindings(capReturn("FIX FIRST", quoted), t.TempDir())
	if unread != "" || len(found) != 2 {
		t.Fatalf("a closed fence hides nothing: %q %+v", unread, found)
	}
	open := minorFinding + "  ```go\n  x := 1\n- **one.txt:2** [critical] — the file is lost.\n"
	if _, unread := readCapFindings(capReturn("FIX FIRST", open), t.TempDir()); unread == "" {
		t.Fatal("a fence left open is read as hiding what follows it")
	}
}

// TestTheCapReadsItsLabelsAndWrappedLines: the FIX-FIRST and NOTES labels a
// ruthless return writes between its findings hold nothing, and a bullet
// wrapped onto a line at column 0 is read as one finding.
func TestTheCapReadsItsLabelsAndWrappedLines(t *testing.T) {
	text := "FIX-FIRST\n\n- **one.txt:1** [minor] — the line ends\nwithout a newline.\n  - *Remedy:* end it.\n\nNOTES\n\n- **one.txt:2** [nitpick] — a word.\n"
	found, unread := readCapFindings(capReturn("FIX FIRST", text), t.TempDir())
	if unread != "" || len(found) != 2 || found[0].severity != "minor" || found[0].remedy != "end it." {
		t.Fatalf("labels hold nothing and a wrapped line is its bullet's: %q %+v", unread, found)
	}
}

// TestACitedRecordResolvesByItsFileName: a finding's citation of an ADR, filed
// under its number alone, names a record; an id no file carries does not.
func TestACitedRecordResolvesByItsFileName(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{".abcd/development/decisions/adrs/2610031751065746-the-worktree-store.md", ".abcd/work/issues/open/iss-2611111111111111-a.md"} {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if id := unresolvedID(root, "see adr-2610031751065746 and iss-2611111111111111"); id != "" {
		t.Fatalf("both ids name a record: %s", id)
	}
	if id := unresolvedID(root, "see adr-2610031751065747"); id != "adr-2610031751065747" {
		t.Fatalf("an ADR no file carries is named: %q", id)
	}
	for _, rel := range []string{".abcd/development/decisions/adrs/0043-inbound-equals-outbound.md", ".abcd/development/brief/04-surfaces/34-build.md"} {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if id := unresolvedID(root, "see adr-43"); id != "" {
		t.Fatalf("an ordinal ADR resolves by its padded file: %s", id)
	}
	if id := unresolvedID(root, "see adr-34"); id != "adr-34" {
		t.Fatalf("an ordinal ADR resolves on the ADR store alone, never a brief page of that number: %q", id)
	}
}

// landsAtTheCap judges a round at the cap whose ruthless reviewer returns FIX
// FIRST with findings while the other reviewers pass, and fails unless the lane
// goes to its landing.
func landsAtTheCap(t *testing.T, findings string) {
	t.Helper()
	repo, id, stages := atTheCap(t)
	handBack(t, repo, id, stages, RoleRuthless, capReturn("FIX FIRST", findings))
	passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
	res, err := advance(repo.Root(), id, stages, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HandBack != nil || res.Stage != StageLand {
		t.Fatalf("the lane goes to its landing: %+v", res)
	}
}

// TestTheSecurityWordsAreWholeWords: auth followed by or (author, authored,
// authority) is not read as bearing on security, so a minor finding stays
// minor.
func TestTheSecurityWordsAreWholeWords(t *testing.T) {
	for name, findings := range map[string]string{
		"author":    "- **one.txt:1** [minor] — the author line is blank.\n  - *Remedy:* fill it.\n",
		"authored":  "- **one.txt:1** [minor] — the line authored last is blank.\n  - *Remedy:* fill it.\n",
		"authority": "- **one.txt:1** [minor] — the authority field is blank.\n  - *Remedy:* fill it.\n",
	} {
		t.Run(name, func(t *testing.T) { landsAtTheCap(t, findings) })
	}
}

// TestAtTheCapAReportCarryingAVerdictIsRefused: only the loop writes a verdict,
// so a lane whose report states one is refused at the cap whether its round
// passes or leaves only minor findings for its landing to file.
func TestAtTheCapAReportCarryingAVerdictIsRefused(t *testing.T) {
	for name, judge := range map[string]func(*testing.T, *gittest.Repo, string, Stages){
		"passes": func(t *testing.T, repo *gittest.Repo, id string, stages Stages) {
			passRound(t, repo, id, stages, RoleRuthless, RoleSecurity, RoleAuditor)
		},
		"fails below major": func(t *testing.T, repo *gittest.Repo, id string, stages Stages) {
			handBack(t, repo, id, stages, RoleRuthless, capReturn("FIX FIRST", minorFinding))
			passRound(t, repo, id, stages, RoleSecurity, RoleAuditor)
		},
	} {
		t.Run(name, func(t *testing.T) {
			repo, id, stages := atTheCap(t)
			report := filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), id, "lane-1", ReportFileName)
			if err := os.WriteFile(report, []byte("built it\n\nVerdict: SHIP\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			judge(t, repo, id, stages)
			_, err := advance(repo.Root(), id, stages, Options{})
			if r := mustRefusal(t, err); r.Stage != string(StageValidate) || !strings.Contains(r.Reason, "verdict") {
				t.Fatalf("the report carrying a verdict is refused: %+v", r)
			}
		})
	}
}

// TestACapLanesPassingRecordsRoundPushesInApprovalMode: in approval mode a cap
// lane's records commit goes to its own round, and once that round passes the
// landing pushes the records commit it read.
func TestACapLanesPassingRecordsRoundPushesInApprovalMode(t *testing.T) {
	f, _ := capLandingAt(t, minorFinding)
	f.step(t)
	f.step(t)
	records := currentLane(t, f.repo, f.runID).HeadSHA
	f.recordsRound(t, "SHIP", "APPROVE")
	l := f.pushToArm(t)
	if l.Landing == nil || l.Landing.Pushed != records || f.remoteBranch(t, l.Branch) == "" {
		t.Fatalf("the records commit the passing round read is pushed: %+v", l.Landing)
	}
}

// TestARecordsRoundFailingOverACapFilingHandsTheLaneBack: a lane whose landing
// filed findings at the cap sends its records commit to a round of its own in
// every facilitator mode, and a round of it that does not pass hands the lane
// back with nothing pushed, so a filed record never reaches the forge unread.
func TestARecordsRoundFailingOverACapFilingHandsTheLaneBack(t *testing.T) {
	for name, fixture := range map[string]func(*testing.T) *landFixture{
		"auto":     autoFixture,
		"approval": func(t *testing.T) *landFixture { return newLandFixture(t, queueRuleset("MERGE")) },
	} {
		t.Run(name, func(t *testing.T) {
			f, _ := capLandingIn(t, fixture(t), minorFinding)
			f.step(t)
			f.step(t)
			if l := currentLane(t, f.repo, f.runID); l.Landing == nil || !l.Landing.RecordsDone {
				t.Fatalf("the records are committed: %+v", l.Landing)
			}
			// The step sends the records commit to its round, before any push.
			f.recordsRound(t, "SHIP", "BLOCK")
			res, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if res.HandBack == nil || res.Stage != StageHandedBack {
				t.Fatalf("a records round that does not pass over a cap filing hands the lane back: %+v", res)
			}
			l := currentLane(t, f.repo, f.runID)
			if f.remoteBranch(t, l.Branch) != "" || l.Landing.Pushed != "" {
				t.Fatalf("nothing is pushed: %+v", l.Landing)
			}
		})
	}
}

// TestAFailingSyncRoundAfterTheCapRoundHandsTheLaneBack: a lane that went to
// its landing at the cap and whose sync round then fails, even on findings
// below major, is handed back rather than filing the later round's findings
// in place of the cap round's.
func TestAFailingSyncRoundAfterTheCapRoundHandsTheLaneBack(t *testing.T) {
	f := capSyncFixture(t)
	handBack(t, f.repo, f.runID, f.stages, RoleRuthless, capReturn("FIX FIRST", "- **fix.txt:1** [nitpick] — another word.\n  - *Remedy:* fix it.\n"))
	passRound(t, f.repo, f.runID, f.stages, RoleSecurity)
	res, err := advance(f.repo.Root(), f.runID, f.stages, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if res.HandBack == nil || res.Stage != StageHandedBack {
		t.Fatalf("a failing sync round after the cap round hands the lane back: %+v", res)
	}
}
