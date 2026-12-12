package cli

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/oracle"
	"github.com/intentdriven/abcd/internal/core/refusal"
	"github.com/intentdriven/abcd/internal/surface/cli/ask"
	"github.com/intentdriven/abcd/internal/term"
	"github.com/spf13/cobra"
)

// The third fix round on `ahoy connect` (the reviews of 4d5de1c): a host
// outside ASCII is refused before the key; a key step gone back from is
// asked again on the way forward; a cancel after a stored key says the key
// stays; going back from the uses removes only the routes the run wrote.

// cyrillicO is U+043E, written as its bytes so no lookalike is typed.
const cyrillicO = "\xd0\xbe"

// TestConnectRefusesALookalikeHostBeforeTheKey: an address whose host holds
// a letter outside ASCII (a Cyrillic o in openrouter) is refused before the
// key step, given as a flag or typed at the address step, naming the
// host's xn-- form and never drawing the lookalike in the refusal.
func TestConnectRefusesALookalikeHostBeforeTheKey(t *testing.T) {
	lookalike := "https://" + cyrillicO + "penrouter.ai/api/v1"
	t.Run("as a flag", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f)
		_, _, err, code := runConnect(t, "", "openrouter", "--base-url", lookalike, "--model", "m", "--home", "abcd")
		if code != 2 || f.reads != 0 || err == nil || !strings.Contains(err.Error(), "xn--penrouter-") || strings.Contains(err.Error(), cyrillicO) {
			t.Fatalf("a lookalike host: %v (exit %d), %d paste(s); want a refusal naming the xn-- form before the key", err, code, f.reads)
		}
	})
	t.Run("typed", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, term.ErrInterrupted)
		fakeConnectSeams(t, nil)
		base, calls, _ := fakeProvider(t, 200, completionReply("m"))
		s := scriptSteps(t, "openai", "openrouter", lookalike, base, "abcd")
		_, _, _, _ = runConnect(t, "", "--model", "m")
		if got := strings.Join(s.asked, ","); got != "kind,name,address,address,home" {
			t.Fatalf("asked %s; want the address asked again after the lookalike", got)
		}
		if !strings.Contains(s.above[3], "not plain ASCII") || !strings.Contains(s.above[3], "xn--penrouter-") {
			t.Errorf("the address asked again does not say why:\n%s", s.above[3])
		}
		if f.reads != 1 || calls.Load() != 0 {
			t.Errorf("%d paste(s), %d call(s); want the key asked only after a plain address", f.reads, calls.Load())
		}
	})
}

