package loop

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/gittest"
)

// A build's review given to Codex (itd-2612090324132384, spc-2612300146386688
// step 2). Codex is the stand-in program in the repository; no test starts the
// real one, and every setting stands under the test's own home.

// codexRun is a run at validate with runner.codex set up under the test's home
// and the reviewer roles of routed going to codex.
type codexRun struct {
	*connectedRun
	// fake is the folder the stand-in codex records into.
	fake   string
	routed []string
	start  StartResult
	// listed is oracle.bundled_context_providers, repositories
	// runner.codex.repositories, and origin the repository's one remote.
	listed       []string
	repositories []string
	origin       string
	// model is runner.codex.model, the test model when "", and oracle further
	// members of the person's oracle block.
	model  string
	oracle map[string]any
	// profile is runner.codex.profile, "reviewer" when "", and claude enables
	// the claude runner too, which a drive's configuration walls every role to.
	profile string
	claude  bool
	// pair runs the package's two reviewers a role, instead gives a role
	// another runner than routed does, the host among them, and top holds
	// further members of the person's file.
	pair    bool
	instead map[string]string
	top     map[string]any
}

// configure writes the person's file.
func (c *codexRun) configure() {
	c.t.Helper()
	roles := map[string]any{}
	for _, r := range c.routed {
		roles[r] = map[string]any{"runner": "codex"}
	}
	model := c.model
	if model == "" {
		model = "openai/gpt-5.1-codex"
	}
	orc := map[string]any{"bundled_context_providers": c.listed}
	for k, v := range c.oracle {
		orc[k] = v
	}
	profile := c.profile
	if profile == "" {
		profile = "reviewer"
	}
	runners := map[string]any{"codex": map[string]any{"profile": profile, "model": model,
		"repositories": c.repositories}}
	if c.claude {
		runners["claude"] = map[string]any{}
	}
	for r, name := range c.instead {
		roles[r] = map[string]any{"runner": name}
		if name != runner.Host {
			runners[name] = map[string]any{}
		}
	}
	file := map[string]any{"runner": runners, "roles": roles, "oracle": orc}
	if !c.pair {
		file["review"] = map[string]any{"reviewers": []string{"top"}}
	}
	for k, v := range c.top {
		file[k] = v
	}
	cfg, err := json.Marshal(file)
	if err != nil {
		c.t.Fatal(err)
	}
	machineConfig(c.t, string(cfg))
}

func (c *codexRun) config() *runner.Config {
	c.t.Helper()
	cfg, err := runner.Load(layered.Roots{Repo: c.repo.Root(), Home: c.home})
	if err != nil {
		c.t.Fatal(err)
	}
	return cfg
}

// newCodexRun starts a run of one reviewer a role and drives its lane to
// validate.
func newCodexRun(t *testing.T, routed ...string) *codexRun {
	t.Helper()
	c := codexSetUp(t, routed...)
	start, err := c.begin()
	if err != nil {
		t.Fatal(err)
	}
	c.start, c.id = start, start.RunID
	implemented(t, c.repo, start.RunID, DefaultStages(), "built.txt")
	return c
}

// begin starts the run.
func (c *codexRun) begin() (StartResult, error) {
	c.t.Helper()
	cfg := c.config()
	return Start(c.repo.Root(), "itd-10", Options{noReserve: true, Runners: cfg, Codex: c.pass(cfg).Codex})
}

// codexSetUp is a repository with a remote and the person's set-up for codex,
// both lists admitting it, with no run started.
func codexSetUp(t *testing.T, routed ...string) *codexRun {
	t.Helper()
	repo := briefRepo(t, agentsMarked)
	home := testHome(t)
	// A remote on this computer, so nothing a start reads of it leaves it.
	origin := filepath.Join(t.TempDir(), "origin.git")
	repo.Git("clone", "--quiet", "--bare", ".", origin)
	repo.Git("remote", "add", "origin", origin)
	return codexOn(t, repo, home, origin, routed...)
}

