package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

// The route `abcd ahoy connect` sets up, end to end (iss-2612131720077122):
// a provider recorded by the setup and given its uses with the command its
// end screen prints, `--use readings,drain`, is the provider a cold reading
// and the drain's judgement are then sent to. The provider is a stand-in on
// this machine's loopback address, so no test reaches a network, and the key
// is a fake.

// connectedProvider is an OpenAI-compatible stand-in that tells the calls it
// is sent apart by what they ask: the setup's verification, a cold reading's
// dispatch, and a typed judgement. It lists no models, so the listing a call
// reads before it is sent is answered not found and is not counted.
type connectedProvider struct {
	srv     *httptest.Server
	reading string
	mu      sync.Mutex
	calls   map[string]int
	auth    map[string]string
	model   map[string]string
}

func newConnectedProvider(t *testing.T, reading string) *connectedProvider {
	t.Helper()
	p := &connectedProvider{reading: reading, calls: map[string]int{}, auth: map[string]string{}, model: map[string]string{}}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") {
			http.NotFound(w, r)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		var req struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(raw, &req)
		kind, content := "", ""
		switch {
		case strings.Contains(body, "abcd is verifying a provider connection"):
			kind, content = "verify", "ok"
		case strings.Contains(body, "cold-reading-detection"):
			kind, content = "reading", p.reading
		case strings.Contains(body, "You answer one typed judgement"):
			kind, content = "judgement", `{"value": "no", "probability": 0.93}`
		default:
			http.Error(w, "the stand-in does not know this call", http.StatusBadRequest)
			return
		}
		p.mu.Lock()
		p.calls[kind]++
		p.auth[kind] = r.Header.Get("Authorization")
		p.model[kind] = req.Model
		p.mu.Unlock()
		out, _ := json.Marshal(map[string]any{"model": req.Model + "-20261201",
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": content}}}})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(out)
	}))
	t.Cleanup(p.srv.Close)
	return p
}

// seen returns how often a kind of call was made, with the Authorization
// header and the model the last one carried.
func (p *connectedProvider) seen(kind string) (calls int, auth, model string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls[kind], p.auth[kind], p.model[kind]
}

// TestAConnectedProviderAnswersTheReadingsAndTheDrain is iss-2612131720077122's
// proof: `ahoy connect` records the provider and prints how to put it to use;
// `--use readings,drain` is run (as printed, for a provider that holds a
// key); then a parked cold reading dispatched with `reading ingest
// --dispatch` and a bare `drain` move each make a real call to that provider,
// under the key the setup kept (none for a local server), for the model it
// recorded, and each takes the provider's answer.
func TestAConnectedProviderAnswersTheReadingsAndTheDrain(t *testing.T) {
	for _, home := range []string{"abcd", "none"} {
		t.Run("home "+home, func(t *testing.T) { connectedProviderAnswers(t, home) })
	}
}

