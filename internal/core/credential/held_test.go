package credential

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
