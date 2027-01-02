package oracle

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/openaiapi"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// The setup's write (criterion 8, the abcd-only home): verify with one call,
// then write the key into the owner-only store and the provider block into
// the machine's configuration, and nothing into the repository.

func connectReq(f *fx, base string) ConnectRequest {
	return ConnectRequest{
		Roots:    f.roots,
		Provider: "openrouter",
		BaseURL:  base,
		Models:   []string{"typesafe/jev-1.13"},
		Home:     KeyHomeABCD,
		Key:      callKey,
		Timeout:  5 * time.Second,
	}
}

func machineFile(f *fx, name string) string { return abcdhome.Path(f.roots.Home, name) }

func TestConnectVerifiesThenWritesTheBlockAndTheKey(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	f.machineConfig(`{"pace":{"work_minutes":90}}`)
	res, err := Connect(context.Background(), connectReq(f, p.base()))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if n := p.calls.Load(); n != 1 {
		t.Fatalf("verification made %d calls, want one", n)
	}
	if p.auth.Load() != "Bearer "+callKey {
		t.Fatal("the verification call did not carry the key")
	}
	want := CallRecord{Provider: "openrouter", ModelAsked: "typesafe/jev-1.13", ModelReported: "typesafe/jev-1.13-20260915", Credential: "openrouter"}
	if !reflect.DeepEqual(who(res.Verified), want) || res.KeyName != "openrouter" || res.KeyHome != KeyHomeABCD {
		t.Fatalf("result = %+v", res)
	}
	if !reflect.DeepEqual(res.Wrote, []string{credential.StorePath, abcdhome.Display("config.json")}) {
		t.Fatalf("wrote = %v", res.Wrote)
	}
	for _, name := range []string{"config.json", credential.StoreFileName} {
		fi, err := os.Lstat(machineFile(f, name))
		if err != nil || fi.Mode().Perm() != 0o600 {
			t.Fatalf("%s: %v, mode %v; want 0600", name, err, fi)
		}
	}
	// The configuration reads back: the block, and the pace key it did not own.
	c := f.loadAPI()
	got, ok := c.Provider("openrouter")
	if !ok || got.BaseURL != p.base() || got.Key != "openrouter" || !reflect.DeepEqual(got.Models, []string{"typesafe/jev-1.13"}) {
		t.Fatalf("provider read back = %+v, %v", got, ok)
	}
	raw, _ := os.ReadFile(machineFile(f, "config.json"))
	if !strings.Contains(string(raw), `"work_minutes": 90`) {
		t.Fatalf("the machine configuration lost a key it did not own:\n%s", raw)
	}
	if strings.Contains(string(raw), callKey) {
		t.Fatal("the key was written into the configuration")
	}
	if v, err := credential.Machine(f.roots.Home).Resolve("openrouter"); err != nil || v != callKey {
		t.Fatal("the key does not resolve by name after the setup")
	}
	enc, _ := json.Marshal(res)
	if strings.Contains(string(enc), callKey) {
		t.Fatal("the result carries the key")
	}
	// Nothing in the repository.
	entries, _ := os.ReadDir(f.roots.Repo)
	if len(entries) != 0 {
		t.Fatalf("the setup wrote into the repository: %v", entries)
	}
}

// TestConnectWritesNothingWhenVerificationFails: a key the provider refuses,
// or a model it does not list, leaves the machine exactly as it was.
func TestConnectWritesNothingWhenVerificationFails(t *testing.T) {
	for _, tc := range []struct {
		code  int
		reply string
	}{
		{401, `{"error":{"message":"No auth credentials found ` + callKey + `"}}`},
		{404, `{"error":{"message":"No endpoints found for typesafe/jev-1.13."}}`},
	} {
		p := newProvFake(t, tc.code, tc.reply)
		f := newFx(t)
		_, err := Connect(context.Background(), connectReq(f, p.base()))
		if err == nil {
			t.Fatalf("HTTP %d: Connect succeeded", tc.code)
		}
		if strings.Contains(err.Error(), callKey) {
			t.Fatalf("HTTP %d: the refusal carries the key", tc.code)
		}
		if !strings.Contains(err.Error(), "nothing was written") {
			t.Fatalf("HTTP %d: err = %v", tc.code, err)
		}
		for _, name := range []string{"config.json", credential.StoreFileName} {
			if _, statErr := os.Lstat(machineFile(f, name)); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("HTTP %d: %s was written", tc.code, name)
			}
		}
	}
}

