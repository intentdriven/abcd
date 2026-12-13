package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/testtiming"
)

// originHang is how long the origin hangOrigin sets up keeps any network call
// waiting: the sleep its command runs.
const originHang = 30 * time.Second

// hangOrigin points root's origin at a command that would hang any network
// call for originHang and first leaves a file at the path it returns, so a test
// knows from the file, not the clock, whether anything reached for origin.
func hangOrigin(t *testing.T, root string) (touched string) {
	t.Helper()
	touched = filepath.Join(t.TempDir(), "origin-reached")
	if strings.ContainsAny(touched, " %") {
		t.Fatalf("the marker path %q needs escaping in an ext:: URL", touched)
	}
	gitCmd(t, root, "config", "protocol.ext.allow", "always")
	// git-remote-ext splits the command at spaces, and "% " is its literal
	// space, so sh -c gets the whole of "touch <file>; sleep 30" as one
	// argument. A backslash escapes nothing there: "sleep\ 30" would hand
	// sleep no argument, and it would exit at once instead of hanging.
	gitCmd(t, root, "remote", "set-url", "origin", "ext::sh -c touch% "+touched+";% sleep% "+fmt.Sprint(int(originHang.Seconds())))
	return touched
}

// ownHookBudgets gives the rest of the test budgets of its own, d for the
// hook and d for the status read, for a test that asks what the hook shows
// rather than how fast it shows it: under the shipped second a loaded runner
// can spend the read's share, and the block then says the status is
// unavailable (iss-2610180735158998). TestThePromptHookReturnsInsideItsSecond
// asks the shipped bound.
func ownHookBudgets(t *testing.T, d time.Duration) {
	t.Helper()
	old := hookBudget
	hookBudget = d
	restore := claim.SetPromptReadBudgetForTest(d)
	t.Cleanup(func() {
		restore()
		hookBudget = old
	})
}

