package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/machineload"
	"github.com/intentdriven/abcd/internal/core/occupancy"
	"github.com/intentdriven/abcd/internal/core/sessionname"
	"github.com/intentdriven/abcd/internal/gittest"
)

// TestBuildAutoPlanIsWiredAndRefusesAnythingLess is step 11 at the surface:
// `abcd build <itd-N> --auto-plan` starts the auto-plan lane on a recorded
// draft, refuses a draft short of the substitute at exit 2 naming the row in
// --json and writing nothing, and goes with no --release.
func TestBuildAutoPlanIsWiredAndRefusesAnythingLess(t *testing.T) {
	repo := buildRepo(t)
	const draft = ".abcd/development/intents/drafts/itd-11-beta.md"
	body := "---\nid: itd-11\nslug: beta\nspec_id: null\nkind: standalone\norigin: researcher-authored\nproduction_mode: hand-written\n---\n# beta\n\n" +
		"## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- Given x, when y, then z.\n\n" +
		"## Open Questions\n\n- Which runner?\n" + cliGroundsSection
	repo.Write(draft, body)
	repo.Commit("draft")

	ref := refusalDocs(t, 2, "build", "itd-11", "--auto-plan", "--json")
	if ref["stage"] != "check" || ref["check"] != "open_questions" || !strings.Contains(ref["reason"].(string), "Which runner?") {
		t.Fatalf("refusal = %v", ref)
	}
	runDirAbsent(t, repo.Root())

	repo.Write(draft, strings.Replace(body, "- Which runner?\n", "_None open._\n", 1))
	repo.Commit("settle")
	out := mustImplement(t, "build", "itd-11", "--auto-plan", "--json")
	var res struct {
		Lane struct {
			Stage    string `json:"stage"`
			AutoPlan *struct {
				Draft string `json:"draft"`
			} `json:"auto_plan"`
		} `json:"lane"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if res.Lane.Stage != "plan-review" || res.Lane.AutoPlan == nil || res.Lane.AutoPlan.Draft != draft {
		t.Fatalf("the auto-plan lane opens at its plan review: %s", out)
	}
	step := mustImplement(t, "implement", "step", "--json")
	if !strings.Contains(step, "ruthless-reviewer") || !strings.Contains(step, "plan-review") {
		t.Fatalf("the step hands the draft to a plan reviewer: %s", step)
	}
	if _, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(draft))); err != nil {
		t.Fatalf("nothing is planned before the reviews: %v", err)
	}

	if text := mustImplement(t, "implement", "status"); !strings.Contains(text, "auto-plan of "+draft+": plan reviews design pending, record pending") {
		t.Fatalf("status renders the auto-plan's reviews:\n%s", text)
	}
	code, _, errOut := implementCLI(t, "build", "itd-10", "--release", "--auto-plan")
	if code != 2 || !strings.Contains(errOut, "--auto-plan") {
		t.Fatalf("--release takes no --auto-plan: exit %d\n%s", code, errOut)
	}
}

// TestAnAutoPlanStepRefusesASharedMainCheckoutBeforeItPlans: the step that
// runs an auto-plan lane's plan keeps the record writers' rule, judged under
// the run's lock just before the plan: in a main checkout two live sessions
// started in it backs off (exit 3) and plans nothing, the steps before it run,
// and once the checkout is one session's the same step plans.
func TestAnAutoPlanStepRefusesASharedMainCheckoutBeforeItPlans(t *testing.T) {
	repo := buildRepo(t)
	const draft = ".abcd/development/intents/drafts/itd-11-beta.md"
	repo.Write(draft, "---\nid: itd-11\nslug: beta\nspec_id: null\nkind: standalone\norigin: researcher-authored\nproduction_mode: hand-written\n---\n# beta\n\n"+
		"## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- Given x, when y, then z.\n\n"+
		"## Open Questions\n\n_None open._\n"+cliGroundsSection)
	repo.Commit("draft")
	mustImplement(t, "build", "itd-11", "--auto-plan", "--json")
	for range 2 {
		var res struct {
			Awaiting *struct {
				Receipt string `json:"receipt"`
			} `json:"awaiting"`
		}
		out := mustImplement(t, "implement", "step", "--json")
		if err := json.Unmarshal([]byte(out), &res); err != nil || res.Awaiting == nil {
			t.Fatalf("a plan review is handed out: %v %s", err, out)
		}
		p := filepath.Join(repo.Root(), filepath.FromSlash(res.Awaiting.Receipt))
		brief, err := os.ReadFile(filepath.Join(filepath.Dir(p), "brief.md"))
		if err != nil {
			t.Fatal(err)
		}
		digest := regexp.MustCompile("`(sha256:[0-9a-f]{64})`").FindStringSubmatch(string(brief))
		if digest == nil {
			t.Fatalf("the brief names no digest for the verdict to name:\n%s", brief)
		}
		if err := os.WriteFile(p, []byte("## Analysis\n\nRead it.\n\n### Verdict\n\nSHIP "+digest[1]+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		mustImplement(t, "implement", "receipt", p)
	}

	f := newNameFixture(t)
	f.procs = []machineload.Proc{
		{PID: 7001, PPID: 1, Name: "claude", Age: time.Hour},
		{PID: 7002, PPID: 1, Name: "claude", Age: time.Hour},
	}
	started := f.made.Add(-time.Hour).Unix()
	tab, _ := f.machine().ReadTable()
	for id, pid := range map[string]int{"s-one": 7001, "s-two": 7002} {
		if err := occupancy.Note(f.home, id, repo.Root(), sessionname.Host{PID: pid, StartUnix: started}, tab); err != nil {
			t.Fatal(err)
		}
	}
	// The plan review's close and the plan's first check write no record,
	// so neither is held to the rule.
	mustImplement(t, "implement", "step")
	mustImplement(t, "implement", "step")
	code, _, errOut := implementCLI(t, "implement", "step")
	if code != 3 || !strings.Contains(errOut, "live sessions work in this main checkout") {
		t.Fatalf("the plan step backs off in a shared main checkout: exit %d\n%s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(repo.Root(), filepath.FromSlash(draft))); err != nil {
		t.Fatalf("the refused step plans nothing: %v", err)
	}
	sessionNameMachine = func() (sessionname.Machine, bool) { return sessionname.Machine{}, false }
	if out := mustImplement(t, "implement", "step", "--full"); !strings.Contains(out, "is planned") {
		t.Fatalf("the same step plans once the checkout is not shared: %s", out)
	}
	if _, err := os.Stat(filepath.Join(repo.Root(), ".abcd", "development", "intents", "planned", "itd-11-beta.md")); err != nil {
		t.Fatalf("the draft is planned: %v", err)
	}
}

// ignoredBuildRepo is buildRepo's records in a repository that keeps .abcd/ out
// of git: they are on disk in the main checkout and in no commit. A person's
// own terminal.
func ignoredBuildRepo(t *testing.T) *gittest.Repo {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	asPerson(t)
	repo := newRepo(t)
	repo.Write(".gitignore", publicIgnore)
	repo.Commit("init")
	repo.Write(buildPlanned, buildIntent())
	repo.Write(buildSpec, "---\nid: spc-1\nslug: alpha\nintent: itd-10\n---\n# alpha\n\n## Summary\n\nA written design record.\n\n"+
		"## Steps\n\n1. The state file\n2. The verb\n")
	repo.Write(".abcd/development/intents/drafts/itd-11-beta.md", autoPlanDraft)
	if err := os.MkdirAll(filepath.Join(repo.Root(), ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo.Root())
	return repo
}

const autoPlanDraft = "---\nid: itd-11\nslug: beta\nspec_id: null\nkind: standalone\norigin: researcher-authored\nproduction_mode: hand-written\n---\n# beta\n\n" +
	"## Scope Conditions\n\nNone stated.\n\n## Acceptance Criteria\n\n- Given x, when y, then z.\n\n" +
	"## Open Questions\n\n_None open._\n" + cliGroundsSection

// wantIgnoredStart runs a start that must be refused because git ignores the
// records: exit 2, naming the rule and no command but the release of a
// reservation, with no run folder made.
func wantIgnoredStart(t *testing.T, root string, args ...string) {
	t.Helper()
	code, out, errOut := implementCLI(t, args...)
	text := out + errOut
	if code != 2 {
		t.Fatalf("abcd %s exited %d, want 2:\n%s", strings.Join(args, " "), code, text)
	}
	for _, want := range []string{"git ignores", ".gitignore line 1", "`/.abcd/`",
		"no build or drain can run in this repository until git stops ignoring its records", "`abcd build <id> --release`"} {
		if !strings.Contains(text, want) {
			t.Errorf("abcd %s: the refusal does not say %q:\n%s", strings.Join(args, " "), want, text)
		}
	}
	if strings.Contains(text, "main checkout") {
		t.Errorf("abcd %s: the refusal points at a main checkout, where this build would fail as well:\n%s", strings.Join(args, " "), text)
	}
	runDirAbsent(t, root)
}

// TestABuildOrADrainIsRefusedAtTheStartWhereGitIgnoresItsRecords: whoever
// starts it, person or agent, and from either a main checkout or a linked
// worktree, the refusal comes first, with no reservation, run folder, run state
// or lane yet made (iss-2612232149566399).
func TestABuildOrADrainIsRefusedAtTheStartWhereGitIgnoresItsRecords(t *testing.T) {
	starts := [][]string{
		{"build", "itd-10"}, {"build", "next"}, {"build", "next", "--max", "3"},
		{"build", "iss-1"}, {"drain"},
	}
	repo := ignoredBuildRepo(t)
	wt := linkedTreeOf(t, repo.Root())
	for _, root := range []string{repo.Root(), wt} {
		t.Chdir(root)
		for _, args := range starts {
			wantIgnoredStart(t, root, args...)
		}
	}
	t.Chdir(repo.Root())
	t.Setenv("CLAUDECODE", "1")
	wantIgnoredStart(t, repo.Root(), "drain")
	wantIgnoredStart(t, repo.Root(), "build", "itd-10")
}

// TestABuildOrADrainRefusedForIgnoredRecordsShowsNoLongPattern: a start's
// refusal is relayed as a verb's is.
func TestABuildOrADrainRefusedForIgnoredRecordsShowsNoLongPattern(t *testing.T) {
	repo := ignoredBuildRepo(t)
	repo.Write(".gitignore", longWords)
	for _, args := range [][]string{{"drain"}, {"build", "itd-10"}} {
		code, out, errOut := implementCLI(t, args...)
		text := out + errOut
		if code != 2 || !strings.Contains(text, "its pattern is left out of this message") || strings.Contains(text, "report it done") {
			t.Errorf("abcd %s: exit %d, want 2 without the pattern:\n%s", strings.Join(args, " "), code, text)
		}
	}
}

// TestAReservationCanStillBeReleasedWhereGitIgnoresTheRecords: --release is
// the one way out a refused start names, so the start's check does not stop it.
func TestAReservationCanStillBeReleasedWhereGitIgnoresTheRecords(t *testing.T) {
	ignoredBuildRepo(t)
	_, out, errOut := implementCLI(t, "build", "itd-10", "--release")
	if strings.Contains(out+errOut, "git ignores") {
		t.Fatalf("--release is refused for the ignored records:\n%s%s", out, errOut)
	}
}

// TestAnAutoPlanWhereGitIgnoresTheRecords: an auto-plan puts its records in the
// tree it runs from. A person may therefore still run it in the main checkout,
// while from a linked worktree, or from an agent, it is turned down. Given a
// planned intent there is nothing to plan, and it gets the refusal every other
// build gets.
func TestAnAutoPlanWhereGitIgnoresTheRecords(t *testing.T) {
	repo := ignoredBuildRepo(t)
	wantIgnoredStart(t, repo.Root(), "build", "itd-10", "--auto-plan")

	wt := linkedTreeOf(t, repo.Root())
	t.Chdir(wt)
	code, _, errOut := implementCLI(t, "build", "itd-11", "--auto-plan")
	for _, want := range []string{"git ignores", "`abcd build` with the same arguments", repo.Root()} {
		if code != 2 || !strings.Contains(errOut, want) {
			t.Errorf("an auto-plan in a linked worktree: exit %d, want 2 naming %q:\n%s", code, want, errOut)
		}
	}
	runDirAbsent(t, wt)

	t.Chdir(repo.Root())
	t.Setenv("CLAUDECODE", "1")
	code, _, errOut = implementCLI(t, "build", "itd-11", "--auto-plan")
	for _, want := range []string{"git ignores", "The person types `abcd build` with the same arguments"} {
		if code != 2 || !strings.Contains(errOut, want) {
			t.Errorf("an agent's auto-plan in the main checkout: exit %d, want 2 naming %q:\n%s", code, want, errOut)
		}
	}
	runDirAbsent(t, repo.Root())

	t.Setenv("CLAUDECODE", "")
	mustImplement(t, "build", "itd-11", "--auto-plan", "--json")
}

// TestAnAutoPlanStepInALinkedWorktreeOfCommittedRecordsStillPlans: the plan
// step passes the record writers' guard under its own name, so a wrong row
// there would refuse a repository that keeps its records in git.
func TestAnAutoPlanStepInALinkedWorktreeOfCommittedRecordsStillPlans(t *testing.T) {
	repo := buildRepo(t)
	asPerson(t)
	repo.Write(".abcd/development/intents/drafts/itd-11-beta.md", autoPlanDraft)
	repo.Commit("draft")
	wt := linkedTreeOf(t, repo.Root())
	if err := os.MkdirAll(filepath.Join(wt, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(wt)
	mustImplement(t, "build", "itd-11", "--auto-plan", "--json")
	for range 2 {
		passPlanReview(t, wt)
	}
	mustImplement(t, "implement", "step")
	mustImplement(t, "implement", "step")
	if out := mustImplement(t, "implement", "step", "--full"); !strings.Contains(out, "is planned") {
		t.Fatalf("the step plans: %s", out)
	}
}

// passPlanReview takes the plan review the run hands out next and returns it
// passed.
func passPlanReview(t *testing.T, root string) {
	t.Helper()
	var res struct {
		Awaiting *struct {
			Receipt string `json:"receipt"`
		} `json:"awaiting"`
	}
	out := mustImplement(t, "implement", "step", "--json")
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Awaiting == nil {
		t.Fatalf("a plan review is handed out: %v %s", err, out)
	}
	p := filepath.Join(root, filepath.FromSlash(res.Awaiting.Receipt))
	brief, err := os.ReadFile(filepath.Join(filepath.Dir(p), "brief.md"))
	if err != nil {
		t.Fatal(err)
	}
	digest := regexp.MustCompile("`(sha256:[0-9a-f]{64})`").FindStringSubmatch(string(brief))
	if digest == nil {
		t.Fatalf("the brief names no digest for the verdict to name:\n%s", brief)
	}
	if err := os.WriteFile(p, []byte("## Analysis\n\nRead it.\n\n### Verdict\n\nSHIP "+digest[1]+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustImplement(t, "implement", "receipt", p)
}
