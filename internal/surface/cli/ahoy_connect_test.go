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
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// The OpenAI-compatible API adapter's front door (itd-2609081951381895):
// `abcd ahoy --providers` explains the adapter and the homes a key may live
// in, and `abcd ahoy connect` verifies a provider with one call and writes its
// block and its key. No test reaches a network: the provider is a fake on
// this machine's loopback address.

const connectKey = "sk-or-v1-00112233445566778899-not-a-real-key"

// fakeProvider answers every chat completion with reply at code, counting
// calls and remembering the Authorization header. It lists no models: the
// listing a call reads before it is sent (to judge the request's size) is
// answered not found and is not counted, so calls counts what was sent.
func fakeProvider(t *testing.T, code int, reply string) (base string, calls *atomic.Int32, auth *atomic.Value) {
	t.Helper()
	calls, auth = &atomic.Int32{}, &atomic.Value{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") {
			http.NotFound(w, r)
			return
		}
		calls.Add(1)
		auth.Store(r.Header.Get("Authorization"))
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/api/v1", calls, auth
}

func completionReply(model string) string {
	b, _ := json.Marshal(map[string]any{"model": model,
		"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "ok"}}}})
	return string(b)
}

// TestAhoyProvidersExplainsWithNothingConfigured is criteria 6 and 8's
// explanation: what an aggregator is and what abcd would use it for, that
// everything works on the host without one, the three homes with the keychain
// recommended in prose, and the command that sets one up.
func TestAhoyProvidersExplainsWithNothingConfigured(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	out, err := runCLIErr(t, "ahoy", "--providers")
	if err != nil {
		t.Fatalf("ahoy --providers: %v\n%s", err, out)
	}
	for _, want := range []string{
		"aggregator", "decision models", "every delegated step runs on the host",
		"none configured", "denylist (oracle.denylist): none written; a provider serves only the models it lists",
		"The platform keychain is the home abcd recommends", "abcd ahoy connect",
		"--home abcd",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("ahoy --providers does not say %q:\n%s", want, out)
		}
	}
	jout, err := runCLIErr(t, "ahoy", "--providers", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Explanation string            `json:"explanation"`
		Providers   []json.RawMessage `json:"providers"`
		Denylist    []json.RawMessage `json:"denylist"`
		Homes       []string          `json:"homes"`
	}
	if err := json.Unmarshal(jout, &v); err != nil {
		t.Fatalf("--json: %v\n%s", err, jout)
	}
	if regexp.MustCompile(`bundled (vendor )?denylist|bundles a denylist`).MatchString(string(out)) || strings.Contains(string(out), "anthropic/*") {
		t.Errorf("ahoy --providers names a bundled vendor denylist abcd no longer ships:\n%s", out)
	}
	if v.Explanation == "" || v.Providers == nil || len(v.Providers) != 0 || v.Denylist == nil || len(v.Denylist) != 0 || len(v.Homes) != 4 {
		t.Fatalf("--json = %s", jout)
	}
}

// TestAhoyConnectVerifiesThenWrites is criterion 8's write, end to end
// through the front door: the key arrives on stdin, one verification call is
// made with it, the block and the key are written under ~/.abcd.noindex/ and nowhere
// else, the output names what was written and never the key, and the board
// reads the provider back with its key set.
func TestAhoyConnectVerifiesThenWrites(t *testing.T) {
	hermeticEnv(t)
	repo := t.TempDir()
	t.Chdir(repo)
	base, calls, auth := fakeProvider(t, 200, completionReply("typesafe/jev-1.13-20260915"))
	out, err := runCLIStdinErr(t, connectKey+"\n", "ahoy", "connect", "openrouter",
		"--base-url", base, "--model", "typesafe/jev-1.13", "--home", "abcd")
	if err != nil {
		t.Fatalf("ahoy connect: %v\n%s", err, out)
	}
	if strings.Contains(string(out), connectKey) {
		t.Fatal("the key reached the output")
	}
	if calls.Load() != 1 || auth.Load() != "Bearer "+connectKey {
		t.Fatalf("verification: %d call(s), auth %v", calls.Load(), auth.Load())
	}
	// The end screen is short (iss-2612111654587344): what is ready, what
	// answered, and how to give the provider its uses; the routing advice
	// it once printed is the uses step now, and --json keeps the rest.
	for _, want := range []string{"openrouter is ready", "typesafe/jev-1.13 answered in", "--use readings,drain"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("ahoy connect does not say %q:\n%s", want, out)
		}
	}
	// The provider holds a key, so only the machine may route to it (ruling
	// AA(b) of 2026-09-29): the advice never offers the repository's file.
	if strings.Contains(string(out), "in .abcd/config.json") {
		t.Errorf("ahoy connect offers the repository's file for a route to a keyed provider:\n%s", out)
	}
	home := os.Getenv("HOME")
	for _, name := range []string{"config.json", "credentials.json"} {
		fi, err := os.Lstat(abcdhome.Path(home, name))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("~/.abcd.noindex/%s: %v", name, err)
		}
	}
	if entries, _ := os.ReadDir(repo); len(entries) != 0 {
		t.Fatalf("ahoy connect wrote into the working directory: %v", entries)
	}
	board, err := runCLIErr(t, "ahoy", "--providers")
	if err != nil {
		t.Fatalf("ahoy --providers: %v\n%s", err, board)
	}
	if !strings.Contains(string(board), "openrouter") || !strings.Contains(string(board), "key openrouter (set, abcd home)") ||
		strings.Contains(string(board), connectKey) {
		t.Fatalf("board after connect:\n%s", board)
	}
}

