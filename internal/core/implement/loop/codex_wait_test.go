package loop

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/codextest"
	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
)

// What a build's Codex review asks again as it leaves, how long it waits, what
// a start says of it, and how each review that goes to the host instead is
// named (spc-2612300146386688 step 2).

// underSlot runs do once, while the launch holds codex's profile.
func underSlot(t *testing.T, do func()) {
	t.Helper()
	was := codexUnderSlot
	t.Cleanup(func() { codexUnderSlot = was })
	codexUnderSlot = func() {
		codexUnderSlot = was
		do()
	}
}

// onPlace changes the run's first place of role that a model or codex holds.
func (c *connectedRun) onPlace(role string, change func(v *ValidatorRun)) {
	c.t.Helper()
	err := saveRun(c.repo.Root(), c.id, c.o, func(_ *os.Root, st *State) (bool, error) {
		for li := range st.Lanes {
			rounds := st.Lanes[li].Validation
			if len(rounds) == 0 {
				continue
			}
			vs := rounds[len(rounds)-1].Validators
			for i := range vs {
				if vs[i].Role == role && vs[i].Connected != nil {
					change(&vs[i])
					return true, nil
				}
			}
		}
		c.t.Fatal("no held place of " + role)
		return false, nil
	})
	if err != nil {
		c.t.Fatal(err)
	}
}

// writes records model as one that was started on the lane's change, on the
// lane and on each place of the round handed out, as the state holds it.
func (c *connectedRun) writes(model string) {
	c.t.Helper()
	err := saveRun(c.repo.Root(), c.id, c.o, func(_ *os.Root, st *State) (bool, error) {
		l := &st.Lanes[0]
		l.Launched = append(l.Launched, LaunchedWriter{Model: model, After: 0})
		vs := l.Validation[len(l.Validation)-1].Validators
		for i := range vs {
			if len(vs[i].WriterModels) > 0 {
				vs[i].WriterModels = append([]string{model}, vs[i].WriterModels...)
			}
		}
		return true, nil
	})
	if err != nil {
		c.t.Fatal(err)
	}
}

// try takes one step and returns what it came to, a refusal among it.
func (c *codexRun) try(ctx context.Context) (StepResult, error) {
	c.t.Helper()
	cfg := c.config()
	res, err := Drive(ctx, c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	return ConnectedAfterStep(ctx, c.repo.Root(), c.id, res, err, DefaultStages(), c.o, c.pass(cfg))
}

// waits takes one step and returns the time it says to look again, whether
// the step refused for want of an agent to hand out or not.
func (c *codexRun) waits() *time.Time {
	c.t.Helper()
	res, err := c.try(context.Background())
	if err == nil {
		return res.WaitingUntil
	}
	rf, ok := AsRefusal(err)
	if !ok {
		c.t.Fatal(err)
	}
	return rf.WaitingUntil
}

func (c *codexRun) state() []byte {
	c.t.Helper()
	data, err := os.ReadFile(runStatePath(c.repo.Root(), c.id))
	if err != nil {
		c.t.Fatal(err)
	}
	return data
}

// clock gives the run a clock the test moves.
func (c *codexRun) clock() *time.Time {
	now := time.Now().UTC().Truncate(time.Second).Add(time.Second)
	c.o.Now = func() time.Time { return now }
	return &now
}

func (c *codexRun) entries(want string) int {
	return strings.Count(c.record(), want)
}

// Everything a request was prepared under is asked again once codex's profile
// is held: a difference sends nothing, the step says what changed, and the
// record names no model that was not asked.
func TestACodexLaunchAsksAgainOnceItHoldsTheProfile(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(c *codexRun)
		status string
		says   string
	}{
		"codex leaves the list": {func(c *codexRun) { c.listed = []string{}; c.configure() },
			ConnectedWaiting, "oracle.bundled_context_providers"},
		"the repository leaves the list": {func(c *codexRun) { c.repositories = []string{}; c.configure() },
			ConnectedWaiting, "runner.codex.repositories"},
		"the cap changes": {func(c *codexRun) {
			c.oracle = map[string]any{"bundles": map[string]any{"cap_bytes": 900}}
			c.configure()
		},
			ConnectedWaiting, "list or cap for this review changed"},
		"the model changes": {func(c *codexRun) { c.model = "openai/gpt-5.2-codex"; c.configure() },
			ConnectedWaiting, "runner.codex.model changed"},
		"the route is removed": {func(c *codexRun) { c.routed = nil; c.configure() },
			ConnectedWaiting, "no longer routed to codex"},
		"the repository keeps the review at the host": {func(c *codexRun) {
			connectedRepoConfig(c.t, c.connectedRun, `{"oracle":{"review":"host"}}`)
		}, ConnectedHost, "keeps this review with the host"},
		"the model has written the change": {func(c *codexRun) { c.writes("gpt-5.1-codex") },
			ConnectedWaiting, "wrote the change"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexRun(t, RoleRuthless)
			codextest.Answered(t, c.fake, c.says("SHIP"))
			underSlot(t, func() { tc.change(c) })
			res := c.step()
			if n := c.launches(); n != 0 {
				t.Fatalf("codex was started %d times (%s)", n, res.Next)
			}
			v := c.place(RoleRuthless, 0)
			if v.Verdict != "" || v.Connected == nil || v.Connected.Status != tc.status || !strings.Contains(v.Connected.Why, tc.says) {
				t.Fatalf("%+v (%s)\n%s", v.Connected, res.Next, c.record())
			}
			if res.Connected == nil || !strings.Contains(res.Connected.Why, tc.says) {
				t.Fatalf("the step says %+v", res.Connected)
			}
			if said := c.record(); strings.Contains(said, "gpt-5.2") || res.Connected.Model != "" {
				t.Fatalf("a model that was not asked is named: %q\n%s", res.Connected.Model, said)
			}
		})
	}
	t.Run("the place is no longer this call's", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		codextest.Answered(t, c.fake, c.says("SHIP"))
		underSlot(t, func() {
			c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected.ReplyKey = "another" })
		})
		res := c.step()
		if n := c.launches(); n != 0 {
			t.Fatalf("codex was started %d times (%s)", n, res.Next)
		}
		if v := c.place(RoleRuthless, 0); v.Connected.ReplyKey != "another" || v.Connected.Status != ConnectedSent {
			t.Fatalf("another call's place was written: %+v", v.Connected)
		}
	})
}

