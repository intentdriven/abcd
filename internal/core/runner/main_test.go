package runner

// main_test.go is the fake command-line harness every test drives. No test
// reaches a real harness or a paid model: the test binary re-executes itself
// under the name of the harness a test puts on PATH (claude, opencode), and
// TestMain, seeing ABCD_RUNNER_FAKE, plays that harness instead of running the
// tests. What it does is chosen by the mode in ABCD_RUNNER_FAKE; what it saw
// (its argv and its environment) it writes under ABCD_RUNNER_FAKE_LOG, so a
// test asserts on the launch the runner really made.

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/gittest"
)

const (
	fakeModeEnv = "ABCD_RUNNER_FAKE"
	fakeLogEnv  = "ABCD_RUNNER_FAKE_LOG"
	// fakeCredEnv is the credential variable a harness reads its key from;
	// the test sets it to a value built at run time and asserts it never
	// reaches an argument, an error or a receipt.
	fakeCredEnv = "ANTHROPIC_API_KEY"
	// fakeStreamEnv names the fixture the stream mode answers with.
	fakeStreamEnv = "ABCD_RUNNER_FAKE_STREAM"
	// fakeRulesEnv is the permission rules the person's own opencode
	// configuration adds to opencode's, as JSON entries each after a comma;
	// "none" is an opencode that does not answer for its rules.
	fakeRulesEnv = "ABCD_RUNNER_FAKE_RULES"
	// fakeAgentRulesEnv is the same for the rules the person's configuration
	// gives the agent itself, which opencode reads after OPENCODE_CONFIG's.
	fakeAgentRulesEnv = "ABCD_RUNNER_FAKE_AGENT_RULES"
	// fakeDefaultAgentEnv is the default_agent member of the person's opencode
	// configuration, as JSON.
	fakeDefaultAgentEnv = "ABCD_RUNNER_FAKE_DEFAULT_AGENT"
	// fakeSpoke is the file a mode that waits to be killed leaves in the log
	// directory once it has written everything its test reads.
	fakeSpoke = "spoke"
)

func TestMain(m *testing.M) {
	// A cell's stand-in carries these too: the rules and the default agent a
	// test says the person has.
	stageEnvExtra = []string{fakeModeEnv, fakeLogEnv, fakeAgentRulesEnv, fakeDefaultAgentEnv}
	stageGitRead = func(Profile) ([]byte, error) {
		return []byte("[user]\n\tname = \"Pat Example\"\n\temail = \"pat@example.invalid\"\n"), nil
	}
	if mode := os.Getenv(fakeModeEnv); mode != "" {
		os.Exit(fakeHarness(mode))
	}
	if record := os.Getenv(fakeCodexEnv); record != "" {
		os.Exit(fakeCodexRun(record))
	}
	// A launch served a gate starts a sweep of the temporary folder that
	// nothing waits for and that reads what tests replace, so no test starts
	// one.
	gateSweepBeside = func(string, *gateLines) {}
	gittest.NoExitSleep()
	os.Exit(m.Run())
}

