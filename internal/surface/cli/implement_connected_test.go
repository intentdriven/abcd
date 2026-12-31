package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/drainrule"
	"github.com/intentdriven/abcd/internal/core/implement/loop"
	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/gittest"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// connectedCLISpending is the weekly figure the test's block is held to.
const connectedCLISpending = `,"spending":{"work-gemini":{"weekly_limit_usd":100}}`

// priceConnected prices the test's connected reviews from made-up prices.
func priceConnected(t *testing.T) {
	t.Helper()
	day := time.Now().UTC().AddDate(0, 0, -1).Format(time.DateOnly)
	table, err := spendlimit.ParseRates([]byte(`{"schema_version":1,"about":"made up for a test",` +
		`"pages":{"pricing":"https://cloud.google.com/made-up/pricing","gemini-2.5-flash":"https://docs.cloud.google.com/made-up/flash"},` +
		`"entries":[{"model":"gemini-2.5-flash","kind":"fixed","prices":{"input":"2.00","cached_input":"0.20","output":"10.00"},` +
		`"input_window":1000000,"largest_output":100000,"thinking":false,"by_location":{"several":false},` +
		`"read":{"pricing":"` + day + `","gemini-2.5-flash":"` + day + `"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(loop.PriceConnectedForTest(table))
}

// connectedAtValidate is a lane at validate with the connected review set up
// under the test's home against a stand-in on this computer, which answers
// SHIP and counts its requests. key says whether a key is stored.
func connectedAtValidate(t *testing.T, key bool) *atomic.Int32 {
	t.Helper()
	// Read before buildRepo changes the folder.
	pluginRoot := repoRootForTest(t)
	repo := buildRepo(t)
	conventions(repo)
	return connectedAtValidateOn(t, pluginRoot, repo, key)
}

// conventions commits the file a lane's brief takes its conventions from.
func conventions(repo *gittest.Repo) {
	repo.Write("AGENTS.md", "# AGENTS.md\n\n- Run make check.\n")
	repo.Commit("conventions")
}

// connectedAtValidateOn is connectedAtValidate over repo, as it stands.
func connectedAtValidateOn(t *testing.T, pluginRoot string, repo *gittest.Repo, key bool) *atomic.Int32 {
	t.Helper()
	t.Setenv("ABCD_PLUGIN_ROOT", pluginRoot)
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")
	laneAtValidate(t, repo)

	sent := &atomic.Int32{}
	head := regexp.MustCompile("which is `([0-9a-f]{40})`")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sent.Add(1)
		sha := ""
		if m := head.FindStringSubmatch(string(b)); m != nil {
			sha = m[1]
		}
		ev, _ := json.Marshal(map[string]any{
			"candidates": []any{map[string]any{"content": map[string]any{"role": "model",
				"parts": []any{map[string]any{"text": "- none\n\n### Verdict\n\n**SHIP** " + sha + "\n"}}}, "finishReason": "STOP"}},
			"modelVersion":  "gemini-2.5-flash-001",
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "totalTokenCount": 46},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}))
	t.Cleanup(srv.Close)
	writeMachineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{`+
		`"connected_review":{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"},`+
		`"api":{"work-gemini":{"api":"vertex","base_url":"`+srv.URL+
		`/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]}},`+
		`"bundled_context_providers":["work-gemini"]}`+connectedCLISpending+`}`)
	priceConnected(t)
	if key {
		if _, err := credential.SetMachine(os.Getenv("HOME"), "work-gemini", "vk-"+testsecret.Synthetic(2612280104, 20)); err != nil {
			t.Fatal(err)
		}
	}
	return sent
}

type connectedStepJSON struct {
	Awaiting *struct {
		Role string `json:"role"`
	} `json:"awaiting"`
	Connected *struct {
		Status  string `json:"status"`
		Why     string `json:"why"`
		Verdict string `json:"verdict"`
	} `json:"connected"`
}

func connectedStep(t *testing.T) (connectedStepJSON, string) {
	t.Helper()
	code, out, errOut := implementCLI(t, "implement", "step", "--json")
	if code != 0 {
		t.Fatalf("step exited %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	var res connectedStepJSON
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	return res, errOut
}

// rewriteMachineConfig replaces old, which the machine's file holds, with new.
func rewriteMachineConfig(t *testing.T, old, new string) {
	t.Helper()
	body := machineConfig(t)
	if !strings.Contains(body, old) {
		t.Fatalf("premise: the machine's file does not hold %q:\n%s", old, body)
	}
	writeMachineConfig(t, strings.Replace(body, old, new, 1))
}

// TestImplementStepSendsTheReviewToAProviderSetUpAsAPersonSetsOneUp: the
// provider is set up by `abcd ahoy connect` at a terminal, the week's figure
// answered there, and the two settings no command writes are added by hand.
// `implement step` then sends the review to it, with no test opening anything.
func TestImplementStepSendsTheReviewToAProviderSetUpAsAPersonSetsOneUp(t *testing.T) {
	pluginRoot := repoRootForTest(t)
	repo := buildRepo(t)
	conventions(repo)
	t.Setenv("ABCD_PLUGIN_ROOT", pluginRoot)
	t.Setenv("CLAUDE_PLUGIN_ROOT", "")

	var mu sync.Mutex
	var keys, paths []string
	head := regexp.MustCompile("which is `([0-9a-f]{40})`")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		keys, paths = append(keys, r.Header.Get("x-goog-api-key")), append(paths, r.URL.Path)
		mu.Unlock()
		text := "ok"
		if m := head.FindStringSubmatch(string(b)); m != nil {
			text = "- none\n\n### Verdict\n\n**SHIP** " + m[1] + "\n"
		}
		ev, _ := json.Marshal(map[string]any{
			"candidates": []any{map[string]any{"content": map[string]any{"role": "model",
				"parts": []any{map[string]any{"text": text}}}, "finishReason": "STOP"}},
			"modelVersion":  "gemini-2.5-flash-001",
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "totalTokenCount": 46},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}))
	t.Cleanup(srv.Close)

	atTerminal(t, vertexConnectKey, nil)
	fakeConnectSeams(t, nil)
	fakeLimit(t, limitAnswer{USD: usd(100)})
	if _, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url",
		srv.URL+"/v1/projects/my-proj-1/locations/global", "--model", "gemini-2.5-flash", "--home", "abcd"); err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	var config map[string]any
	if err := json.Unmarshal([]byte(machineConfig(t)), &config); err != nil {
		t.Fatal(err)
	}
	providers, ok := config["oracle"].(map[string]any)
	if !ok {
		t.Fatalf("connect wrote no oracle block:\n%s", machineConfig(t))
	}
	providers["bundled_context_providers"] = []string{"work-gemini"}
	providers["connected_review"] = map[string]string{"role": "code", "provider": "work-gemini", "model": "gemini-2.5-flash"}
	edited, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	writeMachineConfig(t, string(edited))
	priceConnected(t)

	laneAtValidate(t, repo)
	res, errOut := connectedStep(t)
	if res.Awaiting != nil || res.Connected == nil || res.Connected.Status != "filed" || res.Connected.Verdict != "SHIP" {
		t.Fatalf("the step filed the connected review: %+v (%+v)\n%s", res, res.Connected, errOut)
	}
	mu.Lock()
	defer mu.Unlock()
	// The setup's one check, and the review.
	if len(paths) != 2 || !strings.HasSuffix(paths[1], "/publishers/google/models/gemini-2.5-flash:streamGenerateContent") ||
		keys[1] != vertexConnectKey {
		t.Fatalf("the requests: %q", paths)
	}
	if status := mustImplement(t, "implement", "status"); strings.Contains(status+errOut, vertexConnectKey) {
		t.Fatal("the key reached what was said")
	}
}

