package cli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/interview"
	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/gittest"
)

// iss-2612111035265445: the record writers refused a main checkout only when
// two or more live sessions started in it, so a lone agent session, or one
// whose peers had ended, wrote records straight into the main checkout; on 9
// and 10 December agent sessions left 32 uncommitted record files there. An
// agent's session is now refused a main working tree whatever the count
// (dcn-2612111200395493); a person's own hand use, with no agent host's
// session marker set, is not.

// loneSessionCheckout is a main checkout one live session started in, on a
// fixture machine whose process table holds its host, with no agent host's
// session marker and no stage variable set.
func loneSessionCheckout(t *testing.T) (repo string, f *nameFixture) {
	t.Helper()
	repo, _ = sessionEndRepo(t)
	f = newNameFixture(t)
	f.procs = []machineload.Proc{{PID: 7001, PPID: 1, Name: "claude", Age: time.Hour}}
	tab, _ := f.machine().ReadTable()
	if err := occupancy.Note(f.home, "s-one", repo, sessionname.Host{PID: 7001, StartUnix: f.made.Add(-time.Hour).Unix()}, tab); err != nil {
		t.Fatal(err)
	}
	asPerson(t)
	return repo, f
}

// asPerson clears every agent host's session marker and every stage variable,
// as at a person's own terminal.
func asPerson(t *testing.T) {
	t.Helper()
	for _, k := range owedSessionMarkers {
		t.Setenv(k, "")
	}
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "ABCD_STAGE_") {
			t.Setenv(k, "")
		}
	}
}

// wantAgentRefusal asserts err is the agent's refusal, exit 3, naming the
// worktree command and that nothing was written.
func wantAgentRefusal(t *testing.T, args []string, err error) {
	t.Helper()
	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != 3 {
		t.Fatalf("%v: want exit 3 (back off), got %v", args, err)
	}
	for _, want := range []string{"an agent's session runs this", "ahoy worktree add <name>", "Nothing was written"} {
		if !strings.Contains(ee.Msg, want) {
			t.Errorf("%v: the refusal must say %q; got %q", args, want, ee.Msg)
		}
	}
}

// TestAnAgentCaptureIsRefusedInAMainCheckoutOneSessionWorksIn: one live agent
// session, alone in the main checkout, is refused (exit 3) and writes nothing.
func TestAnAgentCaptureIsRefusedInAMainCheckoutOneSessionWorksIn(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	t.Setenv("CLAUDECODE", "1")
	t.Chdir(repo)

	args := []string{"capture", "a finding an agent filed into the main checkout", "--remedy", "file it from a worktree"}
	_, err := runCLIErr(t, args...)
	wantAgentRefusal(t, args, err)
	if recs := issueRecords(t, repo); len(recs) != 0 {
		t.Errorf("a refused capture wrote %v", recs)
	}
}

// TestAnAgentCaptureIsRefusedOnceItsPeersHaveEnded: no live session counted at
// all (the peers ended) is no licence for an agent's session.
func TestAnAgentCaptureIsRefusedOnceItsPeersHaveEnded(t *testing.T) {
	repo, f := loneSessionCheckout(t)
	f.procs = nil // every host has exited
	t.Setenv("CLAUDECODE", "1")
	t.Chdir(repo)

	args := []string{"capture", "a finding filed after every peer ended", "--remedy", "file it from a worktree"}
	_, err := runCLIErr(t, args...)
	wantAgentRefusal(t, args, err)
}

// TestEveryRecordWriterRefusesAnAgentInAMainCheckout: each record writer holds
// an agent's session to the rule, whichever agent host's marker says so,
// before it reads or writes anything.
func TestEveryRecordWriterRefusesAnAgentInAMainCheckout(t *testing.T) {
	for _, args := range [][]string{
		{"capture", "resolve", "iss-1", "a note", "--impact", "fix"},
		{"capture", "promote", "iss-1"},
		{"intent", "a draft an agent filed into the main checkout"},
		{"intent", "plan", "itd-1"},
		{"spec", "close", "spc-1"},
		{"decide", "a decision an agent recorded into the main checkout"},
		{"decide", "--adr", "an ADR an agent minted into the main checkout"},
	} {
		for _, marker := range []string{"CLAUDECODE", "AI_AGENT", "CODEX_SANDBOX"} {
			t.Run(strings.Join(args[:2], " ")+" "+marker, func(t *testing.T) {
				repo, _ := loneSessionCheckout(t)
				t.Setenv(marker, "1")
				t.Chdir(repo)
				_, err := runCLIErr(t, args...)
				wantAgentRefusal(t, args, err)
			})
		}
	}
}