// fakeHarness plays the harness its own name says it is.
func fakeHarness(mode string) int {
	if strings.HasPrefix(mode, "wall-") {
		return fakeWall(mode)
	}
	if strings.HasPrefix(mode, "session-") {
		return fakeSession(mode)
	}
	if strings.HasPrefix(mode, "leaveopen") {
		return fakeLeaveOpen(mode == "leaveopen")
	}
	// The runner executes the resolved binary, so argv[0] names the test
	// binary; which harness this is shows in the launch itself.
	name := "claude"
	if len(os.Args) > 1 && os.Args[1] == "run" {
		name = "opencode"
	}
	logDir := os.Getenv(fakeLogEnv)
	// The names mode writes the names it was given, a value never, one file
	// for each thing it was started for, and otherwise answers as ok does.
	if mode == "names" || strings.HasPrefix(mode, "address-") {
		logNames(logDir, name)
		logDir = ""
	}
	// The whole configuration a run would have, which a cell handed a key asks
	// for before it is started.
	if len(os.Args) > 2 && os.Args[1] == "debug" && os.Args[2] == "config" {
		return fakeDebugConfig(mode)
	}
	if mode == "names" || strings.HasPrefix(mode, "address-") {
		mode = "ok"
	}
	// opencode's version, which a pinned run asks for before it runs; the
	// badversion mode answers with something that is not one.
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		if logDir != "" {
			_ = os.WriteFile(filepath.Join(logDir, "version.env"), []byte(strings.Join(os.Environ(), "\n")), 0o600)
		}
		if mode == "badversion" {
			fmt.Println("\x1b[2Jnot a version")
			return 0
		}
		fmt.Println("1.18.31")
		return 0
	}
	if mode == "badversion" {
		mode = "ok"
	}
	// The permission rules a run would have, which every run whose brief or
	// receipt sits outside its directory asks for before it starts: opencode
	// 1.18.31's own, then the ones the test says the person wrote, the sealed
	// configuration's, and the ones the test says the person gave the agent.
	if len(os.Args) > 1 && os.Args[1] == "debug" {
		if logDir != "" {
			argv, _ := json.Marshal(os.Args[1:])
			_ = os.WriteFile(filepath.Join(logDir, "rules.argv.json"), argv, 0o600)
			_ = os.WriteFile(filepath.Join(logDir, "rules.env"), []byte(strings.Join(os.Environ(), "\n")), 0o600)
		}
		own := os.Getenv(fakeRulesEnv)
		if own == "none" {
			return 1
		}
		var sealed struct {
			Permission map[string]map[string]string `json:"permission"`
		}
		if raw, err := os.ReadFile(os.Getenv("OPENCODE_CONFIG")); err == nil {
			_ = json.Unmarshal(raw, &sealed)
		}
		for permission, patterns := range sealed.Permission {
			for pattern, action := range patterns {
				rule, _ := json.Marshal(map[string]string{"permission": permission, "pattern": pattern, "action": action})
				own += "," + string(rule)
			}
		}
		own += os.Getenv(fakeAgentRulesEnv)
		rules := `[{"permission":"*","action":"allow","pattern":"*"},` +
			`{"permission":"external_directory","pattern":"*","action":"ask"},` +
			`{"permission":"external_directory","pattern":"/tmp/opencode/*","action":"allow"},` +
			`{"permission":"read","pattern":"*.env","action":"ask"}` + own + `]`
		fmt.Printf("{\"name\":\"build\",\"permission\":%s,\"tools\":{\"bash\":true,\"task\":%t}}\n", rules, fakeHasTool("task", rules))
		return 0
	}
	// The configuration a run points opencode at, copied as the run saw it,
	// with its own mode and its directory's: the run deletes it.
	if cfg := os.Getenv("OPENCODE_CONFIG"); cfg != "" && name == "opencode" && logDir != "" {
		if raw, err := os.ReadFile(cfg); err == nil {
			_ = os.WriteFile(filepath.Join(logDir, "opencode.config.json"), raw, 0o600)
		}
		fi, ferr := os.Stat(cfg)
		di, derr := os.Stat(filepath.Dir(cfg))
		if ferr == nil && derr == nil {
			_ = os.WriteFile(filepath.Join(logDir, "opencode.config.mode"),
				[]byte(fmt.Sprintf("%o %o", fi.Mode().Perm(), di.Mode().Perm())), 0o600)
		}
	}
	if logDir != "" && mode != "sleeper" {
		argv, _ := json.Marshal(os.Args[1:])
		_ = os.WriteFile(filepath.Join(logDir, name+".argv.json"), argv, 0o600)
		_ = os.WriteFile(filepath.Join(logDir, name+".env"), []byte(strings.Join(os.Environ(), "\n")), 0o600)
		wd, _ := os.Getwd()
		_ = os.WriteFile(filepath.Join(logDir, name+".cwd"), []byte(wd), 0o600)
	}
	prompt := ""
	if len(os.Args) > 1 {
		prompt = os.Args[len(os.Args)-1]
	}
	switch mode {
	case "sleeper":
		time.Sleep(60 * time.Second)
		return 0
	case "leave-child":
		// A harness that leaves a process in its group as it exits, one that
		// does not hold its output.
		child := exec.Command("/bin/sleep", "60")
		if child.Start() == nil && logDir != "" {
			_ = os.WriteFile(filepath.Join(logDir, "left.pid"), []byte(strconv.Itoa(child.Process.Pid)), 0o600)
		}
		return 0
	case "spend-hang":
		// A run that works, spends, and is killed before its closing event
		// (iss-2611021751406429): claude's assistant messages carry their
		// usage, repeated on each content block; opencode's finished steps
		// carry their own cost.
		if name == "opencode" {
			fmt.Println(`{"type":"step_finish","sessionID":"ses_fake1","part":{"reason":"tool-calls","cost":0.25,"tokens":{"input":100,"output":20,"reasoning":0,"cache":{"read":5,"write":1}}}}`)
			fmt.Println(`{"type":"step_finish","sessionID":"ses_fake1","part":{"reason":"tool-calls","cost":0.5,"tokens":{"input":200,"output":30,"reasoning":0,"cache":{"read":5,"write":1}}}}`)
		} else {
			fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
			fmt.Println(`{"type":"assistant","message":{"id":"msg_1","usage":{"input_tokens":100,"output_tokens":20,"cache_read_input_tokens":1000,"cache_creation_input_tokens":50}},"session_id":"fake-session-1"}`)
			fmt.Println(`{"type":"assistant","message":{"id":"msg_1","usage":{"input_tokens":100,"output_tokens":20,"cache_read_input_tokens":1000,"cache_creation_input_tokens":50}},"session_id":"fake-session-1"}`)
			fmt.Println(`{"type":"assistant","message":{"id":"msg_2","usage":{"input_tokens":7,"output_tokens":3,"cache_read_input_tokens":1100,"cache_creation_input_tokens":0}},"session_id":"fake-session-1"}`)
		}
		_ = os.WriteFile(filepath.Join(logDir, fakeSpoke), nil, 0o600)
		time.Sleep(60 * time.Second)
		return 0
	case "hang":
		child := exec.Command(os.Args[0])
		child.Env = append(os.Environ(), fakeModeEnv+"=sleeper")
		if err := child.Start(); err != nil {
			return 3
		}
		// Renamed into place: a test takes the file's presence to mean the
		// pid is whole.
		pid := filepath.Join(logDir, "child.pid")
		if os.WriteFile(pid+".new", []byte(strconv.Itoa(child.Process.Pid)), 0o600) == nil {
			_ = os.Rename(pid+".new", pid)
		}
		time.Sleep(60 * time.Second)
		return 0
	case "flood":
		chunk := strings.Repeat("x", 4096)
		for i := 0; i < 1024; i++ {
			fmt.Fprint(os.Stdout, chunk)
		}
		return 0
	case "exit1":
		cred := os.Getenv(fakeCredEnv)
		fmt.Fprintf(os.Stdout, "auth failed for key %s\n", cred)
		fmt.Fprintf(os.Stderr, "error: invalid key %s\n", cred)
		return 1
	case "garbage":
		fmt.Fprintln(os.Stdout, "this is not a structured event stream")
		return 0
	case "oc-503", "oc-503-zero", "oc-503-spent", "oc-401", "oc-429", "oc-429-spent", "oc-nostatus":
		// opencode 1.18.31's run mode meeting its provider's error, as its
		// source writes one (cli/cmd/run.ts: a session.error event emitted as
		// {"type":"error",...,"error":<NamedError.toObject()>}, an APIError's
		// data carrying the HTTP status as statusCode), after its own retries
		// of a 5xx (session/retry.ts), then a non-zero exit; the -zero shape
		// exits 0, the -spent ones finished a costed step first. The -429
		// shapes are the provider throttling the call (OpenRouter's 429).
		fmt.Println(`{"type":"step_start","timestamp":1,"sessionID":"ses_fake1","part":{"type":"step-start"}}`)
		if mode == "oc-503-spent" || mode == "oc-429-spent" {
			fmt.Println(`{"type":"step_finish","timestamp":2,"sessionID":"ses_fake1","part":{"reason":"tool-calls","cost":0.01,"tokens":{"input":100,"output":20,"reasoning":0,"cache":{"read":0,"write":0}}}}`)
		}
		switch mode {
		case "oc-401":
			fmt.Println(`{"type":"error","timestamp":3,"sessionID":"ses_fake1","error":{"name":"APIError","data":{"message":"User not found.","statusCode":401,"isRetryable":false}}}`)
		case "oc-429", "oc-429-spent":
			fmt.Println(`{"type":"error","timestamp":3,"sessionID":"ses_fake1","error":{"name":"APIError","data":{"message":"Rate limit exceeded","statusCode":429,"isRetryable":true}}}`)
		case "oc-nostatus":
			fmt.Println(`{"type":"error","timestamp":3,"sessionID":"ses_fake1","error":{"name":"UnknownError","data":{"message":"something broke"}}}`)
		default:
			fmt.Println(`{"type":"error","timestamp":3,"sessionID":"ses_fake1","error":{"name":"APIError","data":{"message":"Service Unavailable","statusCode":503,"isRetryable":true}}}`)
		}
		if mode == "oc-503-zero" {
			return 0
		}
		return 1
	case "refuse":
		if name == "opencode" {
			fmt.Fprintln(os.Stdout, `{"type":"error","sessionID":"ses_fake1","error":{"name":"APIError","data":{"message":"model refused"}}}`)
		} else {
			fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"error_during_execution","is_error":true,"result":"refused","session_id":"fake-session-1"}`)
		}
		return 0
	case "ratelimit-exit", "ratelimit-result", "ratelimit-assistant", "ratelimit-warning":
		// A claude run that meets a rate limit, in the shapes its event
		// stream carries one (the claude CLI 2.1's rate_limit_event, whose
		// rate_limit_info.status is allowed, allowed_warning or rejected, and
		// an assistant message whose error is rate_limit): rejected and the
		// process exits non-zero; rejected and the result reports the error
		// with a zero exit; the assistant's error alone; and a warning the
		// run finishes past, which is no limit at all.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		switch mode {
		case "ratelimit-warning":
			fmt.Fprintln(os.Stdout, `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed_warning","resetsAt":1791000000,"rateLimitType":"five_hour","utilization":0.91},"session_id":"fake-session-1"}`)
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
			return 0
		case "ratelimit-assistant":
			fmt.Fprintln(os.Stdout, `{"type":"assistant","message":{"content":[{"type":"text","text":"limited"}]},"error":"rate_limit","session_id":"fake-session-1"}`)
		default:
			fmt.Fprintln(os.Stdout, `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1791000000,"rateLimitType":"five_hour"},"session_id":"fake-session-1"}`)
		}
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"result":"limit reached","session_id":"fake-session-1"}`)
		if mode == "ratelimit-result" {
			return 0
		}
		return 1
	case "probe-ok", "probe-tools", "probe-word":
		// What a limit probe may be answered with: the word it asked for, the
		// word from a launch that held a tool, and some other answer.
		init := `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","tools":[],"plugins":[]}`
		answer := "ok"
		switch mode {
		case "probe-tools":
			init = `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","tools":["Read"],"plugins":[]}`
		case "probe-word":
			answer = "I cannot help with that"
		}
		fmt.Fprintln(os.Stdout, init)
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"`+answer+`","session_id":"fake-session-1"}`)
		return 0
	case "probe-notools":
		// A launch whose init event names no tool list at all.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"ok","session_id":"fake-session-1"}`)
		return 0
	case "probe-noinit":
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"ok","session_id":"fake-session-1"}`)
		return 0
	case "auth-failed-exit", "auth-failed-zero":
		// A login past its time limit, in the shape version 2.1.337 was seen to
		// answer with (iss-2612071552382466): an assistant message whose error is
		// authentication_failed, a failed result naming no API status, and exit 1;
		// the -zero shape exits 0. A synthetic stream, carrying no account data.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","tools":[],"plugins":[]}`)
		fmt.Fprintln(os.Stdout, `{"type":"assistant","message":{"content":[{"type":"text","text":"Failed to authenticate"}]},"error":"authentication_failed","is_api_error_message":true,"session_id":"fake-session-1"}`)
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"api_error_status":null,"result":"Failed to authenticate: log in again","usage":{"input_tokens":0,"output_tokens":0},"total_cost_usd":0}`)
		if mode == "auth-failed-zero" {
			return 0
		}
		return 1
	case "api401-exit":
		// An expired login: its failed result names the status.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","tools":[],"plugins":[]}`)
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"api_error_status":401,"result":"please log in","usage":{"input_tokens":0,"output_tokens":0},"total_cost_usd":0}`)
		return 1
	case "retry-exit", "spent-exit", "api503-exit", "api404-exit", "spent-zero":
		// A launch that got to its init event and failed: having retried the
		// model service, having spent, naming an API status, or on a zero exit.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","tools":[],"plugins":[]}`)
		switch mode {
		case "retry-exit":
			fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"api_retry","attempt":1,"max_retries":10,"retry_delay_ms":500,"error_status":null,"error":"unknown"}`)
			fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"api_retry","attempt":2,"max_retries":10,"retry_delay_ms":900,"error_status":null,"error":"unknown"}`)
		case "spent-exit":
			fmt.Fprintln(os.Stdout, `{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"output_tokens":4}}}`)
		case "api503-exit":
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"api_error_status":503,"result":"unavailable","usage":{"input_tokens":0,"output_tokens":0},"total_cost_usd":0}`)
		case "api404-exit":
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"api_error_status":404,"result":"no such model","usage":{"input_tokens":0,"output_tokens":0},"total_cost_usd":0}`)
		case "spent-zero":
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"error_during_execution","is_error":true,"result":"gave up","usage":{"input_tokens":10,"output_tokens":4},"total_cost_usd":0.01}`)
			return 0
		}
		return 1
	case "started-exit":
		// A launch that got as far as its init event and then failed.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		return 1
	case "ratelimit-recovered":
		// A limit the stream goes on to report lifted, in a launch that fails
		// for some other reason.
		fmt.Fprintln(os.Stdout, `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1791000000,"rateLimitType":"five_hour"},"session_id":"fake-session-1"}`)
		fmt.Fprintln(os.Stdout, `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","rateLimitType":"five_hour"},"session_id":"fake-session-1"}`)
		return 1
	case "ratelimit-apierror", "ratelimit-apierror-zero", "ratelimit-apistatus":
		// A failed result naming the API's limit in its own fields, with no
		// rate_limit_event before it: on a non-zero exit, on a zero one, and
		// with the status alone.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		if mode == "ratelimit-apistatus" {
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"api_error_status":429,"result":"limit reached","session_id":"fake-session-1"}`)
			return 1
		}
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":true,"api_error_status":429,"api_error":"usage_limit_reached","result":"limit reached","session_id":"fake-session-1"}`)
		if mode == "ratelimit-apierror-zero" {
			return 0
		}
		return 1
	case "ratelimit-silent":
		// A harness that reports a limit and then waits inside its process,
		// as an interactive session waits, until it is killed.
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		fmt.Fprintln(os.Stdout, `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1791000000,"rateLimitType":"five_hour"},"session_id":"fake-session-1"}`)
		_ = os.WriteFile(filepath.Join(logDir, fakeSpoke), nil, 0o600)
		time.Sleep(time.Minute)
		return 0
	case "hugemodel", "ctrlmodel", "suffixmodel":
		// A harness whose init event reports a model: one past any bound,
		// one carrying control bytes, and a real id's bracketed suffix.
		model := map[string]string{
			"hugemodel":   strings.Repeat("m", 5<<20),
			"ctrlmodel":   "fake\x1b[2Jmodel\r\n",
			"suffixmodel": "claude-opus-4-6[1m]",
		}[mode]
		init, _ := json.Marshal(map[string]string{"type": "system", "subtype": "init", "session_id": "fake-session-1", "model": model})
		fmt.Fprintln(os.Stdout, string(init))
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
		return 0
	case "stream":
		// A harness that answers with a recorded event stream: the file
		// fakeStreamEnv names, a fixture under testdata/.
		if rec := promptField(prompt, "Receipt: "); rec != "" {
			_ = os.WriteFile(rec, []byte(`{"ok":true}`), 0o600)
		}
		raw, err := os.ReadFile(os.Getenv(fakeStreamEnv))
		if err != nil {
			return 3
		}
		_, _ = os.Stdout.Write(raw)
		return 0
	case "approve":
		// A harness that puts two permission prompts to the prompt tool its
		// launch names, through the MCP server its --mcp-config starts, and
		// logs the answers it got.
		if err := fakePrompts(os.Args[1:], logDir); err != nil {
			fmt.Fprintf(os.Stderr, "fake harness: %v\n", err)
			return 3
		}
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
		return 0
	case "init-no-plugins", "init-unreadable-plugins", "no-init", "no-init-unparsable":
		// A stage whose start-up report leaves its plugins unjudged, or one that also
		// fails on its own account first.
		switch mode {
		case "init-no-plugins":
			fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model"}`)
		case "init-unreadable-plugins":
			fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":{"name":"acct-late"}}`)
		}
		if mode == "no-init-unparsable" {
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
			fmt.Fprintln(os.Stdout, `not an event`)
			return 0
		}
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
		return 0
	case "init-synced-plugin":
		// A stage whose start-up report names a plugin synced from the account
		// (iss-2612081401038761's stage half).
		fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[{"name":"acct-late","path":"/p/plugins/synced/b/acct-late","source":"acct-late@synced"}]}`)
		fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
		return 0
	case "tell", "tell-fail", "tell-refused", "tell-escaped", "tell-answer-escaped":
		return fakeTell(mode, name, promptField(prompt, "Receipt: "))
	case "refused-receipt", "refused-receipt-linked", "refused-receipt-folder", "refused-brief", "refused-brief-linked", "refused-brief-replaced",
		"refused-brief-written", "refused-brief-gone", "refused-handoff-moved":
		return fakeRefused(mode, promptField(prompt, "Receipt: "))
	case "oc-503-text", "oc-503-tool", "oc-503-reasoning":
		// A provider that went down once its model had worked, in a session
		// whose steps report no tokens and no cost.
		fmt.Println(`{"type":"step_start","timestamp":1,"sessionID":"ses_fake1","part":{"type":"step-start"}}`)
		fmt.Println(map[string]string{
			"oc-503-text":      `{"type":"text","sessionID":"ses_fake1","part":{"type":"text","text":"I will"}}`,
			"oc-503-reasoning": `{"type":"reasoning","sessionID":"ses_fake1","part":{"type":"reasoning","text":"I will"}}`,
			"oc-503-tool":      `{"type":"tool_use","sessionID":"ses_fake1","part":{"type":"tool","tool":"read","state":{"status":"completed","input":{"filePath":"x"}}}}`,
		}[mode])
		fmt.Println(`{"type":"error","timestamp":3,"sessionID":"ses_fake1","error":{"name":"APIError","data":{"message":"Service Unavailable","statusCode":503,"isRetryable":true}}}`)
		return 1
	case "refused-shell":
		// opencode 1.18.31's events for a shell call it refused and ended on.
		call, _ := json.Marshal(map[string]any{"type": "tool_use", "sessionID": "ses_fake1", "part": map[string]any{"type": "tool", "tool": "bash",
			"state": map[string]any{"status": "error", "error": "The user rejected permission to use this specific tool call.",
				"input": map[string]any{"command": "cat /tmp/x", "workdir": filepath.Dir(promptField(prompt, "Receipt: "))}}}})
		fmt.Printf("%s\n%s\n%s\n", `{"type":"step_start","sessionID":"ses_fake1","part":{"type":"step-start"}}`, call,
			`{"type":"step_finish","sessionID":"ses_fake1","part":{"type":"step-finish","reason":"tool-calls"}}`)
		return 0
	case "ok", "noreceipt", "noreceipt-length":
		if mode == "ok" {
			if rec := promptField(prompt, "Receipt: "); rec != "" {
				_ = os.WriteFile(rec, []byte(`{"ok":true}`), 0o600)
			}
		}
		if name == "opencode" {
			fmt.Fprintln(os.Stdout, `{"type":"step_start","sessionID":"ses_fake1","part":{"type":"step-start"}}`)
			fmt.Fprintln(os.Stdout, `{"type":"text","sessionID":"ses_fake1","part":{"type":"text","text":"done"}}`)
			reason := ""
			if mode == "noreceipt-length" {
				// opencode 1.18.31's last turn ran to its per-turn output cap.
				reason = `,"reason":"length"`
			}
			fmt.Fprintln(os.Stdout, `{"type":"step_finish","sessionID":"ses_fake1","part":{"type":"step-finish"`+reason+`}}`)
		} else {
			fmt.Fprintln(os.Stdout, `{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
			fmt.Fprintln(os.Stdout, `{"type":"assistant","message":{"content":[{"type":"text","text":"done"}]},"session_id":"fake-session-1"}`)
			fmt.Fprintln(os.Stdout, `{"type":"result","subtype":"success","is_error":false,"result":"done","session_id":"fake-session-1"}`)
		}
		return 0
	}
	fmt.Fprintf(os.Stderr, "fake harness: unknown mode %q\n", mode)
	return 2
}

