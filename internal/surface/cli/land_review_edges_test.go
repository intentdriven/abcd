package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/adapter/scanner"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// Edge cases of a review's material: texts too large for one check, files that
// move, secrets found in a whole text, and what is left behind by a call that
// fails.

// sixLarge puts six files on main that are over 1 MiB together and changes
// one line of each on the branch. far, when set, replaces line 100 of the
// last one, which no excerpt reaches.
func sixLarge(t *testing.T, dir, far string) {
	t.Helper()
	base, change := map[string]string{}, map[string]string{}
	for _, name := range []string{"f0.txt", "f1.txt", "f2.txt", "f3.txt", "f4.txt", "f5.txt"} {
		lines := numbered(name, 3400)
		if name == "f5.txt" && far != "" {
			lines[99] = far
		}
		base[name] = joined(lines)
		change[name] = changedAt(lines, 1700, "changed in "+name)
	}
	onMain(t, dir, base)
	onBranch(t, dir, change)
}

// Whole texts that pass the embargo check's limit only one at a time are
// reviewed, and the last of them is still checked.
func TestLandReviewJudgesEachLargeFileOnItsOwn(t *testing.T) {
	t.Run("reviewed", func(t *testing.T) {
		dir, _ := landWorld(t)
		sixLarge(t, dir, "")
		f, code, _, stderr := reviewParts(t, dir)
		if code != 0 || f.calls.Load() != 1 {
			t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
		}
	})
	t.Run("a name in the last file", func(t *testing.T) {
		dir, _ := landWorld(t)
		writeRel(t, dir, ".abcd/.work.local/private-names.txt", "zebrafish-tool\n")
		sixLarge(t, dir, "built with Zebrafish-Tool here")
		f, code, _, stderr := reviewParts(t, dir)
		if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "line 100 of f5.txt") {
			t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
		}
	})
}

// A single text past the check's limit refuses and says which file it is.
func TestLandReviewNamesAFileTooLargeToCheck(t *testing.T) {
	dir, _ := landWorld(t)
	lines := numbered("huge", 17000)
	if n := len(joined(lines)); n <= 1<<20 {
		t.Fatalf("the file is %d bytes, not over the limit", n)
	}
	onMain(t, dir, map[string]string{"docs/huge.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"docs/huge.txt": changedAt(lines, 8000, "changed")})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "docs/huge.txt") || !strings.Contains(stderr, "too large to check") {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
}

// moved puts a large file on main and moves it on the branch, with line 1700
// changed when edit is set. far, when set, replaces line 100 on main.
func moved(t *testing.T, dir string, edit bool, far string) {
	t.Helper()
	lines := numbered("big", 3400)
	if far != "" {
		lines[99] = far
	}
	onMain(t, dir, map[string]string{"docs/big.txt": joined(lines)})
	gitCmd(t, dir, "mv", "docs/big.txt", "docs/moved.txt")
	if edit {
		writeRel(t, dir, "docs/moved.txt", changedAt(lines, 1700, "the one changed line"))
		gitCmd(t, dir, "add", "-A")
	}
	gitCommit(t, dir, "commit", "-q", "-m", "move it")
}

// The diff holds only a moved file's changes, so the file is one sent in part,
// whether or not it was edited on the way.
func TestLandReviewShowsAMovedLargeFileAsSentInPart(t *testing.T) {
	for name, edit := range map[string]bool{"edited": true, "moved only": false} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			moved(t, dir, edit, "")
			f, code, stdout, stderr := reviewParts(t, dir, "--json")
			if code != 0 {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			sent := sentText(t, f)
			if strings.Contains(sent, "FILE NOT REPEATED docs/moved.txt") {
				t.Errorf("a moved file is said to be whole in the diff")
			}
			part := fileSection(t, sent, "PART OF FILE docs/moved.txt")
			want := "no line of its text is changed"
			if edit {
				want = "the one changed line"
			}
			if !strings.Contains(part, want) {
				t.Errorf("the part lacks %q:\n%.1500s", want, part)
			}
			if strings.Contains(sent, "big line 00010") {
				t.Errorf("lines far from any change were sent")
			}
			_, text, inPart := returnAt(t, stdout)
			if len(inPart) != 1 || inPart[0] != "docs/moved.txt" || !strings.Contains(text, `"docs/moved.txt"`) {
				t.Errorf("in_part = %v, return:\n%s", inPart, text)
			}
		})
	}
	t.Run("a secret on an unsent line", func(t *testing.T) {
		dir, _ := landWorld(t)
		moved(t, dir, true, "key = sk-or-v1-"+testsecret.SyntheticHex(2612261100, 64))
		f, code, _, stderr := reviewParts(t, dir)
		if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "docs/moved.txt") {
			t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
		}
	})
}

// keyBody is n lines shaped like a private key's body.
func keyBody(seed uint64, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = testsecret.Synthetic(seed+uint64(i), 64)
	}
	return out
}

func keyFile(body []string) string {
	mark := "PRIVATE" + " KEY-----"
	return "notes on setup\n-----BEGIN " + mark + "\n" + joined(body) + "-----END " + mark + "\nmore notes\n"
}

// A file carries a key block and the branch changes one line of it, so the diff
// shows lines of the key without the line that opens it. No line of the key, as
// it was or as it is now, may reach the provider: nothing does.
func TestLandReviewSendsNoKeyLineFoundInAWholeText(t *testing.T) {
	body := keyBody(2612261200, 24)
	after := append([]string(nil), body...)
	after[11] = testsecret.Synthetic(2612261300, 64)
	dir, _ := landWorld(t)
	onMain(t, dir, map[string]string{"notes/setup.txt": keyFile(body)})
	onBranch(t, dir, map[string]string{"notes/setup.txt": keyFile(after)})
	f, code, stdout, stderr := reviewParts(t, dir)
	if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "still stands") || !strings.Contains(stderr, "notes/setup.txt") {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	for i, line := range append(append([]string(nil), body...), after[11]) {
		if strings.Contains(stdout+stderr, line) {
			t.Errorf("the refusal shows key line %d", i)
		}
	}
}

