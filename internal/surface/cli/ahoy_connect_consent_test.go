package cli

import (
	"io"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/intentdriven/abcd/internal/core/layered"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/spf13/cobra"
)

// The fix round's rulings for `ahoy connect` (the reviews of 7d94fb6): a key
// the keychain saved is used only on the person's choice, named with the
// host it goes to; --use is the person's own; a changed answer clears what
// rested on it; ESC goes back from the key and from the uses; a refused
// listing re-asks the key; a refused saved key is replaced only on a yes.
// The keychain is the fake seam throughout: every run here ends before
// anything is stored there.

// savedKeychain fakes the key the keychain holds for each name, counting
// every look.
type savedKeychain struct {
	mu    sync.Mutex
	looks []string
}

func fakeSaved(t *testing.T, value string, names ...string) *savedKeychain {
	t.Helper()
	k := &savedKeychain{}
	old := connectSavedKey
	t.Cleanup(func() { connectSavedKey = old })
	connectSavedKey = func(_, name string) (string, bool) {
		k.mu.Lock()
		defer k.mu.Unlock()
		k.looks = append(k.looks, name)
		for _, n := range names {
			if n == name {
				return value, true
			}
		}
		return "", false
	}
	return k
}

func (k *savedKeychain) looked() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return len(k.looks)
}

// confirms fakes the yes-or-no question, answering from answers in turn and
// keeping each question asked.
type confirms struct{ asked []string }

func fakeConfirm(t *testing.T, answers ...bool) *confirms {
	t.Helper()
	c := &confirms{}
	old := connectConfirm
	t.Cleanup(func() { connectConfirm = old })
	connectConfirm = func(_ *cobra.Command, q string) (bool, error) {
		c.asked = append(c.asked, q)
		if len(c.asked) > len(answers) {
			t.Fatalf("asked %q with no answer left", q)
		}
		return answers[len(c.asked)-1], nil
	}
	return c
}

// pastes fakes the hidden read, answering from results in turn: a key, or
// one of term's errors.
func pastes(t *testing.T, f *terminalFake, results ...any) {
	t.Helper()
	connectReadHidden = func(io.Reader, io.Writer) (string, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.reads++
		if f.reads > len(results) {
			t.Fatalf("paste %d asked with no answer left", f.reads)
		}
		switch r := results[f.reads-1].(type) {
		case error:
			return "", r
		default:
			return r.(string), nil
		}
	}
}

var savedVertexKey = "vk-saved-" + vertexConnectKey[3:]

// TestConnectOffersTheSavedKeyNamingTheHost (ruling 1 and ruling 7's no):
// with the keychain chosen and a key saved under the name, the key step is
// a choice that opens on a new paste and names the host the saved key
// would go to; picking it sends that key. Refused (403), the person is
// asked whether to replace it, the service's reason above; a no ends the
// run naming abcd ahoy credential, with nothing written.
func TestConnectOffersTheSavedKeyNamingTheHost(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	f := atTerminal(t, "", nil)
	pastes(t, f)
	fakeSaved(t, savedVertexKey, "work-gemini")
	c := fakeConfirm(t, false)
	fakeConnectSeams(t, nil)
	s := scriptSteps(t, keySaved)
	v := newModelVertex(t, vertexConnectKey)
	_, stderr, err, code := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3-flash-preview", "--home", "keychain")
	if strings.Join(s.asked, ",") != "key" {
		t.Fatalf("asked %v; want the key step alone\n%s", s.asked, stderr)
	}
	u, _ := url.Parse(v.base())
	q := s.qs[0]
	if q.Default != keyPaste {
		t.Errorf("the key step opens on %q; want it to open on a new paste, so the saved key is never taken unasked", q.Default)
	}
	var labels []string
	for _, o := range q.Options {
		labels = append(labels, o.Label)
	}
	if !strings.Contains(strings.Join(labels, "|"), "Use the key saved as work-gemini (sent to "+u.Host+")") ||
		!strings.Contains(strings.Join(labels, "|"), "Paste a new key") {
		t.Errorf("the key step offers %q; want the saved key named with its host, and a new paste", labels)
	}
	if sent := v.sentKeys(); len(sent) != 1 || sent[0] != savedVertexKey || f.reads != 0 {
		t.Fatalf("%d call(s), %d paste(s); want the saved key sent once and nothing pasted", len(sent), f.reads)
	}
	if len(c.asked) != 1 || c.asked[0] != "Replace the key saved as work-gemini?" {
		t.Errorf("asked %q; want whether to replace the saved key", c.asked)
	}
	if !strings.Contains(stderr, "refused the key (HTTP 403)") || !strings.Contains(stderr, "the service said: permission denied") {
		t.Errorf("the refusal or the service's reason is not shown:\n%s", stderr)
	}
	if err == nil || code != 2 || !strings.Contains(err.Error(), "abcd ahoy credential work-gemini") || machineConfig(t) != "" {
		t.Errorf("a kept saved key: %v (exit %d), config %q; want exit 2 naming abcd ahoy credential and nothing written", err, code, machineConfig(t))
	}
}