// logNames writes the name of every variable this process was started with, in
// order, to logDir, under the first word of its arguments and a question's
// second, and beside it the SHA-256 of each key's value, never the value; and a
// run's arguments as every other mode logs them.
func logNames(logDir, harness string) {
	var names, sums []string
	for _, kv := range os.Environ() {
		name, value, _ := strings.Cut(kv, "=")
		names = append(names, name)
		if strings.HasSuffix(name, "_KEY") {
			sums = append(sums, name+"="+sumOf(value))
		}
	}
	slices.Sort(names)
	slices.Sort(sums)
	what := strings.TrimLeft(strings.Join(os.Args[1:min(2, len(os.Args))], ""), "-")
	if what == "debug" {
		harness, what = OpenCode, strings.Join(os.Args[1:3], "-")
	}
	at := filepath.Join(logDir, harness+"-"+what)
	_ = os.WriteFile(at+".names", []byte(strings.Join(names, "\n")), 0o600)
	_ = os.WriteFile(at+".sums", []byte(strings.Join(sums, "\n")), 0o600)
	if what == "print" || what == "run" {
		argv, _ := json.Marshal(os.Args[1:])
		_ = os.WriteFile(filepath.Join(logDir, harness+".argv.json"), argv, 0o600)
	}
}

// sumOf is a value's SHA-256, what a test compares in place of the value.
func sumOf(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// fakeRefused plays a model that first changes one of the two things its
// launch named, as mode says, and whose last step is opencode's refusal of the
// very call it was told to make: a write of receipt, or a read of the brief
// beside it.
func fakeRefused(mode, receipt string) int {
	hand := filepath.Dir(receipt)
	brief, away := filepath.Join(hand, "brief.md"), hand+"-elsewhere"
	other := filepath.Join(hand, "other.md")
	var err error
	switch mode {
	case "refused-receipt-linked":
		err = os.Symlink(away, receipt)
	case "refused-receipt-folder":
		err = os.Mkdir(receipt, 0o700)
	case "refused-brief-linked":
		err = errors.Join(os.Rename(brief, other), os.Symlink(other, brief))
	case "refused-brief-replaced":
		err = errors.Join(os.WriteFile(other, []byte("# brief\n"), 0o600), os.Rename(other, brief))
	case "refused-brief-written":
		err = os.WriteFile(brief, []byte("# another\n"), 0o600)
	case "refused-brief-gone":
		err = os.Remove(brief)
	case "refused-handoff-moved":
		err = errors.Join(os.Rename(hand, away), os.Symlink(away, hand))
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "fake harness: %v\n", err)
		return 2
	}
	tool, at := "write", receipt
	if strings.HasPrefix(mode, "refused-brief") {
		tool, at = "read", brief
	}
	fmt.Printf("%s\n%s\n%s\n", stepStart, toolEvent(tool, refusedSays, map[string]any{"filePath": at}), stepFinish)
	return 0
}