// TestImplementStepSendsNothingToABlockWithoutAKeyALimitOrTheList: a Vertex
// block that names no key, has no weekly figure or is not on the person's list
// is sent nothing, and the review waits, saying which; the host does not take
// it over.
func TestImplementStepSendsNothingToABlockWithoutAKeyALimitOrTheList(t *testing.T) {
	for name, tc := range map[string]struct{ without, want string }{
		"no key":          {`"key":"work-gemini",`, "names no key"},
		"no weekly limit": {connectedCLISpending, "no weekly spending limit"},
		"not on the list": {`,"bundled_context_providers":["work-gemini"]`, "is not listed"},
	} {
		t.Run(name, func(t *testing.T) {
			sent := connectedAtValidate(t, true)
			rewriteMachineConfig(t, tc.without, "")
			res, errOut := connectedStep(t)
			if res.Awaiting != nil || res.Connected == nil || res.Connected.Status != "waiting" ||
				!strings.Contains(res.Connected.Why, tc.want) {
				t.Fatalf("want the review waiting on %q: %+v (%+v)\n%s", tc.want, res, res.Connected, errOut)
			}
			if n := sent.Load(); n != 0 {
				t.Fatalf("requests = %d, want none", n)
			}
		})
	}
}

// TestImplementStepWithNoConnectedSettingGivesTheHostTheReview: a Vertex block
// that is keyed, listed and held to a figure is sent nothing where the person's
// settings name no connected review.
func TestImplementStepWithNoConnectedSettingGivesTheHostTheReview(t *testing.T) {
	sent := connectedAtValidate(t, true)
	rewriteMachineConfig(t, `"connected_review":{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"},`, "")
	res, errOut := connectedStep(t)
	if res.Awaiting == nil || res.Awaiting.Role != "ruthless-reviewer" || res.Connected != nil {
		t.Fatalf("the host takes the place: %+v", res)
	}
	if n := sent.Load(); n != 0 || strings.Contains(errOut, "connected") {
		t.Fatalf("requests = %d, stderr %q", n, errOut)
	}
}