// TestAhoyConnectKeylessOffersBothFiles: a provider that takes no key spends
// no key, so it may take the uses a keyed provider cannot (release notes), and
// its end screen offers them; the uses are written to the machine's file
// alone, and the repository's file is never offered. Intent audits are offered
// to no provider (dcn-2612231620102695).
func TestAhoyConnectKeylessOffersBothFiles(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	base, calls, _ := fakeProvider(t, 200, completionReply("qwen/qwen3-8b"))
	out, err := runCLIErr(t, "ahoy", "connect", "local", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none")
	if err != nil {
		t.Fatalf("ahoy connect: %v\n%s", err, out)
	}
	if calls.Load() != 1 {
		t.Fatalf("ahoy connect made %d call(s):\n%s", calls.Load(), out)
	}
	// A keyless provider is offered the uses a keyed one cannot take: its
	// end screen's example names release notes.
	if !strings.Contains(string(out), "--use readings,notes") {
		t.Errorf("a keyless provider's end screen does not offer its uses:\n%s", out)
	}
	if strings.Contains(string(out), `in .abcd/config.json`) {
		t.Errorf("ahoy connect offers the repository's file a route:\n%s", out)
	}
}

// TestAhoyConnectRefusals: a home without what it keeps, an absent key and a
// refused verification each exit non-zero, write nothing and never print the
// key.
func TestAhoyConnectRefusals(t *testing.T) {
	cases := []struct {
		name, stdin, home string
		code              int
		reply             string
		wantCalls         int32
		want              string
	}{
		{"keychain with no key on stdin", "", "keychain", 200, completionReply("m"), 0, "stdin"},
		{"external with no pointer", "", "external", 200, completionReply("m"), 0, "environment variable"},
		{"no key on stdin", "", "abcd", 200, completionReply("m"), 0, "stdin"},
		{"provider refuses the key", connectKey, "abcd", 401, `{"error":{"message":"bad key ` + connectKey + `"}}`, 1, "nothing was written"},
		{"provider does not list the model", connectKey, "abcd", 404, `{"error":{"message":"No endpoints found"}}`, 1, "HTTP 404"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			base, calls, _ := fakeProvider(t, tc.code, tc.reply)
			out, err := runCLIStdinErr(t, tc.stdin, "ahoy", "connect", "openrouter",
				"--base-url", base, "--model", "typesafe/jev-1.13", "--home", tc.home)
			if err == nil {
				t.Fatalf("ahoy connect succeeded:\n%s", out)
			}
			msg := string(out) + err.Error()
			if strings.Contains(msg, connectKey) {
				t.Fatal("the key reached the output or the error")
			}
			if !strings.Contains(msg, tc.want) {
				t.Fatalf("refusal does not say %q:\n%s", tc.want, msg)
			}
			if n := calls.Load(); n != tc.wantCalls {
				t.Fatalf("%d call(s), want %d", n, tc.wantCalls)
			}
			if _, statErr := os.Lstat(abcdhome.Path(os.Getenv("HOME"), "credentials.json")); statErr == nil {
				t.Fatal("a refused setup stored the key")
			}
		})
	}
}

