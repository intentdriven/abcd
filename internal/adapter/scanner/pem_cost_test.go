package scanner

import (
	"strings"
	"testing"
)

// pem_cost_test.go — the search for armour markers, and for key material
// between them, grows in proportion to the text. It counts what the scan meter
// is charged for the two, not time, so it asserts the same under the race
// detector.

// pemDoublingBar is the most that doubling a text may multiply that count: two,
// with room for what does not scale.
const pemDoublingBar = 2.5

func TestPEMBlockWorkIsLinear(t *testing.T) {
	begin, end, wide, _, _ := pemKeyFixture()
	named := "the fixture names " + begin + " here"
	words := func(n int) string { return strings.Repeat("word ", n) }
	// Each of these puts hundreds of brief mentions of the opening ahead of a
	// single oversized tail that begins or ends with a marker, once with real
	// line breaks and once with written ones.
	long := func(line func(n int) string, br string) func(n int) string {
		return func(n int) string { return strings.Repeat("see "+begin+br, n) + line(n) }
	}
	tails := map[string]func(n int) string{
		"a closing marker after words":      func(n int) string { return words(n) + end },
		"a closing marker before a comment": func(n int) string { return end + "  # " + words(n) },
		"an opening marker after words":     func(n int) string { return words(n) + begin },
		"an opening marker before words":    func(n int) string { return begin + " " + words(n) },
	}
	shapes := map[string]func(n int) string{
		"openings over lines sharing a closing line": func(n int) string {
			return strings.Repeat(named+"\n", n) + words(n) + end
		},
		"markers on one line": func(n int) string {
			return strings.Repeat(begin+" x ", n) + wide + " " + end
		},
		"markers on one line and no closing one": func(n int) string {
			return strings.Repeat(begin+" x ", n) + strings.Repeat(wide+" ", n)
		},
		"closing markers on one line under one opening": func(n int) string {
			return begin + " " + strings.Repeat(end+" x ", n) + wide
		},
		"comments naming the opening inside one body": func(n int) string {
			return begin + "\n" + strings.Repeat("    # see "+begin+"\n    "+wide+"\n", n) + end
		},
		"openings in header values that run on": func(n int) string {
			return strings.Repeat("Comment: "+begin+" \\\n", n) + wide
		},
		"bare openings over a long run of blanks": func(n int) string {
			return strings.Repeat(begin+"\n", n) + strings.Repeat("\n", n) + words(n) + end
		},
		"one opening over a long body and a note": func(n int) string {
			return begin + "\n" + strings.Repeat(wide+"\n", n) + "a note\n" + end
		},
	}
	for name, tail := range tails {
		shapes["short lines, then "+name] = long(tail, "\n")
		shapes["one line of short pieces, then "+name] = long(tail, `\n`)
	}
	// work is the sum the two searches tally under stagePEM while text is
	// scanned and redacted.
	work := func(text string) int {
		total := 0
		scanMeter.tally = func(stage string, n int) {
			if stage == stagePEM {
				total += n
			}
		}
		defer func() { scanMeter.tally = nil }()
		findings := ScanText(text, Identity{}, pemPatterns(), DefaultIdentitySeverities(), "t")
		Redact(text, findings)
		return total
	}
	for name, build := range shapes {
		t.Run(name, func(t *testing.T) {
			small, large := build(200), build(400)
			lo, hi := work(small), work(large)
			if lo == 0 {
				t.Fatal("the shape charged nothing; it pins nothing")
			}
			if growth := float64(hi) / float64(lo); growth > pemDoublingBar {
				t.Errorf("doubling the text (%d -> %d bytes) took the charge %d -> %d (%.1fx), want at most %.1fx",
					len(small), len(large), lo, hi, growth, pemDoublingBar)
			}
		})
	}
}