// TestConnectKeepsAKeyInTheExternalHome: the external home stores where the
// key is, never the key, verifies with the key it points at, and the provider
// then resolves it through the store by name (itd-2609221017023290).
func TestConnectKeepsAKeyInTheExternalHome(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	t.Setenv("ABCD_TEST_PROVIDER_KEY", callKey)
	req := connectReq(f, p.base())
	req.Home, req.Key = KeyHomeExternal, ""
	req.Pointer = credential.Pointer{Env: "ABCD_TEST_PROVIDER_KEY"}
	res, err := Connect(context.Background(), req)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if p.auth.Load() != "Bearer "+callKey {
		t.Fatal("the verification call did not carry the key the pointer names")
	}
	if res.KeyHome != KeyHomeExternal || res.KeyName != "openrouter" || res.Verified.Credential != "openrouter" {
		t.Fatalf("result = %+v", res)
	}
	if !reflect.DeepEqual(res.Wrote, []string{credential.IndexPath, abcdhome.Display("config.json")}) {
		t.Fatalf("wrote = %v", res.Wrote)
	}
	if _, err := os.Lstat(machineFile(f, credential.StoreFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the external home wrote the abcd-only store")
	}
	for _, name := range []string{"config.json", credential.IndexFileName} {
		raw, _ := os.ReadFile(machineFile(f, name))
		if strings.Contains(string(raw), callKey) {
			t.Fatalf("%s carries the key", name)
		}
	}
	if v, err := credential.Store(f.roots.Home).Resolve("openrouter"); err != nil || v != callKey {
		t.Fatal("the key does not resolve through the store after the setup")
	}
}

// TestConnectRefusesAPointerAtNothing: an external pointer that resolves to
// nothing is refused before any call and names the walkthrough.
func TestConnectRefusesAPointerAtNothing(t *testing.T) {
	p := newProvFake(t, 200, chat("m", "ok"))
	f := newFx(t)
	t.Setenv("ABCD_TEST_PROVIDER_KEY", "")
	req := connectReq(f, p.base())
	req.Home, req.Key = KeyHomeExternal, ""
	req.Pointer = credential.Pointer{Env: "ABCD_TEST_PROVIDER_KEY"}
	_, err := Connect(context.Background(), req)
	if err == nil || !errors.Is(err, credential.ErrNotSet) {
		t.Fatalf("err = %v, want not set", err)
	}
	if p.calls.Load() != 0 {
		t.Fatal("a call was made")
	}
	if _, statErr := os.Lstat(abcdhome.Path(f.roots.Home)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatal("something was written")
	}
}

// TestConnectRefusesBeforeAnyCall: every fault the read would refuse is
// refused here first, with no call made.
func TestConnectRefusesBeforeAnyCall(t *testing.T) {
	cases := map[string]func(*ConnectRequest){
		"no models":           func(r *ConnectRequest) { r.Models = nil },
		"bad model":           func(r *ConnectRequest) { r.Models = []string{"a b"} },
		"duplicate model":     func(r *ConnectRequest) { r.Models = []string{"m/x", "m/x"} },
		"harness":             func(r *ConnectRequest) { r.Provider = Harness },
		"bad provider name":   func(r *ConnectRequest) { r.Provider = "Open Router" },
		"plain http":          func(r *ConnectRequest) { r.BaseURL = "http://api.example.com/v1" },
		"abcd home no key":    func(r *ConnectRequest) { r.Key = "" },
		"keychain no key":     func(r *ConnectRequest) { r.Home, r.Key = KeyHomeKeychain, "" },
		"external with a key": func(r *ConnectRequest) { r.Home = KeyHomeExternal },
		"external no pointer": func(r *ConnectRequest) { r.Home, r.Key = KeyHomeExternal, "" },
		"none home with key":  func(r *ConnectRequest) { r.Home = KeyHomeNone },
		"unknown home":        func(r *ConnectRequest) { r.Home = "vault" },
		"bad key name":        func(r *ConnectRequest) { r.KeyName = "../x" },
		"key with a new line": func(r *ConnectRequest) { r.Key = callKey + "\nmore" },
	}
	for name, mutate := range cases {
		p := newProvFake(t, 200, chat("m", "ok"))
		f := newFx(t)
		req := connectReq(f, p.base())
		mutate(&req)
		_, err := Connect(context.Background(), req)
		if err == nil {
			t.Errorf("%s: Connect succeeded", name)
			continue
		}
		if strings.Contains(err.Error(), callKey) {
			t.Errorf("%s: the refusal carries the key", name)
		}
		if p.calls.Load() != 0 {
			t.Errorf("%s: a call was made", name)
		}
	}
}

// TestConnectHoldsTheSetupToTheMachinesDenylist: abcd bundles no vendor
// denylist (adr-2609300107513982), so a listed model of any vendor is set up
// like any other; a denylist the machine writes itself still refuses a model
// it names before any call, and a verification answered by a model it names
// writes nothing.
func TestConnectHoldsTheSetupToTheMachinesDenylist(t *testing.T) {
	p := newProvFake(t, 200, chat("anthropic/claude-opus-4", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	req.Models = []string{"anthropic/claude-opus-4"}
	if _, err := Connect(context.Background(), req); err != nil {
		t.Fatalf("Connect of a listed model with no denylist: %v", err)
	}

	const denying = `{"oracle":{"denylist":["anthropic/*"]}}`
	for name, models := range map[string][]string{
		"listed model denied":   {"anthropic/claude-opus-4"},
		"reported model denied": {"typesafe/jev-1.13"},
	} {
		p := newProvFake(t, 200, chat("anthropic/claude-opus-4", "ok"))
		f := newFx(t)
		f.machineConfig(denying)
		req := connectReq(f, p.base())
		req.Models = models
		_, err := Connect(context.Background(), req)
		if err == nil || !strings.Contains(err.Error(), "(anthropic/*, from "+abcdhome.Display("config.json")+")") {
			t.Fatalf("%s: err = %v, want the machine's entry named", name, err)
		}
		if name == "listed model denied" && p.calls.Load() != 0 {
			t.Fatalf("%s: a call was made", name)
		}
		if raw, _ := os.ReadFile(machineFile(f, "config.json")); string(raw) != denying {
			t.Fatalf("%s: config.json changed: %s", name, raw)
		}
		if _, statErr := os.Lstat(machineFile(f, credential.StoreFileName)); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("%s: the key was written", name)
		}
	}
}

// TestCheckConnectRefusesADeniedModelBeforeTheKey: a model the machine's
// denylist refuses needs no key to refuse, so CheckConnect, which a front
// door runs before it asks for the key, refuses it for every kind, naming
// the entry, with no key given and nothing written.
func TestCheckConnectRefusesADeniedModelBeforeTheKey(t *testing.T) {
	const denying = `{"oracle":{"denylist":["anthropic/*","gemini-2.5-flash"]}}`
	for name, build := range map[string]func(*fx) ConnectRequest{
		"openai": func(f *fx) ConnectRequest {
			req := connectReq(f, "https://api.example.com/v1")
			req.Models = []string{"anthropic/claude-opus-4"}
			return req
		},
		"vertex": func(f *fx) ConnectRequest { return vertexConnectReq(f, "") },
	} {
		f := newFx(t)
		f.machineConfig(denying)
		req := build(f)
		req.Key = ""
		err := CheckConnect(req)
		if err == nil || !strings.Contains(err.Error(), "from "+abcdhome.Display("config.json")+")") {
			t.Errorf("%s: CheckConnect = %v, want the machine's denylist entry named", name, err)
		}
		if raw, _ := os.ReadFile(machineFile(f, "config.json")); string(raw) != denying {
			t.Errorf("%s: config.json changed: %s", name, raw)
		}
		if _, statErr := os.Lstat(machineFile(f, credential.StoreFileName)); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("%s: a key store was written", name)
		}
	}
}

// TestConnectOfAPIOpenAIWritesNoAPIMember: a setup that names --api openai
// writes the block every OpenAI-compatible setup writes, naming no kind, as
// before kinds existed; the result names none either.
func TestConnectOfAPIOpenAIWritesNoAPIMember(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13-20260915", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	req.API = KindOpenAI
	res, err := Connect(context.Background(), req)
	if err != nil {
		t.Fatalf("Connect --api openai: %v", err)
	}
	if res.API != "" {
		t.Fatalf("result names api %q, want none", res.API)
	}
	raw, err := os.ReadFile(machineFile(f, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Oracle struct {
			API map[string]map[string]any `json:"api"`
		} `json:"oracle"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	block, ok := doc.Oracle.API["openrouter"]
	if !ok {
		t.Fatalf("no block written:\n%s", raw)
	}
	if v, named := block["api"]; named {
		t.Fatalf("the block names api %v, want no api member:\n%s", v, raw)
	}
}

// TestConnectRefusesAProviderAlreadyConfigured: a block is never replaced
// unasked; the person edits ~/.abcd.noindex/config.json to change one.
func TestConnectRefusesAProviderAlreadyConfigured(t *testing.T) {
	p := newProvFake(t, 200, chat("m", "ok"))
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{"openrouter":{"base_url":"https://openrouter.ai/api/v1","models":["typesafe/jev-1.13"]}}}}`)
	_, err := Connect(context.Background(), connectReq(f, p.base()))
	if err == nil || !strings.Contains(err.Error(), "already configured") {
		t.Fatalf("err = %v", err)
	}
	if p.calls.Load() != 0 {
		t.Fatal("a call was made")
	}
}

// TestConnectRefusesAKeyNameHoldingAnotherValue: the check runs before the
// call, so a person is not billed for a setup that cannot store its key.
func TestConnectRefusesAKeyNameHoldingAnotherValue(t *testing.T) {
	p := newProvFake(t, 200, chat("m", "ok"))
	f := newFx(t)
	if _, err := credential.SetMachine(f.roots.Home, "openrouter", "another-value-0123"); err != nil {
		t.Fatal(err)
	}
	_, err := Connect(context.Background(), connectReq(f, p.base()))
	if err == nil || strings.Contains(err.Error(), "another-value") || strings.Contains(err.Error(), callKey) {
		t.Fatalf("err = %v", err)
	}
	if p.calls.Load() != 0 {
		t.Fatal("a call was made")
	}
}

// TestConnectToALocalServerNeedsNoKey: the none home sends no key and stores
// none, for a local OpenAI-compatible server.
func TestConnectToALocalServerNeedsNoKey(t *testing.T) {
	p := newProvFake(t, 200, chat("local-model", "ok"))
	f := newFx(t)
	req := connectReq(f, p.base())
	req.Provider, req.Home, req.Key = "desk", KeyHomeNone, ""
	res, err := Connect(context.Background(), req)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if a := p.auth.Load(); a != "" {
		t.Fatalf("Authorization = %v", a)
	}
	if !reflect.DeepEqual(res.Wrote, []string{abcdhome.Display("config.json")}) || res.KeyName != "" {
		t.Fatalf("result = %+v", res)
	}
	if got, _ := f.loadAPI().Provider("desk"); got.Key != "" {
		t.Fatalf("a key name was recorded for a keyless provider: %+v", got)
	}
}

// TestConnectCarriesTheConfigurationReadsDiagnostics: the setup reads the
// configuration in force before it writes, and a route that read skipped (a
// repository's route to a provider that holds a key, ruling CD2 of 2026-09-29)
// comes back on the result for the front door to say, never dropped. The JSON
// form omits it, so a front door says it once, on stderr.
func TestConnectCarriesTheConfigurationReadsDiagnostics(t *testing.T) {
	p := newProvFake(t, 200, chat("local-model", "ok"))
	f := newFx(t)
	f.machineConfig(`{"oracle":{"api":{` + openrouterBlock + `}}}`)
	f.repoConfig(`{"oracle":{"roles":{"scribe":"openrouter/typesafe/jev-1.13"}}}`)
	req := connectReq(f, p.base())
	req.Provider, req.Home, req.Key = "desk", KeyHomeNone, ""
	res, err := Connect(context.Background(), req)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	if len(res.Diagnostics) != 1 || !strings.Contains(res.Diagnostics[0], "oracle.roles.scribe") ||
		!strings.Contains(res.Diagnostics[0], "holds a key") {
		t.Fatalf("diagnostics = %q; want the skipped repository route named", res.Diagnostics)
	}
	enc, _ := json.Marshal(res)
	if strings.Contains(string(enc), "holds a key") {
		t.Fatalf("the JSON result carries the diagnostic, which the front door prints on stderr:\n%s", enc)
	}
}

// TestConcurrentConnectsKeepEveryKeyAndBlock: two setups that overlap must
// not lose each other's key or provider block while each reports it wrote
// them. Every connect's key resolves and every block reads back.
func TestConcurrentConnectsKeepEveryKeyAndBlock(t *testing.T) {
	const connects = 12
	p := newProvFake(t, 200, chat("typesafe/jev-1.13", "ok"))
	for round := 0; round < 3; round++ {
		f := newFx(t)
		var wg sync.WaitGroup
		errs := make(chan error, connects)
		start := make(chan struct{})
		for i := 0; i < connects; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				req := connectReq(f, p.base())
				req.Provider = fmt.Sprintf("provider-%02d", i)
				req.Key = fmt.Sprintf("throwaway-key-%02d", i)
				<-start
				_, err := Connect(context.Background(), req)
				errs <- err
			}(i)
		}
		close(start)
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("round %d: Connect: %v", round, err)
			}
		}
		c := f.loadAPI()
		for i := 0; i < connects; i++ {
			name := fmt.Sprintf("provider-%02d", i)
			if _, ok := c.Provider(name); !ok {
				t.Fatalf("round %d: the block for %s was lost by a concurrent connect", round, name)
			}
			if v, err := credential.Machine(f.roots.Home).Resolve(name); err != nil || v != fmt.Sprintf("throwaway-key-%02d", i) {
				t.Fatalf("round %d: the key for %s was lost by a concurrent connect (%v)", round, name, err)
			}
		}
	}
}