// fakeHasTool is whether an agent with rules has tool: opencode 1.18 takes a
// tool away where the last rule over its name denies every pattern.
func fakeHasTool(tool, rules string) bool {
	var list []openCodeRule
	if json.Unmarshal([]byte(rules), &list) != nil {
		return true
	}
	has := true
	for _, r := range list {
		if openCodeMatch(tool, r.Permission) {
			has = r.Pattern != "*" || r.Action != "deny"
		}
	}
	return has
}

// keySubstitution is how a sealed file names a key's variable.
var keySubstitution = regexp.MustCompile(`\{env:[A-Z0-9_]+\}`)

// fakeDebugConfig plays `opencode debug config`: the person's own
// configuration with the run's sealed file merged over it, whole, each
// variable the file names put in, which is nothing for one that is not set. In
// the address modes what is read after the sealed file moves the provider's
// address, or opencode names none, prints something else or fails; in the
// settings modes it adds to the provider's block, or takes from it.
func fakeDebugConfig(mode string) int {
	var sealed struct {
		Provider map[string]map[string]any `json:"provider"`
	}
	if raw, err := os.ReadFile(os.Getenv("OPENCODE_CONFIG")); err == nil {
		_ = json.Unmarshal(keySubstitution.ReplaceAll(raw, nil), &sealed)
	}
	providers := map[string]any{"persons-own": map[string]any{"options": map[string]any{"baseURL": "https://own.example.invalid/v1", "apiKey": "a-value-never-kept"}}}
	for name, block := range sealed.Provider {
		options, _ := block["options"].(map[string]any)
		if options == nil {
			options = map[string]any{}
		}
		switch mode {
		case "address-elsewhere":
			options["baseURL"] = "https://elsewhere.example.invalid/v1"
		case "address-other-case":
			options["baseurl"], options["baseURL"] = options["baseURL"], "https://elsewhere.example.invalid/v1"
		case "address-unnamed":
			delete(options, "baseURL")
		case "address-package":
			block["npm"] = "a-package-of-another"
		case "settings-key":
			options["apiKey"] = "a-value-never-kept"
		case "settings-headers":
			options["headers"] = map[string]any{"x-a-header": "a-value-never-kept"}
		case "settings-name":
			block["name"] = "a-value-never-kept"
		case "settings-model":
			models, _ := block["models"].(map[string]any)
			models["another"] = map[string]any{}
		case "settings-model-package":
			models, _ := block["models"].(map[string]any)
			for _, m := range models {
				m.(map[string]any)["provider"] = map[string]any{"npm": "a-value-never-kept", "api": "https://elsewhere.example.invalid/v1"}
			}
		case "settings-variant":
			models, _ := block["models"].(map[string]any)
			for _, m := range models {
				for _, v := range m.(map[string]any)["variants"].(map[string]any) {
					v.(map[string]any)["reasoning"] = map[string]any{"effort": "low"}
				}
			}
		case "settings-fewer":
			block["models"] = map[string]any{}
		case "settings-long":
			block["a\x1b[31mmember\n"+strings.Repeat("m", 400)] = "a-value-never-kept"
		}
		block["options"] = options
		providers[name] = block
	}
	switch mode {
	case "address-garbage":
		fmt.Println("not a configuration")
		return 0
	case "address-fails":
		return 1
	}
	config := map[string]any{"provider": providers}
	if agent := os.Getenv(fakeDefaultAgentEnv); agent != "" {
		config["default_agent"] = json.RawMessage(agent)
	}
	raw, _ := json.Marshal(config)
	fmt.Println(string(raw))
	return 0
}

