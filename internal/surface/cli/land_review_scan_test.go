package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// What the request holds after every text has been read, and which answers
// count as a review.

// Two keys that open with the same line, one in a touched file and one in a
// commit message: every line of both is cleared.
func TestLandReviewClearsBothKeysThatOpenAlike(t *testing.T) {
	inFile := keyBody(2612262000, 8)
	inMessage := keyBody(2612262100, 8)
	inMessage[0] = inFile[0]
	dir, _ := landWorld(t)
	writeRel(t, dir, "notes/setup.txt", keyFile(inFile))
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "a fixture\n\n"+keyFile(inMessage))
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for i, line := range append(append([]string(nil), inFile...), inMessage...) {
		if strings.Contains(f.received(), line) {
			t.Errorf("key line %d reached the provider", i)
		}
	}
}

// What is masked is what the scanner found, and the rest of its line reaches
// the reviewer. The return says where the request was masked, and the request
// says what a mask is.
func TestLandReviewMasksOnlyWhatTheScannerFound(t *testing.T) {
	hex := testsecret.SyntheticHex(2612262200, 64)
	dir, _ := landWorld(t)
	onBranch(t, dir, map[string]string{"tool.go": "run(everything) // sk-or-v1-" + hex + "\n"})
	f, code, stdout, stderr := reviewParts(t, dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if strings.Contains(sent, hex) {
		t.Fatal("the token reached the provider")
	}
	if !strings.Contains(sent, "+run(everything) // ") {
		t.Errorf("the code beside the token was not sent:\n%s", sent)
	}
	if !strings.Contains(f.received(), "may have been masked before sending") {
		t.Errorf("the request does not say what a mask is")
	}
	if !strings.Contains(sent, " MASKED BY ABCD ===\n\"tool.go\" 2\n") {
		t.Errorf("the request does not count the masks by file:\n%s", sent)
	}
	// Once in the diff and once in the file's own section.
	if _, text, _ := returnAt(t, stdout); !strings.Contains(text, "\nMasked before sending, by place: \"tool.go\" 2\n") {
		t.Errorf("the return does not say where it was masked:\n%s", text)
	}
}

// Short lines inside a key block are words of the code elsewhere, and are
// neither masked nor refused there.
func TestLandReviewMasksNoWordOfAShortKeyLine(t *testing.T) {
	mark := "PRIVATE" + " KEY-----"
	dir, _ := landWorld(t)
	onBranch(t, dir, map[string]string{
		"notes/setup.txt": "-----BEGIN " + mark + "\nexec\nFILE\n-----END " + mark + "\n",
		"tool.go":         "// FILE is read\nexec(everything)\n",
	})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	for _, want := range []string{"+exec(everything)", "// FILE is read", " FILE tool.go ==="} {
		if !strings.Contains(sent, want) {
			t.Errorf("the request lacks %q", want)
		}
	}
}

// The settings the scan takes from the repository are those the base commit
// holds, or nothing is sent.
func TestLandReviewRefusesAChangeToTheScanSettings(t *testing.T) {
	const pii, leaks = ".abcd/config/pii.json", ".abcd/config/gitleaks.json"
	for name, c := range map[string]struct {
		setting string
		arrange func(t *testing.T, dir string)
	}{
		"changed": {pii, func(t *testing.T, dir string) {
			onMain(t, dir, map[string]string{pii: "{}\n"})
			onBranch(t, dir, map[string]string{pii: "{ }\n"})
		}},
		"added": {leaks, func(t *testing.T, dir string) {
			onBranch(t, dir, map[string]string{leaks: "{}\n"})
		}},
		"deleted": {pii, func(t *testing.T, dir string) {
			onMain(t, dir, map[string]string{pii: "{}\n"})
			gitCmd(t, dir, "rm", "-q", pii)
			gitCommit(t, dir, "commit", "-q", "-m", "the change")
		}},
		// The fixture's branch already carries a commit of its own.
		"on disk and in no commit": {leaks, func(t *testing.T, dir string) {
			writeRel(t, dir, ".git/info/exclude", leaks+"\n")
			writeRel(t, dir, leaks, "{}\n")
		}},
		"another spelling": {pii, func(t *testing.T, dir string) {
			onBranch(t, dir, map[string]string{".abcd/config/PII.json": "{}\n"})
			if _, err := os.Stat(filepath.Join(dir, pii)); err != nil {
				t.Skip("this file system does not fold case, so the scan does not open that file")
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			c.arrange(t, dir)
			f, code, _, stderr := reviewParts(t, dir)
			if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, c.setting+" on disk") || !strings.Contains(stderr, "nothing was sent") {
				t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
			}
		})
	}
}

// Settings the branch leaves as they were stop nothing, and a request with no
// mask in it lists none.
func TestLandReviewReviewsABranchThatLeavesTheScanSettings(t *testing.T) {
	dir, _ := landWorld(t)
	onMain(t, dir, map[string]string{".abcd/config/pii.json": "{}\n"})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if strings.Contains(sentText(t, f), "MASKED BY ABCD ===") {
		t.Errorf("a list of masks was sent with none to list")
	}
}

// The number told for a place counts what the scanner found: a private key's
// block is one finding in each section and leaves two marks in each.
func TestLandReviewCountsFindingsAndNotMarks(t *testing.T) {
	mark := "PRIVATE" + " KEY-----"
	dir, _ := landWorld(t)
	onBranch(t, dir, map[string]string{"notes/setup.txt": "-----BEGIN " + mark + "\nexec\nFILE\n-----END " + mark + "\n"})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if !strings.Contains(sent, " MASKED BY ABCD ===\n\"notes/setup.txt\" 2\n") {
		t.Errorf("the two findings are not listed:\n%s", sent)
	}
	section := fileSection(t, sent, "FILE notes/setup.txt")
	if !strings.Contains(section, "*****") || !strings.Contains(section, "[redacted-pem-body:") {
		t.Errorf("the one finding did not leave two marks:\n%s", section)
	}
	if !strings.Contains(f.received(), "not a count of marks") {
		t.Errorf("the request does not say what the number is")
	}
}

// Each mask is counted under its own file, whatever git makes of the name on
// the line that opens its diff, and the request names the files as the return
// does.
func TestLandReviewCountsAMaskUnderItsOwnFile(t *testing.T) {
	accented, spaced := "caf\u00e9/tool.go", "x b/tool.go"
	dir, _ := landWorld(t)
	onBranch(t, dir, map[string]string{
		accented: "run() // sk-or-v1-" + testsecret.SyntheticHex(2612262600, 64) + "\n",
		spaced:   "run() // sk-or-v1-" + testsecret.SyntheticHex(2612262700, 64) + "\n",
	})
	f, code, stdout, stderr := reviewParts(t, dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	want := "\"" + accented + "\" 2, \"" + spaced + "\" 2"
	if _, text, _ := returnAt(t, stdout); !strings.Contains(text, "\nMasked before sending, by place: "+want+"\n") {
		t.Errorf("the return counts the masks elsewhere:\n%s", text)
	}
	if sent := sentText(t, f); !strings.Contains(sent, " MASKED BY ABCD ===\n"+want+"\n") {
		t.Errorf("the request does not list the masked files:\n%s", sent)
	}
}

// A key block with no end, or with a stray line inside it, is not one the
// scanner can clear, so nothing is sent.
func TestLandReviewRefusesAKeyBlockItReadsOnlyInPart(t *testing.T) {
	mark := "PRIVATE" + " KEY-----"
	body := keyBody(2612262300, 6)
	for name, text := range map[string]string{
		"no end":       "notes\n-----BEGIN " + mark + "\n" + joined(body) + "and then other words follow\n",
		"a stray line": "notes\n-----BEGIN " + mark + "\n" + joined(body[:2]) + "cut here by a tool\n" + joined(body[2:]) + "-----END " + mark + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			onBranch(t, dir, map[string]string{"notes/setup.txt": text})
			f, code, _, stderr := reviewParts(t, dir)
			if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "private key") || !strings.Contains(stderr, "notes/setup.txt") {
				t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
			}
		})
	}
}

