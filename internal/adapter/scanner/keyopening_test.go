package scanner

import (
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// keyopening_test.go — a base64 run that opens as a private key does. Every run
// is assembled at run time from the structure's opening bytes and filler: nothing
// in this file is, or scans as, a key.

// madeUp is the base64 of the opening bytes head gives in hexadecimal, followed
// by filler up to n bytes.
func madeUp(t *testing.T, enc *base64.Encoding, seed uint64, head string, n int) string {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(head, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < n {
		b = append(b, testsecret.Synthetic(seed, n-len(b))...)
	}
	return enc.EncodeToString(b)
}

const (
	opensRSA     = "30 82 04 a4 02 01 00 02 82 01 01 00"
	opensPKCS8   = "30 82 04 bd 02 01 00 30 0d 06 09 2a 86 48 86 f7 0d 01 01 01"
	opensOpenSSH = "6f 70 65 6e 73 73 68 2d 6b 65 79 2d 76 31 00"
)

func TestKeyMaterialLineReportsARunThatOpensAsAPrivateKey(t *testing.T) {
	for name, head := range map[string]string{
		"PKCS#1":                     opensRSA,
		"PKCS#1 of several primes":   "30 82 04 a4 02 01 01 02 82 01 01 00",
		"the old DSA form":           "30 82 03 4c 02 01 00 02 82 01 81 00",
		"PKCS#8":                     opensPKCS8,
		"PKCS#8 of the second form":  "30 51 02 01 01 30 05 06 03 2b 65 70",
		"PKCS#8 of a short key":      "30 2e 02 01 00 30 05 06 03 2b 65 70 04 22 04 20",
		"PKCS#8 of a curve":          "30 81 87 02 01 01 30 13 06 07 2a 86 48 ce 3d 02 01",
		"PKCS#8 encrypted, PKCS#5":   "30 82 05 2d 30 57 06 09 2a 86 48 86 f7 0d 01 05 0d",
		"PKCS#8 encrypted, PKCS#12":  "30 82 05 0e 30 1c 06 0a 2a 86 48 86 f7 0d 01 0c 01 03",
		"SEC 1":                      "30 77 02 01 01 04 20",
		"SEC 1 with a longer length": "30 81 dc 02 01 01 04 42",
		"OpenSSH":                    opensOpenSSH,
	} {
		run := madeUp(t, base64.StdEncoding, 2612282000, head, 48)
		if got := KeyMaterialLine("a value:\n" + run + "\nand no more\n"); got != 2 {
			t.Errorf("%s: line %d, want 2", name, got)
		}
	}
}

func TestKeyMaterialLineReportsAKeyAnywhereOnALine(t *testing.T) {
	run := madeUp(t, base64.StdEncoding, 2612282100, opensPKCS8, 48)
	urlSafe := madeUp(t, base64.RawURLEncoding, 2612282101, opensPKCS8+" fb ef be ff ff ff", 48)
	if !strings.ContainsAny(urlSafe, "-_") {
		t.Fatal("the URL-safe fixture holds neither of that alphabet's signs")
	}
	for name, line := range map[string]string{
		"after a name":                    "SERVICE_KEY=" + run,
		"in a JSON value":                 `{"key": "` + run + `"},`,
		"in the middle of a sentence":     "it was " + run + " that day",
		"added in a diff":                 "+" + run,
		"removed in a diff":               "-" + run,
		"behind slashes and no blank":     "//" + run,
		"written-out line breaks follow":  `KEY="` + run + `\nAwEH\n"`,
		"written-out line breaks precede": `"notes\n` + run + `"`,
		"a written-out tab precedes":      `"notes\t` + run + `"`,
		"behind a marker with no blank":   "-----" + run,
		"in the URL-safe alphabet":        `"d": "` + urlSafe + `"`,
	} {
		if got := KeyMaterialLine("a value:\n" + line + "\nand no more\n"); got != 2 {
			t.Errorf("%s: line %d, want 2", name, got)
		}
	}
	// The lowest line is given, whichever rule finds it.
	b := madeUpBody(2)
	end := keyMarker("END")
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"a pair below it":           {joinLines([]string{run, "a note"}, b), 1},
		"a pair above it":           {joinLines(b, []string{"a note", run}), 1},
		"material and an end later": {joinLines(b[:1], []string{"a note", run, "a note", end}), 1},
		"material and no end":       {joinLines(b[:1], []string{"a note", run}), 3},
		"directly over a full one":  {joinLines([]string{"a note", run}, b[:1]), 2},
	} {
		if got := KeyMaterialLine(c.text); got != c.want {
			t.Errorf("%s: line %d, want %d", name, got, c.want)
		}
	}
}

// encodedKinds is the labels of the private-key markers, five-dash form.
var encodedKinds = []string{"", "RSA ", "EC ", "DSA ", "OPENSSH ", "ENCRYPTED "}

// blockText is the text of a block of the kind label names, its body made up.
func blockText(label string, seed uint64) string {
	return marker("BEGIN", label) + "\n" + testsecret.Synthetic(seed, 64) + "\n" + marker("END", label) + "\n"
}

func TestKeyMaterialLineReportsAKeyBlockWrittenInBase64(t *testing.T) {
	std := func(text string) string { return base64.StdEncoding.EncodeToString([]byte(text)) }
	private := "PRIVATE" + " KEY"
	key := blockText(private, 2612282400)
	cert := blockText("CERTIFICATE", 2612282401)
	fourDash := "---- BEGIN SSH2 ENCRYPTED " + private + " ----\nComment: a laptop\n"
	cases := map[string]string{
		"a PGP block":              std(blockText("PGP "+private+" BLOCK", 2612282402)),
		"the four-dash form":       std(fourDash),
		"in lower case":            std(strings.ToLower(key)),
		"behind white space":       std("\n\n \t\r\n" + key),
		"behind a byte order mark": std("\ufeff" + key),
		"the marker's line alone":  std(marker("BEGIN", "RSA "+private)),
		"behind a certificate":     std(cert + key),
		"behind two certificates":  std(cert + cert + fourDash),
		"in the URL-safe alphabet": base64.RawURLEncoding.EncodeToString([]byte(key)),
		"after a name":             "key: " + std(key),
		"added in a diff":          "+" + std(key),
	}
	for _, label := range encodedKinds {
		cases["a block of the kind "+label+"key"] = std(blockText(label+private, 2612282403))
	}
	for name, line := range cases {
		if got := KeyMaterialLine("a value:\n" + line + "\nand no more\n"); got != 2 {
			t.Errorf("%s: line %d, want 2", name, got)
		}
	}
	// The key's marker stands wherever the certificate before it ends.
	for n := range 200 {
		line := std(marker("BEGIN", "CERTIFICATE") + "\n" + testsecret.Synthetic(2612282404, 100+n) + "\n" + key)
		if got := KeyMaterialLine(line); got != 1 {
			t.Fatalf("%d bytes of certificate: line %d, want 1", 100+n, got)
		}
	}
}

func TestKeyMaterialLinePassesOtherBlocksWrittenInBase64(t *testing.T) {
	std := func(text string) string { return base64.StdEncoding.EncodeToString([]byte(text)) }
	cert := blockText("CERTIFICATE", 2612282500)
	for name, text := range map[string]string{
		"a certificate":        cert,
		"a public key":         blockText("PUBLIC KEY", 2612282501),
		"an RSA public key":    blockText("RSA PUBLIC KEY", 2612282502),
		"a chain":              cert + cert + cert,
		"notes":                blockText("NOTES", 2612282503),
		"words about a marker": "the file must open with " + marker("BEGIN", "PRIVATE"+" KEY") + " on its own line",
		"an end marker alone":  marker("END", "PRIVATE"+" KEY") + "\nand the rest of the notes",
	} {
		if got := KeyMaterialLine("a value:\n" + std(text) + "\nand no more\n"); got != 0 {
			t.Errorf("%s: line %d, want none", name, got)
		}
	}
}

func TestKeyMaterialLineReadsAnEscapedSlashAsASlash(t *testing.T) {
	escaped := func(s string) string { return strings.ReplaceAll(s, "/", `\/`) }
	run := madeUp(t, base64.StdEncoding, 2612282600, opensRSA+" ff ff ff ff ff ff", 48)
	if !strings.Contains(run[:40], "/") {
		t.Fatal("the fixture holds no slash in its opening")
	}
	b := madeUpBody(2)
	for i := range b {
		b[i] = b[i][:20] + "/" + b[i][21:44] + "/" + b[i][45:]
	}
	for name, text := range map[string]string{
		"in a run that opens as a key": joinLines([]string{"a value:", `"` + escaped(run) + `"`}),
		"in lines of key material":     joinLines([]string{"a value:", `"` + escaped(b[0]) + `",`, `"` + escaped(b[1]) + `",`}),
	} {
		if got := KeyMaterialLine(text); got != 2 {
			t.Errorf("%s: line %d, want 2", name, got)
		}
	}
}

func TestKeyMaterialLineReadsARunBehindAnEscape(t *testing.T) {
	run := madeUp(t, base64.StdEncoding, 2612282700, opensPKCS8, 48)
	for name, before := range map[string]string{
		"a percent escape of a break": "key%0A",
		"a percent escape of a sign":  "key%3d",
		"a written-out unicode sign":  `"key\u003d`,
		"a written-out unicode break": `"note\u000A`,
	} {
		if got := KeyMaterialLine("a value:\n" + before + run + "\n"); got != 2 {
			t.Errorf("%s: line %d, want 2", name, got)
		}
	}
}

func TestKeyMaterialLinePassesWhatOpensOtherwise(t *testing.T) {
	line := func(head string, n int) string { return madeUp(t, base64.StdEncoding, 2612282200, head, n) }
	jwt := madeUp(t, base64.RawURLEncoding, 2612282201, "7b 22 61 6c 67 22 3a", 36) + "." +
		madeUp(t, base64.RawURLEncoding, 2612282202, "7b 22 73 75 62 22 3a", 80) + "." +
		testsecret.Synthetic(2612282203, 43)
	for name, value := range map[string]string{
		"a certificate":               line("30 82 03 77 30 82 02 5f a0 03 02 01 02", 96),
		"a certificate of no version": line("30 82 02 10 30 82 01 79 02 09 00", 96),
		"a certificate request":       line("30 82 02 6d 30 82 01 55 02 01 00 30", 96),
		"a revocation list":           line("30 82 01 c3 30 81 ac 02 01 01 30 0d", 96),
		"a PKCS#7 structure":          line("30 82 05 aa 06 09 2a 86 48 86 f7 0d 01 07 02", 96),
		"parameters":                  line("30 82 01 08 02 82 01 01 00", 96),
		"a prime curve in full":       line("30 81 f7 02 01 01 30 2c 06 07 2a 86 48 ce 3d 01 01 02 21", 96),
		"a binary curve in full":      line("30 81 f7 02 01 01 30 2c 06 07 2a 86 48 ce 3d 01 02 30 21", 96),
		"an RSA public key":           line("30 82 01 22 30 0d 06 09 2a 86 48 86 f7 0d 01 01 01", 96),
		"a curve public key":          line("30 59 30 13 06 07 2a 86 48 ce 3d 02 01", 91),
		"a PKCS#1 public key":         line("30 82 01 0a 02 82 01 01 00", 96),
		"an SSH public key":           "ssh-ed25519 " + line("00 00 00 0b 73 73 68 2d 65 64 32 35 35 31 39", 51) + " a laptop",
		"a small image":               `<img src="data:image/png;base64,` + line("89 50 4e 47 0d 0a 1a 0a 00 00 00 0d 49 48 44 52", 90) + `">`,
		"a JSON web token":            "Authorization: Bearer " + jwt,
		"another version number":      line("30 82 04 a4 02 01 03 30 0d 06 09 2a", 48),
		"no element after it":         line("30 82 04 a4 02 01 00 04 20", 48),
		"an indefinite length":        line("30 80 02 01 00 02 82 01 01 00", 48),
		"a sequence too short":        line("30 05 02 01 00 02 82 01 01 00", 48),
		"an identifier too long":      line("30 82 04 bd 02 01 00 30 03 06 09 2a", 48),
		"a run too short":             line("30 1a 02 01 01 04 15", 28),
		"the magic without its zero":  line("6f 70 65 6e 73 73 68 2d 6b 65 79 2d 76 31 20", 48),
	} {
		if got := KeyMaterialLine("a value:\n" + value + "\nand no more\n"); got != 0 {
			t.Errorf("%s: line %d, want none", name, got)
		}
	}
}