// TestAnAgentInAStageIsRefusedInAMainCheckout: an agent a run launched in a
// stage is an agent's session too, with or without the host's marker.
func TestAnAgentInAStageIsRefusedInAMainCheckout(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	t.Setenv("ABCD_STAGE_WRITES", t.TempDir())
	t.Chdir(repo)

	args := []string{"decide", "a decision a stage recorded into the main checkout"}
	_, err := runCLIErr(t, args...)
	var ee *exitError
	if !errors.As(err, &ee) || ee.Code != 3 || !strings.Contains(ee.Msg, "ahoy worktree add <name>") {
		t.Fatalf("want the agent's refusal (exit 3), got %v", err)
	}
}

// TestAnAgentCaptureWritesInALinkedWorktree: the remedy the refusal names
// works, for an agent's session alone in the repository.
func TestAnAgentCaptureWritesInALinkedWorktree(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	wt := filepath.Join(t.TempDir(), "lane")
	cmd := exec.Command("git", "worktree", "add", "-q", "-b", "lane", wt)
	cmd.Dir = repo
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, out)
	}
	t.Setenv("CLAUDECODE", "1")
	t.Chdir(wt)

	if _, err := runCLIErr(t, "capture", "a finding an agent filed from a worktree of its own", "--remedy", "none needed"); err != nil {
		t.Fatalf("an agent's session in a linked worktree must not be refused: %v", err)
	}
	if recs := issueRecords(t, wt); len(recs) != 1 {
		t.Errorf("want one record in the worktree, got %v", recs)
	}
}

// TestAPersonAloneWritesInTheMainCheckout: a person typing at a terminal, with
// no agent host's session marker set, is never held up by the rule.
func TestAPersonAloneWritesInTheMainCheckout(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	t.Chdir(repo)

	if _, err := runCLIErr(t, "capture", "a finding a person filed by hand", "--remedy", "none needed"); err != nil {
		t.Fatalf("a person working alone must not be refused: %v", err)
	}
	if recs := issueRecords(t, repo); len(recs) != 1 {
		t.Errorf("want one record in the main checkout, got %v", recs)
	}
}

// TestGuardHookDeniesARecordWriteInAMainCheckoutOneSessionWorksIn: the host's
// own file tools, which only an agent uses, are refused on a record's path in
// a main checkout, new or tracked, whatever the count of live sessions there;
// another file there, and a record in a linked worktree, are written silently.
func TestGuardHookDeniesARecordWriteInAMainCheckoutOneSessionWorksIn(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	tracked := filepath.Join(repo, ".abcd", "work", "issues", "open", "iss-1-tracked.md")
	if err := os.MkdirAll(filepath.Dir(tracked), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tracked, []byte("---\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ tool, cwd, path string }{
		{"Edit", repo, tracked},
		{"Write", repo, filepath.Join(repo, ".abcd", "development", "intents", "drafts", "itd-1-new.md")},
		{"Write", t.TempDir(), filepath.Join(repo, ".abcd", "work", "decisions", "dcn-1-new.md")},
		{"MultiEdit", repo, filepath.Join(repo, ".abcd", "development", "specs", "open", "spc-1-x.md")},
		{"Write", repo, filepath.Join(repo, ".abcd", "development", "decisions", "adrs", "1-x.md")},
		{"Write", repo, filepath.Join(".abcd", "work", "issues", "open", "iss-2-relative.md")},
	} {
		t.Run(tc.tool+" "+filepath.Base(tc.path), func(t *testing.T) {
			stdout, stderr, code := runGuard(fileToolPayload(t, tc.tool, tc.cwd, tc.path), "guard", "hook")
			reason := mustDeny(t, stdout, stderr, code)
			for _, want := range []string{tc.tool, "never in a repository's main checkout", "ahoy worktree add <name>"} {
				if !strings.Contains(reason, want) {
					t.Errorf("the deny must say %q; reason = %q", want, reason)
				}
			}
		})
	}

	wt := filepath.Join(t.TempDir(), "lane")
	cmd := exec.Command("git", "worktree", "add", "-q", "-b", "lane", wt)
	cmd.Dir = repo
	cmd.Env = gittest.Env(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, out)
	}
	for name, path := range map[string]string{
		"a record in a linked worktree":     filepath.Join(wt, ".abcd", "work", "issues", "open", "iss-1-lane.md"),
		"another file in the main checkout": filepath.Join(repo, "README.md"),
		"the main checkout's local tier":    filepath.Join(repo, ".abcd", ".work.local", "scratch", "handover.md"),
	} {
		stdout, stderr, code := runGuard(fileToolPayload(t, "Write", repo, path), "guard", "hook")
		if code != 0 || stdout != "" || stderr != "" {
			t.Errorf("%s: want a silent allow, got exit %d stdout %q stderr %q", name, code, stdout, stderr)
		}
	}
}

