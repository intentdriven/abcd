package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// A plugin's first use downloads a binary of tens of megabytes. Under one short
// time limit, cut and started again from nothing at every try, a slow line never
// installs it, and the refusal blamed a missing network. So the hook that calls
// hooks/bootstrap.sh says how long the whole try may take, every fetch and the
// provenance check share that one deadline, the hook the host cuts too soon for
// a slow line does not try at all, and a download cut on a slow line says so.
//
// The deadlines are scaled down here by rewriting the number each hook passes,
// in a throwaway copy, so no test waits for a real one.

const (
	sessionStartDeadline = 200 // hooks/session-start.sh
	commandHookDeadline  = 540 // the salvage hooks under the host's ten minutes

	noTimeLimitWords = "the terminal installer"
	slowMarker       = ".bootstrap.slow"
)

// cutWords is the sentence a download cut on a slow line is reported with.
var cutWords = regexp.MustCompile(`the download did not finish in [0-9]+ seconds, as the connection is too slow`)

// commandSalvageHooks are the four events that take the host's ten-minute
// default, each with the verb its binary is run with.
var commandSalvageHooks = []binaryHook{
	{event: "PreToolUse", verb: "guard"},
	{event: "PostToolUse", verb: "question-answered"},
	{event: "PermissionRequest", verb: "permission-request"},
	{event: "PreCompact", verb: "prompt-router-reset"},
}

// recordingPayload is a release binary that records the verb it was run with.
const recordingPayload = "#!/bin/sh\ncat >/dev/null\nprintf '%s %s\\n' \"$1\" \"$2\" >> \"$ABCD_CALLS\"\nexit 0\n"

// slowLineServer serves recordingPayload, holding it half sent for delay.
func slowLineServer(t *testing.T, delay time.Duration) *bootstrapFixture {
	t.Helper()
	bootstrapRequires(t)
	fx := bootstrapServer(t, []byte(recordingPayload), bootstrapManifest([]byte(recordingPayload)))
	atomic.StoreInt64(fx.assetDelay, int64(delay))
	return fx
}

// bootstrapWithArgs is a script that runs script with args.
func bootstrapWithArgs(t *testing.T, script string, args ...string) string {
	t.Helper()
	quoted := []string{bootstrapShSingleQuote(script)}
	for _, a := range args {
		quoted = append(quoted, bootstrapShSingleQuote(a))
	}
	wrapper := filepath.Join(t.TempDir(), "with-args.sh")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nexec "+strings.Join(quoted, " ")+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return wrapper
}

