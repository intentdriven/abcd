package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/spf13/cobra"
)

// The Connect lab's setup (approved 11 Dec): the key trimmed
// of the white space a paste carries (iss-2612111650057157), a refused
// verification asked again at a terminal, and the short end screen with the
// uses step (iss-2612111654587344). No test reaches a real service.

// modelVertex answers a Vertex call with 404 for the models in missing and
// 403 for a key other than key, and ok otherwise, counting calls and keeping
// the models asked.
type modelVertex struct {
	srv     *httptest.Server
	calls   atomic.Int32
	mu      sync.Mutex
	asked   []string
	missing map[string]bool
	key     string
	// sent is each call's key, kept in memory only, so a test can say
	// which key went without printing one.
	sent []string
	// refuseOnce answers 403 to the first call for each model in it,
	// whatever the key.
	refuseOnce map[string]bool
}

func newModelVertex(t *testing.T, key string, missing ...string) *modelVertex {
	t.Helper()
	m := &modelVertex{missing: map[string]bool{}, key: key}
	for _, x := range missing {
		m.missing[x] = true
	}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.calls.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		path := r.URL.Path
		model := path[strings.LastIndex(path, "/")+1:]
		model, _, _ = strings.Cut(model, ":")
		m.mu.Lock()
		m.asked = append(m.asked, model)
		m.sent = append(m.sent, r.Header.Get("x-goog-api-key"))
		refuseNow := m.refuseOnce[model]
		delete(m.refuseOnce, model)
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case refuseNow || r.Header.Get("x-goog-api-key") != m.key:
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":{"code":403,"message":"permission denied"}}`)
		case m.missing[model]:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":{"code":404,"message":"model not found"}}`)
		default:
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: "+vertexOK()+"\r\n\r\n")
		}
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func (m *modelVertex) base() string { return m.srv.URL + "/v1/projects/my-proj-1/locations/global" }

// sentKeys is each call's key, in order.
func (m *modelVertex) sentKeys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.sent...)
}

func (m *modelVertex) models() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.asked...)
}

// connectSeams replaces the setup's terminal seams for one test: the uses
// step's answer (recording what it offered) and the end screen's key.
type connectSeams struct {
	mu      sync.Mutex
	offered [][]string
}

func fakeConnectSeams(t *testing.T, uses []string) *connectSeams {
	t.Helper()
	s := &connectSeams{}
	oldUses, oldBack := connectChooseUses, connectBackOrDone
	t.Cleanup(func() { connectChooseUses, connectBackOrDone = oldUses, oldBack })
	connectChooseUses = func(_ *cobra.Command, _ []string, _ string, offered []oracle.Use, _ []string) ([]string, error) {
		var names []string
		for _, u := range offered {
			names = append(names, u.Name)
		}
		s.mu.Lock()
		s.offered = append(s.offered, names)
		s.mu.Unlock()
		return uses, nil
	}
	connectBackOrDone = func(*cobra.Command) (bool, error) { return false, nil }
	return s
}

func machineConfig(t *testing.T) string {
	t.Helper()
	raw, _ := os.ReadFile(abcdhome.Path(os.Getenv("HOME"), "config.json"))
	return string(raw)
}

