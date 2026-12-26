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
	"github.com/intentdriven/abcd/internal/adapter/scanner"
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

// A value the scanner knows only by what stands beside it is cleared where it
// stands alone too.
func TestLandReviewClearsAValueWrittenWhereNoScanKnowsIt(t *testing.T) {
	value := "pw-" + testsecret.Synthetic(2612262200, 20)
	t.Cleanup(scanner.SetDefaultAugmenter(func(string) scanner.Augmenter { return pairAugmenter{value} }))
	dir, _ := landWorld(t)
	writeRel(t, dir, "conf.txt", "run begin-login\nwith "+value+"\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "set it up\n\nthe old one was "+value+" until now")
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if got := f.received(); strings.Contains(got, value) {
		t.Fatal("the value reached the provider")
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
			if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "private-key block") || !strings.Contains(stderr, "notes/setup.txt") {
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
