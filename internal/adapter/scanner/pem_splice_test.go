package scanner

import (
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

// pem_splice_test.go — where the lines of a private key block are replaced.
// Markers are assembled from halves at run time and every body is a repeated
// pattern, so nothing in this file is, or scans as, a private key.

// pemKeyFixture is the two markers, two full body lines and a short last one.
func pemKeyFixture() (begin, end, wide, other, short string) {
	begin = "-----BEGIN " + "RSA PRIVATE KEY-----"
	end = "-----END " + "RSA PRIVATE KEY-----"
	wide = strings.Repeat("Qq7Z", 16)
	other = strings.Repeat("Rr3+", 16)
	short = "Zz9="
	return
}

// pemPatterns is the bundled private-key pattern alone, for a test that scans
// many texts.
func pemPatterns() []Pattern {
	var out []Pattern
	for _, p := range DefaultPatterns() {
		if p.Kind == kindPEMPrivateKey {
			out = append(out, p)
		}
	}
	return out
}

// redactKeys redacts the private keys of text.
func redactKeys(text string) string {
	out, _ := Redact(text, ScanText(text, Identity{}, pemPatterns(), DefaultIdentitySeverities(), "t"))
	return out
}

// Two headers can share one block, as when an armour header's value mentions a
// marker. Whatever follows the block keeps its place and its text.
func TestPEMHeaderInsideABlockBelongsToIt(t *testing.T) {
	begin, end, wide, other, _ := pemKeyFixture()
	block := []string{begin, "Comment: " + begin, wide, other, end}
	var after []string
	for i := range 20 {
		after = append(after, "after "+strconv.Itoa(i))
	}
	for name, tail := range map[string][]string{"nothing below": nil, "lines below": after} {
		t.Run(name, func(t *testing.T) {
			out := redactKeys(strings.Join(append(append([]string(nil), block...), tail...), "\n"))
			got := strings.Split(out, "\n")
			if len(got) != 2+len(tail) || got[1] != pemBodyPlaceholder(4) {
				t.Fatalf("got %d lines, want the header, the placeholder and %d more:\n%s", len(got), len(tail), out)
			}
			for i, line := range tail {
				if got[2+i] != line {
					t.Errorf("line %d below the block is %q, want %q", i+1, got[2+i], line)
				}
			}
		})
	}
}

// Thousands of random arrangements of marker lines, headers that mention a
// marker, body, prose and empty lines are each redacted; whatever no block
// claims has to keep its place, verbatim except where a finding sits on it.
func TestPEMMadeUpTextsKeepEveryLineOutsideABlock(t *testing.T) {
	begin, end, wide, other, short := pemKeyFixture()
	pieces := []string{
		begin, end, end + begin, "  " + begin, "# " + begin, "the fixture names " + begin + " here",
		"Comment: " + begin, "Comment: " + begin + ` \`, "Comment: " + end, "Version: 2",
		wide, other, short, "=Qq7Z", "a line of words.", "another, longer line of prose", "", "```",
	}
	patterns := pemPatterns()
	seed := rand.New(rand.NewPCG(2612, 1226))
	for n := range 3000 {
		lines := make([]string, 2+seed.IntN(14))
		for i := range lines {
			lines[i] = pieces[seed.IntN(len(pieces))]
		}
		text := strings.Join(lines, "\n")
		findings := ScanText(text, Identity{}, patterns, DefaultIdentitySeverities(), "t")
		found, taken := map[int]bool{}, map[int]bool{}
		for _, f := range findings {
			found[f.Line-1] = true
			if !pemEndRe.MatchString(f.Matched) {
				for j := f.Line; j < pemReaches(lines, []int{f.Line - 1})[0]; j++ {
					taken[j] = true
				}
			}
		}
		out, _ := Redact(text, findings)
		got := strings.Split(out, "\n")
		at, replaced := 0, 0
		for i := 0; i < len(lines); i++ {
			if taken[i] {
				for at < len(got) {
					count, ok := strings.CutPrefix(got[at], "[redacted-pem-body: ")
					if !ok {
						break
					}
					k, _ := strconv.Atoi(strings.TrimSuffix(count, " lines]"))
					replaced += k
					at++
				}
				continue
			}
			if at >= len(got) || (!found[i] && got[at] != lines[i]) {
				t.Fatalf("text %d: line %d is out of place:\n%s\n--- redacted ---\n%s", n, i+1, text, out)
			}
			at++
		}
		if at != len(got) || replaced != len(taken) {
			t.Fatalf("text %d: %d of %d lines read, %d replaced for %d taken:\n%s\n--- redacted ---\n%s",
				n, at, len(got), replaced, len(taken), text, out)
		}
	}
}