// TestTheOtherRecordWritersRefuseAnAgentInAMainCheckout: a bare drain move,
// which takes in hand-back notes as draft intents and marked issues (28 of
// the 32 files the issue reports), and the ingests that write records through
// the capture code, a reading's, a scribe's, an idea's verdict and a promoted
// report, refuse an agent's session in a main checkout before they read their
// input or write anything.
func TestTheOtherRecordWritersRefuseAnAgentInAMainCheckout(t *testing.T) {
	verdict := filepath.Join(t.TempDir(), "verdict.json")
	if err := os.WriteFile(verdict, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	absent := filepath.Join(t.TempDir(), "absent")
	for _, args := range [][]string{
		{"drain"},
		{"reading", "ingest", "--reading-json", absent + ".json"},
		{"scribe", "ingest", "--scribe-json", absent + ".json", "--dispositions", absent + ".md"},
		{"ideate", "record", "an-idea", "--verdict-json", verdict},
		{"inbox", "promote", "rpt-2612111200000000"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			repo, _ := loneSessionCheckout(t)
			t.Setenv("CLAUDECODE", "1")
			t.Chdir(repo)
			_, err := runCLIErr(t, args...)
			wantAgentRefusal(t, args, err)
			for _, glob := range []string{".abcd/development/intents/*/itd-*.md", ".abcd/work/decisions/dcn-*.md"} {
				if got, _ := filepath.Glob(filepath.Join(repo, filepath.FromSlash(glob))); len(got) != 0 {
					t.Errorf("a refused %v wrote %v", args, got)
				}
			}
			if recs := issueRecords(t, repo); len(recs) != 0 {
				t.Errorf("a refused %v wrote %v", args, recs)
			}
		})
	}
}

// interviewStage sets the variables a walled launch of the planning
// interview seals into its stage: the working tree it may write in, its role,
// and the one record it was launched on as its declared path.
func interviewStage(t *testing.T, repo, role, declared string) {
	t.Helper()
	t.Setenv(runner.StageWritesEnv, repo)
	t.Setenv(runner.StageRoleEnv, role)
	t.Setenv(runner.StageDeclaredEnv, declared)
}

// TestGuardHookLetsThePlanningInterviewerEditItsOwnRecord: a person alone in
// their main checkout starts `abcd intent interview`, which launches the
// planning interviewer there behind the walled guard hook. Its contract is to
// edit the intent record after each answer, so the record rule lets that one
// file through, and only for that stage: another record, and the same record
// under another role, are still denied.
func TestGuardHookLetsThePlanningInterviewerEditItsOwnRecord(t *testing.T) {
	repo, _ := loneSessionCheckout(t)
	rel := ".abcd/development/intents/drafts/itd-1-the-intent.md"
	own := filepath.Join(repo, filepath.FromSlash(rel))
	other := filepath.Join(repo, ".abcd", "development", "intents", "drafts", "itd-2-another.md")
	for _, p := range []string{own, other} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("---\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	interviewStage(t, repo, interview.RolePlanningInterviewer, rel)
	stdout, stderr, code := runGuard(fileToolPayload(t, "Edit", repo, own), "guard", "hook")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("the interviewer's edit of its own record: want a silent allow, got exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	stdout, stderr, code = runGuard(fileToolPayload(t, "Edit", repo, other), "guard", "hook")
	// Denied by the stage's own write rule, which holds its .abcd writes to
	// its declared paths, before the record rule is asked.
	mustDeny(t, stdout, stderr, code)

	interviewStage(t, repo, "implementer", rel)
	stdout, stderr, code = runGuard(fileToolPayload(t, "Edit", repo, own), "guard", "hook")
	reason := mustDeny(t, stdout, stderr, code)
	if !strings.Contains(reason, "never in a repository's main checkout") {
		t.Errorf("another role's edit of the record must stay denied; reason = %q", reason)
	}
}