// TestConnectReplacesARefusedSavedKeyOnlyOnYes (ruling 7's yes): a yes asks
// for the new key; and a new paste chosen while a key is saved asks the
// same question before any call, a no sending nothing.
func TestConnectReplacesARefusedSavedKeyOnlyOnYes(t *testing.T) {
	t.Run("yes asks for the new key", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, term.ErrInterrupted)
		fakeSaved(t, savedVertexKey, "work-gemini")
		c := fakeConfirm(t, true)
		fakeConnectSeams(t, nil)
		scriptSteps(t, keySaved)
		v := newModelVertex(t, vertexConnectKey)
		_, stderr, _, code := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
			"--model", "gemini-3-flash-preview", "--home", "keychain")
		if len(c.asked) != 1 || f.reads != 1 || code != ask.ExitInterrupted || machineConfig(t) != "" {
			t.Fatalf("asked %q, %d paste(s), exit %d; want the yes followed by the paste\n%s", c.asked, f.reads, code, stderr)
		}
	})
	t.Run("a new paste over a saved key asks first", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, vertexConnectKey)
		fakeSaved(t, savedVertexKey, "work-gemini")
		c := fakeConfirm(t, false)
		fakeConnectSeams(t, nil)
		scriptSteps(t, keyPaste)
		v := newModelVertex(t, vertexConnectKey)
		_, _, err, code := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
			"--model", "gemini-3-flash-preview", "--home", "keychain")
		if len(c.asked) != 1 || v.calls.Load() != 0 || code != 2 || !strings.Contains(err.Error(), "abcd ahoy credential work-gemini") {
			t.Fatalf("asked %q, %d call(s), exit %d (%v); want the question before any call, and a no sending nothing", c.asked, v.calls.Load(), code, err)
		}
	})
}

// TestConnectNeverReusesASavedKeyOffTheSteps (ruling 1): with --json, and
// off a terminal, the keychain is not even looked at: the key comes from
// the paste or the pipe.
func TestConnectNeverReusesASavedKeyOffTheSteps(t *testing.T) {
	pasted := "vk-pasted-" + vertexConnectKey[3:]
	t.Run("--json", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, pasted, term.ErrInterrupted)
		k := fakeSaved(t, savedVertexKey, "work-gemini")
		v := newModelVertex(t, vertexConnectKey)
		_, _, _, _ = runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(),
			"--model", "gemini-3-flash-preview", "--home", "keychain", "--json")
		if sent := v.sentKeys(); k.looked() != 0 || len(sent) != 1 || sent[0] != pasted {
			t.Fatalf("looked %d time(s), %d call(s); want the keychain never read and the pasted key sent", k.looked(), len(sent))
		}
	})
	t.Run("off a terminal", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		atTerminal(t, "", nil)
		connectIsTerminal = func(any) bool { return false }
		k := fakeSaved(t, savedVertexKey, "work-gemini")
		v := newModelVertex(t, vertexConnectKey)
		_, _, err, _ := runConnect(t, pasted+"\n", "work-gemini", "--api", "vertex", "--base-url", v.base(),
			"--model", "gemini-3-flash-preview", "--home", "keychain")
		if sent := v.sentKeys(); err == nil || k.looked() != 0 || len(sent) != 1 || sent[0] != pasted {
			t.Fatalf("%v, looked %d time(s), %d call(s); want the keychain never read and the piped key sent", err, k.looked(), len(sent))
		}
	})
}

// TestConnectNeverOffersAKeyAnotherProviderReads (ruling 1): a credential
// another configured provider's block reads is not offered as the saved
// key; the key is pasted.
func TestConnectNeverOffersAKeyAnotherProviderReads(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	f := atTerminal(t, "", nil)
	pastes(t, f, vertexConnectKey, term.ErrInterrupted)
	fakeConnectSeams(t, nil)
	v := newModelVertex(t, vertexConnectKey)
	if _, stderr, err, _ := runConnect(t, "", "first", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3-flash-preview", "--home", "abcd", "--key", "shared"); err != nil {
		t.Fatalf("the first provider: %v\n%s", err, stderr)
	}
	if got := oracle.KeyUsedBy(layered.Roots{Home: os.Getenv("HOME")}, "shared"); got != "first" {
		t.Fatalf("KeyUsedBy(shared) = %q, want first", got)
	}
	k := fakeSaved(t, savedVertexKey, "shared")
	s := scriptSteps(t)
	_, _, _, _ = runConnect(t, "", "second", "--api", "vertex", "--base-url", v.base(),
		"--model", "gemini-3-flash-preview", "--home", "keychain", "--key", "shared")
	if len(s.asked) != 0 || k.looked() != 0 || f.reads != 2 {
		t.Errorf("asked %v, looked %d time(s), %d paste(s); want no saved key offered and the key pasted", s.asked, k.looked(), f.reads)
	}
}