// limitUntil is codex's words for a used-up allowance naming at, as it prints
// a time in the zone it was started in.
func limitUntil(at time.Time) string {
	at = at.UTC()
	return "You've hit your usage limit. Try again at " + at.Format("Jan 2") + "th, " + at.Format("2006 3:04 PM") + "."
}

// handInAwaited hands in every review and audit the run has out.
func (c *codexRun) handInAwaited() {
	c.t.Helper()
	for _, l := range stateOnDisk(c.t, c.repo.Root(), c.id).Lanes {
		for _, a := range l.Awaits {
			path := filepath.Join(c.repo.Root(), filepath.FromSlash(a.Receipt))
			var body string
			switch a.Role {
			case RoleAuditor:
				body = auditorVerdict(c.t, filepath.Join(filepath.Dir(path), AuditRequestFileName), "MET")
			case RoleSecurity:
				body = briefReturnIn("`Reviewed head: "+c.head()+"`", testReviewerModelLine+"# Review\n\nNothing to fix.\n\n### Verdict\n\nAPPROVE\n")
			default:
				continue
			}
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				c.t.Fatal(err)
			}
			if _, err := Receipt(c.repo.Root(), c.id, a.Receipt, DefaultStages(), c.o); err != nil {
				c.t.Fatal(err)
			}
		}
	}
}

// otherWork takes steps while the run has work beside the reviews that wait,
// handing in what a step hands out to the host. No such step gives a time to
// look again, or starts codex.
func (c *codexRun) otherWork() {
	c.t.Helper()
	launches := c.launches()
	for range 6 {
		res, err := c.try(context.Background())
		until := res.WaitingUntil
		if rf, ok := AsRefusal(err); ok {
			until = rf.WaitingUntil
		} else if err != nil {
			c.t.Fatal(err)
		}
		if n := c.launches(); n != launches {
			c.t.Fatalf("a step before the time started codex (%s)", res.Next)
		}
		if until != nil {
			return
		}
		if strings.Contains(res.Next, "look again at or after") || strings.Contains(res.Next, "again at or after") {
			c.t.Fatalf("a time is given while the run has other work: %s", res.Next)
		}
		c.handInAwaited()
	}
	c.t.Fatalf("no step came to where nothing else can be done\n%s", c.record())
}