// TestImplementStepSaysAProviderOfAnotherKindIsNotYetInUse: a connected review
// naming a server on this computer is not sent yet: the setting is named as not
// in use and the host's reviewer takes the place.
func TestImplementStepSaysAProviderOfAnotherKindIsNotYetInUse(t *testing.T) {
	sent := connectedAtValidate(t, true)
	rewriteMachineConfig(t, `"provider":"work-gemini","model":"gemini-2.5-flash"`, `"provider":"local","model":"qwen3-coder"`)
	rewriteMachineConfig(t, `"api":{`, `"api":{"local":{"base_url":"http://127.0.0.1:9/v1","models":["qwen3-coder"]},`)
	res, errOut := connectedStep(t)
	if !strings.Contains(errOut, "oracle.connected_review is not yet in use") {
		t.Errorf("stderr does not say the setting is not yet in use: %q", errOut)
	}
	if res.Awaiting == nil || res.Awaiting.Role != "ruthless-reviewer" || res.Connected != nil {
		t.Fatalf("the host takes the place: %+v", res)
	}
	if n := sent.Load(); n != 0 {
		t.Fatalf("requests = %d, want none", n)
	}
}

// TestImplementStepSendsTheConnectedReview: `implement step` sends the review
// itself, files the verdict at the place and says so.
func TestImplementStepSendsTheConnectedReview(t *testing.T) {
	sent := connectedAtValidate(t, true)
	res, errOut := connectedStep(t)
	if res.Awaiting != nil || res.Connected == nil || res.Connected.Status != "filed" || res.Connected.Verdict != "SHIP" {
		t.Fatalf("the step filed the connected review: %+v (%+v)\n%s", res, res.Connected, errOut)
	}
	if n := sent.Load(); n != 1 {
		t.Fatalf("requests = %d, want one", n)
	}
	if status := mustImplement(t, "implement", "status"); !strings.Contains(status, "ruthless-reviewer SHIP") {
		t.Fatalf("the status names the verdict the loop recorded:\n%s", status)
	}
}

// TestImplementStepWaitsForASpendingFigure: with no weekly figure for the
// block's key nothing is sent, and the step says which figure it waits for.
func TestImplementStepWaitsForASpendingFigure(t *testing.T) {
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	sent := connectedAtValidate(t, true)
	config := abcdhome.Path(os.Getenv("HOME"), "config.json")
	body, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	writeMachineConfig(t, strings.Replace(string(body), connectedCLISpending, "", 1))
	full := mustImplement(t, "implement", "step", "--full")
	if !strings.Contains(full, "no weekly spending limit") {
		t.Errorf("the step does not say what the review waits for:\n%s", full)
	}
	if n := sent.Load(); n != 0 {
		t.Fatalf("requests = %d, want none", n)
	}
}