// Where the old version of a file is binary the diff prints none of it, so it
// goes whole and is never called unchanged.
func TestLandReviewSendsAFileThatWasBinaryBeforeWhole(t *testing.T) {
	dir, _ := landWorld(t)
	var wide strings.Builder
	for _, r := range "as it was\n" {
		wide.WriteRune(r)
		wide.WriteByte(0)
	}
	onMain(t, dir, map[string]string{"conv.txt": wide.String()})
	text := joined(numbered("conv", 3400))
	onBranch(t, dir, map[string]string{"conv.txt": text})
	f, code, stdout, stderr := reviewParts(t, dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if !strings.Contains(sent, "conv line 00010 ") || !strings.Contains(sent, "conv line 03400 ") {
		t.Errorf("the file's text was not sent")
	}
	if strings.Contains(sent, "no line of its text is changed") {
		t.Errorf("a changed file is said to be unchanged")
	}
	if _, _, inPart := returnAt(t, stdout); len(inPart) != 0 {
		t.Errorf("in_part = %v", inPart)
	}
}

// A hunk heading in the request is its line numbers and nothing after them.
func TestLandReviewSendsHunkHeadingsAsLineNumbersAlone(t *testing.T) {
	dir, _ := landWorld(t)
	lines := []string{"func outer() {"}
	lines = append(lines, numbered("\tbody", 40)...)
	lines = append(lines, "}")
	onMain(t, dir, map[string]string{"tool.go": joined(lines)})
	onBranch(t, dir, map[string]string{"tool.go": changedAt(lines, 30, "\tchanged")})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if !strings.Contains(sent, "\n@@ -") {
		t.Fatalf("no hunk heading was sent:\n%s", sent)
	}
	if m := regexp.MustCompile(`(?m)^@@ [^@]*@@.+$`).FindString(sent); m != "" {
		t.Errorf("a heading carries more than its numbers: %q", m)
	}
}

// A refusal made before the private names check does not print a path that
// check would match.
func TestLandReviewPrintsNoPathTheNamesListMatches(t *testing.T) {
	dir, _ := landWorld(t)
	writeRel(t, dir, ".abcd/.work.local/private-names.txt", "zebrafish-tool\n")
	lines := numbered("big", 3400)
	lines[99] = "key = sk-or-v1-" + testsecret.SyntheticHex(2612262400, 64)
	onMain(t, dir, map[string]string{"docs/zebrafish-tool.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"docs/zebrafish-tool.txt": changedAt(lines, 1700, "changed")})
	f, code, stdout, stderr := reviewParts(t, dir)
	if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "private names list matches") {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	if strings.Contains(strings.ToLower(stdout+stderr), "zebrafish") {
		t.Errorf("the refusal prints the path: %q", stderr)
	}
}

// chatReview answers for an OpenAI-compatible block on this machine with
// answer and finish ("" sends no finish reason), and runs one review.
func chatReview(t *testing.T, dir, answer, finish string) (int, string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		last := map[string]any{"index": 0, "delta": map[string]any{}}
		if finish != "" {
			last["finish_reason"] = finish
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, ev := range []map[string]any{
			{"id": "c1", "model": "local-coder-30b", "choices": []any{map[string]any{"index": 0, "delta": map[string]any{"content": answer}}}},
			{"id": "c1", "model": "local-coder-30b", "choices": []any{last}},
			{"id": "c1", "model": "local-coder-30b", "choices": []any{}, "usage": map[string]any{"prompt_tokens": 40, "completion_tokens": 512, "total_tokens": 552}},
		} {
			j, _ := json.Marshal(ev)
			_, _ = io.WriteString(w, "data: "+string(j)+"\n\n")
		}
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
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
	return code, stderr
}

// An answer the provider did not finish is refused, with or without a verdict
// in it, and says why; a finished one is accepted.
func TestLandReviewRefusesAnAnswerTheProviderCutShort(t *testing.T) {
	for name, tc := range map[string]struct {
		finish  string
		verdict bool
		want    string
	}{
		"cut before the verdict": {"length", false, "limit on its tokens"},
		"cut after the verdict":  {"length", true, "limit on its tokens"},
		"stopped by a filter":    {"content_filter", true, "content_filter"},
		"no reason given":        {"", true, "did not say why"},
		"complete":               {"stop", true, ""},
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			answer := "Reading the change now."
			if tc.verdict {
				answer = shipAnswer("SHIP", headOf(t, dir))
			}
			code, stderr := chatReview(t, dir, answer, tc.finish)
			if tc.want == "" {
				if code != 0 {
					t.Fatalf("exit %d, stderr %q", code, stderr)
				}
				return
			}
			if code != 1 || !strings.Contains(stderr, tc.want) || !strings.Contains(stderr, "answer tokens: 512") {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			if strings.Contains(stderr, "to use it") {
				t.Errorf("the refusal tells how to use a cut answer: %q", stderr)
			}
			noReturns(t, dir)
		})
	}
	t.Run("Vertex", func(t *testing.T) {
		dir, _ := landWorld(t)
		head := headOf(t, dir)
		f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
		f.finish = "MAX_TOKENS"
		reviewHome(t, f, false)
		code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
		if code != 1 || !strings.Contains(stderr, "limit on its tokens") || !strings.Contains(stderr, "MAX_TOKENS") {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		noReturns(t, dir)
	})
}
