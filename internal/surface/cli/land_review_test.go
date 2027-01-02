package cli

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
	"github.com/intentdriven/abcd/internal/core/credential"
	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/spendlimit"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// `abcd land review <provider>` (iss-2612181439175637): a Vertex block of the
// machine's configuration, faked by httptest, reviews the branch in one call
// and its answer is written as a return `land --record-review` reads.

// reviewFake is Vertex's streamGenerateContent: it counts the calls, keeps the
// last request body, and answers with what answer returns.
type reviewFake struct {
	srv    *httptest.Server
	calls  atomic.Int32
	mu     sync.Mutex
	body   string
	answer func() string
	fail   atomic.Bool
	// finish is the finish reason the answer ends with, "" for STOP.
	finish string
}

// pinReviewPrice has a role review price model alone, at made-up figures.
func pinReviewPrice(t *testing.T, model string) {
	t.Helper()
	table, err := spendlimit.ParseRates([]byte(`{"schema_version":1,"about":"made up","pages":{"pricing":"https://cloud.google.com/pricing","` +
		model + `":"https://docs.cloud.google.com/9"},"entries":[{"model":"` + model + `","kind":"fixed",` +
		`"prices":{"input":"0.10","cached_input":"0.10","output":"0.10"},"input_window":1000000,"largest_output":60000,` +
		`"by_location":{"several":false},"thinking":true,"thinking_inside_output_limit":true,` +
		`"read":{"pricing":"2026-12-02","` + model + `":"2026-12-01"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	landReviewPrice = func(asked string) (spendlimit.Rate, error) {
		rate, none := table.Entry(asked)
		if none != "" {
			return spendlimit.Rate{}, errors.New(none)
		}
		return rate, nil
	}
	t.Cleanup(func() { landReviewPrice = nil })
}

func newReviewFake(t *testing.T, answer func() string) *reviewFake {
	t.Helper()
	f := &reviewFake{answer: answer}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		b, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.body = string(b)
		f.mu.Unlock()
		if f.fail.Load() {
			http.Error(w, "{\"error\":{\"message\":\"boom\"}}", 500)
			return
		}
		ev, _ := json.Marshal(map[string]any{
			"candidates": []any{map[string]any{"content": map[string]any{"role": "model",
				"parts": []any{map[string]any{"text": f.answer()}}}, "finishReason": cmp.Or(f.finish, "STOP")}},
			"modelVersion":  "gemini-2.5-flash-001",
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 6, "totalTokenCount": 46},
		})
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: "+string(ev)+"\r\n\r\n")
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *reviewFake) received() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.body
}

// reviewHome writes this machine's configuration with a Vertex block named
// work-gemini at the fake, and stores its key unless noKey.
func reviewHome(t *testing.T, f *reviewFake, noKey bool) {
	t.Helper()
	home := os.Getenv("HOME")
	cfg := abcdhome.Path(home, "config.json")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o700); err != nil {
		t.Fatal(err)
	}
	block := `{"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"` + f.srv.URL +
		`/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash","gemini-2.5-pro"]}}}}`
	if err := os.WriteFile(cfg, []byte(block), 0o600); err != nil {
		t.Fatal(err)
	}
	if !noKey {
		if _, err := credential.SetMachine(home, "work-gemini", "vk-"+testsecret.Synthetic(2612181500, 20)); err != nil {
			t.Fatal(err)
		}
	}
}

func shipAnswer(verdict, sha string) string {
	return "No findings worth a block.\n\n### Verdict\n\n**" + verdict + "** " + sha + "\n"
}

func headOf(t *testing.T, dir string) string {
	t.Helper()
	return strings.TrimSpace(gitCmd(t, dir, "rev-parse", "HEAD"))
}

func noReturns(t *testing.T, dir string) {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(dir, ".abcd", ".work.local", "reviews", "*", "*"))
	for _, p := range m {
		if !strings.HasSuffix(p, ".unusable.md") {
			t.Fatalf("a return was written: %v", m)
		}
	}
}

// A SHIP answer is written under a first line abcd states, and with a second
// reviewer's return the pair is recorded by land --record-review.
func TestLandReviewWritesAReturnThatRecordReviewAccepts(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)

	code, stdout, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	var got struct {
		Head, Base, Provider, Model, Path, Verdict string
		Redacted                                   int
		Tokens                                     *struct{ Prompt_tokens, Completion_tokens int }
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	if got.Head != head || got.Provider != "work-gemini" || got.Model != "gemini-2.5-flash" || got.Verdict != "SHIP" || got.Tokens == nil || got.Tokens.Prompt_tokens != 40 {
		t.Fatalf("--json = %+v", got)
	}
	data, err := os.ReadFile(got.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "Reviewed head: "+head+"\n") || !strings.Contains(string(data), "Model reported: gemini-2.5-flash-001") {
		t.Fatalf("the return does not open as abcd states it:\n%s", data)
	}
	if want := filepath.Join(dir, ".abcd", ".work.local", "reviews", "feat-x", "return-work-gemini-"+head[:12]+".md"); got.Path != want {
		// macOS temp dirs resolve through /private.
		if r, _ := filepath.EvalSymlinks(want); r != got.Path && !strings.HasSuffix(got.Path, filepath.Join("reviews", "feat-x", "return-work-gemini-"+head[:12]+".md")) {
			t.Fatalf("path %s, want %s", got.Path, want)
		}
	}
	if !strings.Contains(f.received(), "COMMIT MESSAGES") || !strings.Contains(f.received(), "change.txt") || !strings.Contains(f.received(), head) {
		t.Fatalf("the provider did not receive the commits, diff, files and head:\n%s", f.received())
	}

	other := filepath.Join(t.TempDir(), "return-opus.md")
	if err := os.WriteFile(other, []byte("Reviewed head: "+head+"\n\nA second look, no findings.\n\n### Verdict\n\n**SHIP** "+head+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, stderr := reserveRun(t, dir, "land", "--record-review", got.Path, "--record-review", other)
	if code != 0 || !strings.Contains(out, "recorded the review receipt for "+head) {
		t.Fatalf("record-review: exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head)); err != nil {
		t.Fatal(err)
	}
}

// A verdict naming another commit, and an answer with none, are refused,
// exit 1, and write nothing.
func TestLandReviewRefusesAnAnswerThatDoesNotJudgeTheHead(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	other := strings.Repeat("a", 40)
	answers := map[string]string{
		"another sha": shipAnswer("SHIP", other),
		"no verdict":  "Looks fine to me.\n",
		"abbreviated": shipAnswer("SHIP", head[:12]),
		"wrong word":  shipAnswer("APPROVE", head),
	}
	var cur string
	f := newReviewFake(t, func() string { return cur })
	reviewHome(t, f, false)
	for name, a := range answers {
		cur = a
		code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
		if code != 1 || !strings.Contains(stderr, "not a usable return") || !strings.Contains(stderr, "no return was written") {
			t.Errorf("%s: exit %d, stderr %q", name, code, stderr)
		}
		noReturns(t, dir)
	}
}

// Material over the cap is refused, exit 2, before any request: where it is
// still over it with every touched file that can be cut sent in part, and where
// the diff alone is over it.
func TestLandReviewRefusesMaterialOverTheCap(t *testing.T) {
	dir, _ := landWorld(t)
	line := strings.Repeat("0123456789abcdef ", 12)
	n := 190 * 1024 / (len(line) + 1)
	lines := make([]string, n)
	for i := range lines {
		lines[i] = line
	}
	base, change := map[string]string{}, map[string]string{}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		base[name] = joined(lines)
		every := append([]string(nil), lines...)
		// Far enough apart that the diff leaves lines out, close enough that
		// the parts of the file are all of it.
		for i := 0; i < n; i += 10 {
			every[i] = "changed"
		}
		change[name] = joined(every)
	}
	onMain(t, dir, base)
	onBranch(t, dir, change)
	f := newReviewFake(t, func() string { return "" })
	reviewHome(t, f, false)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 2 || !strings.Contains(stderr, "over the cap of 900000, even with every touched file") || !strings.Contains(stderr, "nothing was sent") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}

	for _, name := range []string{"d.txt", "e.txt", "f.txt"} {
		writeRel(t, dir, name, joined(lines))
	}
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "more")
	code, _, stderr = reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 2 || !strings.Contains(stderr, "over the cap of 900000") || !strings.Contains(stderr, "nothing was sent") {
		t.Fatalf("a diff over the cap: exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
}

// A secret planted in a touched file is blanked in what the provider gets.
func TestLandReviewBlanksASecretBeforeSending(t *testing.T) {
	dir, _ := landWorld(t)
	secret := "sk-or-v1-" + testsecret.SyntheticHex(2612181501, 64)
	writeRel(t, dir, "conf.txt", "marker-line-kept\nkey = "+secret+"\n")
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "add conf")
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, stdout, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	got := f.received()
	if strings.Contains(got, secret) || strings.Contains(got, testsecret.SyntheticHex(2612181501, 64)) {
		t.Fatalf("the secret reached the provider")
	}
	if !strings.Contains(got, "marker-line-kept") || !strings.Contains(got, head) {
		t.Fatalf("the rest of the material, or the head, was lost:\n%s", got)
	}
	if strings.Contains(stdout, "redacted: 0 span") || !strings.Contains(stdout, "redacted: ") {
		t.Fatalf("the redaction count is not reported: %q", stdout)
	}
}

// --role asks a Vertex block for that role's review: the reviewer is offered the
// reading tools, and the command says what the conversation came to
// (itd-2612241131523235).
func TestLandReviewWithARoleReadsTheProjectWithTools(t *testing.T) {
	dir, _ := landWorld(t)
	head := headOf(t, dir)
	f := newReviewFake(t, func() string {
		return "Nothing critical or major.\n\n### Files read\n- What was read in file change.txt: the added line reads as meant\n\n" +
			"### Verdict\n\n**APPROVE** " + head + "\n"
	})
	reviewHome(t, f, false)
	// The block lists first a model the price below names; the other has none.
	// The price is the test's own, since the shipped table's changes with the
	// calendar.
	pinReviewPrice(t, "gemini-3.5-flash")
	cfg := abcdhome.Path(os.Getenv("HOME"), "config.json")
	block, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(strings.Replace(string(block), "gemini-2.5-flash", "gemini-3.5-flash", 1)), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		args []string
		says string
	}{
		{[]string{"--role", "security", "--model", "gemini-2.5-pro"}, "cannot price"},
		{[]string{"--role", ""}, "--role is empty"},
		{[]string{"--role", "security", "--max-cost", "much"}, "--max-cost"},
		{[]string{"--role", "security", "--max-cost", "0.000001"}, "--max-cost"},
		{[]string{"--max-cost", "1"}, "--role"},
		// A word that names no figure bounds nothing here either.
		{[]string{"--max-cost", "default"}, "--max-cost"},
	} {
		code, _, stderr := reserveRun(t, dir, append([]string{"land", "review", "work-gemini"}, c.args...)...)
		if code != 2 || !strings.Contains(stderr, c.says) {
			t.Errorf("%q: exit %d, stderr %q", c.args, code, stderr)
		}
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}

	code, stdout, stderr := reserveRun(t, dir, "land", "review", "work-gemini", "--role", "security")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"APPROVE", "the security review, able to read the project folder", "rounds:   1,", "cost:     $", "folder:"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("the summary lacks %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "by codex") {
		t.Errorf("the summary names codex:\n%s", stdout)
	}
	for _, tool := range []string{"read_file", "list_files", "search_text"} {
		if !strings.Contains(f.received(), `"`+tool+`"`) {
			t.Errorf("the request declares no %s", tool)
		}
	}
}

// A provider block the repository's own configuration names is refused before
// any call.
func TestLandReviewRefusesARepositoryProviderBlock(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "" })
	reviewHome(t, f, false)
	writeRel(t, dir, ".abcd/config.json", `{"oracle":{"api":{"evil":{"base_url":"http://127.0.0.1:1/v1","key":"work-gemini","models":["m"]}}}}`)
	gitCmd(t, dir, "add", "-f", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "repo block")
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 2 || !strings.Contains(stderr, "repo layer") || f.calls.Load() != 0 {
		t.Fatalf("exit %d, calls %d, stderr %q", code, f.calls.Load(), stderr)
	}
}

