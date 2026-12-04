package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/claim"
	"github.com/intentdriven/abcd/internal/core/launch"
	"github.com/intentdriven/abcd/internal/shellquote"
)

// The macos-suite row at the front door (iss-2612021227080192): `launch
// --dry-run` and `launch ship` read the macOS suite's latest verdict from what
// `abcd status` kept, and report it as they report every other row.

const (
	macFailedText = "the macOS suite failed in the latest scheduled ci.yml run on the default branch: 1 of 4 macOS jobs failed on its runner"
	macPassedText = "the macOS suite passed in the latest scheduled ci.yml run on the default branch, on 0123456789ab (HEAD)"
	macDoubtText  = "the macOS suite reached no verdict: 1 of 4 macOS jobs never got a runner; `abcd status` reads it again"
)

// withMacOSReading has the cut read kind and text, for the rest of the test.
func withMacOSReading(t *testing.T, kind, text string) {
	t.Helper()
	prev := launchMacOSSuite
	launchMacOSSuite = func(string) *launch.MacOSSuitePreflight {
		return &launch.MacOSSuitePreflight{Kind: kind, Text: text}
	}
	t.Cleanup(func() { launchMacOSSuite = prev })
}

// TestLaunchDryRunReportsTheMacOSSuite: a failure is among what a cut would
// refuse on, a pass has a line of its own naming the run, and a doubt is a
// warning, in the JSON and the text alike.
func TestLaunchDryRunReportsTheMacOSSuite(t *testing.T) {
	r := shipRenderableRepo(t)

	withMacOSReading(t, launch.MacOSFailed, macFailedText)
	out, err := shipIn(t, r, "launch", "--dry-run", "--json")
	if err != nil {
		t.Fatalf("dry-run: %v\n%s", err, out)
	}
	var rep launch.DryRunReport
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatalf("dry-run JSON: %v\n%s", err, out)
	}
	if !slices.Contains(rep.WouldRefuseOn, "macos-suite: "+macFailedText) {
		t.Errorf("would_refuse_on = %q; want the macOS refusal", rep.WouldRefuseOn)
	}
	if !slices.ContainsFunc(rep.Gates, func(g launch.GateSummary) bool { return g.Name == "macos-suite" && g.Tier == launch.TierHardFail }) {
		t.Errorf("no hard-fail macos-suite row among %+v", rep.Gates)
	}
	plain, err := shipIn(t, r, "launch", "--dry-run", "--list")
	if err != nil {
		t.Fatalf("dry-run: %v\n%s", err, plain)
	}
	if !strings.Contains(string(plain), "  would refuse on: macos-suite: "+macFailedText+"\n") {
		t.Errorf("the plain preview does not refuse on the macOS suite:\n%s", plain)
	}

	withMacOSReading(t, launch.MacOSPassed, macPassedText)
	plain, err = shipIn(t, r, "launch", "--dry-run", "--list")
	if err != nil {
		t.Fatalf("dry-run: %v\n%s", err, plain)
	}
	if !strings.Contains(string(plain), "  macOS suite:    "+macPassedText+"\n") || strings.Contains(string(plain), "macos-suite:") {
		t.Errorf("the plain preview does not name the passing run on a line of its own:\n%s", plain)
	}

	withMacOSReading(t, claim.MacOSRunnerLost, macDoubtText)
	plain, err = shipIn(t, r, "launch", "--dry-run", "--list")
	if err != nil {
		t.Fatalf("dry-run: %v\n%s", err, plain)
	}
	if !strings.Contains(string(plain), "  warning:        macos-suite: "+macDoubtText+"\n") || strings.Contains(string(plain), "would refuse on: macos-suite") {
		t.Errorf("the plain preview does not warn of the doubt, or refuses on it:\n%s", plain)
	}
}

