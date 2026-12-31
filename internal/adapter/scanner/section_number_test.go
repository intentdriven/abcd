package scanner

import "testing"

// A four-part dotted number is read as a section number only where the text
// marks it as one, with a section word or sign directly before it.
func TestMarkedSectionNumberIsNotAnAddress(t *testing.T) {
	quad := func(text string) int {
		n := 0
		for _, f := range ScanText(text, Identity{}, NetworkPatterns(), nil, "x.md") {
			if f.Kind == kindNetIPv4 {
				n++
			}
		}
		return n
	}
	for _, text := range []string{
		"see section 2.2.23.2 of the specification",
		"Section 2.2.23.2 says so",
		"see § 2.2.23.2 and §2.2.24.2",
		"see §§ 2.2.23.2",
		"subsection 2.2.23.2",
		"(sections 2.2.23.2)",
		"see section 2.2.23.2.",
		"(see section 2.2.23.2).",
		"section 2.2.23.2, then",
		"\"section 2.2.23.2\"", // abcd-lint:allow
	} {
		if n := quad(text); n != 0 {
			t.Errorf("%q: %d address finding(s), want none", text, n)
		}
	}
	for _, text := range []string{
		"[MS-SMB2] 2.2.23.2",                          // abcd-lint:allow
		"section 2.2.23.2 and 2.2.24.2",               // abcd-lint:allow
		"the host 10.1.2.3 answered",                  // abcd-lint:allow
		"intersection 10.1.2.3",                       // abcd-lint:allow
		"section: 10.1.2.3",                           // abcd-lint:allow
		"section=10.1.2.3",                            // abcd-lint:allow
		"Section\n10.1.2.3",                           // abcd-lint:allow
		"server_address 10.1.2.3",                     // abcd-lint:allow
		"in the network section 192.168.1.44 answers", // abcd-lint:allow
		"see section 10.1.2.3:8080",                   // abcd-lint:allow
		"after 30 sec. 10.1.2.3 is down",              // abcd-lint:allow
		"section 10.1.2.3/24",                         // abcd-lint:allow
		"section 10.1.2.3.8080",                       // abcd-lint:allow
		"sect. 2.2.23.2/next",                         // abcd-lint:allow
	} {
		if n := quad(text); n != 1 {
			t.Errorf("%q: %d address finding(s), want one", text, n)
		}
	}
}