// requireOriginUntouched fails the test if anything reached for the origin
// hangOrigin set up.
func requireOriginUntouched(t *testing.T, touched string) {
	t.Helper()
	if _, err := os.Stat(touched); err == nil {
		t.Fatal("the hook reached for origin; want it never to touch the network")
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
}

// TestThePromptHookReturnsInsideItsSecond is C12's bound at the hook: with an
// announcement to show and an origin that would hang any network call, the
// status read keeps the hook inside its one-second budget and never reaches
// for origin. Each of three tries runs in a checkout of its own, so each has
// the announcement still to show. The bound is a testtiming.Bound, so a slow
// runner is scaled there rather than the tolerance widened by hand
// (iss-2612130829585719): before each try the hook runs once with no time for
// the status read, which is its own work, the reference; the try may take that
// plus what the shipped read budget and its write reserve allow, a timer's
// time a slow runner does not stretch, and never less than the shipped
// second, which is the whole bound on a machine where the hook's own work is
// quick. So the test judges only what the status read adds to the hook: a
// hook whose read outruns its budget fails. Growth in the hook's own work is
// not judged here, on any machine, since the reference grows with it; the
// logged times show it, and an absolute bound on the whole hook is what
// flaked on a slow runner, so none is held here. Two
// tries over the bound fail the test, so one spike is absorbed and a hook that
// is usually slow is not; a try that does not come back well inside the
// origin's hang (testtiming.CutShort) fails it too, so the one try forgiven is
// a spike, never a hang. Each try's times are reported on every run, in CI's
// job summary too (testtiming.Report). At least one try must show the
// announcement, so the shipped budgets are enough to show it and a hook that
// skipped the read would not pass. Whether origin was reached is decided by
// the file hangOrigin's command leaves, checked after each try and again
// after the last, never by the clock.
func TestThePromptHookReturnsInsideItsSecond(t *testing.T) {
	const tries = 3
	bound := testtiming.Bound{Ratio: 1, Allowance: claim.PromptBlockBudgetForTest(), Floor: hookBudget}
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	w := newReserveWorld(t)
	octo := w.clone(t, "octo", octoMail)
	t.Cleanup(claim.WaitPromptReadsForTest)
	if code, _, stderr := reserveRun(t, octo, "announce", "merging", "1012"); code != 0 {
		t.Fatalf("announce: exit %d, %s", code, stderr)
	}
	over, shown := 0, 0
	var markers []string
	for i := 1; i <= tries; i++ {
		pat := w.clone(t, fmt.Sprintf("pat%d", i), "5+pat@users.noreply.github.com")
		if code, _, stderr := reserveRun(t, pat, "status"); code != 0 {
			t.Fatalf("status: exit %d, %s", code, stderr)
		}
		touched := hangOrigin(t, pat)
		markers = append(markers, touched)
		// runHook runs the hook in this process, so the time around it is
		// the hook's own, from its start to its last write: no process start
		// or exit is in it. With no read budget the status block says at once
		// that no time was left, reads nothing and keeps nothing shown, so
		// the try after it still has the announcement to show.
		restore := claim.SetPromptReadBudgetForTest(0)
		start := time.Now()
		runHook(t, hookInputJSON(t, fmt.Sprintf("s-own-%d", i), pat, "hello there"), "hook", "prompt-router")
		own := time.Since(start)
		restore()
		start = time.Now()
		out, _ := runHook(t, hookInputJSON(t, fmt.Sprintf("s-bound-%d", i), pat, "hello there"), "hook", "prompt-router")
		took := time.Since(start)
		showed := strings.Contains(out, "- "+heldBy(t, octo)+" (claimed): merging #1012, for 30 min\n")
		testtiming.Report(t, "try %d: the hook took %s against a bound of %s, its own work %s, showing the announcement: %t", i, took, bound.Limit(own), own, showed)
		requireOriginUntouched(t, touched)
		if err := testtiming.CutShort.Check(fmt.Sprintf("try %d", i), took, originHang); err != nil {
			t.Fatalf("%v; want the hook never to wait on the hung origin", err)
		}
		if err := bound.Check(fmt.Sprintf("try %d", i), took, own); err != nil {
			t.Log(err)
			over++
		}
		if showed {
			shown++
		}
	}
	for _, touched := range markers {
		requireOriginUntouched(t, touched)
	}
	if over >= 2 {
		t.Fatalf("%d of %d tries took over the hook's bound; want at most one", over, tries)
	}
	if shown == 0 {
		t.Fatalf("no try showed the announcement; want the shipped budgets enough to show it")
	}
}

// TestThePromptHookShowsEachAnnouncementOnce is C6 at the hook: after a fetch
// brought an announcement in, the next prompt's injected text carries it,
// rendered from its fields, with the grants-nothing line, with an origin that
// would hang any network call and is never reached; the prompt after shows it
// no more; and a rules.json that will not load does not switch it off. Its
// budgets are its own (ownHookBudgets).
func TestThePromptHookShowsEachAnnouncementOnce(t *testing.T) {
	ownHookBudgets(t, 10*time.Second)
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	w := newReserveWorld(t)
	octo := w.clone(t, "octo", octoMail)
	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
	t.Cleanup(claim.WaitPromptReadsForTest)
	if code, _, stderr := reserveRun(t, octo, "announce", "merging", "1012"); code != 0 {
		t.Fatalf("announce: exit %d, %s", code, stderr)
	}
	if code, _, stderr := reserveRun(t, pat, "status"); code != 0 {
		t.Fatalf("status: exit %d, %s", code, stderr)
	}
	touched := hangOrigin(t, pat)

	out, _ := runHook(t, hookInputJSON(t, "s-status", pat, "hello there"), "hook", "prompt-router")
	for _, want := range []string{claim.NotesHeading + "\n", "- " + heldBy(t, octo) + " (claimed): merging #1012, for 30 min\n", claim.GrantsNothing + "\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the hook's text:\n%s\nwant it to carry %q", out, want)
		}
	}
	again, _ := runHook(t, hookInputJSON(t, "s-status", pat, "hello again"), "hook", "prompt-router")
	if strings.Contains(again, claim.NotesHeading) {
		t.Fatalf("the second prompt shows the status again:\n%s", again)
	}
	requireOriginUntouched(t, touched)

	// A second announcement, then a rules.json that will not load: the
	// status block is still emitted, in both forms.
	gitCmd(t, pat, "remote", "set-url", "origin", w.origin)
	if code, _, stderr := reserveRun(t, octo, "announce", "merged", "1012"); code != 0 {
		t.Fatalf("announce: exit %d, %s", code, stderr)
	}
	if code, _, stderr := reserveRun(t, pat, "status"); code != 0 {
		t.Fatalf("status: exit %d, %s", code, stderr)
	}
	writeRepoRules(t, pat, `{"schema_version": 1, "domains": `)
	env := routerJSON(t, "s-status", pat, "hello")
	if env.Error == "" || !strings.Contains(env.Text, "- "+heldBy(t, octo)+" (claimed): merged #1012, for 30 min\n") {
		t.Fatalf("with rules.json unreadable, the envelope = %+v; want the error and the status block", env)
	}
	if code, _, stderr := reserveRun(t, octo, "announce", "asking", "1012"); code != 0 {
		t.Fatalf("announce: exit %d, %s", code, stderr)
	}
	if code, _, stderr := reserveRun(t, pat, "status"); code != 0 {
		t.Fatalf("status: exit %d, %s", code, stderr)
	}
	plain, _ := runHook(t, hookInputJSON(t, "s-status", pat, "hello"), "hook", "prompt-router")
	if !strings.Contains(plain, "- "+heldBy(t, octo)+" (claimed): asking #1012, for 30 min\n") {
		t.Fatalf("with rules.json unreadable, the plain hook:\n%s\nwant the status block", plain)
	}
}

