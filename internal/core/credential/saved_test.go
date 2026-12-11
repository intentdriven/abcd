package credential

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSavedFindsTheKeychainItemALeftoverSetupHolds: a key a setup stored in
// the keychain is found again, with its index entry and with none (the
// configuration removed by hand), and a name the keychain holds nothing for,
// or that another home holds, is not.
func TestSavedFindsTheKeychainItemALeftoverSetupHolds(t *testing.T) {
	home := t.TempDir()
	dir := withFakeKeychain(t, keychainMacOS)
	if _, err := Set(home, "vertex", Choice{Home: HomeKeychain, Value: secretValue}); err != nil {
		t.Fatal(err)
	}
	if v, ok := Saved(home, "vertex"); !ok || v != secretValue {
		t.Errorf("indexed: Saved = %v; want the stored value", ok)
	}
	// An item with no index entry: what a removed configuration leaves.
	if err := os.WriteFile(filepath.Join(dir, "item-leftover"), []byte(secretValue), 0o600); err != nil {
		t.Fatal(err)
	}
	if v, ok := Saved(home, "leftover"); !ok || v != secretValue {
		t.Errorf("unindexed item: Saved = %v; want the item's value", ok)
	}
	if _, ok := Saved(home, "absent"); ok {
		t.Error("absent: Saved found a value the keychain does not hold")
	}
	if _, err := Set(home, "filed", Choice{Home: HomeABCD, Value: "abcd-" + secretValue}); err != nil {
		t.Fatal(err)
	}
	if _, ok := Saved(home, "filed"); ok {
		t.Error("abcd home: Saved took a value another home holds")
	}
}