// TestConcurrentConnectsOfOneProviderWriteOneBlock: two setups of the same
// provider both pass the check made before the call; the write re-checks
// under the lock, so the second is refused rather than replacing the first.
func TestConcurrentConnectsOfOneProviderWriteOneBlock(t *testing.T) {
	const connects = 8
	p := newProvFake(t, 200, chat("typesafe/jev-1.13", "ok"))
	f := newFx(t)
	var wg sync.WaitGroup
	var won atomic.Int32
	start := make(chan struct{})
	for i := 0; i < connects; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := connectReq(f, p.base())
			req.Home, req.Key = KeyHomeNone, ""
			<-start
			if _, err := Connect(context.Background(), req); err == nil {
				won.Add(1)
			} else if !strings.Contains(err.Error(), "already configured") {
				t.Errorf("Connect: %v, want a refusal naming the block already configured", err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if n := won.Load(); n != 1 {
		t.Fatalf("%d concurrent setups of one provider reported success; want exactly one", n)
	}
}

// TestConnectNamesAnUnsafeConfigLockRatherThanContention: a lock beside
// ~/.abcd.noindex/config.json that is a symlink is refused, and the refusal says so;
// it is not the contention message, because retrying cannot cure a symlink.
// The symlink's target is never created and no block is written.
func TestConnectNamesAnUnsafeConfigLockRatherThanContention(t *testing.T) {
	p := newProvFake(t, 200, chat("local-model", "ok"))
	f := newFx(t)
	dir := abcdhome.Path(f.roots.Home)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "elsewhere")
	if err := os.Symlink(target, filepath.Join(dir, configLockFileName)); err != nil {
		t.Fatal(err)
	}
	req := connectReq(f, p.base())
	req.Provider, req.Home, req.Key = "desk", KeyHomeNone, ""
	_, err := Connect(context.Background(), req)
	if err == nil {
		t.Fatal("Connect succeeded through a symlinked lock")
	}
	msg := err.Error()
	if strings.Contains(msg, "retry") || strings.Contains(msg, "another abcd") {
		t.Fatalf("err = %v, want the unsafe lock named, not contention", err)
	}
	if !strings.Contains(msg, abcdhome.Display(configLockFileName)) || !strings.Contains(msg, "not a regular file") {
		t.Fatalf("err = %v, want it to name the lock and that it is not a regular file", err)
	}
	if strings.Contains(msg, f.roots.Home) {
		t.Fatalf("err = %v carries the home path", err)
	}
	for _, name := range []string{target, machineFile(f, "config.json")} {
		if _, statErr := os.Lstat(name); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("%s was created", name)
		}
	}
}