// codexOn is the person's set-up for codex over repo, whose one remote is
// origin.
func codexOn(t *testing.T, repo *gittest.Repo, home, origin string, routed ...string) *codexRun {
	t.Helper()
	bin, record := codextest.Fake(t)
	t.Setenv("PATH", filepath.Dir(bin)+string(os.PathListSeparator)+os.Getenv("PATH"))
	profile := abcdhome.Path(home, "codex", "profiles", "reviewer")
	baseline, err := os.ReadFile(filepath.Join("..", "..", "runner", "codex_baseline.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"config.toml": string(baseline), "auth.json": "{}"} {
		if err := os.MkdirAll(profile, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(profile, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c := &codexRun{connectedRun: &connectedRun{t: t, repo: repo, home: home}, fake: record, routed: routed,
		listed: []string{"codex"}, repositories: []string{origin}, origin: origin}
	c.configure()
	return c
}

// TestACodexStartNeedsBothOfThePersonsLists: a run whose review goes to codex
// starts only where the person's two lists admit it, and the refusal names the
// key that does not and what to add there.
func TestACodexStartNeedsBothOfThePersonsLists(t *testing.T) {
	for name, tc := range map[string]struct {
		cut          func(*codexRun)
		says, unsaid []string
	}{
		"the repository is not listed": {
			cut:    func(c *codexRun) { c.repositories = []string{} },
			says:   []string{"runner.codex.repositories", "add each address"},
			unsaid: []string{`add "codex"`},
		},
		"codex is not listed": {
			cut:    func(c *codexRun) { c.listed = []string{} },
			says:   []string{`add "codex" to oracle.bundled_context_providers`},
			unsaid: []string{"add each address"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t, RoleSecurity)
			tc.cut(c)
			c.configure()
			_, err := c.begin()
			r := mustRefusal(t, err)
			said := r.Reason + " " + r.Remedy
			for _, want := range tc.says {
				if !strings.Contains(said, want) {
					t.Errorf("the refusal lacks %q: %s", want, said)
				}
			}
			for _, not := range tc.unsaid {
				if strings.Contains(said, not) {
					t.Errorf("the refusal asks for %q, which is there already: %s", not, said)
				}
			}
			runTierAbsent(t, c.repo.Root())
		})
	}
}

// head is the lane's head.
func (c *codexRun) head() string {
	c.t.Helper()
	return currentLane(c.t, c.repo, c.id).HeadSHA
}

// says is an answer stating word, with the section that counts.
func (c *codexRun) says(word string) string {
	return "No finding is critical or major.\n\n### Files read\nWhat was read in file built.txt: holds the line the lane's commit added\n\n" +
		"### Verdict\n\n**" + word + "** " + c.head() + "\n"
}

// options is what a step is run with.
func (c *codexRun) pass(cfg *runner.Config) ConnectedRoute {
	return ConnectedRoute{Roots: layered.Roots{Repo: c.repo.Root(), Home: c.home}, Runners: cfg,
		AgentPrompt: func(role string) (string, error) { return "name: " + role + "\nRead the diff and judge it.\n", nil },
		Codex: func(cfg *runner.Config) *runner.CodexCLI {
			return runner.StandInCodexForTest(cfg, codextest.Version, filepath.Join(c.home, "nowhere"),
				[]string{"PATH=" + os.Getenv("PATH"), "LANG=en_GB.UTF-8"})
		}}
}

// step is one `implement step`: the loop's move as the process driver makes it,
// then abcd's own calls.
func (c *codexRun) step() StepResult {
	c.t.Helper()
	cfg := c.config()
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	res, err = ConnectedAfterStep(context.Background(), c.repo.Root(), c.id, res, err, DefaultStages(), c.o, c.pass(cfg))
	if err != nil {
		c.t.Fatal(err)
	}
	return res
}

// wantHandOut takes one step and checks the host is handed role at index.
func (c *codexRun) wantHandOut(role string, index int) {
	c.t.Helper()
	res := c.step()
	if res.Awaiting == nil || res.Awaiting.Role != role || res.Awaiting.Reviewer == nil || *res.Awaiting.Reviewer != index {
		c.t.Fatalf("want the host handed %s %d: %+v (%s)", role, index, res.Awaiting, res.Next)
	}
}

// launches counts the starts of the stand-in that asked for a review.
func (c *codexRun) launches() int {
	n := 0
	for _, call := range codextest.Calls(c.fake) {
		if call != "--version" {
			n++
		}
	}
	return n
}

func (c *codexRun) fallbacks() []runner.FallbackReceipt {
	return stateOnDisk(c.t, c.repo.Root(), c.id).Fallbacks
}

// wantFiled fails unless role's place is filed with word by codex.
func (c *codexRun) wantFiled(role, word string) {
	c.t.Helper()
	v := c.place(role, 0)
	if v.Verdict != word || v.Connected == nil || !v.Connected.Codex || v.Connected.Status != ConnectedFiled {
		c.t.Fatalf("%s: %+v %+v\n%s", role, v, v.Connected, c.record())
	}
	if v.Route == nil || v.Route.Ran != "codex" {
		c.t.Fatalf("%s: the route recorded is %+v", role, v.Route)
	}
	ret := c.file(v.Return)
	for _, want := range []string{"Reviewed head: " + c.round().HeadSHA, "Reviewer model: gpt-5.1-codex",
		"Codex was sent the change and not the repository", "Files spoken of: 1 of 1"} {
		if !strings.Contains(ret, want) {
			c.t.Fatalf("%s: the return lacks %q:\n%s", role, want, ret)
		}
	}
}

// TestALanesCodeReviewGoesToCodex: the lane's self-contained request reaches
// codex for the code reviewer's role, and its verdict is recorded on the same
// receipt; the security review stays with the host.
func TestALanesCodeReviewGoesToCodex(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	codextest.Answered(t, c.fake, c.says("SHIP"))
	res := c.step()
	c.wantFiled(RoleRuthless, "SHIP")
	if res.Connected == nil || !res.Connected.Codex || res.Connected.Verdict != "SHIP" {
		t.Fatalf("the step says %+v (%s)", res.Connected, res.Next)
	}
	sent := codextest.Recorded(c.fake, "stdin")
	for _, want := range []string{"This is a defensive code review", "You are a fresh ruthless-reviewer", c.round().HeadSHA,
		"the lane's brief", "### Files read", "What was read in file built.txt"} {
		if !strings.Contains(sent, want) {
			t.Fatalf("the request lacks %q:\n%s", want, sent)
		}
	}
	if v := c.place(RoleSecurity, 0); v.Connected != nil {
		t.Fatalf("security is the host's: %+v", v.Connected)
	}
	c.wantHandOut(RoleSecurity, 0)
	if n := c.launches(); n != 1 {
		t.Fatalf("codex was started %d times", n)
	}
}

// TestALanesSecurityReviewGoesToCodex: the same for the security reviewer's
// role, with its own words.
func TestALanesSecurityReviewGoesToCodex(t *testing.T) {
	c := newCodexRun(t, RoleSecurity)
	c.wantHandOut(RoleRuthless, 0)
	codextest.Answered(t, c.fake, c.says("APPROVE"))
	c.step()
	c.wantFiled(RoleSecurity, "APPROVE")
	if sent := codextest.Recorded(c.fake, "stdin"); !strings.Contains(sent, "This is a defensive security review") {
		t.Fatalf("the request:\n%s", sent)
	}
}

// TestBothReviewsGoToCodexAndTheRunSaysNoReviewerOpensTheFiles: both roles may
// be codex's, one a step, and the run says so at its start.
func TestBothReviewsGoToCodexAndTheRunSaysNoReviewerOpensTheFiles(t *testing.T) {
	c := newCodexRun(t, RoleRuthless, RoleSecurity)
	const said = "no code or security reviewer of its lanes opens the repository's files"
	if got := strings.Join(c.start.Diagnostics, "\n"); !strings.Contains(got, said) {
		t.Fatalf("diagnostics = %q", got)
	}
	if got := c.record(); !strings.Contains(got, said) {
		t.Fatalf("record:\n%s", got)
	}
	codextest.Answered(t, c.fake, c.says("SHIP"))
	if res := c.step(); res.Awaiting != nil {
		t.Fatalf("an agent was asked: %+v", res.Awaiting)
	}
	codextest.Answered(t, c.fake, c.says("APPROVE"))
	if res := c.step(); res.Awaiting != nil {
		t.Fatalf("an agent was asked: %+v", res.Awaiting)
	}
	c.wantFiled(RoleRuthless, "SHIP")
	c.wantFiled(RoleSecurity, "APPROVE")
}

// TestADeclinedCodexReviewFallsBackForItsRoleAlone: a declined review is
// recorded as no review, with a fallback receipt, and the host's reviewer takes
// that place alone.
func TestADeclinedCodexReviewFallsBackForItsRoleAlone(t *testing.T) {
	c := newCodexRun(t, RoleRuthless, RoleSecurity)
	codextest.Answered(t, c.fake, c.says("SHIP"))
	c.step()
	codextest.Answered(t, c.fake, "DECLINED "+c.head()+"\n")
	res := c.step()
	c.wantFiled(RoleRuthless, "SHIP")
	v := c.place(RoleSecurity, 0)
	if v.Verdict != "" || v.Connected == nil || v.Connected.Status != ConnectedHost || v.Connected.Kept == "" {
		t.Fatalf("security: %+v %+v (%s)", v, v.Connected, res.Next)
	}
	if _, err := os.Lstat(filepath.Join(c.repo.Root(), filepath.FromSlash(v.Return))); err == nil {
		t.Fatalf("a declined review wrote a return at %s", v.Return)
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || fbs[0].Role != RoleSecurity || fbs[0].Asked != "codex" || fbs[0].Ran != runner.Host ||
		fbs[0].Reason != runner.ReasonRefused || !strings.Contains(fbs[0].Detail, "declined") {
		t.Fatalf("fallbacks = %+v", fbs)
	}
	c.wantHandOut(RoleSecurity, 0)
	if n := c.launches(); n != 2 {
		t.Fatalf("codex was started %d times: it is not asked again", n)
	}
}

// TestACodexLimitOrLapsedSignInNeverChangesRoute: the review waits, is never
// handed to another reviewer, and codex is asked again at the time the wait
// names and not before.
func TestACodexLimitOrLapsedSignInNeverChangesRoute(t *testing.T) {
	for name, said := range map[string]string{
		"limit":   "You've hit your usage limit. Try again in 3 hours.",
		"sign-in": "unexpected status 401 Unauthorized",
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexRun(t, RoleRuthless)
			now := c.clock()
			codextest.Failed(t, c.fake, said)
			for i, starts := range []int{1, 1, 2} {
				if i == 2 {
					*now = now.Add(codexRetry)
				}
				res := c.step()
				v := c.place(RoleRuthless, 0)
				if v.Connected == nil || v.Connected.Status != ConnectedWaiting || v.Verdict != "" {
					t.Fatalf("step %d: %+v (%s)", i+1, v.Connected, res.Next)
				}
				if res.Awaiting != nil && res.Awaiting.Role == RoleRuthless {
					t.Fatalf("step %d: the host was handed the review", i+1)
				}
				if n := c.launches(); n != starts {
					t.Fatalf("step %d: codex was started %d times, want %d", i+1, n, starts)
				}
			}
			if fbs := c.fallbacks(); len(fbs) != 0 {
				t.Fatalf("fallbacks = %+v", fbs)
			}
			if got := ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), nil); !strings.HasPrefix(got, "Codex review") {
				t.Fatalf("status line = %q", got)
			}
		})
	}
}

