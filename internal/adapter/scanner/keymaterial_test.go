package scanner

import (
	"os"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// keymaterial_test.go — the line a text holding part of a private key is
// reported at. Every marker is assembled from halves at run time and every body
// is synthetic: nothing in this file is, or scans as, a private key.

// madeUpBody is n lines shaped like the body of a key.
func madeUpBody(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = testsecret.Synthetic(2612281000+uint64(i), 64)
	}
	return out
}

// marker is the BEGIN or END line of a block of the kind label names.
func marker(edge, label string) string { return "-----" + edge + " " + label + "-----" }

func keyMarker(edge string) string { return marker(edge, "PRIVATE"+" KEY") }

func framed(prefix string, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = prefix + l
	}
	return out
}

func joinLines(groups ...[]string) string {
	var all []string
	for _, g := range groups {
		all = append(all, g...)
	}
	return strings.Join(all, "\n") + "\n"
}

func TestKeyMaterialLineReportsPartOfAKey(t *testing.T) {
	b := madeUpBody(3)
	begin, end := keyMarker("BEGIN"), keyMarker("END")
	short := []string{testsecret.Synthetic(2612281100, 12) + "="}
	prose := []string{"notes on setup", "more notes"}
	cert := []string{marker("BEGIN", "CERTIFICATE")}
	certEnd := []string{marker("END", "CERTIFICATE")}
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"no opening marker":                {joinLines(prose, b, []string{end}), 3},
		"one body line and a closing line": {joinLines(prose, b[:1], []string{end}), 3},
		"lines between body and end":       {joinLines(prose, b[:1], []string{"a note", "", "another"}, []string{end}), 3},
		"body and end on one line":         {joinLines(prose, []string{b[0] + `\n` + end}), 3},
		"a note between header and body":   {joinLines([]string{begin, "a note"}, b), 3},
		"no marker at all":                 {joinLines(prose, b[:2]), 3},
		"a short last line":                {joinLines(prose, b[:2], short, prose), 3},
		"a short last line and an end":     {joinLines(prose, b[:2], short, []string{end}), 3},
		"windows line ends":                {strings.ReplaceAll(joinLines(prose, b), "\n", "\r\n"), 3},
		"quoted":                           {joinLines(prose, framed("> > ", b)), 3},
		"indented":                         {joinLines(prose, framed("\t    ", b)), 3},
		"numbered":                         {joinLines(prose, []string{"  41 | " + b[0], "  42 | " + b[1]}), 3},
		"log lines":                        {joinLines(prose, framed("2026-12-28T10:11:12Z INFO ", b)), 3},
		"array elements":                   {joinLines(prose, []string{`  "` + b[0] + `",`, `  "` + b[1] + `",`}), 3},
		"a diff hunk from mid block": {joinLines([]string{"@@ -40,6 +40,6 @@"},
			framed(" ", b[:1]), framed("-", b[1:2]), framed("+", b[2:])), 2},
		"an end in a diff hunk":           {joinLines([]string{"@@ -40,2 +40,2 @@"}, framed("-", b[:1]), []string{" " + end}), 2},
		"markers of two kinds":            {joinLines(cert, b, []string{marker("END", "PUBLIC KEY")}), 2},
		"an unclosed certificate":         {joinLines(cert, b), 2},
		"an unopened certificate":         {joinLines(b, certEnd), 1},
		"prose inside a certificate":      {joinLines(cert, []string{"see below"}, b, certEnd), 3},
		"a block of an unnamed kind":      {joinLines([]string{marker("BEGIN", "NOTES")}, b, []string{marker("END", "NOTES")}), 2},
		"lines after a whole certificate": {joinLines(cert, b, certEnd, b), 6},
		"the lowest of two stretches":     {joinLines(b[:1], prose, b, []string{end}), 1},
		"the lowest of two pairs":         {joinLines(prose, b[:2], prose, b[:2]), 3},
		"a small curve key's body":        {joinLines(prose, b[:1], []string{"AwEH"}), 3},
		"a full line and its last":        {joinLines(prose, b[:1], short, prose), 3},
		"a padded last line in a diff": {joinLines([]string{"@@ -1,2 +1,2 @@"},
			framed("+", b[:1]), []string{"+AQ=="}), 2},
		"a numbered short last line":      {joinLines(prose, []string{"  41 | " + b[0], "  42 | AwEH"}), 3},
		"behind hashes":                   {joinLines(prose, framed("# ", b)), 3},
		"behind a hash and no blank":      {joinLines(prose, framed("#", b)), 3},
		"behind slashes":                  {joinLines(prose, framed("\t// ", b)), 3},
		"behind stars":                    {joinLines(prose, framed(" * ", b)), 3},
		"behind dashes":                   {joinLines(prose, framed("-- ", b)), 3},
		"behind semicolons":               {joinLines(prose, framed(";; ", b)), 3},
		"behind three slashes":            {joinLines(prose, framed("/// ", b)), 3},
		"behind a module comment":         {joinLines(prose, framed("//! ", b)), 3},
		"behind slash and star":           {joinLines(prose, framed("/* ", b)), 3},
		"between slash and star":          {joinLines(prose, []string{"/* " + b[0] + " */", "/* " + b[1] + " */"}), 3},
		"behind slash and two stars":      {joinLines(prose, framed("/** ", b)), 3},
		"behind percent signs":            {joinLines(prose, framed("% ", b)), 3},
		"behind a log prefix and slashes": {joinLines(prose, framed("2026-12-28T10:11:12Z INFO // ", b)), 3},
		"behind bangs":                    {joinLines(prose, framed("! ", b)), 3},
		"behind a markup comment":         {joinLines(prose, []string{"<!-- " + b[0] + " -->", "<!-- " + b[1] + " -->"}), 3},
		"its last behind a bang":          {joinLines(prose, framed("! ", b[:1]), []string{"! AwEH"}), 3},
		"before trailing comments":        {joinLines(prose, []string{b[0] + "  // one", b[1] + "  # two"}), 3},
		"commented, with its last":        {joinLines(prose, framed("// ", b[:1]), []string{"// AwEH"}), 3},
		"source markers of two kinds": {joinLines([]string{"const ca = `" + marker("BEGIN", "CERTIFICATE")}, b,
			[]string{marker("END", "PUBLIC KEY") + "`"}), 2},
		"code inside a source certificate": {joinLines([]string{`ca: "` + marker("BEGIN", "CERTIFICATE")},
			[]string{"return nil, err"}, b, []string{marker("END", "CERTIFICATE") + `"`}), 3},
	} {
		if got := KeyMaterialLine(c.text); got != c.want {
			t.Errorf("%s: line %d, want %d", name, got, c.want)
		}
	}
}