// TestConnectUseIsThePersonsOwn (ruling 2): --use off a terminal is refused
// with exit 2, writing nothing and calling nothing; at a terminal a use DR5
// keeps off a keyed provider is refused before the key is read, and so is the
// audits use, which no provider is offered (dcn-2612231620102695).
func TestConnectUseIsThePersonsOwn(t *testing.T) {
	t.Run("off a terminal", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		_, _, err, code := runConnect(t, "sk-use-off-terminal-0123456789\n", "local", "--base-url", base,
			"--model", "m", "--home", "abcd", "--use", "readings")
		if code != 2 || !strings.Contains(err.Error(), "your own terminal") || calls.Load() != 0 || machineConfig(t) != "" {
			t.Fatalf("--use off a terminal: %v (exit %d), %d call(s), config %q", err, code, calls.Load(), machineConfig(t))
		}
	})
	t.Run("DR5 before the key", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "sk-use-dr5-test-key-0123456789", nil)
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		_, _, err, code := runConnect(t, "", "local", "--base-url", base, "--model", "m", "--home", "abcd", "--use", "notes")
		if code != 2 || f.reads != 0 || calls.Load() != 0 || !strings.Contains(err.Error(), "DR5") {
			t.Fatalf("--use notes with a key: %v (exit %d), %d paste(s), %d call(s); want a refusal before the key", err, code, f.reads, calls.Load())
		}
	})
	t.Run("audits before anything", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "sk-use-audits-test-key-0123456789", nil)
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		_, _, err, code := runConnect(t, "", "local", "--base-url", base, "--model", "m", "--home", "none", "--use", "audits")
		if code != 2 || f.reads != 0 || calls.Load() != 0 || machineConfig(t) != "" || !strings.Contains(err.Error(), "delivered code") {
			t.Fatalf("--use audits: %v (exit %d), %d call(s); want a refusal naming the reason", err, code, calls.Load())
		}
	})
}

// TestConnectChangedKindClearsWhatRestedOnIt (ruling 3, ruling 5): ESC at
// the key goes back; going back to the kind and changing it asks again for
// where the service is and where the key lives, in both directions, and
// nothing of the old kind's answers reaches the request.
func TestConnectChangedKindClearsWhatRestedOnIt(t *testing.T) {
	t.Run("openai to vertex", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, term.ErrBack, term.ErrInterrupted)
		fakeConnectSeams(t, nil)
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		s := scriptSteps(t, "openai", "openrouter", base, "abcd",
			"<back>", "<back>", "<back>", "vertex", "my-proj-1", "global", "abcd")
		_, stderr, _, code := runConnect(t, "", "--model", "m")
		want := "kind,name,address,home,home,address,name,kind,project,location,home"
		if got := strings.Join(s.asked, ","); got != want {
			t.Fatalf("asked %s; want %s\n%s", got, want, stderr)
		}
		if last := s.above[len(s.above)-1]; strings.Contains(last, base) || !strings.Contains(last, "my-proj-1") {
			t.Errorf("the tree after the change still holds the old address, or lacks the project:\n%s", last)
		}
		if code != ask.ExitInterrupted || calls.Load() != 0 || f.reads != 2 {
			t.Errorf("exit %d, %d call(s), %d paste(s)", code, calls.Load(), f.reads)
		}
	})
	t.Run("vertex to openai", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, term.ErrBack, "sk-kind-change-test-key-0123456789")
		fakeConnectSeams(t, nil)
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		s := scriptSteps(t, "vertex", "vertex", "my-proj-1", "global", "abcd",
			"<back>", "<back>", "<back>", "<back>", "openai", base, "abcd")
		_, stderr, err, _ := runConnect(t, "", "--model", "m")
		want := "kind,name,project,location,home,home,location,project,name,kind,address,home"
		if got := strings.Join(s.asked, ","); got != want || err != nil {
			t.Fatalf("asked %s (%v); want %s\n%s", got, err, want, stderr)
		}
		cfg := machineConfig(t)
		if calls.Load() != 1 || strings.Contains(cfg, "my-proj-1") || strings.Contains(cfg, `"api": "vertex"`) || !strings.Contains(cfg, base) {
			t.Errorf("%d call(s); the block keeps the vertex answers or lacks the address:\n%s", calls.Load(), cfg)
		}
	})
}