// TestAhoyConnectRefusesBareNamingTheExplanation: without a provider name the
// verb does nothing and names the read that explains it.
func TestAhoyConnectRefusesBareNamingTheExplanation(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	out, err := runCLIErr(t, "ahoy", "connect")
	if err == nil || !strings.Contains(string(out)+err.Error(), "abcd ahoy --providers") {
		t.Fatalf("bare ahoy connect = %v\n%s", err, out)
	}
}

// TestBareAhoyNamesTheProviderAdapter is criterion 6 at the bare board: a
// repository on a machine with no provider names the optional adapter, that
// every step runs on the host, and where the explanation is.
func TestBareAhoyNamesTheProviderAdapter(t *testing.T) {
	hermeticEnv(t)
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	out, err := runCLIErr(t, "ahoy", "--list")
	if err != nil {
		t.Fatalf("ahoy: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "provider:    none configured (optional); every delegated step runs on the host") ||
		!strings.Contains(string(out), "abcd ahoy --providers") {
		t.Fatalf("bare ahoy does not name the provider adapter:\n%s", out)
	}
}

// repoRouteToKeyedProvider sets up a machine provider that holds a key and a
// repository whose configuration routes a role to it, the route ruling CD2 of
// 2026-09-29 skips, and changes into the repository.
func repoRouteToKeyedProvider(t *testing.T) string {
	t.Helper()
	providerNamingKey(t, "https://openrouter.ai/api/v1")
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".abcd"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".abcd", "config.json"),
		[]byte(`{"oracle":{"roles":{"scribe":"openrouter/typesafe/jev-1.13"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	return repo
}

// TestAhoyConnectSaysASkippedRoute: the setup reads the configuration in
// force, and a route that read skipped is said once on stderr, in the text
// form and the JSON form alike, and never in what a machine reader parses.
func TestAhoyConnectSaysASkippedRoute(t *testing.T) {
	for _, asJSON := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "json"}[asJSON], func(t *testing.T) {
			hermeticEnv(t)
			repoRouteToKeyedProvider(t)
			base, calls, _ := fakeProvider(t, 200, completionReply("qwen/qwen3-8b"))
			args := []string{"ahoy", "connect", "desk", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none"}
			if asJSON {
				args = append(args, "--json")
			}
			root := NewRootCommand()
			root.SetArgs(args)
			var so, se bytes.Buffer
			root.SetOut(&so)
			root.SetErr(&se)
			if err := root.Execute(); err != nil || calls.Load() != 1 {
				t.Fatalf("ahoy connect (%d call(s)): %v\n%s%s", calls.Load(), err, so.String(), se.String())
			}
			if n := strings.Count(se.String(), "holds a key"); n != 1 {
				t.Fatalf("stderr carries %d keyed-route warning(s), want one:\n%s", n, se.String())
			}
			for _, want := range []string{"abcd oracle adapter: ", "oracle.roles.scribe", "openrouter/typesafe/jev-1.13", "skipped"} {
				if !strings.Contains(se.String(), want) {
					t.Errorf("the warning does not name %q:\n%s", want, se.String())
				}
			}
			if strings.Contains(so.String(), "holds a key") {
				t.Errorf("stdout carries the warning:\n%s", so.String())
			}
			if asJSON && !json.Valid(so.Bytes()) {
				t.Errorf("stdout is not one JSON document:\n%s", so.String())
			}
		})
	}
}

// TestBareAhoyNamesASkippedRoute: the bare board names a route the
// configuration read skipped, where it names the provider adapter.
func TestBareAhoyNamesASkippedRoute(t *testing.T) {
	hermeticEnv(t)
	repoRouteToKeyedProvider(t)
	out, err := runCLIErr(t, "ahoy", "--list")
	if err != nil {
		t.Fatalf("ahoy: %v\n%s", err, out)
	}
	for _, want := range []string{"provider:    route skipped — oracle adapter: ", "oracle.roles.scribe", "holds a key"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("bare ahoy does not say %q:\n%s", want, out)
		}
	}
}

// usageRefusingProvider refuses with HTTP 400 every chat completion that asks
// for usage in the stream, and answers reply to one that does not, counting
// the chat requests.
func usageRefusingProvider(t *testing.T, reply string) (base string, calls *atomic.Int32) {
	t.Helper()
	calls = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			http.NotFound(w, r)
			return
		}
		calls.Add(1)
		raw, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		if bytes.Contains(raw, []byte("stream_options")) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":{"message":"Unrecognized request argument supplied: stream_options"}}`)
			return
		}
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/v1", calls
}