// TestImplementStepSaysWhyTheConnectedReviewWaits: the text summary says the
// review waits, and a later step with a key sends it.
func TestImplementStepSaysWhyTheConnectedReviewWaits(t *testing.T) {
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	sent := connectedAtValidate(t, false)
	text := mustImplement(t, "implement", "step")
	if !strings.Contains(text, "Connected review waiting") || strings.Contains(text, "Nothing moved") {
		t.Errorf("the summary does not say the connected review waits:\n%s", text)
	}
	full := mustImplement(t, "implement", "step", "--full")
	if !strings.Contains(full, "connected: ruthless-reviewer by work-gemini (gemini-2.5-flash): waiting") {
		t.Errorf("the full form does not name the connected review:\n%s", full)
	}
	if n := sent.Load(); n != 0 {
		t.Fatalf("requests = %d, want none", n)
	}
}

// TestImplementStepTakesUpTheConnectedReviewBesideAWait: the step's own answer
// is the wait for the second step's lane, whose package a peer holds. The first
// lane's review is sent beside it, and the refusal says so.
func TestImplementStepTakesUpTheConnectedReviewBesideAWait(t *testing.T) {
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	pluginRoot := repoRootForTest(t)
	repo := buildRepo(t)
	repo.Write(buildSpec, "---\nid: spc-1\nslug: alpha\nintent: itd-10\n---\n# alpha\n\n## Summary\n\nA written design record.\n\n"+
		"## Steps\n\n1. The state file\n   - packages: internal/core/needs\n"+
		"2. The verb\n   - needs: none\n   - packages: internal/surface/cli\n\n"+
		"## Footprint\n\n- packages: internal/core/needs, internal/surface/cli\n- tests: the state file\n")
	repo.Commit("two steps that need nothing of each other")
	conventions(repo)
	withOrigin(t, repo.Root())

	// A peer, another person in another copy, holds the second step's package.
	peer := filepath.Join(t.TempDir(), "peer")
	gitCmd(t, repo.Root(), "clone", "-q", gitCmd(t, repo.Root(), "remote", "get-url", "origin"), peer)
	gitCmd(t, peer, "config", "user.name", "Quinn Example")
	gitCmd(t, peer, "config", "user.email", "quinn@example.com")
	if err := os.MkdirAll(filepath.Join(peer, ".abcd", ".work.local"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := os.Getenv("HOME")
	t.Setenv("HOME", t.TempDir())
	stubGH(t, `{"login":"quinn","id":99}`)
	if code, out, errOut := reserveRun(t, peer, "reserve", "iss-2611010000000001", "--footprint", "internal/surface/cli/root.go"); code != 0 {
		t.Fatalf("the peer's reservation: exit %d\n%s%s", code, out, errOut)
	}
	t.Setenv("HOME", home)
	stubGH(t, `{"login":"pat","id":7}`)
	t.Chdir(repo.Root())

	sent := connectedAtValidateOn(t, pluginRoot, repo, false)
	// beside takes steps until one is refused, the wait that is its own answer.
	beside := func() string {
		t.Helper()
		for range 5 {
			if code, _, errOut := implementCLI(t, "implement", "step"); code != 0 {
				if code != 3 {
					t.Fatalf("step exited %d\n%s", code, errOut)
				}
				return errOut
			}
		}
		t.Fatal("no step ever waited for the second step's lane")
		return ""
	}
	if said := beside(); !strings.Contains(said, "lane-1: the connected review") || !strings.Contains(said, "waits, nothing sent") {
		t.Errorf("the wait does not say the review waits: %s", said)
	}
	if _, err := credential.SetMachine(os.Getenv("HOME"), "work-gemini", "vk-"+testsecret.Synthetic(2612280104, 20)); err != nil {
		t.Fatal(err)
	}
	if said := beside(); !strings.Contains(said, "lane-1: the connected review") || !strings.Contains(said, "is filed, SHIP") {
		t.Errorf("the wait does not say the review is filed: %s", said)
	}
	if n := sent.Load(); n != 1 {
		t.Fatalf("requests = %d, want one", n)
	}
}

// TestImplementStepAsksAHeldConnectedReviewAgain: a held review is named by the
// status with the step that asks again, an ordinary step leaves it, and
// --ask-again sends it once more; with nothing held it is refused.
func TestImplementStepAsksAHeldConnectedReviewAgain(t *testing.T) {
	t.Cleanup(oracle.AdmitConnectedForTest(oracle.KindVertex))
	sent := connectedAtValidate(t, true)
	config := abcdhome.Path(os.Getenv("HOME"), "config.json")
	answering, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	// A model that states no verdict holds the review.
	silent := &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		silent.Add(1)
		ev, _ := json.Marshal(map[string]any{
			"candidates": []any{map[string]any{"content": map[string]any{"role": "model",
				"parts": []any{map[string]any{"text": "I have nothing to say.\n"}}}, "finishReason": "STOP"}},
			"modelVersion":  "gemini-2.5-flash-001",
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "totalTokenCount": 46},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}))
	t.Cleanup(srv.Close)
	writeMachineConfig(t, regexp.MustCompile(`"base_url":"http://[^/"]+`).ReplaceAllString(string(answering), `"base_url":"`+srv.URL))
	if res, errOut := connectedStep(t); res.Connected == nil || res.Connected.Status != "held" {
		t.Fatalf("premise: held: %+v\n%s", res.Connected, errOut)
	}
	writeMachineConfig(t, string(answering))
	if status := mustImplement(t, "implement", "status"); !strings.Contains(status, "connected review by work-gemini (gemini-2.5-flash) is held:") ||
		!strings.Contains(status, "--ask-again lane-1") {
		t.Fatalf("the status does not say the review is held and what moves it:\n%s", status)
	}
	connectedStep(t)
	if n := sent.Load(); n != 0 || silent.Load() != 1 {
		t.Fatalf("an ordinary step sent the held review: %d, %d", n, silent.Load())
	}
	code, _, errOut := implementCLI(t, "implement", "step", "--ask-again", "lane-1", "--discard", "lane-1")
	if code != 2 || !strings.Contains(errOut, "another decision") || sent.Load() != 0 {
		t.Fatalf("two decisions: exit %d\n%s", code, errOut)
	}
	out := mustImplement(t, "implement", "step", "--ask-again", "lane-1", "--full")
	if n := sent.Load(); n != 1 || !strings.Contains(out, "is filed, SHIP") {
		t.Fatalf("the named step sends once: %d requests\n%s", n, out)
	}
	code, _, errOut = implementCLI(t, "implement", "step", "--ask-again", "lane-1")
	if code != 2 || !strings.Contains(errOut, "no held connected review") || sent.Load() != 1 {
		t.Fatalf("nothing held: exit %d\n%s", code, errOut)
	}
}

