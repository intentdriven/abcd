package capture

import (
	"context"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// Secrets gives as Key the lowest line of a text that holds what looks like part
// of a private key: the lower of the line of a marker the scanner reports and the
// line of the key material. Markers are
// assembled at run time and every body is synthetic.
func TestSecretsGivesTheLineOfPartOfAKey(t *testing.T) {
	red, err := NewTextRedactor(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	body := testsecret.Synthetic(2612281200, 64) + "\n" + testsecret.Synthetic(2612281201, 64) + "\n"
	begin := "-----BEGIN " + "PRIVATE KEY-----"
	end := "-----END " + "PRIVATE KEY-----"
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"no opening marker":            {"notes\n" + body + end + "\n", 2},
		"no marker at all":             {"notes\n" + body, 2},
		"one line and a shorter one":   {"notes\n" + strings.SplitAfter(body, "\n")[0] + "AwEH\n", 2},
		"behind a comment sign":        {"notes\n# " + strings.ReplaceAll(strings.TrimSuffix(body, "\n"), "\n", "\n# ") + "\n", 2},
		"material below a marker line": {"it opens with " + begin + " always\n\n" + body, 1},
		"material above a marker line": {"notes\n" + body + "\nit opens with " + begin + " always\n", 2},
		"one long line alone":          {"notes\n" + strings.SplitAfter(body, "\n")[0], 0},
	} {
		s, err := red.Secrets(c.text)
		if err != nil {
			t.Fatal(err)
		}
		if s.Key != c.want {
			t.Errorf("%s: Key = %d, want %d", name, s.Key, c.want)
		}
	}
}
