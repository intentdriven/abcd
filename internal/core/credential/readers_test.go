package credential

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// bypassPatterns are the lines a reader that bypasses the store writes.
var bypassPatterns = []struct {
	why string
	re  *regexp.Regexp
}{
	{"reads the abcd home directly instead of through Store", regexp.MustCompile(`credential\.(Machine|UserMachine)\(`)},
	{"writes the abcd home directly instead of through Set or Walk", regexp.MustCompile(`credential\.SetMachine\(`)},
	// A dot before the name makes it another program's file: ".credentials.json"
	// is where a harness keeps its own sign-in, and no name abcd gives.
	{"names a store file instead of resolving by name", regexp.MustCompile(`"([^"]*[^".])?(credentials\.json|credential-homes\.json)"`)},
	{"runs a keychain command instead of resolving by name", regexp.MustCompile(`"(find-generic-password|add-generic-password|secret-tool)"`)},
	{"reads a secret-shaped environment variable instead of resolving by name",
		regexp.MustCompile(`os\.(Getenv|LookupEnv)\("[A-Za-z0-9_]*(?i:token|secret|passw|api_?key|_key)[A-Za-z0-9_]*"\)`)},
}

// otherProgramsFiles are the quoted names another program gives its own
// credential file, which no abcd store uses: a line naming one, such as a
// list of file names a review never sends, reads no abcd credential.
var otherProgramsFiles = map[string]bool{
	`"application_default_credentials.json"`: true,
}

// bypassIn reports whether one pattern takes the line for a bypass, once each
// quoted name another program owns is taken out of it.
func bypassIn(re *regexp.Regexp, line string) bool {
	for _, m := range re.FindAllString(line, -1) {
		if !otherProgramsFiles[m] {
			return true
		}
	}
	return false
}

// TestEveryReaderGoesThroughTheStore (criterion 4, adr-2609221017021499
// ruling 3): outside this package, no production code reads a credential any
// way but Store(...).Resolve, writes one any way but Set or Walk, names the
// store's files, runs a keychain command, or reads a secret-shaped
// environment variable. It is a drift grep for an accidental bypass, not an
// evasion gate: a new reader written the obvious way fails here, naming the
// file and the line, while one written to slip past it (an aliased or dot
// import, a variable's name held in a variable, os.Environ, an argv built by
// concatenation) does not, and only cmd/ and internal/ are walked.
//
// The one exception to the keychain rule is the runner's Codex probe, which
// starts the security program with ProbeItem's words. The grep does not see it,
// since those words are spelt here; the item holds a word the probe made, under
// the probe's own account.
func TestEveryReaderGoesThroughTheStore(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("the module root is not where this test expects it: %v", err)
	}
	self := filepath.Join(root, "internal", "core", "credential")
	var scanned int
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p == self || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			scanned++
			for i, line := range strings.Split(string(raw), "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "//") {
					continue
				}
				for _, b := range bypassPatterns {
					if bypassIn(b.re, line) {
						rel, _ := filepath.Rel(root, p)
						t.Errorf("%s:%d %s:\n\t%s", filepath.ToSlash(rel), i+1, b.why, strings.TrimSpace(line))
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if scanned < 100 {
		t.Fatalf("scanned %d Go files; the walk did not reach the tree", scanned)
	}
}

// TestTheReaderGrepCatchesABypass proves the patterns bite: each line is one a
// bypassing reader would write.
func TestTheReaderGrepCatchesABypass(t *testing.T) {
	for _, line := range []string{
		`v, err := credential.Machine(home).Resolve("x")`,
		`credential.SetMachine(home, "x", v)`,
		`p := filepath.Join(home, ".abcd", "credentials.json")`,
		`p := home + "/.abcd/credentials.json"`,
		`p := "old-credentials.json"`,
		`names := []string{"application_default_credentials.json", "credentials.json"}`,
		`p := filepath.Join(home, ".abcd", "credential-homes.json")`,
		`exec.Command("security", "find-generic-password", "-w")`,
		`tok := os.Getenv("CLOUDFLARE_API_TOKEN")`,
		`k, _ := os.LookupEnv("OPENROUTER_API_KEY")`,
	} {
		hit := false
		for _, b := range bypassPatterns {
			hit = hit || bypassIn(b.re, line)
		}
		if !hit {
			t.Errorf("the grep misses a bypass: %s", line)
		}
	}
}

// TestTheReaderGrepPassesAnotherProgramsFile: the fence denies a harness's own
// sign-in file by name, which reads no credential.
func TestTheReaderGrepPassesAnotherProgramsFile(t *testing.T) {
	for _, line := range []string{`".claude/.credentials.json",`, `filepath.Join(dir, ".credentials.json")`, `"credentials", "application_default_credentials.json", "client_secret*.json",`} {
		for _, b := range bypassPatterns {
			if bypassIn(b.re, line) {
				t.Errorf("the grep takes %s for a bypass: it %s", line, b.why)
			}
		}
	}
}