// A provenance file holds lists of digests in base64, one to a line, which by
// their bytes cannot be told from the body of a key: it is refused.
func TestKeyMaterialLineRefusesAProvenanceFile(t *testing.T) {
	data, err := os.ReadFile("../../core/update/testdata/provenance/abcd-v0.13.4-site.attestations.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := KeyMaterialLine(string(data)); got == 0 {
		t.Error("the provenance file is passed")
	}
}

// A whole certificate or public key written into source code, behind the code
// that opens its string and before the code that closes it.
func TestKeyMaterialLinePassesAWholeBlockInSource(t *testing.T) {
	b := madeUpBody(3)
	body := append(append([]string(nil), b...), testsecret.Synthetic(2612281102, 20)+"==")
	for _, label := range []string{"CERTIFICATE", "PUBLIC KEY"} {
		begin, end := marker("BEGIN", label), marker("END", label)
		source := func(before, after string) string {
			return joinLines([]string{before + begin}, body, []string{end + after})
		}
		joinedStrings := []string{`ca := "` + begin + `\n" +`}
		for _, l := range body {
			joinedStrings = append(joinedStrings, "\t\""+l+`\n" +`)
		}
		for name, text := range map[string]string{
			"a raw string":             source("const ca = `", "`"),
			"a byte slice":             source("var ca = []byte(`", "`)"),
			"a shell variable":         source(`CA_CERT="`, `"`),
			"a triple-quoted string":   source(`CERT = """`, `"""`),
			"a mapping value":          source(`ca: "`, `"`),
			"a list in brackets":       source("certs = [`", "`];"),
			"braces and a comment":     source("certs := []string{`", "`} // the root"),
			"strings joined by lines":  joinLines(joinedStrings, []string{"\t\"" + end + `\n"`}),
			"a commented block":        joinLines(framed("// ", append(append([]string{begin}, body...), end))),
			"a raw string with hashes": source(`let ca = r#"`, `"#;`),
			"a string trimmed":         source(`let ca = "`, `".trim();`),
			"an indented block":        source(`val ca = """`, `""".trimIndent()`),
			"a string encoded":         source(`ca = """`, `""".encode()`),
			"a markup comment":         joinLines([]string{"<!--", begin}, body, []string{end, "-->"}),
			"comments line by line":    joinLines([]string{"/* " + begin + " */"}, body, []string{"/* " + end + " */"}),
		} {
			if got := KeyMaterialLine(text); got != 0 {
				t.Errorf("%s, %s: line %d, want none", label, name, got)
			}
		}
	}
}