func connectedProviderAnswers(t *testing.T, home string) {
	srcRoot := repoRootFromTest(t)
	hermeticEnv(t)
	wantAuth, keyArgs := "Bearer "+connectKey, []string{"--home", home}
	if home == "none" {
		wantAuth = ""
	}
	// The drain's repository first: its fixture sets HOME, which the setup
	// below then writes into.
	drainRepoWithIssue(t)
	drainDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	readDir := readingRepo(t)
	t.Chdir(readDir)
	runID, manifestHash, def := parkedRunForIngest(t, srcRoot, readDir, "detection")
	answer, err := os.ReadFile(detectionPayloadFile(t, runID, manifestHash, def.Regime, def))
	if err != nil {
		t.Fatal(err)
	}
	p := newConnectedProvider(t, string(answer))
	const model = "typesafe/jev-1.13"

	// The setup, at a terminal, with no use chosen: its end screen prints the
	// command that gives the provider its uses. atTerminal's uses step
	// answers none.
	atTerminal(t, connectKey, nil)
	stdout, stderr, err, _ := runConnect(t, "", append([]string{"remote", "--base-url", p.srv.URL + "/api/v1", "--model", model}, keyArgs...)...)
	if err != nil {
		t.Fatalf("ahoy connect: %v\n%s", err, stderr)
	}
	if strings.Contains(stdout+stderr, connectKey) {
		t.Fatal("the key reached the setup's output")
	}
	if n, auth, asked := p.seen("verify"); n != 1 || auth != wantAuth || asked != model {
		t.Fatalf("the verification: %d call(s), the key sent as set up %t, model %q", n, auth == wantAuth, asked)
	}
	var printed []string
	for _, line := range strings.Split(stdout, "\n") {
		if i := strings.Index(line, "abcd ahoy connect remote --use "); i >= 0 {
			printed = strings.Fields(line[i:])
		}
	}
	// A provider that holds a key is offered readings,drain as its example;
	// a local server, which may take the uses that read files too, is
	// offered readings,notes (intent audits are offered to no provider,
	// dcn-2612231620102695), and readings,drain is run as the issue names it.
	example := "readings,drain"
	if home == "none" {
		example = "readings,notes"
	}
	if len(printed) != 6 || printed[5] != example {
		t.Fatalf("the end screen does not print the command that sets %s:\n%s", example, stdout)
	}
	use := []string{"remote", "--use", "readings,drain"}
	if stdout, stderr, err, _ = runConnect(t, "", use...); err != nil {
		t.Fatalf("ahoy connect %s: %v\n%s", strings.Join(use, " "), err, stderr)
	}
	if strings.Contains(stdout+stderr, connectKey) {
		t.Fatal("the key reached the uses step's output")
	}

	// readings: the parked run is sent to the provider and its answer ingested.
	stdout, stderr, err = runCLISplit(t, "reading", "ingest", "--dispatch", runID, "--json")
	if err != nil {
		t.Fatalf("reading ingest --dispatch: %v\n%s", err, stderr)
	}
	if n, auth, asked := p.seen("reading"); n != 1 || auth != wantAuth || asked != model {
		t.Fatalf("the cold reading: %d call(s), the key sent as set up %t, model %q", n, auth == wantAuth, asked)
	}
	var ingested struct {
		RunID   string            `json:"run_id"`
		Records []json.RawMessage `json:"records"`
		Route   struct {
			ConnectionUsed string `json:"connection_used"`
		} `json:"route"`
	}
	if err := json.Unmarshal([]byte(stdout), &ingested); err != nil || ingested.RunID != runID || len(ingested.Records) != 1 ||
		ingested.Route.ConnectionUsed != "remote" {
		t.Fatalf("the reading's answer was not ingested from remote: %v\n%s", err, stdout)
	}
	if strings.Contains(stdout+stderr, connectKey) {
		t.Fatal("the key reached the reading's output")
	}

	// drain: the move asks the provider the drain's judgement and takes its
	// answer, the record naming the route.
	t.Chdir(drainDir)
	code, out, errOut := implementCLI(t, "drain", "--json")
	if code != 0 {
		t.Fatalf("drain exited %d\n%s%s", code, out, errOut)
	}
	if n, auth, asked := p.seen("judgement"); n != 1 || auth != wantAuth || asked != model {
		t.Fatalf("the drain's judgement: %d call(s), the key sent as set up %t, model %q\n%s%s", n, auth == wantAuth, asked, out, errOut)
	}
	var moved struct {
		Judged *struct {
			Answer string `json:"answer"`
			Route  *struct {
				Asked string `json:"asked"`
				Model string `json:"model"`
			} `json:"route"`
		} `json:"judged"`
	}
	if err := json.Unmarshal([]byte(out), &moved); err != nil || moved.Judged == nil || moved.Judged.Answer != "no" ||
		moved.Judged.Route == nil || moved.Judged.Route.Asked != "decision-adapter remote/"+model ||
		moved.Judged.Route.Model != model+"-20261201" {
		t.Fatalf("the drain did not take the provider's answer: %v\n%s", err, out)
	}
	if strings.Contains(out+errOut, connectKey) {
		t.Fatal("the key reached the drain's output")
	}
}