// curlShim is a directory holding a curl that runs script, in which REAL is the
// machine's own curl.
func curlShim(t *testing.T, script string) string {
	t.Helper()
	real, err := exec.LookPath("curl")
	if err != nil {
		t.Skip("curl unavailable")
	}
	shim := t.TempDir()
	body := "#!/bin/sh\n" + strings.ReplaceAll(script, "REAL", bootstrapShSingleQuote(real))
	if err := os.WriteFile(filepath.Join(shim, "curl"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return shim
}

// slowLineRoot is a plugin root holding the fixture-pointed bootstrap where the
// hooks look for it.
func slowLineRoot(t *testing.T, fx *bootstrapFixture) string {
	t.Helper()
	root := bootstrapRoot(t)
	if err := os.MkdirAll(filepath.Join(root, "hooks"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := mustReadFile(t, bootstrapFixtureScript(t, fx.base))
	if err := os.WriteFile(filepath.Join(root, "hooks", "bootstrap.sh"), []byte(src), 0o755); err != nil {
		t.Fatal(err)
	}
	return root
}

// runScaledHook runs an event's shipped command with its deadline rewritten to
// seconds. A hook that states none runs as it ships, so the case then fails on
// what the hook does rather than on how it is spelled.
func runScaledHook(t *testing.T, event, root string, fx *bootstrapFixture, seconds int) (string, int) {
	t.Helper()
	body := hookCommand(t, event)
	n := strconv.Itoa(seconds)
	body = strings.Replace(body, "--deadline="+strconv.Itoa(sessionStartDeadline), "--deadline="+n, 1)
	body = strings.Replace(body, "dl="+strconv.Itoa(commandHookDeadline)+";", "dl="+n+";", 1)
	cmd := exec.Command("sh", "-c", body)
	cmd.Stdin = strings.NewReader(`{"session_id":"s1"}`)
	cmd.Env = append([]string{
		"PATH=" + newGhStub(t, ghVerified).dir + ":/usr/bin:/bin",
		"HOME=" + sandboxHome(t),
		"CLAUDE_PLUGIN_ROOT=" + root,
		"ABCD_CALLS=" + filepath.Join(root, "calls.log"),
	}, fx.env()...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		e, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("running the %s command: %v (stderr %s)", event, err, stderr.String())
		}
		code = e.ExitCode()
	}
	return stderr.String(), code
}

// takeSlowMarker returns what the slow marker in root holds and removes it, and
// fails when there is none.
func takeSlowMarker(t *testing.T, root string) string {
	t.Helper()
	path := filepath.Join(root, slowMarker)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("a try that ran out of time must leave %s: %v", slowMarker, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}

// ageAttemptStamp makes the ten-minute pause look spent.
func ageAttemptStamp(t *testing.T, root string) {
	t.Helper()
	stamp := filepath.Join(root, ".bootstrap.attempt")
	if err := os.WriteFile(stamp, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-11 * time.Minute)
	if err := os.Chtimes(stamp, old, old); err != nil {
		t.Fatal(err)
	}
}

// assertNoDownloadLeft fails when dir, at any depth, holds any part of a
// download or a lock.
func assertNoDownloadLeft(t *testing.T, dir string) {
	t.Helper()
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		name := info.Name()
		if strings.HasPrefix(name, ".bootstrap.tmp") || name == ".bootstrap.lock" || name == bootstrapAsset() {
			t.Errorf("a cut download must leave nothing behind, found %s", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// assertNetworkRefusal holds a run to the refusal every failure but a slow line
// keeps, with no slow marker.
func assertNetworkRefusal(t *testing.T, root, out string, code int) {
	t.Helper()
	if code != 1 {
		t.Fatalf("exit = %d, want 1 (output %q)", code, out)
	}
	if !strings.Contains(out, "there may be no network") || !strings.Contains(out, "HTTPS_PROXY") || strings.Contains(out, "did not finish") {
		t.Errorf("a timeout that brought no bytes keeps the network refusal; output %q", out)
	}
	if _, err := os.Stat(filepath.Join(root, slowMarker)); !os.IsNotExist(err) {
		t.Errorf("a timeout that brought no bytes leaves no slow marker (%v)", err)
	}
	assertNothingInstalled(t, root, out)
}

// TestBootstrapTimeoutWithNoBytesKeepsTheNetworkRefusal: curl ends with 28 when
// no connection was ever made, and when one was made and nothing came over it.
// Neither is a slow line.
func TestBootstrapTimeoutWithNoBytesKeepsTheNetworkRefusal(t *testing.T) {
	t.Run("no connection", func(t *testing.T) {
		fx := slowLineServer(t, 0)
		root := bootstrapRoot(t)
		// The binary's own fetch is the one carrying -w '%{size_download}':
		// answer it as curl answers a connection that never opened.
		shim := curlShim(t, "case \"$*\" in\n*size_download*) printf '0'; exit 28 ;;\nesac\nexec REAL \"$@\"\n")
		out, code := runBootstrap(t, root, fx, shim)
		assertNetworkRefusal(t, root, out, code)
	})
	t.Run("connected and silent", func(t *testing.T) {
		fx := slowLineServer(t, 0)
		atomic.StoreInt64(fx.assetStall, int64(10*time.Second))
		root := bootstrapRoot(t)
		script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), "--deadline=4")
		out, code := runScript(t, script, root, fx.env(), "")
		assertNetworkRefusal(t, root, out, code)
	})
}

// TestBootstrapCutDownloadMarksOnlyAHooksTry: the mark stops the command hooks
// until the next session start, so only a try a hook made leaves it; a run by
// hand says the next command tries again, and that stays true.
func TestBootstrapCutDownloadMarksOnlyAHooksTry(t *testing.T) {
	for _, tc := range []struct {
		name   string
		args   []string
		marked bool
	}{
		{"by hand", nil, false},
		{"a hook's try", []string{"--deadline=200"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := slowLineServer(t, 0)
			root := bootstrapRoot(t)
			// curl's own answer for a transfer its limit ended part way.
			shim := curlShim(t, "case \"$*\" in\n*size_download*) printf '5'; exit 28 ;;\nesac\nexec REAL \"$@\"\n")
			script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), tc.args...)
			out, code := runScript(t, script, root, fx.env(), shim)
			if code != 1 || !cutWords.MatchString(firstLine(out)) || !strings.Contains(out, "the next command tries again") {
				t.Fatalf("want the cut refusal; exit %d, output %q", code, out)
			}
			_, err := os.Stat(filepath.Join(root, slowMarker))
			if marked := err == nil; marked != tc.marked {
				t.Errorf("mark left = %t, want %t (%v)", marked, tc.marked, err)
			}
		})
	}
}

// curlMaxTimePattern reads the total limit a logged curl call carried.
var curlMaxTimePattern = regexp.MustCompile(` --max-time ([0-9]+) `)

// TestBootstrapDeadlineIsCheckedBeforeCurl: the deadline is a whole number
// within bounds, and anything else is the shortest a hook gives; a bad value
// never reaches curl, every fetch is limited within the deadline, and the
// download gets what is left after a reserve for the checks.
func TestBootstrapDeadlineIsCheckedBeforeCurl(t *testing.T) {
	const shortest = sessionStartDeadline
	for _, tc := range []struct {
		name string
		args []string
		want int
	}{
		{"none", nil, shortest},
		{"the command hooks' deadline", []string{"--deadline=540"}, 540},
		{"the session start's deadline", []string{"--deadline=200"}, 200},
		{"a shorter one", []string{"--deadline=40"}, 40},
		{"beside --unseen", []string{"--unseen", "--deadline=540"}, 540},
		{"empty", []string{"--deadline="}, shortest},
		{"words", []string{"--deadline=abc"}, shortest},
		{"zero", []string{"--deadline=0"}, shortest},
		{"leading zero", []string{"--deadline=0540"}, shortest},
		{"negative", []string{"--deadline=-5"}, shortest},
		{"fraction", []string{"--deadline=1.5"}, shortest},
		{"over the bound", []string{"--deadline=541"}, shortest},
		{"far over the bound", []string{"--deadline=99999999999999999999"}, shortest},
		{"a second option smuggled in", []string{"--deadline=540 --insecure"}, shortest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := slowLineServer(t, 0)
			log := filepath.Join(t.TempDir(), "curl.log")
			shim := curlShim(t, "printf '%s\\n' \"$*\" >> "+bootstrapShSingleQuote(log)+"\nexec REAL \"$@\"\n")
			script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), tc.args...)
			root := bootstrapRoot(t)
			began := time.Now()
			out, code := runScript(t, script, root, fx.env(), shim)
			// The script counts whole seconds, so it can see one more than
			// passed here.
			passed := int(time.Since(began).Seconds()) + 1
			if code != 0 {
				t.Fatalf("the install must succeed, got %d (output %q)", code, out)
			}
			reserve := min(90, tc.want/3)
			downloads := 0
			for _, call := range strings.Split(strings.TrimSpace(mustReadFile(t, log)), "\n") {
				if strings.Contains(call, "--insecure") {
					t.Errorf("a bad value reached curl: %q", call)
				}
				m := curlMaxTimePattern.FindStringSubmatch(call)
				if m == nil {
					t.Errorf("every fetch carries a total limit; %q does not", call)
					continue
				}
				got, _ := strconv.Atoi(m[1])
				if got > tc.want {
					t.Errorf("a fetch may take %d s of a %d s deadline: %q", got, tc.want, call)
				}
				if !strings.HasSuffix(call, "/"+bootstrapAsset()) {
					continue
				}
				downloads++
				// The script also takes off the seconds that passed before the
				// download began, which on a loaded computer are many, so the
				// floor follows the time this run took.
				if got > tc.want-reserve || got < tc.want-reserve-passed {
					t.Errorf("the download gets the deadline less a %d s reserve, %d s less at most the %d s the run took; curl was handed %d", reserve, tc.want-reserve, passed, got)
				}
				if !strings.Contains(call, " --connect-timeout 15 ") {
					t.Errorf("the download carries --connect-timeout 15; curl was handed %q", call)
				}
			}
			if downloads != 1 {
				t.Errorf("want one download of the binary, saw %d", downloads)
			}
		})
	}
}