// TestConnectTrimsThePastedKey is iss-2612111650057157: a key piped or pasted
// with white space at either end is trimmed, one line says so, and the
// trimmed key is the one verified and kept; white space inside a key is
// still refused before any call.
func TestConnectTrimsThePastedKey(t *testing.T) {
	for _, pasted := range []string{" " + vertexConnectKey + "\n\n", "\t" + vertexConnectKey + " \r\n"} {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		fakeConnectSeams(t, nil)
		v := newModelVertex(t, vertexConnectKey)
		_, stderr, err, _ := runConnect(t, pasted, "work-gemini", "--api", "vertex", "--base-url", v.base(),
			"--model", "gemini-3-flash-preview", "--home", "abcd")
		if err != nil {
			t.Fatalf("a key pasted with white space around it: %v\n%s", err, stderr)
		}
		if !strings.Contains(stderr, "trimmed white space from the pasted key") {
			t.Errorf("no line says the key was trimmed:\n%s", stderr)
		}
		creds, _ := os.ReadFile(abcdhome.Path(os.Getenv("HOME"), "credentials.json"))
		if !strings.Contains(string(creds), `"`+vertexConnectKey+`"`) {
			t.Error("the key kept is not the trimmed key")
		}
	}
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey)
	inner := vertexConnectKey[:8] + " " + vertexConnectKey[8:]
	if _, stderr, err, _ := runConnect(t, inner+"\n", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3-flash-preview", "--home", "abcd"); err == nil || v.calls.Load() != 0 {
		t.Fatalf("white space inside the key was not refused before the call: %v\n%s", err, stderr)
	}
}

// TestConnectAsksAgainForAModelNotFound: at a terminal a verification the
// service answers 404 keeps the key and every other answer and asks for
// another model (typed, for vertex), and the setup goes on with it; the key
// is read once.
func TestConnectAsksAgainForAModelNotFound(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	f := atTerminal(t, vertexConnectKey, func([]string) (string, error) { return "gemini-3-flash-preview", nil })
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey, "gemini-2.5-flash")
	_, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-2.5-flash", "--home", "abcd")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if got := v.models(); len(got) != 2 || got[0] != "gemini-2.5-flash" || got[1] != "gemini-3-flash-preview" {
		t.Fatalf("models asked %v, want the missing one and then the one picked", got)
	}
	if f.reads != 1 {
		t.Errorf("the key was read %d times, want once", f.reads)
	}
	// The refusal is drawn above the model asked again.
	if said := strings.Join(f.above, "\n"); !strings.Contains(said, "gemini-2.5-flash isn't available") || !strings.Contains(said, "the key is kept") {
		t.Errorf("the screen asking again does not say the model was not found:\n%s", said)
	}
	if cfg := machineConfig(t); !strings.Contains(cfg, `"gemini-3-flash-preview"`) || strings.Contains(cfg, `"gemini-2.5-flash"`) {
		t.Errorf("the block does not hold the model picked again:\n%s", cfg)
	}

}

// TestConnectOffATerminalNamesTheModelNotFound: off a terminal a 404 ends
// the run, naming the model and the address it was asked at.
func TestConnectOffATerminalNamesTheModelNotFound(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey, "gemini-2.5-flash")
	_, _, err, code := runConnect(t, vertexConnectKey+"\n", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-2.5-flash", "--home", "abcd")
	if err == nil || code != 2 || v.calls.Load() != 1 {
		t.Fatalf("off a terminal: err %v code %d, %d call(s)", err, code, v.calls.Load())
	}
	host := strings.TrimPrefix(v.srv.URL, "http://")
	if !strings.Contains(err.Error(), "model gemini-2.5-flash was not found at "+host) {
		t.Fatalf("the refusal does not name the model and where: %v", err)
	}
}

// TestConnectAsksAgainForARefusedKey: at a terminal a 403 asks for the key
// again, keeping the model and the rest.
func TestConnectAsksAgainForARefusedKey(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	keys := []string{"vk-wrong-" + vertexConnectKey[3:], vertexConnectKey}
	f := atTerminal(t, "", nil)
	connectReadHidden = func(io.Reader, io.Writer) (string, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.reads++
		return keys[f.reads-1], nil
	}
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey)
	_, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3-flash-preview", "--home", "abcd")
	if err != nil || f.reads != 2 || v.calls.Load() != 2 {
		t.Fatalf("a refused key: %v, %d read(s), %d call(s)\n%s", err, f.reads, v.calls.Load(), stderr)
	}
	if !strings.Contains(stderr, "refused the key (HTTP 403)") {
		t.Errorf("stderr does not say the key was refused:\n%s", stderr)
	}
}