// slowPayload is a hook payload that arrives after a delay, as from a host
// that writes it late: the hook's first step, reading it, takes that long.
type slowPayload struct {
	r     io.Reader
	delay time.Duration
	once  bool
}

func (p *slowPayload) Read(b []byte) (int, error) {
	if !p.once {
		p.once = true
		time.Sleep(p.delay)
	}
	return p.r.Read(b)
}

// runSlowHook runs the prompt hook in this process with a payload that takes
// delay to arrive, under budget.
func runSlowHook(t *testing.T, payload string, delay, budget time.Duration) string {
	t.Helper()
	old := hookBudget
	hookBudget = budget
	defer func() { hookBudget = old }()
	cmd := NewRootCommand()
	var so, se bytes.Buffer
	cmd.SetOut(&so)
	cmd.SetErr(&se)
	cmd.SetIn(&slowPayload{r: strings.NewReader(payload), delay: delay})
	cmd.SetArgs([]string{"hook", "prompt-router"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("hook exited non-zero: %v\n%s", err, se.String())
	}
	return so.String()
}

// TestTheHooksDeadlineStartsWithTheHook is C12's one deadline: it is set when
// the hook starts, before its first step, not when the status read does, so
// what the steps before the read take comes out of the read's share. With a
// payload that takes 500 ms to arrive against a 600 ms budget, nothing is
// left for the read: the block says the status is unavailable, and nothing
// is kept shown. Set any later, the read would have 450 ms, ample for one
// announcement. The same payload with time to spare after it leaves the read
// its time, and the announcement is shown. That half's budgets are the
// test's own: the hook's is the payload's delay plus readSpare, and the
// read's cap is readSpare in place of its shipped 600 ms. Under the shipped
// one second the read had at most 350 ms after the payload, less what the
// steps before it took, and a loaded merge-queue runner spent that
// (iss-2610180712063858). The first half keeps the shipped read cap and its
// tight budget: the read's deadline is the hook's less 150 ms, which the
// payload has already passed, so load only makes its "unavailable" surer.
func TestTheHooksDeadlineStartsWithTheHook(t *testing.T) {
	const delay, tight, readSpare = 500 * time.Millisecond, 600 * time.Millisecond, 10 * time.Second
	t.Setenv("ABCD_RULES_STATE_DIR", t.TempDir())
	w := newReserveWorld(t)
	octo := w.clone(t, "octo", octoMail)
	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
	if code, _, stderr := reserveRun(t, octo, "announce", "merging", "1012"); code != 0 {
		t.Fatalf("announce: exit %d, %s", code, stderr)
	}
	if code, _, stderr := reserveRun(t, pat, "status"); code != 0 {
		t.Fatalf("status: exit %d, %s", code, stderr)
	}
	out := runSlowHook(t, hookInputJSON(t, "s-spent", pat, "hello there"), delay, tight)
	if !strings.Contains(out, "status unavailable: no time was left to read it at this prompt; `abcd status` reads it without this prompt's deadline\n") || strings.Contains(out, "merging #1012") {
		t.Fatalf("with the hook's first step taking most of its budget, the hook's text:\n%s\nwant the status unavailable", out)
	}
	defer claim.SetPromptReadBudgetForTest(readSpare)()
	again := runSlowHook(t, hookInputJSON(t, "s-spent", pat, "hello again"), delay, delay+readSpare)
	if !strings.Contains(again, "- "+heldBy(t, octo)+" (claimed): merging #1012, for 30 min\n") {
		t.Fatalf("the next prompt, with time left after the payload:\n%s\nwant the announcement, never shown", again)
	}
}