// TestConnectAsksAKeyGoneBackFromAgain: ESC at a key step already answered
// leaves it unanswered, so going forward asks it again rather than sending
// no key; in each way the step is reached again: after the model list with
// a pasted key, with the saved key picked, after the uses with --model
// given, and after a refused key, where the first ESC goes back.
func TestConnectAsksAKeyGoneBackFromAgain(t *testing.T) {
	const key = "sk-key-gone-back-from-0123456789"
	t.Run("pasted, back from the list", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		svc := newListingService(t, []string{"vendor/coder-small"}, 200)
		picks := 0
		f := atTerminal(t, "", func(ids []string) (string, error) {
			picks++
			if picks == 1 {
				return "", ask.ErrBack
			}
			return ids[0], nil
		})
		pastes(t, f, key, term.ErrBack, key)
		fakeConnectSeams(t, nil)
		s := scriptSteps(t, "abcd", "abcd")
		_, stderr, err, _ := runConnect(t, "", "example", "--base-url", svc.base())
		if err != nil || f.reads != 3 || strings.Join(s.asked, ",") != "home,home" {
			t.Fatalf("%v: %d paste(s), asked %v; want the key asked again after going back past it\n%s", err, f.reads, s.asked, stderr)
		}
		if !strings.Contains(machineConfig(t), `"vendor/coder-small"`) {
			t.Errorf("the provider was not written:\n%s", machineConfig(t))
		}
	})
	t.Run("saved, back from the list", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		svc := newListingService(t, []string{"vendor/coder-small"}, 200)
		f := atTerminal(t, "", func([]string) (string, error) { return "", ask.ErrBack })
		pastes(t, f, term.ErrInterrupted)
		fakeSaved(t, "sk-saved-gone-back-0123456789", "example")
		fakeConnectSeams(t, nil)
		s := scriptSteps(t, "keychain", keySaved, "<back>", "keychain", keyPaste)
		_, _, _, code := runConnect(t, "", "example", "--base-url", svc.base())
		if got := strings.Join(s.asked, ","); got != "home,key,key,home,key" || code != ask.ExitInterrupted || f.reads != 1 {
			t.Fatalf("asked %s, exit %d, %d paste(s); want the key choice asked again after going back past it", got, code, f.reads)
		}
	})
	t.Run("--model given, back from the uses", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		svc := newListingService(t, []string{"vendor/coder-small"}, 200)
		f := atTerminal(t, "", nil)
		pastes(t, f, key, term.ErrBack, key)
		uses := 0
		connectChooseUses = func(*cobra.Command, []string, string, []oracle.Use, []string) ([]string, error) {
			uses++
			if uses == 1 {
				return nil, ask.ErrBack
			}
			return nil, nil
		}
		s := scriptSteps(t, "abcd", "abcd")
		_, stderr, err, _ := runConnect(t, "", "example", "--base-url", svc.base(), "--model", "vendor/coder-small")
		if err != nil || f.reads != 3 || strings.Join(s.asked, ",") != "home,home" {
			t.Fatalf("%v: %d paste(s), asked %v\n%s", err, f.reads, s.asked, stderr)
		}
	})
	t.Run("after a refused key, the first ESC goes back", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "", nil)
		pastes(t, f, "vk-wrong-"+vertexConnectKey[3:], term.ErrBack, vertexConnectKey)
		fakeConnectSeams(t, nil)
		v := newModelVertex(t, vertexConnectKey)
		s := scriptSteps(t, "abcd", "abcd")
		_, stderr, err, _ := runConnect(t, "", "work-gemini", "--api", "vertex", "--base-url", v.base(), "--model", "gemini-3-flash-preview")
		if err != nil || f.reads != 3 || strings.Join(s.asked, ",") != "home,home" {
			t.Fatalf("%v: %d paste(s), asked %v; want one ESC at the re-asked key to reach the home\n%s", err, f.reads, s.asked, stderr)
		}
	})
}

// TestConnectSaysTheKeyStaysAfterACancel: once a verification stored the
// key and ESC at the uses took the block back, a cancel, or an interrupt,
// says the block was taken back and the key stays under its name, naming
// abcd ahoy credential, never that nothing was written.
func TestConnectSaysTheKeyStaysAfterACancel(t *testing.T) {
	for _, last := range []error{term.ErrBack, term.ErrInterrupted} {
		t.Run(last.Error(), func(t *testing.T) {
			hermeticEnv(t)
			t.Chdir(t.TempDir())
			svc := newListingService(t, []string{"vendor/coder-small"}, 200)
			picks := 0
			f := atTerminal(t, "", func(ids []string) (string, error) {
				picks++
				if picks == 1 {
					return ids[0], nil
				}
				return "", ask.ErrBack
			})
			pastes(t, f, "sk-stays-stored-0123456789", last)
			connectChooseUses = func(*cobra.Command, []string, string, []oracle.Use, []string) ([]string, error) {
				return nil, ask.ErrBack
			}
			_, stderr, err, _ := runConnect(t, "", "example", "--base-url", svc.base(), "--home", "abcd")
			said := stderr
			if err != nil {
				said += err.Error()
			}
			if strings.Contains(said, "nothing was written") || !strings.Contains(said, "the key stays stored under example") ||
				!strings.Contains(said, "abcd ahoy credential example") {
				t.Fatalf("an early end after the key was stored says:\n%s", said)
			}
			if _, statErr := os.Stat(abcdhome.Path(os.Getenv("HOME"), "credentials.json")); statErr != nil || strings.Contains(machineConfig(t), `"example": {`) {
				t.Errorf("want the key stored and the block taken back: %v\n%s", statErr, machineConfig(t))
			}
		})
	}
}