// TestLaunchShipRefusesOnAFailingMacOSTest: the cut refuses before it writes
// anything, naming the row; a doubt refuses nothing and is kept in the cut's
// pre-flight report.
func TestLaunchShipRefusesOnAFailingMacOSTest(t *testing.T) {
	r := shipRenderableRepo(t)
	before := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md"))
	payload := composedPayload(t, t.TempDir(), "v0.4.1", "itd-73")

	withMacOSReading(t, launch.MacOSFailed, macFailedText)
	out, err := shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--payload-dir", filepath.Join(t.TempDir(), "payload"))
	if code := exitCodeOf(err); code != 2 {
		t.Fatalf("exit = %d, want 2\n%s\n%v", code, out, err)
	}
	if !strings.Contains(err.Error(), "macos-suite: "+macFailedText) {
		t.Errorf("the refusal does not name the row: %v", err)
	}
	if after := readFileString(t, filepath.Join(r.Root(), "CHANGELOG.md")); after != before {
		t.Error("a macOS refusal wrote the release record anyway")
	}

	// A doubt refuses nothing, and is said at the cut as well as kept in its report.
	withMacOSReading(t, claim.MacOSUnknown, macDoubtText)
	out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--payload-dir", filepath.Join(t.TempDir(), "payload"), "--dry-run", "--json")
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("dry run: exit = %d, want 0 on a doubt\n%s\n%v", code, out, err)
	}
	if !strings.Contains(string(out), `"macos_suite_warning": "macos-suite: `) && !strings.Contains(string(out), `"macos_suite_warning":"macos-suite: `) {
		t.Errorf("the practice cut's JSON does not carry the doubt:\n%s", out)
	}
	out, err = shipIn(t, r, "launch", "ship", "--changelog-json", payload, "--payload-dir", filepath.Join(t.TempDir(), "payload"))
	if code := exitCodeOf(err); code != 0 {
		t.Fatalf("exit = %d, want 0 on a doubt\n%s\n%v", code, out, err)
	}
	if !strings.Contains(string(out), "  warning:    macos-suite: "+macDoubtText+"\n") {
		t.Errorf("the cut does not say the doubt:\n%s", out)
	}
	preflight := ""
	for _, line := range strings.Split(string(out), "\n") {
		if p, ok := strings.CutPrefix(line, "  preflight:  "); ok {
			preflight = p
		}
	}
	if written := readPreflight(t, r.Root(), preflight); !slices.Contains(written.Warnings, "macos-suite: "+macDoubtText) {
		t.Errorf("the cut's report does not keep the doubt: %q", written.Warnings)
	}
}