// TestACodexReviewThatCannotBeHadFallsBack: a missing codex, an unlisted name
// and an answer with no verdict each give the place to the host with a receipt.
func TestACodexReviewThatCannotBeHadFallsBack(t *testing.T) {
	for name, tc := range map[string]struct {
		arrange  func(c *codexRun)
		reason   runner.Reason
		launches int
	}{
		"codex is not on PATH": {func(c *codexRun) {
			c.t.Setenv("PATH", "/usr/bin:/bin")
		}, runner.ReasonAbsent, 0},
		"codex is not on the person's list": {func(c *codexRun) {
			c.listed = []string{}
			c.configure()
		}, runner.ReasonRefused, 0},
		"the answer states no verdict": {func(c *codexRun) {
			codextest.Answered(c.t, c.fake, "It looks fine.\n")
		}, runner.ReasonInvalid, 1},
		"the run breaks": {func(c *codexRun) {
			codextest.Failed(c.t, c.fake, "stream disconnected")
		}, runner.ReasonFailed, 1},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexRun(t, RoleRuthless)
			tc.arrange(c)
			res := c.step()
			v := c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Connected == nil || v.Connected.Status != ConnectedHost {
				t.Fatalf("%+v (%s)", v.Connected, res.Next)
			}
			fbs := c.fallbacks()
			if len(fbs) != 1 || fbs[0].Asked != "codex" || fbs[0].Ran != runner.Host || fbs[0].Reason != tc.reason {
				t.Fatalf("fallbacks = %+v", fbs)
			}
			if n := c.launches(); n != tc.launches {
				t.Fatalf("codex was started %d times, want %d", n, tc.launches)
			}
			c.wantHandOut(RoleRuthless, 0)
		})
	}
}