// TestBootstrapHungProvenanceCheckEndsAtTheDeadline: gh attestation verify has
// no limit of its own, so the run ends it when the deadline passes and installs
// nothing, saying the time ran out and not that the check failed, before the
// host can end the hook and drop its lines. So too after a download that
// finished just inside its own limit.
func TestBootstrapHungProvenanceCheckEndsAtTheDeadline(t *testing.T) {
	for _, tc := range []struct {
		name     string
		download time.Duration
		deadline int
		noPS     bool
	}{
		{"a quick download", 0, 4, false},
		{"no ps to ask", 0, 4, true},
		// A third of 12 s is kept back, so the download may take 8.
		{"a download just inside its limit", 6 * time.Second, 12, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fx := slowLineServer(t, tc.download)
			root := bootstrapRoot(t)
			data := t.TempDir()
			gh := t.TempDir()
			stub := "#!/bin/sh\ncase \"$*\" in\n*--help*) printf '%s\\n' --cert-identity --deny-self-hosted-runners --source-digest --source-ref; exit 0 ;;\nesac\nexec sleep 14\n"
			if err := os.WriteFile(filepath.Join(gh, "gh"), []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}
			script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), "--deadline="+strconv.Itoa(tc.deadline))
			deadline := time.Duration(tc.deadline) * time.Second
			if tc.noPS {
				t.Setenv("PATH", pathWithout(t, os.Getenv("PATH"), "ps"))
			}
			began := time.Now()
			out, code := runScriptGh(t, script, root, append(fx.env(), "CLAUDE_PLUGIN_DATA="+data), "", gh)
			if took := time.Since(began); took > deadline+5*time.Second {
				t.Errorf("a %s deadline was passed by %s", deadline, took-deadline)
			}
			if code != 1 || !strings.Contains(out, "ran out before its checks finished") {
				t.Fatalf("the check must be ended at the deadline and refused; exit %d, output %q", code, out)
			}
			if strings.Contains(out, "could not verify") {
				t.Errorf("a check the deadline ended judged nothing; output %q", out)
			}
			if got := takeSlowMarker(t, root); got != "" {
				t.Errorf("the download finished, so the marker names no download limit; got %q", got)
			}
			assertNothingInstalled(t, root, out)
			assertNoDownloadLeft(t, data)
		})
	}
}