// TestConnectKeepsEveryModelGivenWhenItAsksAgain: the request made after the
// key or the model is asked for again still lists every other model the person
// named, so a setup that names what its machine's routes need names it at the
// next call too.
func TestConnectKeepsEveryModelGivenWhenItAsksAgain(t *testing.T) {
	const (
		first, second, picked = "gemini-3-flash-preview", "gemini-2.5-pro", "gemini-2.5-flash"
		route                 = "shadow:work-gemini/" + second
	)
	wrong := "vk-wrong-" + vertexConnectKey[3:]
	for name, tc := range map[string]struct {
		keys       []any // pasted, in order
		missing    []string
		refuseOnce string
		want       []string // the block's models
	}{
		"a refused key": {keys: []any{wrong, vertexConnectKey}, want: []string{first, second}},
		"a model not found": {keys: []any{vertexConnectKey}, missing: []string{first},
			want: []string{picked, second}},
		"a model not found, then a refused key": {keys: []any{vertexConnectKey, vertexConnectKey}, missing: []string{first},
			refuseOnce: picked, want: []string{picked, second}},
	} {
		t.Run(name, func(t *testing.T) {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			writeMachineConfig(t, `{"oracle":{"judgements":{"duplicate-match":"`+route+`"}}}`)
			f := atTerminal(t, "", func([]string) (string, error) { return picked, nil })
			pastes(t, f, tc.keys...)
			fakeConnectSeams(t, nil)
			v := newModelVertex(t, vertexConnectKey, tc.missing...)
			v.refuseOnce = map[string]bool{tc.refuseOnce: true}
			_, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
				"--model", first, "--model", second, "--home", "abcd")
			if err != nil || f.reads != len(tc.keys) {
				t.Fatalf("connect: %v, %d paste(s)\n%s", err, f.reads, stderr)
			}
			var doc struct {
				Oracle struct {
					API        map[string]struct{ Models []string }
					Judgements map[string]string
				}
			}
			if err := json.Unmarshal([]byte(machineConfig(t)), &doc); err != nil {
				t.Fatal(err)
			}
			if got := doc.Oracle.API["work-gemini"].Models; !slices.Equal(got, tc.want) {
				t.Errorf("the block lists %v, want %v", got, tc.want)
			}
			if doc.Oracle.Judgements["duplicate-match"] != route {
				t.Errorf("the route changed:\n%s", machineConfig(t))
			}
		})
	}
}

// TestConnectUseOnAnUnreadableConfigurationAsksNothing: --use with no provider
// named ends at once on a configuration that cannot be read, rather than after
// the setup's questions.
func TestConnectUseOnAnUnreadableConfigurationAsksNothing(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	writeMachineConfig(t, `{"oracle":{"api":5}}`)
	atTerminal(t, "", nil)
	fakeConnectSeams(t, nil)
	s := scriptSteps(t)
	_, _, err, code := runConnect(t, "", "--use", "readings")
	if err == nil || code != 2 || len(s.asked) != 0 {
		t.Fatalf("exit %d, asked %v, %v", code, s.asked, err)
	}
	if !strings.Contains(err.Error(), "fix the configuration") {
		t.Errorf("the refusal does not say what to fix: %v", err)
	}
}