// TestADriveEndSaysWhichPassedLaneIsASessions: a lane passed over for its
// connected review is not named as one the drive may not save.
func TestADriveEndSaysWhichPassedLaneIsASessions(t *testing.T) {
	var b strings.Builder
	renderDriveEnd(&b, loop.TerminalResult{Ended: loop.TerminalPassedLanes, Resume: loop.TerminalResumeCommand,
		PassedLanes: []loop.PassedLane{{Issue: "iss-2", Run: "run-2", Reason: "why", Session: true}}})
	if out := b.String(); !strings.Contains(out, "passed over, since a session sends its connected review: iss-2, run run-2: why") {
		t.Fatalf("the end does not say whose the lane is:\n%s", out)
	}
}

// TestBuildIsRefusedByAConnectedReviewItCannotKeep: with the connected review in
// use and a rule of its set-up not met, `abcd build` is refused at the review
// stage, saying why and what to change, and no run is written. The second case
// turns on the runner configuration the command hands its start.
func TestBuildIsRefusedByAConnectedReviewItCannotKeep(t *testing.T) {
	const listed, key = `,"bundled_context_providers":["work-gemini"]`, `"key":"work-gemini",`
	for name, tc := range map[string]struct{ top, model, key, list, spending, want string }{
		"a Vertex block with no key": {model: "gemini-2.5-flash", list: listed, spending: connectedCLISpending, want: "names no key"},
		"no weekly limit":            {model: "gemini-2.5-flash", key: key, list: listed, want: "no weekly spending limit"},
		"a block not on the list":    {model: "gemini-2.5-flash", key: key, spending: connectedCLISpending, want: "is not listed"},
		"a model the implementer's runner runs": {
			top:   `"roles":{"implementer":{"runner":"claude"}},"runner":{"claude":{"model":"anthropic/claude-sonnet-5"}},`,
			model: "claude-sonnet-5", key: key, list: listed, spending: connectedCLISpending, want: "writes the change",
		},
		"a key the credential home does not hold": {model: "gemini-2.5-flash", key: key, list: listed, spending: connectedCLISpending, want: "not set on this machine"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := buildRepo(t)
			priceConnected(t)
			conventions(repo)
			writeMachineConfig(t, `{`+tc.top+`"review":{"reviewers":["top"]},"oracle":{`+
				`"connected_review":{"role":"code","provider":"work-gemini","model":"`+tc.model+`"},`+
				`"api":{"work-gemini":{"api":"vertex","base_url":"http://127.0.0.1:1/v1/projects/my-proj/locations/global",`+
				tc.key+`"models":["`+tc.model+`"]}}`+tc.list+`}`+tc.spending+`}`)
			ref := refusalDocs(t, 2, "build", "itd-10", "--json")
			reason, _ := ref["reason"].(string)
			if ref["stage"] != "review" || !strings.Contains(reason, tc.want) {
				t.Fatalf("refusal = %v, want %q at review", ref, tc.want)
			}
			if runs, err := loop.Runs(repo.Root()); err != nil || len(runs) != 0 {
				t.Fatalf("a refused build left %d runs (%v)", len(runs), err)
			}
		})
	}
}

