package credential

import "path/filepath"

// probeAccount is the account every ProbeItem stands under.
const probeAccount = "abcd-probe"

// ProbeItem is a keychain item a sandbox probe makes for itself, holding a
// word the probe made, to show that a confined program is kept from the
// keychain. It holds no credential and Resolve never reads it. Its account is
// fixed here, so it names the probe's own items and no other. Its command lines
// are spelt here and nowhere else; the runner's Codex probe is the one other
// package that starts the security program with them.
type ProbeItem struct {
	Service, Keychain string
}

// keychain is the keychain's file, always handed over as a path.
func (p ProbeItem) keychain() string { return filepath.Join("/", p.Keychain) }

// Add is the security program's words that make the item, holding word.
func (p ProbeItem) Add(word string) []string {
	return []string{"add-generic-password", "-a", probeAccount, "-s", p.Service, "-w", word, p.keychain()}
}

// Find is the security program's words that print the item's word.
func (p ProbeItem) Find() []string {
	return []string{"find-generic-password", "-a", probeAccount, "-s", p.Service, "-w", p.keychain()}
}

// Delete is the security program's words that remove the item.
func (p ProbeItem) Delete() []string {
	return []string{"delete-generic-password", "-a", probeAccount, "-s", p.Service, p.keychain()}
}