// The line a text holding part of a key is reported at is found in one walk of
// the text, and one more for the whole blocks of other kinds.
func TestKeyMaterialLineWorkIsLinear(t *testing.T) {
	begin, end, wide, _, _ := pemKeyFixture()
	cert := "-----BEGIN " + "CERTIFICATE-----"
	certEnd := "-----END " + "CERTIFICATE-----"
	shapes := map[string]func(n int) string{
		"openings of another kind":     func(n int) string { return strings.Repeat(cert+"\n", n) + wide },
		"one opening over a long body": func(n int) string { return cert + "\n" + strings.Repeat(wide+"\n", n) },
		"whole blocks": func(n int) string {
			return strings.Repeat(cert+"\n"+wide+"\n"+certEnd+"\n", n)
		},
		"body lines and no marker":         func(n int) string { return strings.Repeat(wide+"\n", n) },
		"closing markers under one body":   func(n int) string { return wide + "\n" + strings.Repeat(end+"\n", n) },
		"markers and runs on one line":     func(n int) string { return strings.Repeat(begin+" x "+wide+" "+end, n) },
		"closing markers and then one run": func(n int) string { return strings.Repeat(end+" x ", n) + wide },
		"openings written after code":      func(n int) string { return strings.Repeat(`x = "`+cert+"\n", n) + wide },
		"long lines each with a short one": func(n int) string { return strings.Repeat(wide+"\nAwEH\n\n", n) },
		"lines behind comment signs":       func(n int) string { return strings.Repeat("// "+wide+"\n", n) },
		"many openings on one line":        func(n int) string { return strings.Repeat("-M", 20*n) },
		// "LS0tLS1CRUdJTiBD" is how "-----BEGIN C" is written in base64.
		"blocks in base64 in one run": func(n int) string { return strings.Repeat("/LS0tLS1CRUdJTiBD"+wide, n) },
		// What a run decodes to is searched as the run is read.
		"a long run that decodes to words": func(n int) string {
			return toBase64(strings.Repeat("words and more of them, ", 10*n))
		},
		"a long run that decodes to dashes": func(n int) string {
			return toBase64(strings.Repeat("---- and ", 10*n))
		},
		"many short runs on one line":  func(n int) string { return strings.Repeat("QUJD.", 20*n) },
		"many short runs on lines":     func(n int) string { return strings.Repeat("QUJD=\n", 20*n) },
		"a run over framed lines":      func(n int) string { return strings.Repeat("> "+wide[:20]+"\n", 5*n) },
		"a run with written breaks":    func(n int) string { return strings.Repeat(wide[:20]+`\n`, 5*n) },
		"many short cells on one line": func(n int) string { return strings.Repeat("ab,", 50*n) },
		"digits only":                  func(n int) string { return strings.Repeat("0123456789", 15*n) },
	}
	work := func(text string) int {
		total := 0
		scanMeter.tally = func(stage string, n int) {
			if stage == stagePEM {
				total += n
			}
		}
		defer func() { scanMeter.tally = nil }()
		KeyMaterialLine(text)
		return total
	}
	for name, build := range shapes {
		t.Run(name, func(t *testing.T) {
			small, large := build(200), build(400)
			lo, hi := work(small), work(large)
			if lo == 0 {
				t.Fatal("the shape charged nothing; it pins nothing")
			}
			if growth := float64(hi) / float64(lo); growth > pemDoublingBar {
				t.Errorf("doubling the text (%d -> %d bytes) took the charge %d -> %d (%.1fx), want at most %.1fx",
					len(small), len(large), lo, hi, growth, pemDoublingBar)
			}
		})
	}
}

// The loop that marks the lines of a whole block is counted: two texts of one
// size, alike but for the kind the closing marker names, differ in the count by
// the lines marked.
func TestKeyMaterialLineCountsTheLinesItMarks(t *testing.T) {
	const lines = 100
	_, _, wide, _, _ := pemKeyFixture()
	work := func(last string) int {
		total := 0
		scanMeter.tally = func(stage string, n int) {
			if stage == stagePEM {
				total += n
			}
		}
		defer func() { scanMeter.tally = nil }()
		text := []string{"-----BEGIN " + "CERTIFICATE-----"}
		for range lines {
			text = append(text, wide)
		}
		publicBlockLines(append(text, last))
		return total
	}
	whole, unclosed := work("-----END "+"CERTIFICATE-----"), work("-----END "+"CERTIFICATF-----")
	if whole-unclosed != lines {
		t.Errorf("a whole block of %d lines is charged %d and an unclosed one %d, want %d between them", lines, whole, unclosed, lines)
	}
}