// walled is the configuration a drive really runs on: the person's own, walled
// to the claude harness with the class map's routes, the roles the person
// routes to codex among those it replaced.
func (c *codexRun) walled() *runner.Config {
	c.t.Helper()
	// A walled launch commits under the checkout's own identity, and refuses
	// without one.
	c.repo.Git("config", "user.name", "Fixture")
	c.repo.Git("config", "user.email", "fixture@example.invalid")
	routes, err := ClassRoutes(layered.Roots{Repo: c.repo.Root(), Home: c.home})
	if err != nil {
		c.t.Fatal(err)
	}
	c.fakeClaudeUnderTheWall()
	// A home of this test's own, so no harness an earlier test's launch was
	// held to stands for this one. The one profile a drive finds has to be
	// there before it is looked for.
	home := c.t.TempDir()
	if err := os.MkdirAll(abcdhome.Path(home, "profiles", "walled"), 0o700); err != nil {
		c.t.Fatal(err)
	}
	p, err := runner.DriveProfile(home, "")
	if err != nil {
		c.t.Fatal(err)
	}
	p = p.ForCheckout(c.repo.Root())
	if _, err := runner.WriteWallSettings(p, runner.SelfBinary()); err != nil {
		c.t.Fatal(err)
	}
	return c.config().Walled(p).WithClassRoutes(routes)
}

