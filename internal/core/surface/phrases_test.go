package surface

import (
	"testing"
	"unicode/utf8"
)

// TestPhrasesKeepWithinTheCap holds every help phrase to PhraseCap columns, so
// a listing row keeps to the CLI output style's 52 (iss-2612071542595793), and
// to one line with no sentence form: the sentence is the long text's.
func TestPhrasesKeepWithinTheCap(t *testing.T) {
	if len(PhrasePathsForTest()) == 0 {
		t.Fatal("the manifest declares no help phrase; the check would pass vacuously")
	}
	for _, path := range PhrasePathsForTest() {
		p, _ := PhraseFor(path)
		if n := utf8.RuneCountInString(p); n == 0 || n > PhraseCap {
			t.Errorf("%s: the help phrase %q runs to %d characters, want 1 to %d", path, p, n, PhraseCap)
		}
		if s, ok := SentenceFor(path); ok && s == p {
			t.Errorf("%s: the help phrase is the whole sentence", path)
		}
	}
}