// TestCommandHooksSayADownloadWasCut: the four command hooks throw the
// bootstrap's output away, so their own line carries the words; and after the
// long try no command hook tries again until the next session start.
func TestCommandHooksSayADownloadWasCut(t *testing.T) {
	for _, h := range commandSalvageHooks {
		t.Run(h.event, func(t *testing.T) {
			fx := slowLineServer(t, 10*time.Second)
			root := slowLineRoot(t, fx)
			check := func(stderr string, code int) {
				t.Helper()
				if code != 1 {
					t.Fatalf("%s exit = %d, want 1 (stderr %q)", h.event, code, stderr)
				}
				line := firstLine(stderr)
				if !cutWords.MatchString(line) {
					t.Errorf("%s must say the download was cut on a slow line; got %q", h.event, stderr)
				}
				for _, want := range []string{
					"no command tries again before the next session start", noTimeLimitWords, "has no time limit",
					"copy the abcd it installs to " + filepath.Join(root, "abcd"), "#install",
				} {
					if !strings.Contains(line, want) {
						t.Errorf("%s must say %q; got %q", h.event, want, stderr)
					}
				}
			}
			check(runScaledHook(t, h.event, root, fx, 4))
			assertNoDownloadLeft(t, root)
			tries := atomic.LoadInt32(fx.artefactHits)

			// The pause between tries is spent, and still no second long try.
			ageAttemptStamp(t, root)
			check(runScaledHook(t, h.event, root, fx, 4))
			if got := atomic.LoadInt32(fx.artefactHits); got != tries {
				t.Errorf("%s made another long try after one ran out of time", h.event)
			}
		})
	}
}