func TestKeyMaterialLinePassesWhatIsNotAKey(t *testing.T) {
	b := madeUpBody(3)
	whole := func(label string) []string {
		return []string{marker("BEGIN", label), b[0], b[1], b[2],
			testsecret.Synthetic(2612281101, 20) + "==", marker("END", label)}
	}
	digest := func(seed uint64) string { return testsecret.SyntheticHex(seed, 64) }
	// link is a comment that names a commit by its address.
	link := func(frame string, seed uint64) string {
		return frame + "https://example.org/Acme/widgets/commit/" + testsecret.SyntheticHex(seed, 40)
	}
	sri := func(seed uint64) string { return "sha512-" + testsecret.Synthetic(seed, 86) + "==" }
	for name, text := range map[string]string{
		"a whole certificate":   joinLines(whole("CERTIFICATE")),
		"a certificate request": joinLines(whole("NEW CERTIFICATE REQUEST")),
		"a whole public key":    joinLines(whole("PUBLIC KEY")),
		"a whole signature":     joinLines(whole("SSH SIGNATURE")),
		"a whole message":       joinLines(whole("PGP MESSAGE")),
		"a four-dash public key": joinLines([]string{"---- BEGIN SSH2 " + "PUBLIC KEY ----", `Comment: "a laptop"`}, b,
			[]string{"---- END SSH2 " + "PUBLIC KEY ----"}),
		"a quoted certificate":    joinLines(framed("> ", whole("CERTIFICATE"))),
		"a certificate in a diff": joinLines(framed("+", whole("CERTIFICATE"))),
		"a certificate with indented comments": joinLines([]string{marker("BEGIN", "CERTIFICATE"), b[0],
			"  // renewed every year", "  # and kept here", b[1], marker("END", "CERTIFICATE")}),
		"a whole revocation list":    joinLines(whole("X509 CRL")),
		"a whole PKCS7 block":        joinLines(whole("PKCS7")),
		"a whole CMS block":          joinLines(whole("CMS")),
		"whole DH parameters":        joinLines(whole("DH PARAMETERS")),
		"whole EC parameters":        joinLines(whole("EC PARAMETERS")),
		"a whole age file":           joinLines(whole("AGE ENCRYPTED FILE")),
		"a number under a full line": joinLines([]string{"a value:", b[0], "1234567", "and so on"}),
		"a numbered row under it":    joinLines([]string{"a value:", b[0], "  42 | 123456"}),
		"a row of signs under it":    joinLines([]string{"a value:", b[0], "========", "and so on"}),
		"a row of slashes under it":  joinLines([]string{"a value:", b[0], "////////"}),
		"a conflict middle under it": joinLines([]string{"<<<<<<< HEAD", b[0], "=======", b[1], ">>>>>>> feature"}),
		"a conflict end under it":    joinLines([]string{b[0], ">>>>>>> feature"}),
		"a conflict base under it":   joinLines([]string{b[0], "||||||| base"}),
		"a conflict end in a diff":   joinLines([]string{"+" + b[0], "+>>>>>>> feature"}),
		"links ending in commit ids": joinLines([]string{link("    // ", 1), link("    // ", 2)}),
		"links behind hashes":        joinLines([]string{link("    # ", 3), link("    # ", 4)}),
		"a link over a short line":   joinLines([]string{link("    // ", 5), "AwEH"}),
		"a certificate changed": joinLines([]string{" " + marker("BEGIN", "CERTIFICATE")}, framed("-", b[:2]),
			framed("+", b[1:]), []string{" " + marker("END", "CERTIFICATE")}),
		"a package lock": joinLines([]string{`  "integrity": "` + sri(1) + `",`, `  "integrity": "` + sri(2) + `",`}),
		"a module lock": joinLines([]string{
			"example.org/a v1.2.3 h1:" + testsecret.Synthetic(3, 43) + "=",
			"example.org/a v1.2.3/go.mod h1:" + testsecret.Synthetic(4, 43) + "="}),
		"a yarn lock": joinLines([]string{"  integrity " + sri(5), "  integrity " + sri(6)}),
		"hex digests": joinLines([]string{digest(7), digest(8), digest(9)}),
		"a hex dump": joinLines([]string{
			"00000000  4d 5a 90 00 03 00 00 00  04 00 00 00 ff ff 00 00  |MZ..............|",
			"00000010  b8 00 00 00 00 00 00 00  40 00 00 00 00 00 00 00  |........@.......|"}),
		"one long line alone": joinLines([]string{"a value:", b[0], "and so on"}),
		"paths": joinLines([]string{
			"internal/adapter/scanner/testdata/Provenance2/attestations",
			"internal/adapter/scanner/testdata/Provenance3/attestations"}),
		"long identifiers": joinLines([]string{
			"TestScanLineWorkIsLinearForEveryStage2OfTheScanner",
			"TestPrivateKeyBlockWorkIsLinearOverOneHundred4Lines"}),
		"a list of words": joinLines([]string{
			"Alpha+Bravo+Charlie+Delta+Echo+Foxtrot+Golf+Hotel2+India",
			"Juliett+Kilo+Lima+Mike+November+Oscar+Papa+Quebec3+Romeo"}),
	} {
		if got := KeyMaterialLine(text); got != 0 {
			t.Errorf("%s: line %d, want none", name, got)
		}
	}
}