// TestTheProviderBlockWriteRefusesAConfigNamingAKeyTwice: the write re-reads
// config.json under its lock, and that read is the one the rewrite trusts, so it
// is held to the check LoadAPI makes: a key named twice, or two spellings of
// one, is refused and the file is left as it stands, never collapsed
// last-wins and rewritten without the other spelling (iss-2609261312108500).
func TestTheProviderBlockWriteRefusesAConfigNamingAKeyTwice(t *testing.T) {
	for name, body := range map[string]string{
		"repeat at the top":        `{"pace": 1, "pace": 2}`,
		"case twin under oracle":   `{"oracle": {"api": {}, "API": {"x": {}}}}`,
		"repeat inside a provider": `{"oracle": {"api": {"a": {"base_url": "https://one.example.com", "base_url": "https://two.example.com"}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			dir := abcdhome.Path(home)
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(dir, "config.json")
			if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			// A block the read admits, so nothing but the doubled key is left
			// to refuse.
			block := map[string]any{"base_url": "http://127.0.0.1:1", "models": []string{"m"}}
			_, err := writeProviderBlock(home, "desk", block, nil, nil)
			if err == nil {
				t.Fatal("the provider block was written over a config naming a key twice")
			}
			if !strings.Contains(err.Error(), "is refused") {
				t.Errorf("the write was refused for something else: %v", err)
			}
			if raw, _ := os.ReadFile(p); string(raw) != body {
				t.Fatalf("config.json was rewritten:\n%s", raw)
			}
		})
	}
}

// A figure given for a provider whose entry of spending is spelt another way by
// hand would write a second spelling of the name, which every later read
// refuses. The setup meets that before it keeps or sends anything.
func TestASecondSpellingUnderSpendingIsRefusedBeforeTheCall(t *testing.T) {
	p := newProvFake(t, 200, chat("typesafe/jev-1.13", "ok"))
	f := newFx(t)
	const byHand = `{"spending":{"OpenRouter":{"daily_limit_usd":1}}}`
	f.machineConfig(byHand)
	req := connectReq(f, p.base())
	req.Limits = LimitFigures{DailyLimitKey: amount(2)}
	if err := CheckConnect(req); err == nil {
		t.Error("CheckConnect admitted the setup")
	}
	if _, err := Connect(context.Background(), req); err == nil {
		t.Fatal("Connect set it up")
	}
	if n := p.calls.Load(); n != 0 {
		t.Errorf("%d call(s) reached the service", n)
	}
	if raw, _ := os.ReadFile(machineFile(f, "config.json")); string(raw) != byHand {
		t.Errorf("config.json was rewritten:\n%s", raw)
	}
	if _, err := os.Lstat(machineFile(f, credential.StoreFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a key was kept: %v", err)
	}
}

// TestTheProviderBlockIsReadWhereItIsWritten is iss-2609290300313698's
// sibling in the machine configuration: writeProviderBlockLocked writes
// ~/.abcd.noindex/config.json through the ~/.abcd.noindex its walk opened, so it reads the
// file through it too. ~/.abcd.noindex is swapped for a different real directory,
// carrying a configuration of its own, after that walk; the held file keeps
// its own keys and gains the provider block, and the swapped-in directory is
// left as it was.
func TestTheProviderBlockIsReadWhereItIsWritten(t *testing.T) {
	home := t.TempDir()
	abcd := abcdhome.Path(home)
	fresh := filepath.Join(home, "fresh")
	aside := filepath.Join(home, "moved-aside")
	for _, c := range []struct{ dir, body string }{
		{abcd, `{"held_own": 1}` + "\n"},
		{fresh, `{"swapped_in": 2}` + "\n"},
	} {
		if err := os.MkdirAll(c.dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(c.dir, "config.json"), []byte(c.body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir, err := fsutil.EnsureHomeScope(home, abcdhome.Rel(), 0o700)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	if err := os.Rename(abcd, aside); err != nil {
		t.Fatalf("swap: %v", err)
	}
	if err := os.Rename(fresh, abcd); err != nil {
		t.Fatalf("swap: %v", err)
	}
	if err := writeProviderBlockLocked(home, dir, "desk", map[string]any{"base_url": "http://127.0.0.1:1", "models": []string{"m"}}); err != nil {
		t.Fatalf("the provider block was not written into the directory held: %v", err)
	}
	held, err := os.ReadFile(filepath.Join(aside, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"held_own"`, `"desk"`} {
		if !strings.Contains(string(held), want) {
			t.Errorf("the held configuration lost or never gained %s:\n%s", want, held)
		}
	}
	if strings.Contains(string(held), `"swapped_in"`) {
		t.Errorf("the held configuration carries the swapped-in directory's key:\n%s", held)
	}
	if after, err := os.ReadFile(filepath.Join(abcd, "config.json")); err != nil || string(after) != `{"swapped_in": 2}`+"\n" {
		t.Errorf("the directory swapped in was changed: err %v, now\n%s", err, after)
	}
}

