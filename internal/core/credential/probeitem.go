package credential

// ProbeItem is a keychain item a sandbox probe makes for itself, holding a
// word the probe made, to show that a confined program is kept from the
// keychain. It holds no credential and Resolve never reads it. Its command
// lines stand here because no other package runs a keychain command.
type ProbeItem struct {
	Account, Service, Keychain string
}

// Add is the security program's words that make the item, holding word.
func (p ProbeItem) Add(word string) []string {
	return []string{"add-generic-password", "-a", p.Account, "-s", p.Service, "-w", word, p.Keychain}
}

// Find is the security program's words that print the item's word.
func (p ProbeItem) Find() []string {
	return []string{"find-generic-password", "-a", p.Account, "-s", p.Service, "-w", p.Keychain}
}

// Delete is the security program's words that remove the item.
func (p ProbeItem) Delete() []string {
	return []string{"delete-generic-password", "-a", p.Account, "-s", p.Service, p.Keychain}
}