// A used-up allowance or a failed sign-in gives the time to look again, once
// nothing else in the run can be done: the reset codex names, else fifteen
// minutes on. A step before it starts no codex and writes nothing, and tries
// that end the same way keep one entry, which names the role, when the wait
// began and the newest time.
func TestACodexWaitGivesTheTimeToLookAgain(t *testing.T) {
	for name, tc := range map[string]struct {
		said  string
		named bool
	}{
		"no reset time named": {said: "You've hit your usage limit. Try again later."},
		"a reset time named":  {named: true},
		"a failed sign-in":    {said: "unexpected status 401 Unauthorized: the token is expired"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexRun(t, RoleRuthless, RoleSecurity)
			now := c.clock()
			said, want := tc.said, now.Add(15*time.Minute)
			if tc.named {
				at := now.Add(time.Hour).Truncate(time.Minute)
				said, want = limitUntil(at), at.Add(time.Minute)
			}
			began := now.Format(time.RFC3339)
			codextest.Failed(t, c.fake, said)
			// The other review and the audit are still to be handed out.
			if got := c.waits(); got != nil {
				t.Fatalf("a time is given while the run has other work: %v\n%s", got, c.record())
			}
			if n := c.launches(); n != 1 {
				t.Fatalf("codex was started %d times: one place's wait is the run's", n)
			}
			c.otherWork()
			before := c.state()
			*now = want.Add(-time.Minute)
			if got := c.waits(); got == nil || !got.Equal(want) {
				t.Fatalf("before the time: look again at %v, want %v", got, want)
			}
			if n := c.launches(); n != 1 {
				t.Fatalf("before the time: codex was started %d times", n)
			}
			if after := c.state(); !bytes.Equal(before, after) {
				t.Fatalf("a step before the time wrote the state:\n%s", c.record())
			}
			const entry = "the ruthless-reviewer's Codex review (gpt-5.1-codex) has waited since "
			waiting := c.entries(entry)
			*now = want
			c.waits()
			if n := c.launches(); n != 2 {
				t.Fatalf("at the time: codex was started %d times", n)
			}
			if got := c.entries(entry); waiting != 1 || got != 1 || !strings.Contains(c.record(), entry+began) {
				t.Fatalf("want one entry naming the role and the start: %d then %d\n%s", waiting, got, c.record())
			}
			if fbs := c.fallbacks(); len(fbs) != 0 {
				t.Fatalf("fallbacks = %+v", fbs)
			}
		})
	}
}

// A connected review that waits gives the time to look again too; a held one
// gives none.
func TestAWaitingConnectedReviewGivesTheTimeToLookAgain(t *testing.T) {
	for name, tc := range map[string]struct {
		arrange func(c *connectedRun)
		status  string
		timed   bool
	}{
		"waiting": {func(c *connectedRun) { c.allows(personsFile{unlisted: true}) }, ConnectedWaiting, true},
		"held":    {func(c *connectedRun) { c.allows(personsFile{}); noVerdictFrom(c.in) }, ConnectedHeld, false},
	} {
		t.Run(name, func(t *testing.T) {
			c := newConnectedRun(t, `["top"]`, "code", "")
			now := time.Now().UTC().Truncate(time.Second).Add(time.Second)
			c.o.Now = func() time.Time { return now }
			tc.arrange(c)
			res := c.step()
			if v := c.place(RoleRuthless, 0); v.Connected == nil || v.Connected.Status != tc.status {
				t.Fatalf("premise: %+v (%s)", v.Connected, res.Next)
			}
			switch {
			case !tc.timed && res.WaitingUntil != nil:
				t.Fatalf("a held review is given a time: %v (%s)", res.WaitingUntil, res.Next)
			case tc.timed && (res.WaitingUntil == nil || !res.WaitingUntil.Equal(now.Add(15*time.Minute))):
				t.Fatalf("look again at %v, want %v (%s)", res.WaitingUntil, now.Add(15*time.Minute), res.Next)
			}
		})
	}
}