// fakeClaudeUnderTheWall puts a claude first on PATH that has this test binary
// play the harness: a walled launch hands its harness none of the test's
// environment, so the script names the mode and the log itself. The mode is the
// one newDriveEnv set, "ok" where no test set one.
func (c *codexRun) fakeClaudeUnderTheWall() {
	c.t.Helper()
	self, err := os.Executable()
	if err != nil {
		c.t.Fatal(err)
	}
	bin, err := filepath.EvalSymlinks(c.t.TempDir())
	if err != nil {
		c.t.Fatal(err)
	}
	mode := os.Getenv(loopFakeEnv)
	if mode == "" {
		mode = "ok"
	}
	script := "#!/bin/sh\n" + loopFakeEnv + "='" + mode + "'\n" + loopFakeLogEnv + "='" + os.Getenv(loopFakeLogEnv) + "'\n" +
		"GORACE='" + os.Getenv("GORACE") + "'\nexport GORACE " + loopFakeEnv + " " + loopFakeLogEnv + "\n" +
		"exec '" + self + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(script), 0o755); err != nil {
		c.t.Fatal(err)
	}
	c.t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestADriveSendsCodexNothing: a drive, on the configuration it really uses,
// marks no place as codex's, hands the review to its own reviewer with a
// receipt saying who made it, and gives an open place a session left to that
// reviewer too.
func TestADriveSendsCodexNothing(t *testing.T) {
	t.Run("a place that falls due", func(t *testing.T) {
		c := codexSetUp(t, RoleRuthless)
		c.claude = true
		c.configure()
		start, err := c.begin()
		if err != nil {
			t.Fatal(err)
		}
		c.start, c.id = start, start.RunID
		implemented(t, c.repo, start.RunID, DefaultStages(), "built.txt")
		newDriveEnv(t, "ok", "claude")
		walled := c.walled()
		c.o.driverIsSelf = true
		res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o,
			Runners{Config: walled, Transcripts: &memTranscripts{}})
		if err != nil {
			t.Fatal(err)
		}
		res.sayUnmade()
		v := c.place(RoleRuthless, 0)
		if v.Connected != nil || v.Verdict == "" {
			t.Fatalf("%+v %+v (%s)\n%s", v, v.Connected, res.Next, c.record())
		}
		fbs := c.fallbacks()
		if len(fbs) != 1 || fbs[0].Asked != runner.Codex || fbs[0].Ran != runner.Claude || fbs[0].Place != v.Return ||
			!strings.Contains(fbs[0].Detail, "a drive asks codex nothing") {
			t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
		}
		if res.Fallback == nil {
			t.Fatalf("the step names no review codex did not make: %s", res.Next)
		}
	})
	t.Run("a place a session left waiting", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		codextest.Failed(t, c.fake, "You've hit your usage limit.")
		c.step()
		c.claude = true
		c.configure()
		walled := c.walled()
		term := &terminal{repoRoot: c.repo.Root(), o: TerminalOptions{Options: Options{Runners: walled},
			Runners: Runners{Config: walled}, Stages: DefaultStages()}}
		_, why, err := term.leftToSession(context.Background(), c.id)
		if err != nil || why != "" {
			t.Fatalf("why = %q, %v", why, err)
		}
		if v := c.place(RoleRuthless, 0); v.Connected == nil || v.Connected.Status != ConnectedHost {
			t.Fatalf("%+v", v.Connected)
		}
		if fbs := c.fallbacks(); len(fbs) != 1 || fbs[0].Ran != runner.Claude {
			t.Fatalf("fallbacks = %+v", fbs)
		}
		if n := c.launches(); n != 1 {
			t.Fatalf("codex was started %d times", n)
		}
	})
}

// TestACodexPlaceIsStateVersion38: a file of an earlier version carrying one is
// not one its version wrote.
func TestACodexPlaceIsStateVersion38(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	stateAtVersion(t, c.repo.Root(), c.id, 37)
	_, err := ReadState(c.repo.Root(), c.id)
	if rf, ok := AsRefusal(err); !ok || !strings.Contains(rf.Reason, "`connected.codex`") {
		t.Fatalf("a version-37 file carrying codex's place: %v", err)
	}
}