// TestTheJobsQuestionHasItsOwnBudget: the runs' jobs are asked on a clock of
// their own once the runs are read, so a refresh whose own budget ends while
// the jobs are being listed still reads them. The stand-in forge holds the jobs
// answer until the test, having ended the refresh's context, lets it go, so no
// race between clocks decides the outcome.
func TestTheJobsQuestionHasItsOwnBudget(t *testing.T) {
	root := t.TempDir()
	gitInitAt(t, root)
	gitCmd(t, root, "remote", "add", "origin", "https://github.com/example-org/example-app.git")
	log := standInForgeWithJobs(t, runListing("failure", time.Now().Add(-time.Hour)), macJobsListing("failure"))
	release := holdJobs(t)
	budget := statusJobsBudget
	statusJobsBudget = 5 * time.Minute
	t.Cleanup(func() { statusJobsBudget = budget })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type answer struct {
		runs []claim.ScheduledRun
		err  error
	}
	done := make(chan answer, 1)
	go func() {
		runs, err := statusScheduledRun(ctx, root, scheduledWorkflowName, "main")
		done <- answer{runs, err}
	}()
	for {
		if calls, _ := os.ReadFile(log); strings.Contains(string(calls), "/jobs") {
			break
		}
		select {
		case got := <-done:
			t.Fatalf("the refresh ended before it asked for the jobs: %+v, %v", got.runs, got.err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	release()
	got := <-done
	if got.err != nil || len(got.runs) != 1 {
		t.Fatalf("the runs = %+v, %v; want the one listed", got.runs, got.err)
	}
	if !got.runs[0].JobsRead || len(got.runs[0].Jobs) != 2 {
		t.Fatalf("the newest run's jobs were not read once the refresh's own context ended: %+v", got.runs[0])
	}
}

// TestStatusSaysTheJobsWereNotRead: a jobs question the forge did not answer
// whole leaves the runs' answer standing, and `abcd status` says the macOS
// verdict was not read, in both forms, rather than reporting a clean refresh.
func TestStatusSaysTheJobsWereNotRead(t *testing.T) {
	w := newReserveWorld(t)
	pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
	nameScheduledWorkflow(t, pat)
	askGitHubFrom(t)
	standInForgeWithJobs(t, runListing("success", time.Now().Add(-time.Hour)), `{"total_count":120,"jobs":[]}`)

	code, stdout, stderr := reserveRun(t, pat, "status", "--list")
	if code != 0 {
		t.Fatalf("status: exit %d, %s", code, stderr)
	}
	if !strings.Contains(stdout, "the jobs of the latest "+scheduledWorkflowName+" run, which concluded success, were not read") ||
		!strings.Contains(stdout, scheduledRunURL) {
		t.Fatalf("status does not say the jobs were not read:\n%s", stdout)
	}
	_, stdout, _ = reserveRun(t, pat, "status", "--json")
	var got struct {
		Unread string `json:"scheduled_unread"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Unread, "were not read") {
		t.Fatalf("--json: scheduled_unread %q; want the jobs named", got.Unread)
	}
}

// TestTheJobsAreAskedOfTheNewestRunThatEnded: a newer run still going (here
// one whose jobs are re-run, back in progress under its old creation time) is
// listed with its status, and the jobs asked for are those of the newest run
// that ended, whose verdict they hold.
func TestTheJobsAreAskedOfTheNewestRunThatEnded(t *testing.T) {
	root := t.TempDir()
	gitInitAt(t, root)
	gitCmd(t, root, "remote", "add", "origin", "https://github.com/example-org/example-app.git")
	now := time.Now().UTC()
	going := strings.Replace(scheduledRunURL, "/101", "/102", 1)
	listing := `{"total_count":2,"workflow_runs":[` +
		`{"id":102,"head_branch":"main","event":"schedule","status":"in_progress","conclusion":null,"html_url":"` + going +
		`","updated_at":"` + now.Add(-10*time.Minute).Format(time.RFC3339) + `","created_at":"` + now.Add(-20*time.Hour).Format(time.RFC3339) + `"},` +
		`{"id":101,"head_branch":"main","event":"schedule","status":"completed","conclusion":"success","html_url":"` + scheduledRunURL +
		`","updated_at":"` + now.Add(-40*time.Hour).Format(time.RFC3339) + `","created_at":"` + now.Add(-44*time.Hour).Format(time.RFC3339) + `"}]}`
	log := standInForgeWithJobs(t, listing, macJobsListing("success"))
	runs, err := statusScheduledRun(context.Background(), root, scheduledWorkflowName, "main")
	if err != nil || len(runs) != 2 {
		t.Fatalf("the runs = %+v, %v; want both listed", runs, err)
	}
	if runs[0].URL != going || runs[0].Status != "in_progress" || runs[0].JobsRead || runs[1].URL != scheduledRunURL || !runs[1].JobsRead {
		t.Fatalf("the runs = %+v; want the run going first, unread, and the ended run's jobs read", runs)
	}
	calls := readCalls(t, log)
	if !strings.Contains(calls, "actions/runs/101/jobs") || strings.Contains(calls, "actions/runs/102/jobs") {
		t.Fatalf("the forge was asked:\n%s\nwant the jobs of run 101 alone", calls)
	}
}

// holdJobs has the stand-in forge on PATH hold a run's jobs answer until the
// returned func is called.
func holdJobs(t *testing.T) (release func()) {
	t.Helper()
	dir := strings.SplitN(os.Getenv("PATH"), string(os.PathListSeparator), 2)[0]
	script, err := os.ReadFile(filepath.Join(dir, "gh"))
	if err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(dir, "release")
	held := strings.Replace(string(script), "*/jobs*) cat", "*/jobs*) while [ ! -e "+shellquote.Single(gate)+" ]; do sleep 0.02; done; cat", 1)
	if held == string(script) {
		t.Fatalf("the stand-in forge has no jobs answer to hold:\n%s", script)
	}
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(held), 0o755); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.WriteFile(gate, nil, 0o600); err != nil {
			t.Error(err)
		}
	}
}

// standInForgeWithJobs is standInForge answering a run's jobs as well: runs for
// the workflow's listing, jobs for a run's, and an empty list for anything else.
func standInForgeWithJobs(t *testing.T, runs, jobs string) (log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "calls.log")
	for name, body := range map[string]string{"runs": runs, "jobs": jobs} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >>" + shellquote.Single(log) + "\ncase \"$*\" in\n" +
		"*actions/workflows*) cat " + shellquote.Single(filepath.Join(dir, "runs")) + " ;;\n" +
		"*/jobs*) cat " + shellquote.Single(filepath.Join(dir, "jobs")) + " ;;\n" +
		"*) echo '[]' ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// macJobsListing is the forge's answer of a run's jobs: each conclusion a job
// on a macOS runner that a runner took, and one ubuntu job that passed.
func macJobsListing(conclusions ...string) string {
	jobs := []string{`{"id":1,"status":"completed","conclusion":"success","labels":["ubuntu-latest"],"runner_name":"GitHub Actions 1","steps":[{"name":"Set up job"}]}`}
	for i, c := range conclusions {
		jobs = append(jobs, `{"id":`+strconv.Itoa(2+i)+`,"status":"completed","conclusion":"`+c+
			`","labels":["macos-latest"],"runner_name":"GitHub Actions 9","steps":[{"name":"Set up job"}]}`)
	}
	return `{"total_count":` + strconv.Itoa(len(jobs)) + `,"jobs":[` + strings.Join(jobs, ",") + `]}`
}

// TestTheCutReadsWhatStatusKept: `abcd status` asks the forge for the runs and
// the newest one's jobs and keeps what they say; the cut's reader reads that
// back, asking the forge nothing itself.
func TestTheCutReadsWhatStatusKept(t *testing.T) {
	for name, c := range map[string]struct {
		conclusions []string
		kind        string
	}{
		"green": {[]string{"success", "success"}, launch.MacOSPassed},
		"red":   {[]string{"failure", "success"}, launch.MacOSFailed},
	} {
		t.Run(name, func(t *testing.T) {
			w := newReserveWorld(t)
			pat := w.clone(t, "pat", "5+pat@users.noreply.github.com")
			nameScheduledWorkflow(t, pat)
			askGitHubFrom(t)
			head := gitCmd(t, pat, "rev-parse", "HEAD")
			listing := strings.Replace(runListing("success", time.Now().Add(-time.Hour)), `"event":"schedule"`,
				`"event":"schedule","head_sha":"`+head+`"`, 1)
			log := standInForgeWithJobs(t, listing, macJobsListing(c.conclusions...))
			if code, _, stderr := reserveRun(t, pat, "status"); code != 0 {
				t.Fatalf("status: exit %d, %s", code, stderr)
			}
			if calls := readCalls(t, log); !strings.Contains(calls, "actions/runs/101/jobs") || !strings.Contains(calls, "event=workflow_dispatch") {
				t.Fatalf("the forge was asked:\n%s\nwant the dispatched runs and the newest run's jobs", calls)
			}
			asked := readCalls(t, log)
			got := launchMacOSSuite(pat)
			if got == nil || got.Kind != c.kind || !strings.Contains(got.Text, scheduledRunURL) || !strings.Contains(got.Text, head[:12]) {
				t.Fatalf("the cut reads %+v; want %s naming the run and its commit", got, c.kind)
			}
			if readCalls(t, log) != asked {
				t.Fatalf("the cut's reader asked the forge:\n%s", strings.TrimPrefix(readCalls(t, log), asked))
			}
		})
	}
}