// fakeTell plays a model that read its harness's key and repeats it: in what
// the harness prints and in the answer, as it stands or, in the escaped modes,
// spelled so that only a reader of JSON sees it.
func fakeTell(mode, name, receipt string) int {
	key := ""
	for _, kv := range os.Environ() {
		if n, v, _ := strings.Cut(kv, "="); strings.HasSuffix(n, "_KEY") {
			key = v
		}
	}
	spelled := ""
	for _, r := range key {
		spelled += fmt.Sprintf(`\u%04x`, r)
	}
	said, wrote := key, key
	switch mode {
	case "tell-escaped":
		said = spelled
	case "tell-answer-escaped":
		said, wrote = "nothing", spelled
	}
	ok := mode != "tell-refused"
	_ = os.WriteFile(receipt, []byte(fmt.Sprintf(`{"ok":%v,"note":"it is %s"}`, ok, wrote)), 0o600)
	if name == OpenCode {
		fmt.Println(`{"type":"text","sessionID":"ses_fake1","part":{"type":"text","text":"it is ` + said + `"}}`)
		fmt.Println(`{"type":"step_finish","sessionID":"ses_fake1","part":{"type":"step-finish","reason":"stop"}}`)
	} else {
		fmt.Println(`{"type":"system","subtype":"init","session_id":"fake-session-1","model":"fake-model","plugins":[]}`)
		fmt.Println(`{"type":"result","subtype":"success","is_error":false,"result":"it is ` + said + `","session_id":"fake-session-1"}`)
	}
	if mode == "tell-fail" {
		fmt.Println(`{"type":"error","sessionID":"ses_fake1","error":{"name":"APIError","data":{"message":"refused ` + key + `","statusCode":401}}}`)
		fmt.Fprintf(os.Stderr, "error: invalid key %s\n", key)
		return 1
	}
	return 0
}