// pairAugmenter finds a value only where the line above it opens a login, and
// then reports every place the value stands, as the external scanner does.
type pairAugmenter struct{ value string }

func (pairAugmenter) Available() error { return nil }

// It reads no exemption written in the text.
func (a pairAugmenter) WithoutExemptions() scanner.Augmenter { return a }

func (a pairAugmenter) Scan(text, file string) []scanner.Finding {
	lines := strings.Split(text, "\n")
	found := false
	for i := 1; i < len(lines); i++ {
		if strings.HasSuffix(lines[i-1], "begin-login") && strings.Contains(lines[i], a.value) {
			found = true
		}
	}
	var out []scanner.Finding
	for i, line := range lines {
		if at := strings.Index(line, a.value); found && at >= 0 {
			out = append(out, scanner.Finding{Line: i + 1, Column: at + 1, Matched: a.value, Kind: "token:pair"})
		}
	}
	return out
}

// A match that needs two lines is not lost when an excerpt opens between them.
func TestLandReviewSendsNoMatchThatAnExcerptEdgeSplits(t *testing.T) {
	value := "pw-" + testsecret.Synthetic(2612261400, 20)
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return pairAugmenter{value} }))
	dir, _ := landWorld(t)
	lines := numbered("big", 3400)
	// The excerpt around line 1700 opens at line 1680.
	lines[1678], lines[1679] = "run begin-login", "with "+value
	onMain(t, dir, map[string]string{"big.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"big.txt": changedAt(lines, 1700, "the one changed line")})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "still stands") || !strings.Contains(stderr, "big.txt") {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	if strings.Contains(stderr, value) {
		t.Fatalf("the refusal shows the value: %q", stderr)
	}
}

// Each heading within an excerpt has the marker token of this run.
func TestLandReviewMarksTheLinesOfAPartWithTheToken(t *testing.T) {
	dir, _ := landWorld(t)
	lines := numbered("big", 3400)
	onMain(t, dir, map[string]string{"big.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"big.txt": changedAt(lines, 1700, "the one changed line")})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	m := regexp.MustCompile(`(?m)^=== ([0-9a-f]{32}) PART OF FILE big\.txt`).FindStringSubmatch(sent)
	if m == nil || !strings.Contains(sent, "\n--- "+m[1]+" lines 1680-1720 ---\n") {
		t.Fatalf("the heading of the lines carries no token:\n%.1500s", fileSection(t, sent, "PART OF FILE big.txt"))
	}
}

// A file's name in abcd's own header is never read as a second verdict.
func TestLandReviewAcceptsAnAnswerAboutAFileNamedLikeAVerdict(t *testing.T) {
	dir, _ := landWorld(t)
	lines := numbered("big", 3400)
	onMain(t, dir, map[string]string{"verdict=1.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"verdict=1.txt": changedAt(lines, 1700, "changed")})
	_, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
}

// What is generated comes from the base commit, not from this checkout's own
// attribute file.
func TestLandReviewIgnoresTheCheckoutsOwnAttributes(t *testing.T) {
	dir, _ := landWorld(t)
	own := numbered("own", 400)
	onMain(t, dir, map[string]string{"own.txt": joined(own)})
	onBranch(t, dir, map[string]string{"own.txt": changedAt(own, 200, "changed own line")})
	if err := os.WriteFile(filepath.Join(dir, ".git", "info", "attributes"), []byte("own.txt linguist-generated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if fileSection(t, sentText(t, f), "FILE own.txt") == "" {
		t.Errorf("the checkout's attribute file changed what is sent")
	}
}

// The record of a failed call holds neither the provider's address nor its
// words.
func TestLandReviewRecordsAFailedCallWithoutTheProvidersWords(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "" })
	f.fail.Store(true)
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	traces := callTraces(t, dir)
	if code != 1 || len(traces) != 1 {
		t.Fatalf("exit %d, records %v, stderr %q", code, traces, stderr)
	}
	b, err := os.ReadFile(traces[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, not := range []string{"boom", "127.0.0.1", "change.txt"} {
		if strings.Contains(string(b), not) {
			t.Errorf("the record holds %q:\n%s", not, b)
		}
	}
	if !strings.Contains(string(b), "HTTP status 500") {
		t.Errorf("the record does not say what happened:\n%s", b)
	}
}

// A request the server turns down as it stands costs nothing and leaves no
// record, on an OpenAI-compatible block too.
func TestLandReviewKeepsNoRecordOfARefusedRequest(t *testing.T) {
	dir, _ := landWorld(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		http.Error(w, `{"error":{"message":"too long for this model"}}`, http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)
	cfg := abcdhome.Path(os.Getenv("HOME"), "config.json")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
		t.Fatal(err)
	}
	block := `{"oracle":{"api":{"my-server":{"base_url":"` + srv.URL + `/v1","models":["local-coder-30b"]}}}}`
	if err := os.WriteFile(cfg, []byte(block), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := reserveRun(t, dir, "land", "review", "my-server")
	if code != 1 || !strings.Contains(stderr, "400") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if traces := callTraces(t, dir); len(traces) != 0 {
		t.Fatalf("a refused request left a record: %v", traces)
	}
}
