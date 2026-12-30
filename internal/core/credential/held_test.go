package credential

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// Held answers whether a home holds a name without handing its value back, and
// asks a keychain without the secret ever coming to abcd.
func TestHeldSaysOnlyWhetherAKeyIsThere(t *testing.T) {
	t.Run("the abcd home", func(t *testing.T) {
		home := t.TempDir()
		if err := Held(home, "work-gemini"); !errors.Is(err, ErrNotSet) {
			t.Fatalf("with nothing stored: %v, want ErrNotSet", err)
		}
		if _, err := SetMachine(home, "work-gemini", "value-of-a-test"); err != nil {
			t.Fatal(err)
		}
		if err := Held(home, "work-gemini"); err != nil {
			t.Fatalf("with a key stored: %v", err)
		}
	})
	for _, kind := range []string{keychainMacOS, keychainSecretService} {
		t.Run(kind, func(t *testing.T) {
			dir := withFakeKeychain(t, kind)
			home := t.TempDir()
			if _, err := Set(home, "work-gemini", Choice{Home: HomeKeychain, Value: "value-of-a-test"}); err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(dir, "argv.log")
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}
			if err := Held(home, "work-gemini"); err != nil {
				t.Fatalf("with an item held: %v", err)
			}
			asked, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(" "+strings.ReplaceAll(string(asked), "\n", " "), " -w ") {
				t.Errorf("the keychain was asked for the secret: %s", asked)
			}
			if err := os.Remove(filepath.Join(dir, "item-work-gemini")); err != nil {
				t.Fatal(err)
			}
			if err := Held(home, "work-gemini"); !errors.Is(err, ErrNotSet) {
				t.Fatalf("with the item gone: %v, want ErrNotSet", err)
			}
		})
	}
}

// Remedy tells the three causes apart, so a locked keychain or a name in two
// homes is not answered with "store it".
func TestRemedyFitsWhyTheKeyIsNotHeld(t *testing.T) {
	said := func(t *testing.T, home string, want string) {
		t.Helper()
		err := Held(home, "work-gemini")
		if err == nil {
			t.Fatal("premise: the key is held")
		}
		if got := Remedy("work-gemini", err); !strings.Contains(got, want) {
			t.Errorf("for %v the remedy is %q, want %q in it", err, got, want)
		}
	}
	t.Run("not set", func(t *testing.T) {
		said(t, t.TempDir(), "abcd ahoy credential work-gemini")
	})
	t.Run("a locked keychain", func(t *testing.T) {
		withFakeKeychain(t, keychainMacOS)
		home := t.TempDir()
		if _, err := Set(home, "work-gemini", Choice{Home: HomeKeychain, Value: "value-of-a-test"}); err != nil {
			t.Fatal(err)
		}
		locateKeychain = func() (keychainTool, error) { return keychainTool{kind: keychainMacOS, path: "/usr/bin/false"}, nil }
		said(t, home, "unlock the keychain")
	})
	t.Run("two homes", func(t *testing.T) {
		home := t.TempDir()
		if _, err := SetMachine(home, "work-gemini", "value-of-a-test"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abcdhome.Path(home, IndexFileName), []byte(`{"work-gemini":{"home":"keychain"}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		said(t, home, "one of the two homes")
	})
}