// TestTheVerificationCallKeepsItsOwnShortBound: a dispatched step may stream
// for many minutes, but the setup's verification call is one short exchange
// and keeps its own bound, so a provider that takes it and says nothing is
// refused promptly, and nothing is written.
func TestTheVerificationCallKeepsItsOwnShortBound(t *testing.T) {
	old := verifyTimeout
	verifyTimeout = 300 * time.Millisecond
	t.Cleanup(func() { verifyTimeout = old })
	f := newFx(t)
	stalled := newStalledProvider(t)
	req := connectReq(f, stalled+"/v1")
	req.Provider, req.Home, req.Key, req.Timeout = "desk", KeyHomeNone, "", 0
	done := make(chan error, 1)
	go func() {
		_, err := Connect(context.Background(), req)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "no answer within 300ms") {
			t.Fatalf("Connect: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the verification call was still waiting after 10s")
	}
	if _, err := os.Stat(machineFile(f, "config.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a failed verification wrote the configuration: %v", err)
	}
}

// usageRefuser is a provider that refuses, with code and refusal, every chat
// request asking for usage in the stream and answers ok to one that does not,
// or refuses it too when always is set. It counts the chat requests.
func usageRefuser(t *testing.T, code int, refusal string, always bool) (base string, calls *atomic.Int32) {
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
		if always || strings.Contains(string(raw), "stream_options") {
			w.WriteHeader(code)
			_, _ = io.WriteString(w, refusal)
			return
		}
		_, _ = io.WriteString(w, chat("typesafe/jev-1.13-20260915", "ok"))
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/v1", calls
}

