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

// TestReplaceWritesOverOnlyWhenAsked: a different value for a name the
// keychain holds is refused, as abcd never replaces a stored secret, unless
// the Choice says Replace (the person's yes at their terminal); then the new
// value is kept, for an indexed item and for a leftover one alike. Replace
// changes nothing for the abcd home.
func TestReplaceWritesOverOnlyWhenAsked(t *testing.T) {
	home := t.TempDir()
	dir := withFakeKeychain(t, keychainMacOS)
	if _, err := Set(home, "vertex", Choice{Home: HomeKeychain, Value: "old-" + secretValue}); err != nil {
		t.Fatal(err)
	}
	if _, err := Set(home, "vertex", Choice{Home: HomeKeychain, Value: "new-" + secretValue}); err == nil {
		t.Fatal("a different value replaced the item unasked")
	}
	if changed, err := Set(home, "vertex", Choice{Home: HomeKeychain, Value: "new-" + secretValue, Replace: true}); err != nil || !changed {
		t.Fatalf("Replace: %v, %v; want the item replaced", changed, err)
	}
	if v, _ := Saved(home, "vertex"); v != "new-"+secretValue {
		t.Error("the item does not hold the replacing value")
	}
	if err := os.WriteFile(filepath.Join(dir, "item-leftover"), []byte("old-"+secretValue), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Set(home, "leftover", Choice{Home: HomeKeychain, Value: "new-" + secretValue}); err == nil {
		t.Fatal("a leftover item was replaced unasked")
	}
	if _, err := Set(home, "leftover", Choice{Home: HomeKeychain, Value: "new-" + secretValue, Replace: true}); err != nil {
		t.Fatalf("Replace over a leftover item: %v", err)
	}
	if v, _ := Saved(home, "leftover"); v != "new-"+secretValue {
		t.Error("the leftover item does not hold the replacing value")
	}
	if _, err := Set(home, "filed", Choice{Home: HomeABCD, Value: "a-" + secretValue}); err != nil {
		t.Fatal(err)
	}
	if _, err := Set(home, "filed", Choice{Home: HomeABCD, Value: "b-" + secretValue, Replace: true}); err == nil {
		t.Error("Replace replaced a value in the abcd home")
	}
}