// TestADrainSaysTheConnectedReviewWarningOfTheLaneItOpens: a drain's move that
// opens a lane tells its caller what the lane's start warns of, as a build does.
func TestADrainSaysTheConnectedReviewWarningOfTheLaneItOpens(t *testing.T) {
	for _, form := range []string{"--full", "--json"} {
		t.Run(form, func(t *testing.T) {
			repo := drainRuleRepo(t, drainrule.ProposalFrontmatter())
			if err := os.MkdirAll(filepath.Join(repo, ".abcd", ".work.local"), 0o755); err != nil {
				t.Fatal(err)
			}
			home := t.TempDir()
			t.Setenv("HOME", home)
			captureWithRemedy(t, "a nil map is written before it is made", "--category", "bug", "--remedy", "make the map first")
			writeMachineConfig(t, `{"review":{"reviewers":["top"]},"oracle":{`+
				`"connected_review":{"role":"code","provider":"work-gemini","model":"gemini-2.5-flash"},`+
				`"api":{"work-gemini":{"api":"vertex","base_url":"http://127.0.0.1:1/v1/projects/my-proj/locations/global",`+
				`"key":"work-gemini","models":["gemini-2.5-flash"]}},"bundled_context_providers":["work-gemini"]},`+
				`"spending":{"work-gemini":{"weekly_limit_usd":5}}}`)
			priceConnected(t)
			if _, err := credential.SetMachine(home, "work-gemini", "vk-"+testsecret.Synthetic(2612280104, 20)); err != nil {
				t.Fatal(err)
			}
			if err := (&spendlimit.Ledger{Roots: layered.Roots{Repo: repo, Home: home}}).Record("work-gemini", 4.5); err != nil {
				t.Fatal(err)
			}
			var judging struct {
				Judging struct {
					Issue  string `json:"issue"`
					Answer string `json:"answer"`
					Sum    string `json:"remedy_sha256"`
				} `json:"judging"`
			}
			first := mustImplement(t, "drain", "--max", "1", "--json")
			if err := json.Unmarshal([]byte(first), &judging); err != nil || judging.Judging.Answer == "" {
				t.Fatalf("the drain awaits a judgement: %v\n%s", err, first)
			}
			answer, err := json.Marshal(map[string]any{"schema_version": 1, "issue": judging.Judging.Issue,
				"remedy_sha256": judging.Judging.Sum, "answer": "no", "reason": "an internal ordering fix"})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(repo, filepath.FromSlash(judging.Judging.Answer)), answer, 0o644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := Run([]string{"drain", "--judgement", judging.Judging.Answer, form}, &stdout, &stderr); code != 0 {
				t.Fatalf("drain exited %d:\n%s%s", code, stdout.String(), stderr.String())
			}
			said := stderr.String()
			if form == "--json" {
				var res struct {
					Start *struct {
						Warnings []string `json:"connected_warnings"`
					} `json:"start"`
				}
				if err := json.Unmarshal(stdout.Bytes(), &res); err != nil || res.Start == nil {
					t.Fatalf("the move opened no lane: %v\n%s", err, stdout.String())
				}
				said = strings.Join(res.Start.Warnings, "\n")
			}
			for _, want := range []string{"connected review", "work-gemini", "Monday 00:00 UTC"} {
				if !strings.Contains(said, want) {
					t.Errorf("the drain says %q, want %q in it\n%s", said, want, stdout.String())
				}
			}
		})
	}
}