// TestConnectGoingBackFromTheUsesLeavesOtherRoutes: ESC at the uses step,
// never answered, takes back the block and no route: a route the person
// wrote that points at the provider's name stays.
func TestConnectGoingBackFromTheUsesLeavesOtherRoutes(t *testing.T) {
	hermeticEnv(t)
	t.Chdir(t.TempDir())
	home := os.Getenv("HOME")
	if err := os.MkdirAll(abcdhome.Path(home), 0o700); err != nil {
		t.Fatal(err)
	}
	own := `{"oracle":{"roles":{"custom-agent":"example/vendor/coder-small"}}}`
	if err := os.WriteFile(abcdhome.Path(home, "config.json"), []byte(own), 0o600); err != nil {
		t.Fatal(err)
	}
	svc := newListingService(t, []string{"vendor/coder-small"}, 200)
	atTerminal(t, "sk-other-routes-0123456789", func(ids []string) (string, error) { return ids[0], nil })
	uses := 0
	connectChooseUses = func(*cobra.Command, []string, string, []oracle.Use, []string) ([]string, error) {
		uses++
		if uses == 1 {
			return nil, ask.ErrBack
		}
		return nil, nil
	}
	_, stderr, err, _ := runConnect(t, "", "example", "--base-url", svc.base(), "--home", "abcd")
	if err != nil || uses != 2 {
		t.Fatalf("%v: uses asked %d time(s)\n%s", err, uses, stderr)
	}
	if cfg := machineConfig(t); !strings.Contains(cfg, `"custom-agent": "example/vendor/coder-small"`) {
		t.Errorf("going back from the uses removed a route the run did not write:\n%s", cfg)
	}
}

// TestConnectInterruptAtAStepListExits130 (ruthless review of f169b2efe,
// note 1): Ctrl-C at a step's list (here "Which service?", and where the
// key lives) is an interrupt, as at the paste and the model list: exit 130
// with no refusal code. At the first step nothing was written and it says
// so; after a verification stored the key and going back took its block
// back, it says the key stays stored under its name and names abcd ahoy
// credential, as commands/ahoy.md says.
func TestConnectInterruptAtAStepListExits130(t *testing.T) {
	t.Run("at the first step", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		f := atTerminal(t, "sk-wizard-test-key-0123456789", nil)
		fakeConnectSeams(t, nil)
		s := scriptSteps(t, "<interrupt>")
		_, stderr, err, code := runConnect(t, "")
		var ee *exitError
		if code != ask.ExitInterrupted || !errors.As(err, &ee) || ee.ref != refusal.None {
			t.Fatalf("Ctrl-C at the first step: %v (exit %d); want exit 130 with no code\n%s", err, code, stderr)
		}
		if !strings.Contains(err.Error(), "interrupted") || !strings.Contains(err.Error(), "nothing was written") ||
			strings.Join(s.asked, ",") != "kind" || f.reads != 0 || machineConfig(t) != "" {
			t.Errorf("Ctrl-C at the first step: %v, asked %v, %d read(s), config %q", err, s.asked, f.reads, machineConfig(t))
		}
	})
	t.Run("after the block was taken back", func(t *testing.T) {
		hermeticEnv(t)
		t.Chdir(t.TempDir())
		svc := newListingService(t, []string{"vendor/coder-small"}, 200)
		picks := 0
		f := atTerminal(t, "", func(ids []string) (string, error) {
			picks++
			if picks == 1 {
				return ids[0], nil
			}
			return "", ask.ErrBack
		})
		// The key is stored by the verification; ESC at the uses takes the
		// block back, ESC at the model list and at the paste asked again
		// go back to where the key lives, and Ctrl-C there ends the run.
		pastes(t, f, "sk-stays-stored-0123456789", term.ErrBack)
		connectChooseUses = func(*cobra.Command, []string, string, []oracle.Use, []string) ([]string, error) {
			return nil, ask.ErrBack
		}
		s := scriptSteps(t, "abcd", "<interrupt>")
		_, stderr, err, code := runConnect(t, "", "example", "--base-url", svc.base())
		var ee *exitError
		if code != ask.ExitInterrupted || !errors.As(err, &ee) || ee.ref != refusal.None {
			t.Fatalf("Ctrl-C after the block was taken back: %v (exit %d); want exit 130 with no code\n%s", err, code, stderr)
		}
		if got := strings.Join(s.asked, ","); got != "home,home" {
			t.Errorf("asked %s; want where the key lives, then again after going back", got)
		}
		if said := err.Error(); strings.Contains(said, "nothing was written") || !strings.Contains(said, "the key stays stored under example") ||
			!strings.Contains(said, "abcd ahoy credential example") {
			t.Errorf("Ctrl-C after the key was stored says: %s", said)
		}
	})
}