// TestAhoyConnectSaysItTurnedStreamUsageOff is iss-2610170934491794 through
// the front door: a server that refuses the usage request is verified asked
// again without it, and the setup says, in the text and the JSON form, that
// the block it wrote sets stream_usage to false.
func TestAhoyConnectSaysItTurnedStreamUsageOff(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	base, calls := usageRefusingProvider(t, completionReply("qwen/qwen3-8b"))
	out, err := runCLIErr(t, "ahoy", "connect", "local", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none")
	if err != nil {
		t.Fatalf("ahoy connect: %v\n%s", err, out)
	}
	if calls.Load() != 2 || !strings.Contains(string(out), "stream_usage to false") {
		t.Fatalf("ahoy connect (%d call(s)):\n%s", calls.Load(), out)
	}
	base, _ = usageRefusingProvider(t, completionReply("qwen/qwen3-8b"))
	jout, err := runCLIErr(t, "ahoy", "connect", "desk", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none", "--json")
	if err != nil {
		t.Fatalf("ahoy connect --json: %v\n%s", err, jout)
	}
	var v struct {
		StreamUsage *bool  `json:"stream_usage"`
		Note        string `json:"stream_usage_note"`
		Dispatch    string `json:"dispatch"`
	}
	if err := json.Unmarshal(jout, &v); err != nil || v.StreamUsage == nil || *v.StreamUsage || v.Note == "" {
		t.Fatalf("--json = %s (%v)", jout, err)
	}
	// The JSON keeps the routing note the short end screen leaves out.
	if v.Dispatch != dispatchNote {
		t.Errorf("--json dispatch = %q, want the routing note", v.Dispatch)
	}
}

// TestAhoyConnectTakesStreamUsage: --stream-usage=false sends the
// verification without the usage request and writes the block's setting.
func TestAhoyConnectTakesStreamUsage(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	base, calls := usageRefusingProvider(t, completionReply("qwen/qwen3-8b"))
	out, err := runCLIErr(t, "ahoy", "connect", "local", "--base-url", base, "--model", "qwen/qwen3-8b", "--home", "none", "--stream-usage=false")
	if err != nil {
		t.Fatalf("ahoy connect: %v\n%s", err, out)
	}
	if calls.Load() != 1 || !strings.Contains(string(out), "stream_usage: false, as given") {
		t.Fatalf("ahoy connect (%d call(s)), want the end screen to say stream_usage is false as given:\n%s", calls.Load(), out)
	}
	raw, _ := os.ReadFile(abcdhome.Path(os.Getenv("HOME"), "config.json"))
	if !strings.Contains(string(raw), `"stream_usage": false`) {
		t.Fatalf("config.json:\n%s", raw)
	}
}

// TestAhoyProvidersSpellsAShadowJudgementRoute: the text board spells a
// judgement route as the configuration does, so a shadow route reads as
// shadow and never as the bare <provider>/<model> that turns a type on.
func TestAhoyProvidersSpellsAShadowJudgementRoute(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	cfg := abcdhome.Path(os.Getenv("HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(`{"oracle":{"api":{"local":{"base_url":"http://localhost:11434/v1","models":["m"]}},`+
		`"judgements":{"remedy-read":"shadow:local/m","duplicate-match":"local/m"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runCLIErr(t, "ahoy", "--providers")
	if err != nil {
		t.Fatalf("ahoy --providers: %v\n%s", err, out)
	}
	for _, want := range []string{"judgement remedy-read -> shadow:local/m (", "judgement duplicate-match -> local/m ("} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the board does not say %q:\n%s", want, out)
		}
	}
}