// TestCommandHooksSayATryRanOutInItsChecks: a try whose checks ran out of time
// leaves an empty mark; the command hooks then make no try, and say so.
func TestCommandHooksSayATryRanOutInItsChecks(t *testing.T) {
	for _, h := range commandSalvageHooks {
		t.Run(h.event, func(t *testing.T) {
			root := hookRoot(t, provisioningBootstrap, false)
			if err := os.WriteFile(filepath.Join(root, slowMarker), []byte("\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			_, stderr, _ := hookRun(t, h.event, root, "")
			if got := callLog(t, filepath.Join(root, "boot.log")); got != "" {
				t.Errorf("%s ran the bootstrap while the mark stands", h.event)
			}
			for _, want := range []string{
				"ran out of time before the download was checked", "a slow connection",
				"no command tries again before the next session start", "has no time limit",
			} {
				if !strings.Contains(firstLine(stderr), want) {
					t.Errorf("%s must say %q; got %q", h.event, want, stderr)
				}
			}
		})
	}
}

// TestSessionStartClearsTheSlowMarker: the next session start lifts the hold a
// long try left, and a session start that fails for another reason leaves it
// lifted and keeps the pause.
func TestSessionStartClearsTheSlowMarker(t *testing.T) {
	root := hookRoot(t, failingBootstrap, false)
	if err := os.WriteFile(filepath.Join(root, slowMarker), []byte("480\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hookRun(t, "SessionStart", root, "")
	if _, err := os.Stat(filepath.Join(root, slowMarker)); !os.IsNotExist(err) {
		t.Errorf("the session start must clear the slow marker (%v)", err)
	}
}

// TestCommandHooksKeepTheirLineForOtherFailures: a try that failed for any
// other reason says what it said before, and a variable the hook inherits
// cannot make it claim a cut.
func TestCommandHooksKeepTheirLineForOtherFailures(t *testing.T) {
	for _, h := range commandSalvageHooks {
		t.Run(h.event, func(t *testing.T) {
			root := hookRoot(t, failingBootstrap, false)
			_, stderr, _ := hookRunHomeEnv(t, h.event, root, "", "", "", []string{"late=inherited words ", "n=7", "dl=7"})
			if strings.Contains(stderr, "did not finish") || strings.Contains(stderr, "inherited words") {
				t.Errorf("%s claims a cut download after an ordinary failure: %q", h.event, stderr)
			}
		})
	}
}

// TestSessionStartKeepsThePauseAfterOtherFailures: only a try that ran out of
// time removes the stamp.
func TestSessionStartKeepsThePauseAfterOtherFailures(t *testing.T) {
	root := hookRoot(t, failingBootstrap, false)
	hookRun(t, "SessionStart", root, "")
	if _, err := os.Stat(filepath.Join(root, ".bootstrap.attempt")); err != nil {
		t.Errorf("a session start that failed for another reason must keep its stamp: %v", err)
	}
}

// TestEveryHookEventLineNamesASlowConnection: the line a hook writes for a missing
// binary names a slow connection, not only a missing network, and the installer
// that has no time limit.
func TestEveryHookEventLineNamesASlowConnection(t *testing.T) {
	events := []string{"SessionStart", "UserPromptSubmit"}
	for _, h := range commandSalvageHooks {
		events = append(events, h.event)
	}
	for _, event := range events {
		t.Run(event, func(t *testing.T) {
			// A bootstrap that says nothing, so the hook's own line is the
			// whole message.
			root := hookRoot(t, failingBootstrap, false)
			_, stderr, _ := hookRun(t, event, root, "")
			for _, want := range []string{"a slow connection", noTimeLimitWords, "has no time limit", "#install"} {
				if !strings.Contains(firstLine(stderr), want) {
					t.Errorf("%s's line must say %q; got %q", event, want, stderr)
				}
			}
		})
	}
}

// TestEverySalvageEntryDeadlineStaysUnderItsHostLimit: each hook that runs the bootstrap
// gives its try a deadline clearly below the limit hooks/hooks.json sets for it,
// or below the host's ten minutes where it sets none, so the host never ends the
// hook first and lets the event pass without the hook's line.
func TestEverySalvageEntryDeadlineStaysUnderItsHostLimit(t *testing.T) {
	const hostDefault = 600
	const margin = 30
	doc := decodedHooksManifest(t)
	passed := regexp.MustCompile(`--deadline="?(\$dl\b|[0-9]+)`)
	assigned := regexp.MustCompile(`\bdl=([0-9]+);`)
	checked := 0
	for event, entries := range doc.Hooks {
		for _, entry := range entries {
			for _, h := range entry.Hooks {
				body := resolveHookCommand(t, h.Command)
				if !strings.Contains(body, "hooks/bootstrap.sh") {
					continue
				}
				checked++
				m := passed.FindStringSubmatch(body)
				if m != nil && m[1] == "$dl" {
					m = assigned.FindStringSubmatch(body)
				}
				if m == nil {
					t.Errorf("%s runs hooks/bootstrap.sh with no --deadline", event)
					continue
				}
				deadline, _ := strconv.Atoi(m[1])
				limit := hostDefault
				if h.Timeout != nil {
					limit = *h.Timeout
				}
				if deadline+margin > limit {
					t.Errorf("%s gives its try %d s of the %d s the host gives the hook", event, deadline, limit)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no hook entry runs hooks/bootstrap.sh, so this test checked nothing")
	}
}

// TestMessageHookMakesNoDownloadTry: the message hook has too little time to
// download in, so it makes no try, leaves the pause unused for a hook that has,
// and says what happens next.
func TestMessageHookMakesNoDownloadTry(t *testing.T) {
	for _, tc := range []struct {
		name, next string
		held       bool
	}{
		{"a command tries", "the next command the agent runs tries the download", false},
		{"after a long try ran out", "no command tries the download again before the next session start", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := hookRoot(t, provisioningBootstrap, false)
			if tc.held {
				if err := os.WriteFile(filepath.Join(root, slowMarker), []byte("480\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, stderr, code := hookRun(t, "UserPromptSubmit", root, "")
			if got := callLog(t, filepath.Join(root, "boot.log")); got != "" {
				t.Errorf("the message hook ran the bootstrap")
			}
			if _, err := os.Stat(filepath.Join(root, ".bootstrap.attempt")); !os.IsNotExist(err) {
				t.Errorf("the message hook used up the pause between tries (%v)", err)
			}
			if code != 1 {
				t.Errorf("exit = %d, want 1, which never blocks the message", code)
			}
			for _, want := range []string{tc.next, noTimeLimitWords, "has no time limit", "#install"} {
				if !strings.Contains(firstLine(stderr), want) {
					t.Errorf("the message hook's one line must say %q; got %q", want, stderr)
				}
			}
		})
	}
}

// TestFailedTryRestartsThePause: a try can outlast the ten-minute pause it
// began under, so a hook whose try fails stamps the marker again and the pause
// counts from the try's end.
func TestFailedTryRestartsThePause(t *testing.T) {
	// A try that took longer than the pause, and failed.
	const longFailure = "#!/bin/sh\ntouch -t 200001010000 \"$CLAUDE_PLUGIN_ROOT/.bootstrap.attempt\"\nexit 1\n"
	events := []string{"SessionStart"}
	for _, h := range commandSalvageHooks {
		events = append(events, h.event)
	}
	for _, event := range events {
		t.Run(event, func(t *testing.T) {
			root := hookRoot(t, longFailure, false)
			// Cut to the second: a file system may keep whole seconds.
			before := time.Now().Truncate(time.Second)
			hookRun(t, event, root, "")
			info, err := os.Stat(filepath.Join(root, ".bootstrap.attempt"))
			if err != nil {
				t.Fatalf("a failed try must keep its marker: %v", err)
			}
			if info.ModTime().Before(before) {
				t.Errorf("%s left the marker dated %s, from before the try, so the next try starts at once", event, info.ModTime())
			}
		})
	}
}

// ghThatSignalsItsParent is a gh whose provenance check records its process
// number, waits until the script waits on it, sends the script signal, and
// stays. The number it recorded is returned by the second result.
func ghThatSignalsItsParent(t *testing.T, signal string) (string, func() int) {
	t.Helper()
	dir := t.TempDir()
	pidFile := filepath.Join(t.TempDir(), "gh.pid")
	stub := "#!/bin/sh\ncase \"$*\" in\n*--help*) printf '%s\\n' --cert-identity --deny-self-hosted-runners --source-digest --source-ref; exit 0 ;;\nesac\n" +
		"echo $$ > " + bootstrapShSingleQuote(pidFile) + "\nsleep 1\nkill -" + signal + " \"$PPID\"\nexec sleep 30\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, func() int {
		pid, err := strconv.Atoi(strings.TrimSpace(mustReadFile(t, pidFile)))
		if err != nil || pid <= 1 {
			t.Fatalf("gh recorded no process number (%v)", err)
		}
		t.Cleanup(func() {
			if processRuns(pid) {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		})
		return pid
	}
}

func processRuns(pid int) bool { return syscall.Kill(pid, 0) == nil }

// TestBootstrapEndedInItsProvenanceCheckEndsGh: a run told to end while gh
// runs takes gh with it, since nothing else would hold gh to a limit.
func TestBootstrapEndedInItsProvenanceCheckEndsGh(t *testing.T) {
	fx := slowLineServer(t, 0)
	root := bootstrapRoot(t)
	gh, ghPID := ghThatSignalsItsParent(t, "TERM")
	script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), "--deadline=30")
	out, code := runScriptGh(t, script, root, fx.env(), "", gh)
	if code == 0 {
		t.Fatalf("a run told to end must not report success: %q", out)
	}
	pid := ghPID()
	for i := 0; i < 40 && processRuns(pid); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if processRuns(pid) {
		t.Error("gh is still running after the run ended")
	}
}

// TestBootstrapWatchdogLeavesAProcessThatIsNotItsChild: a run killed outright
// leaves its watchdog behind, and by the time that fires the number may be
// another process's. gh stands in for that process here: once the run is gone
// it is no longer the run's child.
func TestBootstrapWatchdogLeavesAProcessThatIsNotItsChild(t *testing.T) {
	fx := slowLineServer(t, 0)
	root := bootstrapRoot(t)
	gh, ghPID := ghThatSignalsItsParent(t, "KILL")
	script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), "--deadline=6")
	began := time.Now()
	runScriptGh(t, script, root, fx.env(), "", gh)
	pid := ghPID()
	// Past the deadline, when the watchdog has fired.
	time.Sleep(time.Until(began.Add(9 * time.Second)))
	if !processRuns(pid) {
		t.Error("the watchdog ended a process that is not the run's child")
	}
}

// TestBootstrapUnwritableMarkKeepsTheRefusalFirst: where the slow mark cannot
// be written, the refusal is still the first line, the one a transcript keeps.
func TestBootstrapUnwritableMarkKeepsTheRefusalFirst(t *testing.T) {
	fx := slowLineServer(t, 0)
	root := bootstrapRoot(t)
	if err := os.Mkdir(filepath.Join(root, slowMarker), 0o755); err != nil {
		t.Fatal(err)
	}
	shim := curlShim(t, "case \"$*\" in\n*size_download*) printf '5'; exit 28 ;;\nesac\nexec REAL \"$@\"\n")
	script := bootstrapWithArgs(t, bootstrapFixtureScript(t, fx.base), "--deadline=200")
	out, code := runScript(t, script, root, fx.env(), shim)
	if code != 1 || !strings.HasPrefix(firstLine(out), "abcd bootstrap: downloading ") {
		t.Errorf("the refusal must come first; exit %d, output %q", code, out)
	}
}