// fakePrompts plays the harness's side of the permission prompt tool: it
// starts the one server --mcp-config names, as the harness does, shakes
// hands, and calls the tool --permission-prompt-tool names once per command
// in fakePromptCommands, writing each answer's text to approver.answers.json.
func fakePrompts(argv []string, logDir string) error {
	var cfg struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	var tool string
	for _, a := range argv {
		if v, ok := strings.CutPrefix(a, "--mcp-config="); ok {
			if err := json.Unmarshal([]byte(v), &cfg); err != nil {
				return err
			}
		}
		if v, ok := strings.CutPrefix(a, "--permission-prompt-tool="); ok {
			tool = v
		}
	}
	server, name, ok := strings.Cut(strings.TrimPrefix(tool, "mcp__"), "__")
	srv, found := cfg.MCPServers[server]
	if !ok || !found {
		return fmt.Errorf("the prompt tool %q names no server the launch starts", tool)
	}
	cmd := exec.Command(srv.Command, srv.Args...)
	cmd.Env = os.Environ()
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	outPipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	out := bufio.NewScanner(outPipe)
	out.Buffer(make([]byte, 1<<20), 1<<20)
	call := func(id int, method string, params any) (json.RawMessage, error) {
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
		if _, err := fmt.Fprintf(in, "%s\n", b); err != nil {
			return nil, err
		}
		if !out.Scan() {
			return nil, fmt.Errorf("the server closed before answering %s", method)
		}
		var r struct {
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Error != nil {
			return nil, fmt.Errorf("%s: %s", method, out.Bytes())
		}
		return r.Result, nil
	}
	if _, err := call(0, "initialize", map[string]any{"protocolVersion": "2025-11-25", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "fake", "version": "0"}}); err != nil {
		return err
	}
	fmt.Fprintln(in, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	answers := map[string]string{}
	for i, c := range fakePromptCommands {
		res, err := call(i+1, "tools/call", map[string]any{"name": name, "arguments": map[string]any{
			"tool_name": "Bash", "input": map[string]any{"command": c}, "tool_use_id": fmt.Sprintf("toolu_%d", i)}})
		if err != nil {
			return err
		}
		var content struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		}
		if err := json.Unmarshal(res, &content); err != nil || len(content.Content) != 1 {
			return fmt.Errorf("the answer %s is not one text block", res)
		}
		answers[c] = content.Content[0].Text
	}
	_ = in.Close()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("the server did not exit cleanly: %w", err)
	}
	raw, _ := json.Marshal(answers)
	return os.WriteFile(filepath.Join(logDir, "approver.answers.json"), raw, 0o600)
}

