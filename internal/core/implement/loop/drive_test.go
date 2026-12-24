package loop

// drive_test.go proves the process driver (spc-2609202134338445 piece 3) and
// the runner's loop half (itd-2609201916056194 phase 2) without a model or a
// real harness. The test binary re-executes itself under the name of the
// harness a test puts on PATH (claude, opencode), and TestMain, seeing
// ABCD_LOOP_FAKE_HARNESS, plays that harness. PATH holds the fake's directory
// alone, so no real harness on the machine can be reached.
//
// The events each fake prints follow what the harnesses document, read on
// 2026-09-30. The claude CLI (code.claude.com/docs/en/headless): print mode's
// stream-json output is one JSON object per line, the system/init event
// carries the session metadata including the model, and the last line is a
// result message with the final text and the session; --bare skips hooks,
// plugins, MCP servers and CLAUDE.md, and never reads OAuth credentials or the
// keychain; dontAsk denies every call that would otherwise prompt while the
// --allowedTools entries run, and a shell launch names the guard as its
// --permission-prompt-tool instead (dcn-2610161624025493). opencode (opencode.ai/docs/cli): `run --format
// json` prints "raw JSON events", --pure (a global flag) runs "without
// external plugins", --dir, --file and --model provider/model; the page does
// NOT document the events' shape, so the step_start/text/step_finish lines
// with a sessionID and a part are the adapter's assumption, and the live
// shape is owed to a person's check.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/runner"
	"github.com/intentdriven/abcd/internal/core/runstop"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testshard"
)

const (
	loopFakeEnv    = "ABCD_LOOP_FAKE_HARNESS"
	loopFakeLogEnv = "ABCD_LOOP_FAKE_LOG"
	// loopFakeReceiptEnv names the file the "receipt" mode writes as the
	// implementer's receipt, and loopFakeReceiptModel the model its claude
	// init event reports.
	loopFakeReceiptEnv   = "ABCD_LOOP_FAKE_RECEIPT"
	loopFakeReceiptModel = "claude-opus-5-5"
)

// shippedReviewers is BundledReviewers as the binary ships it, kept before
// TestMain gives the package's fixtures the pair.
var shippedReviewers []string

func TestMain(m *testing.M) {
	if mode := os.Getenv(loopFakeEnv); mode != "" {
		os.Exit(loopFakeHarness(mode))
	}
	announceBeforePush = noAnnouncement
	// The package's fixtures run two reviewers per role, the pair abcd's own
	// repository configures in review.reviewers: the judge, the disagreement
	// and the two-out step tests need a pair, and the bundled default is one
	// (iss-2612021707229946). The test of the bundled set puts the shipped
	// list back for its own run.
	shippedReviewers = BundledReviewers
	BundledReviewers = []string{ClassResearch, ClassDefault}
	// A stop on the machine running the tests stops no test: a test of the stop
	// names its own fixture home (stop_test.go).
	defaultStopHome = func() string { return "" }
	accountStopHome = func() string { return "" }
	stopReadingOff = true
	// Nor does a test read the machine's own launch ledger: a test of it names
	// its own fixture home (resume_test.go).
	launchLedgerHome = func() string { return "" }
	// Nor does a lane's review sheet go under the machine's own home: a test of
	// the sheet names its own (sheet_test.go).
	reviewSheetHome = func() (string, error) { return "", nil }
	// Nor does a lane's landing keep its report in the machine's own home: a
	// test of the report names its own (land_test.go).
	landingReportHome = func() string { return "" }
	runstop.WellKnownFolder = func() string { return "" }
	// The package is too long for one test process under the preflight's
	// package budget (iss-2610251004378066).
	if code, ok := testshard.ShardBy(loopShardWeights); ok {
		os.Exit(code)
	}
	gittest.NoExitSleep()
	// Nor does a test reach the machine's own GitHub login, which CI lacks.
	cleanup, err := gittest.HideGHLogin()
	if err != nil {
		fmt.Fprintln(os.Stderr, "loop tests: cannot hide the machine's gh login:", err)
		os.Exit(1)
	}
	// Nor does a drive's preflight checkout go under the machine's own home: a
	// test of where it goes names its own (terminal_checkout_test.go).
	checkoutHome, err := os.MkdirTemp("", "loop-preflight-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "loop tests: cannot make a home for the preflight checkouts:", err)
		os.Exit(1)
	}
	preflightCheckoutHome = func() (string, error) { return checkoutHome, nil }
	code := m.Run()
	cleanup()
	removeFixtureWorlds()
	removeBuiltAbcd()
	_ = os.RemoveAll(checkoutHome)
	os.Exit(code)
}