// TestConnectRefusedListingAsksForTheKeyAgain (ruling 4): a 403 at the model
// list is a refused key: the key is asked again, every other answer kept.
func TestConnectRefusedListingAsksForTheKeyAgain(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	svc := newListingService(t, []string{"vendor/coder-small"}, 200)
	svc.refuse = "sk-refused-listing-key-0123456789"
	f := atTerminal(t, "", func(ids []string) (string, error) { return ids[0], nil })
	pastes(t, f, svc.refuse, "sk-accepted-listing-key-0123456789")
	fakeConnectSeams(t, nil)
	_, stderr, err, _ := runConnect(t, "", "example", "--base-url", svc.base(), "--home", "abcd")
	if err != nil || f.reads != 2 || !strings.Contains(stderr, "refused the key (HTTP 403)") {
		t.Fatalf("a refused listing: %v, %d paste(s)\n%s", err, f.reads, stderr)
	}
	if !strings.Contains(machineConfig(t), `"vendor/coder-small"`) {
		t.Errorf("the provider was not written:\n%s", machineConfig(t))
	}
}

// TestConnectEscapeAtTheModelListReturnsToTheKeyChoice (ruling 6): with the
// saved key picked, ESC at the model list lands on the key step's choice
// again, opening on a new paste.
func TestConnectEscapeAtTheModelListReturnsToTheKeyChoice(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	svc := newListingService(t, []string{"vendor/coder-small"}, 200)
	f := atTerminal(t, "", func([]string) (string, error) { return "", ask.ErrBack })
	pastes(t, f, term.ErrInterrupted)
	fakeSaved(t, "sk-saved-listing-key-0123456789", "example")
	fakeConnectSeams(t, nil)
	s := scriptSteps(t, keySaved, keyPaste)
	_, _, _, code := runConnect(t, "", "example", "--base-url", svc.base(), "--home", "keychain")
	if strings.Join(s.asked, ",") != "key,key" || s.qs[1].Default != keyPaste || f.reads != 1 || code != ask.ExitInterrupted {
		t.Fatalf("asked %v, %d paste(s), exit %d; want the key choice again after ESC at the list", s.asked, f.reads, code)
	}
	if listAuth, _, _ := svc.seen(); len(listAuth) != 1 || listAuth[0] != "Bearer sk-saved-listing-key-0123456789" {
		t.Errorf("%d listing(s); want one, with the saved key", len(listAuth))
	}
}

// TestConnectEscapeAtTheUsesGoesBackKeepingTheTicks (note A): ESC at the
// uses step takes back the block the run wrote and returns to the model;
// the uses step asked again shows the ticks it had, and the block is
// written once.
func TestConnectEscapeAtTheUsesGoesBackKeepingTheTicks(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	svc := newListingService(t, []string{"vendor/coder-small"}, 200)
	picks := 0
	atTerminal(t, "sk-uses-back-test-key-0123456789", func(ids []string) (string, error) { picks++; return ids[0], nil })
	var seen [][]string
	connectChooseUses = func(_ *cobra.Command, _ []string, _ string, _ []oracle.Use, ticked []string) ([]string, error) {
		seen = append(seen, append([]string{}, ticked...))
		if len(seen) == 1 {
			return []string{"readings"}, ask.ErrBack
		}
		return ticked, nil
	}
	_, stderr, err, _ := runConnect(t, "", "example", "--base-url", svc.base(), "--home", "abcd")
	if err != nil || picks != 2 || len(seen) != 2 || strings.Join(seen[1], ",") != "readings" {
		t.Fatalf("%v: %d pick(s), uses asked with %v; want the model asked again and the ticks kept\n%s", err, picks, seen, stderr)
	}
	if cfg := machineConfig(t); strings.Count(cfg, `"example": {`) != 1 || !strings.Contains(cfg, `"cold-reading-detection": "example/vendor/coder-small"`) {
		t.Errorf("the block or its routes:\n%s", cfg)
	}
}

// TestCredentialReadsThePipedKeyAsBefore (note D): ahoy credential's piped
// read drops the pipe's one line ending and nothing else, as it did before
// the connect rework; trimming and the inner-space refusal are connect's.
func TestCredentialReadsThePipedKeyAsBefore(t *testing.T) {
	got, err := readKey(strings.NewReader(" sk-credential-read-0123456789 \n"))
	if err != nil || got != " sk-credential-read-0123456789 " {
		t.Fatalf("readKey = %q, %v; want the value with its spaces, the line ending alone dropped", got, err)
	}
	if got, trimmed, err := readKeyTrimmed(strings.NewReader(" sk-connect-read-0123456789 \n")); err != nil || !trimmed || got != "sk-connect-read-0123456789" {
		t.Errorf("readKeyTrimmed = %q, %t, %v; want connect's read trimmed", got, trimmed, err)
	}
}