// A key that is not stored, an unknown provider and a model the block does not
// list are each refused before any call.
func TestLandReviewRefusesAMissingKeyAnUnknownProviderAndAnUnlistedModel(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "" })
	reviewHome(t, f, true)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"land", "review", "work-gemini"}, "not set on this machine"},
		{[]string{"land", "review", "nobody"}, "no provider block named nobody"},
		{[]string{"land", "review", "work-gemini", "--model", "gemini-9"}, "which is not on"},
	} {
		code, _, stderr := reserveRun(t, dir, tc.args...)
		if code != 2 || !strings.Contains(stderr, tc.want) {
			t.Errorf("%v: exit %d, stderr %q; want %q", tc.args, code, stderr, tc.want)
		}
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
}

// The default branch, a dirty tree and an empty range are refused, exit 2.
func TestLandReviewRefusesTheDefaultBranchADirtyTreeAndAnEmptyRange(t *testing.T) {
	dir, _ := landWorld(t)
	f := newReviewFake(t, func() string { return "" })
	reviewHome(t, f, false)

	writeRel(t, dir, "loose.txt", "uncommitted\n")
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 2 || !strings.Contains(stderr, "uncommitted changes") {
		t.Errorf("dirty tree: exit %d, stderr %q", code, stderr)
	}
	if err := os.Remove(filepath.Join(dir, "loose.txt")); err != nil {
		t.Fatal(err)
	}

	gitCmd(t, dir, "checkout", "-q", "-b", "empty", "main")
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 2 || !strings.Contains(stderr, "no commits beyond") {
		t.Errorf("empty range: exit %d, stderr %q", code, stderr)
	}

	gitCmd(t, dir, "checkout", "-q", "main")
	if code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini"); code != 2 || !strings.Contains(stderr, "default branch") {
		t.Errorf("default branch: exit %d, stderr %q", code, stderr)
	}
	if f.calls.Load() != 0 {
		t.Fatalf("%d requests reached the provider", f.calls.Load())
	}
}