// A start says when codex cannot be used as things stand, and why, and goes on.
func TestAStartSaysWhyCodexCannotBeUsed(t *testing.T) {
	profile := func(c *codexRun, name string) string {
		return abcdhome.Path(c.home, "codex", "profiles", "reviewer", name)
	}
	for name, tc := range map[string]struct {
		arrange func(c *codexRun)
		version string
		says    string
	}{
		"no sign-in file": {func(c *codexRun) {
			if err := os.Remove(profile(c, "auth.json")); err != nil {
				c.t.Fatal(err)
			}
		}, codextest.Version, "holds no sign-in"},
		"no passing log for the version": {func(*codexRun) {}, "", "probe"},
		"codex is not installed":         {func(c *codexRun) { c.t.Setenv("PATH", "/usr/bin:/bin") }, codextest.Version, "PATH"},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t, RoleRuthless)
			tc.arrange(c)
			cfg := c.config()
			res, err := Start(c.repo.Root(), "itd-10", Options{noReserve: true, Runners: cfg,
				Codex: func(cfg *runner.Config) *runner.CodexCLI {
					return runner.StandInCodexForTest(cfg, tc.version, filepath.Join(c.home, "nowhere"),
						[]string{"PATH=" + os.Getenv("PATH")})
				}})
			if err != nil {
				t.Fatal(err)
			}
			c.id = res.RunID
			for _, said := range []string{strings.Join(res.Diagnostics, "\n"), c.record()} {
				if !strings.Contains(said, "codex cannot be used as things stand") || !strings.Contains(said, tc.says) {
					t.Fatalf("want %q named:\n%s", tc.says, said)
				}
			}
		})
	}
}