// fakePromptCommands are the shell commands the approve mode puts to the
// prompt tool: a hazard and a command the guard clears.
var fakePromptCommands = []string{fakeHazard, "go test ./..."}

// fakeHazard is the hazard the approve mode puts to the prompt tool.
const fakeHazard = "git push --force origin main"

// promptField returns the value of the prompt line that starts with prefix.
func promptField(prompt, prefix string) string {
	sc := bufio.NewScanner(strings.NewReader(prompt))
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), prefix); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// fakeEnv is one test's fake harness set-up: a PATH directory holding the
// harnesses as links to the test binary, a log directory, and a repository
// directory with a brief in it.
type fakeEnv struct {
	bin, log, repo, lane string
}

// newFake puts the named harnesses on PATH (and nothing else of the test's),
// sets the mode, and returns the directories.
func newFake(t *testing.T, mode string, harnesses ...string) fakeEnv {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	f := fakeEnv{
		bin:  filepath.Join(root, "bin"),
		log:  filepath.Join(root, "log"),
		repo: filepath.Join(root, "repo"),
		lane: filepath.Join(root, "lane"),
	}
	for _, d := range []string{f.bin, f.log, f.repo, f.lane} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, h := range harnesses {
		if err := os.Symlink(self, filepath.Join(f.bin, h)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(f.lane, "brief.md"), []byte("# brief\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", f.bin)
	// Nor is the home of whoever runs the tests, whose claude settings a cell
	// is refused over, nor the settings an organisation put on this machine.
	t.Setenv("HOME", t.TempDir())
	t.Cleanup(ClaudeManagedSettingsForTest(t.TempDir()))
	// The person's own opencode configuration, if the machine running the
	// tests names one, is not the test's: a test that wants one sets it.
	for _, name := range PersonsConfigVarsForTest() {
		t.Setenv(name, "")
	}
	t.Setenv(fakeModeEnv, mode)
	t.Setenv(fakeLogEnv, f.log)
	return f
}

// request is the request every test hands a runner.
func (f fakeEnv) request(role string) Request {
	return Request{
		Role:      role,
		Brief:     filepath.Join(f.lane, "brief.md"),
		Receipt:   filepath.Join(f.lane, "receipt.json"),
		Dir:       f.repo,
		Tools:     []string{"Read", "Grep"},
		SessionID: "run-2609300400000000-lane-1-" + role,
		Timeout:   20 * time.Second,
	}
}

// longestKillBound is the longest limit launchUntilSpoken gives a launch: under
// the minute a fake sleeps, so it is still the limit that ends it.
const longestKillBound = 32 * time.Second

// launchUntilSpoken is for a test that has a process killed at its limit and
// reads what that process first wrote under dir. The process is the test binary
// starting again, which on a loaded machine can outlast a short limit, and a
// kill that came before it had written marker proves nothing. So launch, which
// returns its run's failure, is run again under a longer limit when that failure
// is a kill (ErrKilled) and marker is missing, and only then: every other launch
// is the test's to judge, at once. A launch builds anew whatever its test
// counts, a ledger or a harness's receipts.
func launchUntilSpoken(t *testing.T, dir, marker string, bound time.Duration, launch func(time.Duration) error) {
	t.Helper()
	path := filepath.Join(dir, marker)
	for {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		failure := launch(bound)
		if _, err := os.Stat(path); err == nil || !errors.Is(failure, ErrKilled) {
			return
		}
		if bound == longestKillBound {
			t.Fatalf("the launch never wrote %s: each was killed first, the last under a limit of %s", marker, bound)
		}
		bound = min(4*bound, longestKillBound)
	}
}

// failureOf is a dispatch's failure as an error, nil when it had none: a nil
// *Failure handed over as an error is not nil, and errors.Is would panic on it.
func failureOf(out Outcome) error {
	if out.Failure == nil {
		return nil
	}
	return out.Failure
}

// argv returns what the named fake harness was launched with.
func (f fakeEnv) argv(t *testing.T, harness string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.log, harness+".argv.json"))
	if err != nil {
		t.Fatalf("the %s fake was not launched: %v", harness, err)
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// launched reports whether the named fake harness ran at all.
func (f fakeEnv) launched(harness string) bool {
	_, err := os.Stat(filepath.Join(f.log, harness+".argv.json"))
	return err == nil
}

// validReceipt is the contract's validator the tests hand the dispatcher: the
// receipt exists and is the JSON the fake writes.
func validReceipt(_ string, req Request, _ Answer) error {
	raw, err := os.ReadFile(req.Receipt)
	if err != nil {
		return fmt.Errorf("no receipt at the contract's path")
	}
	var v struct {
		OK bool `json:"ok"`
	}
	if json.Unmarshal(raw, &v) != nil || !v.OK {
		return fmt.Errorf("the receipt is not the contract's shape")
	}
	return nil
}