// TestConnectAsksAgainWithoutUsageWhenItIsRefused is iss-2610170934491794:
// a server that refuses the verification call's usage request, with 400 or
// 422 and whatever its body says, is asked once more without it; the setup
// then writes stream_usage false into the block it creates and says so.
func TestConnectAsksAgainWithoutUsageWhenItIsRefused(t *testing.T) {
	for _, tc := range []struct {
		code int
		body string
	}{
		{400, `{"error":{"message":"Unrecognized request argument supplied: stream_options"}}`},
		{422, `{"error":{"message":"invalid request"}}`},
	} {
		base, calls := usageRefuser(t, tc.code, tc.body, false)
		f := newFx(t)
		res, err := Connect(context.Background(), connectReq(f, base))
		if err != nil {
			t.Fatalf("HTTP %d: Connect: %v", tc.code, err)
		}
		if n := calls.Load(); n != 2 {
			t.Fatalf("HTTP %d: %d calls, want the refused one and one without the field", tc.code, n)
		}
		if res.StreamUsage == nil || *res.StreamUsage || !strings.Contains(res.StreamUsageNote, "stream_usage") {
			t.Fatalf("HTTP %d: result stream_usage %v, note %q", tc.code, res.StreamUsage, res.StreamUsageNote)
		}
		if len(res.Verified.AdapterAdded) != 0 {
			t.Fatalf("HTTP %d: the record names the field as sent: %v", tc.code, res.Verified.AdapterAdded)
		}
		got, ok := f.loadAPI().Provider("openrouter")
		if !ok || got.StreamUsage == nil || *got.StreamUsage || got.AsksStreamUsage() {
			t.Fatalf("HTTP %d: block read back = %+v", tc.code, got)
		}
	}
}