// The start says no reviewer opens the repository's files exactly where that
// is so.
func TestTheStartSaysNoReviewerOpensTheFilesExactlyWhereThatIsSo(t *testing.T) {
	const line = "no code or security reviewer of its lanes opens the repository's files"
	rp := map[string]any{"review": "rp", "rp": map[string]any{"url": "http://127.0.0.1:7777/mcp"}}
	for name, tc := range map[string]struct {
		routed []string
		oracle map[string]any
		repo   string
		want   bool
	}{
		"one role stays with an agent":  {[]string{RoleRuthless}, nil, "", false},
		"both go to codex":              {[]string{RoleRuthless, RoleSecurity}, nil, "", true},
		"the other is sent as text":     {[]string{RoleRuthless}, rp, "", true},
		"the repository keeps one home": {[]string{RoleRuthless, RoleSecurity}, nil, `{"roles":{"security-reviewer":{"runner":"host"}}}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			c := codexSetUp(t, tc.routed...)
			c.oracle = tc.oracle
			c.configure()
			if tc.repo != "" {
				repoConfig(t, c.repo, tc.repo)
			}
			res, err := c.begin()
			if err != nil {
				t.Fatal(err)
			}
			c.id = res.RunID
			if got := strings.Contains(strings.Join(res.Diagnostics, "\n"), line); got != tc.want {
				t.Fatalf("said %v, want %v: %q", got, tc.want, res.Diagnostics)
			}
		})
	}
}

// Each review that goes to the host although its role is routed to codex has a
// receipt and a line in the run's record, once.
func TestAReviewCodexWasNotAskedForIsNamed(t *testing.T) {
	want := func(t *testing.T, c *codexRun, res StepResult, says string) {
		t.Helper()
		fbs := c.fallbacks()
		if len(fbs) != 1 || fbs[0].Role != RoleRuthless || fbs[0].Asked != runner.Codex || fbs[0].Ran != runner.Host ||
			!strings.Contains(fbs[0].Detail, says) {
			t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
		}
		if res.Fallback == nil || !strings.Contains(c.record(), says) {
			t.Fatalf("the step says %+v (%s)\n%s", res.Fallback, res.Next, c.record())
		}
	}
	t.Run("a drive", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		c.o.driverIsSelf = true
		res := c.step()
		want(t, c, res, "a drive asks codex nothing")
		c.step()
		if fbs := c.fallbacks(); len(fbs) != 1 {
			t.Fatalf("named twice: %+v", fbs)
		}
	})
	t.Run("the route is removed while it waits", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		codextest.Failed(t, c.fake, "You've hit your usage limit.")
		c.step()
		c.routed = nil
		c.configure()
		res := c.step()
		want(t, c, res, "no longer route")
		if v := c.place(RoleRuthless, 0); v.Connected.Status != ConnectedHost {
			t.Fatalf("%+v", v.Connected)
		}
	})
}

// A trial asks codex nothing, and names each review it hands out instead, in
// the write that hands it out.
func TestATrialNamesTheReviewCodexDidNotMake(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	asTrial(t, c.repo.Root(), c.id)
	cfg := c.config()
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	if err != nil || res.Awaiting == nil {
		t.Fatalf("%+v %v", res, err)
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || fbs[0].Ran != runner.Host || fbs[0].Place != res.Awaiting.Receipt ||
		!strings.Contains(fbs[0].Detail, "a model trial asks codex nothing") {
		t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
	}
	if v := c.place(RoleRuthless, 0); v.Connected != nil || c.launches() != 0 {
		t.Fatalf("%+v", v.Connected)
	}
	stateAtVersion(t, c.repo.Root(), c.id, 37)
	_, err = ReadState(c.repo.Root(), c.id)
	if rf, ok := AsRefusal(err); !ok || !strings.Contains(rf.Reason, "`place` on fallback receipt") {
		t.Fatalf("a version-37 file naming a receipt's place: %v", err)
	}
}

// Where RepoPrompt answers a review codex gave back, the receipt of that review
// names it as who made it, and there is still one.
func TestTheReceiptNamesTheReviewerThatMadeTheReview(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	codextest.Answered(t, c.fake, "DECLINED "+c.head()+"\n")
	c.step()
	cfg := c.config()
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	if err != nil {
		t.Fatal(err)
	}
	rr := &ReviewRoute{Name: "rp", Reviewer: answering(briefReturnIn("`Reviewed head: "+c.head()+"`", reviewReturn)),
		AgentPrompt: c.pass(cfg).AgentPrompt}
	if res, err = DriveReview(context.Background(), c.repo.Root(), c.id, res, DefaultStages(), c.o, rr); err != nil {
		t.Fatal(err)
	}
	v := c.place(RoleRuthless, 0)
	fbs := c.fallbacks()
	if v.Verdict == "" || len(fbs) != 1 || fbs[0].Asked != runner.Codex || fbs[0].Ran != "rp" || !strings.Contains(fbs[0].Detail, "declined") {
		t.Fatalf("%+v %+v (%s)\n%s", v, fbs, res.Next, c.record())
	}
}

// answering is a reviewer route that returns itself.
type answering string

func (a answering) Review(context.Context, string) (string, error) { return string(a), nil }

// A connected model that reviews a role routed to codex is named on that
// review's one receipt.
func TestAConnectedReviewOfARoleRoutedToCodexIsNamed(t *testing.T) {
	c := newConnectedRun(t, `["top"]`, "code", "")
	c.allows(personsFile{})
	routed := runnerConfig(t, `{"roles":{"ruthless-reviewer":{"runner":"codex"}}}`, "")
	c.route.Runners = routed
	res := c.step()
	v := c.place(RoleRuthless, 0)
	fbs := stateOnDisk(t, c.repo.Root(), c.id).Fallbacks
	if v.Verdict == "" || len(fbs) != 1 || fbs[0].Asked != runner.Codex || fbs[0].Ran != connectedRouteName ||
		fbs[0].Place != v.Return || !strings.Contains(fbs[0].Detail, "work-gemini") {
		t.Fatalf("%+v %+v (%s)", v, fbs, res.Next)
	}
}

// A reset time codex names is taken only within a bound, and the minute it
// names has to end.
func TestACodexResetTimeIsTakenWithinABound(t *testing.T) {
	now := time.Date(2030, time.March, 4, 9, 0, 30, 0, time.UTC)
	minute := now.Truncate(time.Minute)
	for name, tc := range map[string]struct{ named, want time.Time }{
		"none":                        {time.Time{}, now.Add(15 * time.Minute)},
		"later today":                 {minute.Add(time.Hour), minute.Add(time.Hour + time.Minute)},
		"a week on":                   {minute.Add(7 * 24 * time.Hour), minute.Add(7*24*time.Hour + time.Minute)},
		"nine days on":                {minute.Add(9 * 24 * time.Hour), now.Add(15 * time.Minute)},
		"a year far off":              {minute.AddDate(1, 0, 0), now.Add(15 * time.Minute)},
		"the minute not yet ended":    {minute, minute.Add(time.Minute)},
		"a time just past":            {minute.Add(-time.Minute), now.Add(15 * time.Minute)},
		"another zone, the same time": {minute.Add(time.Hour).In(time.FixedZone("east", 9*60*60)), minute.Add(time.Hour + time.Minute)},
	} {
		t.Run(name, func(t *testing.T) {
			p := &placeCall{o: Options{Now: func() time.Time { return now }}}
			k := p.codexJudged(runner.CodexReply{Waits: "the allowance is used up", ResetsAt: tc.named}, landreview.CodexWorth{}, "", nil, "", "")
			if !k.Waits || k.Until == nil || !k.Until.Equal(tc.want) {
				t.Fatalf("until %v, want %v", k.Until, tc.want)
			}
		})
	}
}

// A changed setting ends the wait, in a build and in a drain, whatever time is
// stored.
func TestAChangedSettingEndsTheWait(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(c *codexRun)
		status string
		starts int
	}{
		"a list": {func(c *codexRun) { c.listed = []string{}; c.configure() }, ConnectedHost, 1},
		"the repository's rule": {func(c *codexRun) {
			connectedRepoConfig(c.t, c.connectedRun, `{"oracle":{"review":"host"}}`)
		}, ConnectedHost, 1},
		"the profile": {func(c *codexRun) {
			from := abcdhome.Path(c.home, "codex", "profiles", "reviewer")
			to := abcdhome.Path(c.home, "codex", "profiles", "second")
			if err := os.CopyFS(to, os.DirFS(from)); err != nil {
				c.t.Fatal(err)
			}
			for _, name := range []string{"config.toml", "auth.json"} {
				if err := os.Chmod(filepath.Join(to, name), 0o600); err != nil {
					c.t.Fatal(err)
				}
			}
			if err := os.Chmod(to, 0o700); err != nil {
				c.t.Fatal(err)
			}
			c.profile = "second"
			c.configure()
		}, ConnectedWaiting, 2},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCodexRun(t, RoleRuthless)
			c.clock()
			codextest.Failed(t, c.fake, "You've hit your usage limit.")
			c.step()
			c.otherWork()
			st := DrainState{Lanes: []DrainLane{{Issue: "iss-1", RunID: c.id, Outcome: DrainLaneInProgress}}}
			roots := layered.Roots{Repo: c.repo.Root(), Home: c.home}
			standing := st.drainConnected(c.repo.Root(), DrainOptions{}, roots, c.o.now())
			if len(standing) != 1 || standing[0].due(c.o.now()) {
				t.Fatalf("premise: the drain waits on it: %+v", standing)
			}
			if said := standing[0].said(); !strings.Contains(said, codexWaitEnds) {
				t.Fatalf("the message naming the time does not say a change ends it: %s", said)
			}
			tc.change(c)
			standing = st.drainConnected(c.repo.Root(), DrainOptions{}, roots, c.o.now())
			if len(standing) != 1 || !standing[0].due(c.o.now()) {
				t.Fatalf("the drain's next move does not act on the change: %+v", standing)
			}
			c.waits()
			if v := c.place(RoleRuthless, 0); v.Connected.Status != tc.status || c.launches() != tc.starts {
				t.Fatalf("%+v, %d starts\n%s", v.Connected, c.launches(), c.record())
			}
		})
	}
}

// A drain counts a lane as in work while its run has other work than a Codex
// review that waits.
func TestADrainHoldsNoLaneOnACodexWaitWithOtherWork(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	st := DrainState{Lanes: []DrainLane{{Issue: "iss-1", RunID: c.id, Outcome: DrainLaneInProgress}}}
	roots := layered.Roots{Repo: c.repo.Root(), Home: c.home}
	if standing := st.drainConnected(c.repo.Root(), DrainOptions{}, roots, c.o.now()); len(standing) != 0 {
		t.Fatalf("the security review is still to be handed out: %+v", standing)
	}
	if line := ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), nil); !strings.Contains(line, "other work now") || strings.Contains(line, "at or after") {
		t.Fatalf("status line = %q", line)
	}
}

// A launch queued behind one that has just met the limit sends nothing: the
// time to look again is asked once the profile is held.
func TestAQueuedCodexLaunchSeesTheNewWait(t *testing.T) {
	c := newCodexRun(t, RoleRuthless, RoleSecurity)
	now := c.clock()
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	c.step()
	c.otherWork()
	*now = now.Add(codexRetry)
	// Later than the retry, and near enough to be told as it stands.
	later := now.Add(codexRetry + 5*time.Minute)
	underSlot(t, func() {
		c.onPlace(RoleSecurity, func(v *ValidatorRun) { v.Connected.NotBefore, v.Connected.Profile = &later, "reviewer" })
	})
	got := c.waits()
	if n := c.launches(); n != 1 {
		t.Fatalf("codex was started %d times\n%s", n, c.record())
	}
	if v := c.place(RoleRuthless, 0); v.Connected.Status != ConnectedWaiting || got == nil || !got.Equal(later) {
		t.Fatalf("%+v, look again at %v, want %v\n%s", v.Connected, got, later, c.record())
	}
}

// A step stopped while codex runs gives the place to the host, and says the
// step was stopped.
func TestAStoppedStepKeepsNothingOfCodexs(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	codextest.Answered(t, c.fake, c.says("SHIP"))
	started := filepath.Join(c.fake, "started")
	codextest.Put(t, c.fake, codextest.During, ": > '"+started+"'\nexec /bin/sleep 5\n")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for ctx.Err() == nil {
			if _, err := os.Stat(started); err == nil {
				cancel()
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	defer func() { cancel(); <-done }()
	res, err := c.try(ctx)
	if v := c.place(RoleRuthless, 0); v.Verdict != "" || v.Connected.Status != ConnectedHost {
		t.Fatalf("%+v (%s, %v)", v.Connected, res.Next, err)
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || fbs[0].Reason != reasonInterrupted || !strings.Contains(fbs[0].Detail, "stopped while codex ran") {
		t.Fatalf("fallbacks = %+v", fbs)
	}
}

// What codex answered is on disk before the run's lock is asked for: a step
// that finds it busy loses nothing, and a later one files the answer.
func TestACodexAnswerOutlastsABusyRunLock(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	codextest.Answered(t, c.fake, c.says("SHIP"))
	shortLockTimeout(t)
	lockPatience(t, 0)
	var release func()
	underSlot(t, func() { release = holdRunLock(t, c.repo.Root()) })
	_, err := c.try(context.Background())
	if release == nil {
		t.Fatal("nothing was sent")
	}
	release()
	if rf, ok := AsRefusal(err); !ok || !rf.Contention {
		t.Fatalf("the step ends on the busy lock: %v", err)
	}
	res := c.step()
	c.wantFiled(RoleRuthless, "SHIP")
	if n, fbs := c.launches(), c.fallbacks(); n != 1 || len(fbs) != 0 {
		t.Fatalf("codex was started %d times; %+v (%s)", n, fbs, res.Next)
	}
}

// A place left marked as sent, with nothing kept, stays until no launch of it
// could still answer, then goes to the host.
func TestAStaleSentCodexPlaceGoesToTheHost(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	codextest.Failed(t, c.fake, "You've hit your usage limit.")
	now := c.clock()
	c.step()
	sent := *now
	c.onPlace(RoleRuthless, func(v *ValidatorRun) {
		v.Connected.Status, v.Connected.SentAt, v.Connected.ReplyKey, v.Connected.NotBefore = ConnectedSent, &sent, "gone", nil
	})
	*now = sent.Add(time.Hour)
	res := c.step()
	then := sent.Add(codexStale(c.config(), RoleRuthless)).Format(time.RFC3339)
	if v := c.place(RoleRuthless, 0); v.Connected.Status != ConnectedSent || !strings.Contains(res.Connected.Why, "may still answer") ||
		!strings.Contains(res.Connected.Why, "again at or after "+then) {
		t.Fatalf("%+v %+v", v.Connected, res.Connected)
	}
	*now = sent.Add(3 * time.Hour)
	c.step()
	fbs := c.fallbacks()
	if v := c.place(RoleRuthless, 0); v.Connected.Status != ConnectedHost || len(fbs) != 1 || fbs[0].Reason != reasonInterrupted {
		t.Fatalf("%+v %+v", v.Connected, fbs)
	}
}

// How long a sent place waits for its answer is fixed by the time limit its
// launch was started with: a role's timeout changed afterwards neither retires
// a launch still within it nor puts off the recovery of one that stopped.
func TestACodexLaunchKeepsTheTimeItWasStartedWith(t *testing.T) {
	timed := func(c *codexRun, limit string) {
		c.top = map[string]any{"roles": map[string]any{RoleRuthless: map[string]any{"runner": "codex", "timeout": limit}}}
		c.configure()
	}
	t.Run("shortened while the launch runs", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		timed(c, "3h")
		codextest.Answered(t, c.fake, c.says("SHIP"))
		now := c.clock()
		sent := *now
		then := sent.Add(6*time.Hour + 5*time.Minute).Format(time.RFC3339)
		var next StepResult
		var line string
		underSlot(t, func() {
			timed(c, "45m")
			*now = sent.Add(100 * time.Minute)
			next = c.step()
			line = ConnectedLine(stateOnDisk(t, c.repo.Root(), c.id), currentLane(t, c.repo, c.id), c.config())
		})
		c.step()
		if fbs := c.fallbacks(); len(fbs) != 0 {
			t.Fatalf("a launch still within its time limit was retired: %+v", fbs)
		}
		c.wantFiled(RoleRuthless, "SHIP")
		if next.Connected == nil || !strings.Contains(next.Connected.Why, "again at or after "+then) ||
			!strings.Contains(line, "at or after "+then) {
			t.Fatalf("want the time the launch was started with, %s: %+v %q", then, next.Connected, line)
		}
	})
	t.Run("lengthened after the step stopped", func(t *testing.T) {
		c := newCodexRun(t, RoleRuthless)
		codextest.Failed(t, c.fake, "You've hit your usage limit.")
		now := c.clock()
		sent := *now
		var out ConnectedPlace
		underSlot(t, func() { out = *c.place(RoleRuthless, 0).Connected })
		c.step()
		// The place as the launch had it, under a key nothing is kept for, as if
		// its step had stopped there.
		out.ReplyKey = "gone"
		c.onPlace(RoleRuthless, func(v *ValidatorRun) { v.Connected = &out })
		timed(c, "12h")
		*now = sent.Add(3 * time.Hour)
		c.step()
		fbs := c.fallbacks()
		if v := c.place(RoleRuthless, 0); v.Connected.Status != ConnectedHost || len(fbs) != 1 || fbs[0].Reason != reasonInterrupted {
			t.Fatalf("the recovery was put off by the new setting: %+v %+v", v.Connected, fbs)
		}
	})
}

// Two builds on one profile: a launch that finds the profile held for as long
// as it waits names that as why the host reviews, and a start does not call a
// held profile unusable.
func TestAProfileInUseByAnotherBuild(t *testing.T) {
	c := newCodexRun(t, RoleRuthless)
	release := holdLock(t, abcdhome.Path(c.home, "codex", "locks", "reviewer.lock"))
	defer release()
	cfg := c.config()
	pass := c.pass(cfg)
	if err := pass.Codex(cfg).Usable(context.Background(), RoleRuthless, c.repo.Root()); err != nil {
		t.Fatalf("a profile in use reads as unusable: %v", err)
	}
	busy := pass.Codex
	pass.Codex = func(cfg *runner.Config) *runner.CodexCLI { return busy(cfg).WaitForSlotForTest(20 * time.Millisecond) }
	res, err := Drive(context.Background(), c.repo.Root(), c.id, DefaultStages(), c.o, Runners{Config: cfg})
	if _, err = ConnectedAfterStep(context.Background(), c.repo.Root(), c.id, res, err, DefaultStages(), c.o, pass); err != nil {
		t.Fatal(err)
	}
	fbs := c.fallbacks()
	if len(fbs) != 1 || !strings.Contains(fbs[0].Detail, "in use") {
		t.Fatalf("fallbacks = %+v\n%s", fbs, c.record())
	}
	if n := c.launches(); n != 0 {
		t.Fatalf("codex was started %d times", n)
	}
}

// A drain whose reviews go to codex is refused where the person's lists do not
// admit it, before it reserves anything.
func TestADrainIsRefusedForCodexBeforeItReserves(t *testing.T) {
	repo, bare := reservingDrainRepo(t, "commands/drain.md")
	madeUpPrices(t, 1)
	machineConfig(t, `{"runner":{"codex":{"profile":"reviewer","model":"openai/gpt-5.1-codex"}},`+
		`"roles":{"ruthless-reviewer":{"runner":"codex"}}}`)
	cfg := (&codexRun{connectedRun: &connectedRun{t: t, repo: repo, home: testHome(t)}}).config()
	_, err := Drain(repo.Root(), Options{Runners: cfg}, DrainOptions{})
	rf := mustRefusal(t, err)
	if rf.Stage != StageReview || !strings.Contains(rf.Reason, "codex") {
		t.Fatalf("%+v", rf)
	}
	for _, id := range []string{secondIssue, eligibleIssue} {
		if got := refOf(t, bare, id); got != "" {
			t.Fatalf("the move reserved %s before it refused: %s", id, got)
		}
	}
}