// loopFakeHarness plays the harness its launch names: opencode's argv starts
// with "run". It writes what it was launched with under the log directory,
// then, by mode, writes the receipt its prompt names (a reviewer's return for
// a reviewer, an implementer's receipt otherwise) or does not.
func loopFakeHarness(mode string) int {
	if mode == goraceFakeMode {
		fmt.Print(os.Getenv("GORACE"))
		return 0
	}
	// opencode asked for the permission rules a run would have, which is no
	// launch of a role: it answers with its own default, and with access once
	// the run's configuration gives some.
	if len(os.Args) > 1 && os.Args[1] == "debug" {
		action := "ask"
		if raw, err := os.ReadFile(os.Getenv("OPENCODE_CONFIG")); err == nil && strings.Contains(string(raw), `"permission"`) {
			action = "allow"
		}
		fmt.Printf(`{"permission":[{"permission":"external_directory","pattern":"*","action":%q}]}`+"\n", action)
		return 0
	}
	name := "claude"
	if len(os.Args) > 1 && os.Args[1] == "run" {
		name = "opencode"
	}
	if dir := os.Getenv(loopFakeLogEnv); dir != "" {
		argv, _ := json.Marshal(os.Args[1:])
		_ = os.WriteFile(filepath.Join(dir, name+".argv.json"), argv, 0o600)
		// One line per launch, so a test can count them.
		if f, err := os.OpenFile(filepath.Join(dir, name+".launches"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = f.WriteString("launched\n")
			_ = f.Close()
		}
	}
	prompt := os.Args[len(os.Args)-1]
	field := func(prefix string) string {
		sc := bufio.NewScanner(strings.NewReader(prompt))
		for sc.Scan() {
			if v, ok := strings.CutPrefix(sc.Text(), prefix); ok {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	if mode == terminalFakeMode {
		mode = terminalFakeTurn(field("You are the "))
	}
	if mode == "noshape" {
		_ = os.WriteFile(field("Receipt: "), []byte("not a receipt\n"), 0o600)
	}
	if mode == "leaveopen" {
		// A child in a session of its own, so out of this launch's process
		// group, holding this launch's stdout after it exits; its pid is logged
		// so the test can end it. The launch then answers as asked.
		child := exec.Command("/bin/sleep", "30")
		child.Stdout = os.Stdout
		child.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if child.Start() == nil {
			if dir := os.Getenv(loopFakeLogEnv); dir != "" {
				_ = os.WriteFile(filepath.Join(dir, name+".left.pid"), []byte(strconv.Itoa(child.Process.Pid)), 0o600)
			}
		}
		mode = "ok"
	}
	if mode == "ratelimit" {
		// The claude CLI cut off by a rate limit mid-work: an edit left
		// uncommitted in the worktree it runs in, a partial receipt, and the
		// rejected rate_limit_event and error result its stream carries.
		_ = os.WriteFile("halfway.txt", []byte("half done\n"), 0o600)
		_ = os.WriteFile(field("Receipt: "), []byte(`{"schema_version": 1, "run_id": "`), 0o600)
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-3","model":"gemma-test-1","plugins":[]}`)
		resets := os.Getenv(terminalResetEnv)
		if resets == "" {
			resets = "1791000000"
		}
		fmt.Println(`{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":` + resets + `,"rateLimitType":"five_hour"},"session_id":"fake-session-3"}`)
		fmt.Println(`{"type":"result","subtype":"success","is_error":true,"result":"limit reached","session_id":"fake-session-3"}`)
		return 1
	}
	if mode == "spentcrash" || mode == "retrycrash" || mode == "apicrash" || mode == "accountzero" {
		// A launch past its init event that failed: having spent, stuck
		// retrying, naming an API status, or on a zero exit with nothing spent.
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-5","model":"gemma-test-1","tools":[],"plugins":[]}`)
		switch mode {
		case "spentcrash":
			fmt.Println(`{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"output_tokens":4}}}`)
		case "retrycrash":
			fmt.Println(`{"type":"system","subtype":"api_retry","attempt":1,"max_retries":10,"retry_delay_ms":500,"error_status":null,"error":"unknown"}`)
		case "apicrash":
			fmt.Println(`{"type":"result","subtype":"success","is_error":true,"api_error_status":503,"result":"unavailable"}`)
		case "accountzero":
			fmt.Println(`{"type":"result","subtype":"error_during_execution","is_error":true,"result":"gave up"}`)
			return 0
		}
		return 1
	}
	if mode == "authcrash" {
		// A login past its time limit (iss-2612071552382466): an assistant message
		// whose error is authentication_failed, a failed result naming no API status,
		// and exit 1. A synthetic stream, carrying no account data.
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-6","model":"gemma-test-1","tools":[],"plugins":[]}`)
		fmt.Println(`{"type":"assistant","message":{"content":[{"type":"text","text":"Failed to authenticate"}]},"error":"authentication_failed","is_api_error_message":true}`)
		fmt.Println(`{"type":"result","subtype":"success","is_error":true,"api_error_status":null,"result":"Failed to authenticate: log in again"}`)
		return 1
	}
	if mode == "startedcrash" {
		// A launch that reached its init event and then failed.
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-4","model":"gemma-test-1","plugins":[]}`)
		return 1
	}
	if mode == "notloggedin" {
		// The claude CLI run with --bare and no API key in its environment
		// (iss-2611012047534449): nothing on stdout, the cause on stderr's
		// first line, and a non-zero exit.
		fmt.Fprintln(os.Stderr, "Not logged in · Please run /login")
		fmt.Fprintln(os.Stderr, "a second line the pause does not carry")
		return 1
	}
	if mode == "hang" {
		// A harness that does not finish, with a child of its own in its
		// process group: both pids are logged, the child's first, so a test
		// can stop the run and see that neither outlived it.
		if dir := os.Getenv(loopFakeLogEnv); dir != "" {
			child := exec.Command("/bin/sleep", "60")
			if child.Start() == nil {
				_ = os.WriteFile(filepath.Join(dir, name+".child.pid"), []byte(strconv.Itoa(child.Process.Pid)), 0o600)
			}
			_ = os.WriteFile(filepath.Join(dir, name+".pid"), []byte(strconv.Itoa(os.Getpid())), 0o600)
		}
		time.Sleep(60 * time.Second)
		return 0
	}
	if answer, ok := strings.CutPrefix(mode, "judge-"); ok {
		// The drain's judge (judgement.go): the answer the routed brief asks
		// for, naming the issue the brief names and no digest, which abcd
		// computes itself. It logs the directory it was started in, what that
		// directory held, and the brief, since the directory is removed once
		// the move has read the answer.
		brief, _ := os.ReadFile(field("Brief: "))
		if dir := os.Getenv(loopFakeLogEnv); dir != "" {
			cwd, _ := os.Getwd()
			var held []string
			if es, err := os.ReadDir("."); err == nil {
				for _, e := range es {
					held = append(held, e.Name())
				}
			}
			mode := ""
			if fi, err := os.Stat("."); err == nil {
				mode = fi.Mode().Perm().String()
			}
			where, _ := json.Marshal(map[string]any{"cwd": cwd, "held": held, "mode": mode})
			_ = os.WriteFile(filepath.Join(dir, name+".judge-dir.json"), where, 0o600)
			_ = os.WriteFile(filepath.Join(dir, name+".judge-brief.md"), brief, 0o600)
		}
		issue := ""
		for _, line := range strings.Split(string(brief), "\n") {
			if v, ok := strings.CutPrefix(line, "- id: "); ok && issue == "" {
				issue = v
			}
		}
		a := map[string]any{"schema_version": DrainJudgementSchemaVersion, "issue": issue, "answer": answer,
			"reason": "the fake judge's reason"}
		if answer == JudgementYes {
			a["kind"] = HandBackTrustRule
		}
		body, _ := json.Marshal(a)
		_ = os.WriteFile(field("Receipt: "), body, 0o600)
	}
	if mode == "ok" || mode == "metered" || strings.HasPrefix(mode, "model-") {
		body := "{}\n"
		if role := field("You are the "); strings.HasPrefix(role, RoleRuthless) {
			body = briefReturn(field("Brief: "), reviewReturn)
		}
		_ = os.WriteFile(field("Receipt: "), []byte(body), 0o600)
	}
	if mode == "lengthstop" {
		// A reviewer whose return reads as whole and whose launch reports it was
		// stopped for length.
		_ = os.WriteFile(field("Receipt: "), []byte(briefReturn(field("Brief: "), reviewReturn)), 0o600)
		if name == "opencode" {
			fmt.Println(`{"type":"step_start","sessionID":"ses_fake2","part":{"type":"step-start"}}`)
			fmt.Println(`{"type":"step_finish","sessionID":"ses_fake2","part":{"type":"step-finish","reason":"length"}}`)
			return 0
		}
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-2","model":"gemma-test-1","plugins":[]}`)
		fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-2","stop_reason":"max_tokens"}`)
		return 0
	}
	if mode == "headonretry" {
		// A reviewer that leaves the head out until a brief says what is missing.
		body := reviewReturn
		if raw, err := os.ReadFile(field("Brief: ")); err == nil && strings.Contains(string(raw), retryHeading) {
			body = briefReturn(field("Brief: "), reviewReturn)
		}
		_ = os.WriteFile(field("Receipt: "), []byte(body), 0o600)
	}
	if mode == "receipt" {
		// An implementer that writes the lane receipt the test prepared, in
		// whatever shape the test gave it (iss-2611022247103872: one with no
		// model), as the agent its runner launched would.
		if body, err := os.ReadFile(os.Getenv(loopFakeReceiptEnv)); err == nil {
			_ = os.WriteFile(field("Receipt: "), body, 0o600)
		}
	}
	if name == "opencode" {
		fmt.Println(`{"type":"step_start","sessionID":"ses_fake2","part":{"type":"step-start"}}`)
		fmt.Println(`{"type":"text","sessionID":"ses_fake2","part":{"type":"text","text":"done"}}`)
		fmt.Println(`{"type":"step_finish","sessionID":"ses_fake2","part":{"type":"step-finish"}}`)
		return 0
	}
	model := "gemma-test-1"
	switch mode {
	case "model-huge":
		model = strings.Repeat("m", 5<<20)
	case "model-ctrl":
		model = "fake\x1b[2Jmodel\r\n"
	case "receipt":
		model = loopFakeReceiptModel
	}
	init, _ := json.Marshal(map[string]any{"type": "system", "subtype": "init", "session_id": "fake-session-2", "model": model, "plugins": []any{}})
	if mode == "metered" {
		// The claude CLI 2.1's init and result events as they meter a run
		// (internal/core/runner's real-stream fixture, reduced).
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-2","model":"claude-haiku-5-5","claude_code_version":"2.1.302","plugins":[]}`)
		fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-2","stop_reason":"end_turn",` +
			`"total_cost_usd":0.0038,"usage":{"input_tokens":2,"output_tokens":76,"cache_read_input_tokens":11228,"cache_creation_input_tokens":18650},` +
			`"modelUsage":{"claude-haiku-5-5":{"provider":"firstParty"}}}`)
		return 0
	}
	fmt.Println(string(init))
	fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-2"}`)
	return 0
}

// briefReturn is body as the reviewer's brief at path asks for it.
func briefReturn(path, body string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return body
	}
	return briefReturnIn(string(raw), body)
}

// briefReturnIn is body as a brief's or a request's text asks for it: opening with the
// line it names and naming that head in its Verdict section, as it was when the text
// asks for none.
func briefReturnIn(text, body string) string {
	if m := regexp.MustCompile("`Reviewed head: ([0-9a-f]+)`").FindStringSubmatch(text); m != nil {
		return "Reviewed head: " + m[1] + "\n\n" + namingHead(body, m[1])
	}
	return body
}

// reviewReturn is a ruthless reviewer's return, the same bytes whichever route
// wrote it.
const reviewReturn = testReviewerModelLine + "# Review\n\nNothing to fix.\n\n### Verdict\n\nSHIP\n"

// driveEnv is one test's harness set-up: the fakes on a PATH of their own and
// the log they write.
type driveEnv struct{ bin, log string }

func newDriveEnv(t *testing.T, mode string, harnesses ...string) driveEnv {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	e := driveEnv{bin: filepath.Join(root, "bin"), log: filepath.Join(root, "log")}
	for _, d := range []string{e.bin, e.log} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range harnesses {
		if err := os.Symlink(self, filepath.Join(e.bin, h)); err != nil {
			t.Fatal(err)
		}
	}
	// git stays reachable: it is no harness, and the loop's root-commit
	// lookup (the run's outage, the lane's store) refuses on a git that
	// cannot start rather than reading the checkout as one with no root
	// commit (iss-2610051434156079).
	if git, err := exec.LookPath("git"); err == nil {
		if err := os.Symlink(git, filepath.Join(e.bin, "git")); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", e.bin)
	t.Setenv(loopFakeEnv, mode)
	t.Setenv(loopFakeLogEnv, e.log)
	return e
}

func (e driveEnv) argv(t *testing.T, harness string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(e.log, harness+".argv.json"))
	if err != nil {
		t.Fatalf("the %s fake was not launched: %v", harness, err)
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// runnerConfig reads a runner configuration from a machine and a repository
// config file written for the test.
func runnerConfig(t *testing.T, machine, repo string) *runner.Config {
	t.Helper()
	r := layered.Roots{Repo: t.TempDir(), Home: t.TempDir()}
	for path, body := range map[string]string{
		abcdhome.Path(r.Home, "config.json"):          machine,
		filepath.Join(r.Repo, ".abcd", "config.json"): repo,
	} {
		if body == "" {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c, err := runner.Load(r)
	if err != nil {
		t.Fatalf("runner config: %v", err)
	}
	return c
}

// memTranscripts is a transcript store that keeps what it is handed.
type memTranscripts struct{ stored []string }

func (m *memTranscripts) Store(name string, req runner.Request, _ runner.Answer, raw []byte) error {
	m.stored = append(m.stored, name+" "+req.Role+" "+fmt.Sprint(len(raw) > 0))
	return nil
}

// driveSteps is fakeSteps with a worktree the runner can run in and an
// implement stage whose verifier reads the receipt the agent wrote.
func driveSteps(worktree string) Stages {
	return Stages{
		{Name: StageWorktree, Piece: 6, Run: func(c Context, l *Lane) (Outcome, error) {
			l.Branch, l.Worktree, l.BaseSHA = "build/"+l.ID, worktree, driveBase
			return Outcome{Note: "worktree done"}, nil
		}},
		{Name: StageBrief, Piece: 5, Run: func(c Context, l *Lane) (Outcome, error) {
			l.Brief = RunRelDir + "/brief.md"
			return Outcome{Note: "brief done"}, nil
		}},
		{Name: StageImplement, Piece: 7,
			Run: func(c Context, l *Lane) (Outcome, error) {
				return Outcome{Await: &Await{Role: RoleImplementer, Brief: filepath.Join(c.RepoRoot, l.Brief),
					Receipt: filepath.Join(c.RepoRoot, "receipt-"+l.ID+".json")}}, nil
			},
			Verify: func(c Context, l *Lane, receipt string) error {
				raw, err := os.ReadFile(receipt)
				if err != nil || strings.TrimSpace(string(raw)) != "{}" {
					return refuse("receipt", "", l.ID, "no receipt the contract accepts at "+receipt, "write it, then hand it back")
				}
				l.Receipts = append(l.Receipts, ReceiptRecord{Role: RoleImplementer, Receipt: receipt})
				return nil
			}},
		{Name: StageValidate, Piece: 8, Run: func(Context, *Lane) (Outcome, error) { return Outcome{Note: "validate done"}, nil }},
		{Name: StageLand, Piece: 9, Run: func(Context, *Lane) (Outcome, error) { return Outcome{Note: "land done"}, nil }},
	}
}

// driveBase is the commit driveSteps' worktree stage cuts a lane from.
const driveBase = "0123456789abcdef0123456789abcdef01234567"

// startToImplement starts a run and takes its lane to the implement stage.
func startToImplement(t *testing.T) (root, id string, steps Stages, o Options) {
	t.Helper()
	repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
	start, err := startedOnce(t, repo, "itd-10")
	if err != nil {
		t.Fatal(err)
	}
	wt := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo.Root(), filepath.FromSlash(RunRelDir), "brief.md"), []byte("# brief\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	steps = driveSteps(wt)
	clock := time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC)
	o = Options{Now: func() time.Time { return clock }}
	for range 2 {
		if _, err := advance(repo.Root(), start.RunID, steps, o); err != nil {
			t.Fatal(err)
		}
	}
	return repo.Root(), start.RunID, steps, o
}

// TestAnUnsetRouteLeavesTheAwaitAndTheStateByteIdentical is criterion 2: with
// no runner configured, the driven step hands the host exactly what a plain
// step hands it, and writes exactly the same state.
func TestAnUnsetRouteLeavesTheAwaitAndTheStateByteIdentical(t *testing.T) {
	root, id, steps, o := startToImplement(t)
	newDriveEnv(t, "ok", "claude", "opencode")
	path := filepath.Join(root, filepath.FromSlash(StateRelPath(id)))
	before := stateBytes(t, root, id)

	plain, err := advance(root, id, steps, o)
	if err != nil {
		t.Fatal(err)
	}
	plainState := stateBytes(t, root, id)
	if err := os.WriteFile(path, before, 0o600); err != nil {
		t.Fatal(err)
	}
	store := &memTranscripts{}
	driven, err := Drive(context.Background(), root, id, steps, o, Runners{Config: runnerConfig(t, "", ""), Transcripts: store})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plain, driven) {
		t.Fatalf("an unset route changed the step's result:\nplain  %+v\ndriven %+v", plain, driven)
	}
	if !bytes.Equal(plainState, stateBytes(t, root, id)) {
		t.Fatalf("an unset route changed the state:\nplain  %s\ndriven %s", plainState, stateBytes(t, root, id))
	}
	if len(store.stored) != 0 {
		t.Fatalf("an unset route launched a runner: %v", store.stored)
	}
}

// TestARoutedRoleRunsThroughItsRunner is criterion 1 and the loop's criterion
// 9: a role routed to a runner is started by the loop itself with the brief
// and the receipt path the host would get, its receipt is verified by the
// stage's own verifier, its transcript is stored, and the record names the
// runner that ran it.
func TestARoutedRoleRunsThroughItsRunner(t *testing.T) {
	root, id, steps, o := startToImplement(t)
	env := newDriveEnv(t, "ok", "claude")
	store := &memTranscripts{}
	cfg := runnerConfig(t, `{"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{}}}`, "")
	res, err := Drive(context.Background(), root, id, steps, o, Runners{Config: cfg, Transcripts: store})
	if err != nil {
		t.Fatal(err)
	}
	if res.PerformedStage != StageImplement || res.Stage != StageValidate || res.Awaiting != nil {
		t.Fatalf("the runner's verified receipt completes the stage: %+v", res)
	}
	if res.Route == nil || res.Route.Asked != runner.Claude || res.Route.Ran != runner.Claude || res.Route.Model != "gemma-test-1" {
		t.Fatalf("the result names the route that ran: %+v", res.Route)
	}
	argv := strings.Join(env.argv(t, "claude"), "\n")
	// The implementer's contract grants the shell, so the launch carries the
	// guard as its permission prompt answerer and grants the rest unasked.
	granted := slices.DeleteFunc(toolsFor(RoleImplementer), func(t string) bool { return t == "Bash" })
	for _, want := range []string{"--bare", "--allowedTools=" + strings.Join(granted, ","),
		"--permission-prompt-tool=" + runner.ApproverTool,
		// The approver judges against the registry at the lane's base.
		`"--base=` + driveBase + `"`,
		"Brief: " + filepath.Join(root, filepath.FromSlash(RunRelDir), "brief.md"),
		// An implementer is bounded by its role's default, not the hour that
		// killed three with their work committed (iss-2611012202511008).
		"stopped " + runner.DefaultImplementerTimeout.String() + " after it starts"} {
		if !strings.Contains(argv, want) {
			t.Fatalf("the launch carries %q:\n%s", want, argv)
		}
	}
	if len(store.stored) != 1 || store.stored[0] != "claude implementer true" {
		t.Fatalf("the transcript lands in abcd's store: %v", store.stored)
	}
	st, err := ReadState(root, id)
	if err != nil {
		t.Fatal(err)
	}
	rs := st.Lanes[0].Receipts
	if len(rs) != 1 || rs[0].Route == nil || rs[0].Route.Ran != runner.Claude {
		t.Fatalf("the verified receipt names the route that ran it: %+v", rs)
	}
	named := false
	for _, e := range st.Record {
		if e.Stage == StageRunner && strings.Contains(e.Note, "claude") {
			named = true
		}
	}
	if !named || len(st.Fallbacks) != 0 {
		t.Fatalf("the run record names the runner and records no fallback: %+v %+v", st.Record, st.Fallbacks)
	}
}

// TestARoutedRoleIsBoundByItsRolesTimeout: the person's roles.<role>.timeout
// bounds the run, and the role is told it (iss-2611012202511008).
func TestARoutedRoleIsBoundByItsRolesTimeout(t *testing.T) {
	root, id, steps, o := startToImplement(t)
	env := newDriveEnv(t, "ok", "claude")
	cfg := runnerConfig(t, `{"roles":{"implementer":{"runner":"claude","timeout":"4h30m"}},"runner":{"claude":{}}}`, "")
	if _, err := Drive(context.Background(), root, id, steps, o, Runners{Config: cfg, Transcripts: &memTranscripts{}}); err != nil {
		t.Fatal(err)
	}
	if argv := strings.Join(env.argv(t, "claude"), "\n"); !strings.Contains(argv, "stopped 4h30m0s after it starts") {
		t.Fatalf("the launch names the role's own bound:\n%s", argv)
	}
}

// TestARunnerThatCannotRunTheRoleFallsBackAndIsRecorded is criterion 3, under
// iss-2611012047534449: an absent runner, and a runner whose answer the
// stage's verifier refuses, each pause the lane rather than handing the role
// to the host, and each leaves one fallback receipt naming the role, the
// runner, the reason and none as the route that ran.
func TestARunnerThatCannotRunTheRoleFallsBackAndIsRecorded(t *testing.T) {
	for _, tc := range []struct {
		name, mode, route string
		harnesses         []string
		reason            runner.Reason
	}{
		{"absent", "ok", "opencode", nil, runner.ReasonAbsent},
		{"invalid", "noreceipt", "claude", []string{"claude"}, runner.ReasonInvalid},
		// A model past its bound or carrying control bytes is a refusal of
		// the route, never written into the state: a 5 MiB one there would
		// push state.json past its read bound and brick the run.
		{"huge-model", "model-huge", "claude", []string{"claude"}, runner.ReasonUnparsable},
		{"control-model", "model-ctrl", "claude", []string{"claude"}, runner.ReasonUnparsable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, id, steps, o := startToImplement(t)
			newDriveEnv(t, tc.mode, tc.harnesses...)
			cfg := runnerConfig(t, `{"roles":{"implementer":{"runner":"`+tc.route+`"}},"runner":{"claude":{},"opencode":{}}}`, "")
			res, err := Drive(context.Background(), root, id, steps, o, Runners{Config: cfg, Transcripts: &memTranscripts{}})
			if err != nil {
				t.Fatal(err)
			}
			if res.Awaiting != nil || res.Paused == nil || res.Paused.Role != RoleImplementer || res.PerformedStage != "" {
				t.Fatalf("the role is paused, handed to no one: %+v", res)
			}
			p := res.Paused.Paused
			if p == nil || p.Runner != tc.route || p.Reason != tc.reason {
				t.Fatalf("the result names why the role is paused: %+v", p)
			}
			st, err := ReadState(root, id)
			if err != nil {
				t.Fatal(err)
			}
			fb := st.Fallbacks
			if len(fb) != 1 || fb[0].Role != RoleImplementer || fb[0].Asked != tc.route || fb[0].Reason != tc.reason || fb[0].Ran != ranNone {
				t.Fatalf("the state carries the one fallback receipt: %+v", fb)
			}
			if len(st.Lanes[0].Awaits) == 0 || st.Lanes[0].Awaits[0].Paused == nil {
				t.Fatal("the lane's await stays out, paused")
			}
			if len(st.Lanes[0].Receipts) != 0 {
				t.Fatalf("a refused route verified no receipt: %+v", st.Lanes[0].Receipts)
			}
			rec, err := ReadRecord(root, id)
			if err != nil {
				t.Fatal(err)
			}
			c := rec.FallbackCounts
			if c.Total != 1 || c.ByRunner[tc.route] != 1 || c.ByRole[RoleImplementer] != 1 {
				t.Fatalf("the run record counts the fallback per runner and per role (criterion 4): %+v", c)
			}
		})
	}
}

// TestAReviewThroughARunnerDiffersFromAHostReviewOnlyInItsRoute is criterion
// 7's structural half: one review, returned with the same bytes once by the
// host and once by the opencode runner, is recorded by the stage's own
// verifier with records that differ in the route alone.
func TestAReviewThroughARunnerDiffersFromAHostReviewOnlyInItsRoute(t *testing.T) {
	review := func(t *testing.T, routed bool) ValidatorRun {
		repo := loopRepo(t, readyIntent("", settledQuestions), specWithSteps(""))
		start, err := startedOnce(t, repo, "itd-10")
		if err != nil {
			t.Fatal(err)
		}
		wt := t.TempDir()
		steps := driveSteps(wt)
		const briefRel, returnRel = "review/brief.md", "review/return.md"
		if err := os.MkdirAll(filepath.Join(repo.Root(), "review"), 0o700); err != nil {
			t.Fatal(err)
		}
		head := strings.Repeat("a", 40)
		if err := os.WriteFile(filepath.Join(repo.Root(), "review", "brief.md"), []byte("# review\n\n`Reviewed head: "+head+"`\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		steps[2] = StageDef{Name: StageImplement, Piece: 7,
			Run: func(c Context, l *Lane) (Outcome, error) {
				if len(l.Validation) == 0 {
					l.Validation = []ValidationRound{{Round: 1, HeadSHA: head,
						Validators: []ValidatorRun{{Role: RoleRuthless, Brief: briefRel, Return: returnRel, WriterModels: []string{"grok-test-1"}}}}}
					l.Receipts = []ReceiptRecord{{Role: RoleImplementer, Receipt: "review/receipt.json", Model: "grok-test-1"}}
				}
				return Outcome{Await: &Await{Role: RoleRuthless, Brief: briefRel, Receipt: returnRel}}, nil
			},
			Verify: func(c Context, l *Lane, receipt string) error {
				c.Await.Role = RoleRuthless
				return verifyValidation(c, l, receipt)
			}}
		o := Options{Now: func() time.Time { return time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC) }}
		for range 2 {
			if _, err := advance(repo.Root(), start.RunID, steps, o); err != nil {
				t.Fatal(err)
			}
		}
		if routed {
			newDriveEnv(t, "ok", "opencode")
			cfg := runnerConfig(t, `{"roles":{"ruthless-reviewer":{"runner":"opencode"}},"runner":{"opencode":{}}}`, "")
			res, err := Drive(context.Background(), repo.Root(), start.RunID, steps, o, Runners{Config: cfg, Transcripts: &memTranscripts{}})
			if err != nil || res.PerformedStage != StageImplement {
				t.Fatalf("the opencode review is verified: %+v %v", res, err)
			}
		} else {
			res, err := advance(repo.Root(), start.RunID, steps, o)
			if err != nil || res.Awaiting == nil {
				t.Fatalf("the host is handed the review: %+v %v", res, err)
			}
			if err := os.WriteFile(filepath.Join(repo.Root(), returnRel), []byte("Reviewed head: "+head+"\n\n"+namingHead(reviewReturn, head)), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := Receipt(repo.Root(), start.RunID, returnRel, steps, o); err != nil {
				t.Fatal(err)
			}
		}
		st, err := ReadState(repo.Root(), start.RunID)
		if err != nil {
			t.Fatal(err)
		}
		return st.Lanes[0].Validation[0].Validators[0]
	}
	host, routed := review(t, false), review(t, true)
	if host.Route != nil {
		t.Fatalf("a host-run review names no runner route: %+v", host.Route)
	}
	if routed.Route == nil || routed.Route.Asked != runner.OpenCode || routed.Route.Ran != runner.OpenCode {
		t.Fatalf("the opencode review names its route: %+v", routed.Route)
	}
	if host.Verdict != "SHIP" {
		t.Fatalf("the host review is recorded: %+v", host)
	}
	routed.Route = nil
	if !reflect.DeepEqual(host, routed) {
		t.Fatalf("the two reviews differ beyond the route:\nhost   %+v\nrouted %+v", host, routed)
	}
}

// TestAVersion7StateCarryingARunnersRecordIsRefused: version 7 never wrote a
// fallback or a route, so a file of that version carrying one is refused, and
// one without either is read and written back at the current version.
func TestAVersion7StateCarryingARunnersRecordIsRefused(t *testing.T) {
	root, id, _, _ := startToImplement(t)
	path := filepath.Join(root, filepath.FromSlash(StateRelPath(id)))
	current := stateBytes(t, root, id)
	old := strings.Replace(string(olderState(t, current, schemaVersionUnreviewed)), fmt.Sprintf(`"schema_version": %d,`, schemaVersionUnreviewed), `"schema_version": 7,`, 1)
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	if st, err := ReadState(root, id); err != nil || st.SchemaVersion != SchemaVersion {
		t.Fatalf("a version-7 file is read as the current version: %v", err)
	}
	carrying := strings.Replace(old, `"record": [`, `"fallbacks": [{"at":"2026-09-30T12:00:00Z","role":"implementer","asked":"claude","reason":"absent","detail":"x","ran":"host"}],
  "record": [`, 1)
	if err := os.WriteFile(path, []byte(carrying), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadState(root, id); err == nil {
		t.Fatal("a version-7 file carrying a fallback must be refused")
	}
}

// TestRoleToolsFollowTheAgentDefinitions: a reviewer run through a runner is
// granted the tools its agent definition names, plus Write for the return its
// brief tells it to write, and nothing its definition does not name.
func TestRoleToolsFollowTheAgentDefinitions(t *testing.T) {
	for _, role := range []string{RoleRuthless, RoleSecurity} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "agents", role+".md"))
		if err != nil {
			t.Fatal(err)
		}
		var def []string
		for _, ln := range strings.Split(string(raw), "\n") {
			if v, ok := strings.CutPrefix(ln, "tools:"); ok {
				for _, tool := range strings.Split(v, ",") {
					def = append(def, strings.TrimSpace(tool))
				}
				break
			}
		}
		want := append(def, "Write")
		if got := toolsFor(role); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: tools = %v, want its definition's %v plus Write", role, got, def)
		}
	}
	if got := toolsFor("scribe"); got != nil {
		t.Fatalf("a role the loop does not start is granted nothing: %v", got)
	}
}

// TestAStepRetriesAPausedRoleOnceAndRecordsEachFailedStart: once a runner
// has failed to start the role, each later step retries it exactly once
// (iss-2611012047534449): two steps on an absent runner are two failed starts,
// two fallback receipts and one pause whose tries count both.
func TestAStepRetriesAPausedRoleOnceAndRecordsEachFailedStart(t *testing.T) {
	root, id, steps, o := startToImplement(t)
	newDriveEnv(t, "ok")
	cfg := runnerConfig(t, `{"roles":{"implementer":{"runner":"opencode"}},"runner":{"opencode":{}}}`, "")
	for range 2 {
		if _, err := Drive(context.Background(), root, id, steps, o, Runners{Config: cfg, Transcripts: &memTranscripts{}}); err != nil {
			t.Fatal(err)
		}
	}
	st, err := ReadState(root, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Fallbacks) != 2 {
		t.Fatalf("one fallback per failed start, got %d", len(st.Fallbacks))
	}
	if p := st.Lanes[0].Awaits[0].Paused; p == nil || p.Tries != 2 {
		t.Fatalf("the pause counts both tries: %+v", p)
	}
}