// TestConnectRefusedAgainMakesNoThirdCall: a refusal of a request that
// did not ask for usage, or a second refusal of the one asked again, is the
// setup's failure: nothing is written, and no third call is made.
func TestConnectRefusedAgainMakesNoThirdCall(t *testing.T) {
	base, calls := usageRefuser(t, 400, `{"error":{"message":"bad model"}}`, true)
	f := newFx(t)
	_, err := Connect(context.Background(), connectReq(f, base))
	if err == nil || !strings.Contains(err.Error(), "nothing was written") || !strings.Contains(err.Error(), "without "+openaiapi.StreamUsageField) {
		t.Fatalf("Connect: %v", err)
	}
	if n := calls.Load(); n != 2 {
		t.Fatalf("%d calls, want two", n)
	}
	if _, err := os.Stat(machineFile(f, "config.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a failed verification wrote the configuration: %v", err)
	}
}

// TestConnectWritesTheStreamUsageItIsGiven: a setup told the server's
// stream_usage verifies with it, writes it into the block, and asks nothing
// again; told true and refused, its refusal names what the person can do.
func TestConnectWritesTheStreamUsageItIsGiven(t *testing.T) {
	base, calls := usageRefuser(t, 400, `{"error":{"message":"Unrecognized request argument supplied: stream_options"}}`, false)
	f := newFx(t)
	req := connectReq(f, base)
	off := false
	req.StreamUsage = &off
	res, err := Connect(context.Background(), req)
	if err != nil || calls.Load() != 1 {
		t.Fatalf("Connect: %v after %d calls", err, calls.Load())
	}
	if res.StreamUsage == nil || *res.StreamUsage || res.StreamUsageNote != "" {
		t.Fatalf("result stream_usage %v, note %q", res.StreamUsage, res.StreamUsageNote)
	}
	if got, _ := f.loadAPI().Provider("openrouter"); got.AsksStreamUsage() {
		t.Fatalf("block read back = %+v", got)
	}

	calls.Store(0)
	f = newFx(t)
	req = connectReq(f, base)
	on := true
	req.StreamUsage = &on
	_, err = Connect(context.Background(), req)
	if err == nil || calls.Load() != 1 || !strings.Contains(err.Error(), "--stream-usage=false") || strings.Contains(err.Error(), "config.json") {
		t.Fatalf("Connect told true: %v after %d calls", err, calls.Load())
	}
	if _, err := os.Stat(machineFile(f, "config.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a failed verification wrote the configuration: %v", err)
	}
}