// TestConnectEndsShortAndWritesItsUses is iss-2612111654587344 and the uses
// step: the end screen names the provider ready, what answered, the uses
// chosen and how to change them, and nothing about routing internals; the
// routes of each use chosen are written as <name>/<model>; a provider that
// holds a key is offered only the uses DR5 lets it take. --json keeps the
// routing note.
func TestConnectEndsShortAndWritesItsUses(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	atTerminal(t, vertexConnectKey, nil)
	s := fakeConnectSeams(t, []string{"readings", "drain"})
	v := newModelVertex(t, vertexConnectKey)
	stdout, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3-flash-preview", "--home", "abcd")
	if err != nil {
		t.Fatalf("connect: %v\n%s", err, stderr)
	}
	if len(s.offered) != 1 || strings.Join(s.offered[0], ",") != "readings,drain" {
		t.Errorf("a keyed provider was offered %v, want readings and drain", s.offered)
	}
	for _, want := range []string{"abcd ahoy connect", "✓ work-gemini is ready", "gemini-3-flash-preview answered in",
		"→ cold readings", "→ the drain's checks", "To change later: Run abcd ahoy connect work-gemini --use readings,drain"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the end screen lacks %q:\n%s", want, stdout)
		}
	}
	for _, never := range []string{"oracle.roles", "oracle.judgements", "DR5", "bundled_context_providers", "wrote:"} {
		if strings.Contains(stdout, never) {
			t.Errorf("the end screen names %q:\n%s", never, stdout)
		}
	}
	cfg := machineConfig(t)
	for _, want := range []string{`"cold-reading-detection": "work-gemini/gemini-3-flash-preview"`,
		`"cold-reading-widening": "work-gemini/gemini-3-flash-preview"`, `"eligibility-residual": "work-gemini/gemini-3-flash-preview"`} {
		if !strings.Contains(cfg, want) {
			t.Errorf("the config lacks %s:\n%s", want, cfg)
		}
	}

	// --use on the provider now configured changes only its uses: no key,
	// no call.
	calls := v.calls.Load()
	stdout, stderr, err, _ = runConnect(t, "", "work-gemini", "--use", "none")
	if err != nil || v.calls.Load() != calls {
		t.Fatalf("--use none: %v, %d call(s) made\n%s", err, v.calls.Load()-calls, stderr)
	}
	if cfg := machineConfig(t); strings.Contains(cfg, "cold-reading") || strings.Contains(cfg, "eligibility-residual") || !strings.Contains(cfg, `"work-gemini"`) {
		t.Errorf("--use none did not clear the routes alone:\n%s", cfg)
	}
	if !strings.Contains(stdout, "Not used for anything yet, to use it, run e.g.") ||
		!strings.Contains(stdout, "abcd ahoy connect work-gemini --use readings,drain") {
		t.Errorf("the screen with no use:\n%s", stdout)
	}
	if _, _, err, code := runConnect(t, "", "work-gemini", "--use", "audits"); err == nil || code != 2 {
		t.Errorf("audits on a provider that holds a key was not refused: %v", err)
	}
	stdout, _, err, _ = runConnect(t, "", "work-gemini", "--use", "readings", "--json")
	var set oracle.UsesResult
	if err != nil || json.Unmarshal([]byte(stdout), &set) != nil {
		t.Fatalf("--use --json: %v\n%s", err, stdout)
	}
	if strings.Join(set.Uses, ",") != "readings" || len(set.Routes) != 4 ||
		!slices.Contains(set.Routes, "oracle.roles.cold-reading-detection = work-gemini/gemini-3-flash-preview") {
		t.Errorf("--use readings --json: uses %v, routes %v; want the four cold-reading routes to work-gemini", set.Uses, set.Routes)
	}
	for _, r := range set.Routes {
		if !strings.HasPrefix(r, "oracle.roles.cold-reading-") || !strings.HasSuffix(r, " = work-gemini/gemini-3-flash-preview") {
			t.Errorf("--use readings wrote a route that is not a cold reading's: %s", r)
		}
	}
}

// TestNewestFirstOrdersTheModelList is requirement F's order: created
// times where the list gives them, else the names' version numbers, else
// the service's order.
func TestNewestFirstOrdersTheModelList(t *testing.T) {
	// The order itself is oracle's (TestNewestFirstOrdersByDateThenVersion);
	// this is the short list drawn over it.
	ids := []string{"m1", "m2", "m3", "m4", "m5", "m6", "m7"}
	a := shortPickQuestion(ids)
	choices := a.Questions[0].List.Choices
	if len(choices) != 6 || choices[5].Value != allModelsValue || choices[5].Label != "All models (7)…" {
		t.Errorf("the short list: %+v", choices)
	}
}
