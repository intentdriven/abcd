package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/intentdriven/abcd/internal/core/landing"
	"github.com/intentdriven/abcd/internal/core/landreview"
	"github.com/intentdriven/abcd/internal/testsecret"
)

// Cases for a branch whose touched files cannot all travel in full
// (iss-2612241043273192): what the provider gets instead, what the person is
// told, and what still stops a run.

// numbered is n distinct lines, each about 60 bytes, so a far line and a near
// one are told apart.
func numbered(prefix string, n int) []string {
	lines := make([]string, n)
	for i := range lines {
		lines[i] = fmt.Sprintf("%s line %05d of a long file that a branch touches in one place", prefix, i+1)
	}
	return lines
}

func joined(lines []string) string { return strings.Join(lines, "\n") + "\n" }

// onMain commits files on main, pushes it and rebases feat/x onto it, so they
// are part of the branch's base.
func onMain(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	gitCmd(t, dir, "checkout", "-q", "main")
	for name, text := range files {
		writeRel(t, dir, name, text)
	}
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "on the default branch")
	gitCmd(t, dir, "push", "-q", "origin", "main")
	gitCmd(t, dir, "fetch", "-q", "origin")
	gitCmd(t, dir, "checkout", "-q", "feat/x")
	gitCmd(t, dir, "rebase", "-q", "main")
}

func onBranch(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		writeRel(t, dir, name, text)
	}
	gitCmd(t, dir, "add", "-A")
	gitCommit(t, dir, "commit", "-q", "-m", "the change")
}

// changedAt is lines with line n (1-based) replaced.
func changedAt(lines []string, n int, with string) string {
	out := append([]string(nil), lines...)
	out[n-1] = with
	return joined(out)
}

// fileSection is the material's section under the marker that opens with what,
// up to the next marker.
func fileSection(t *testing.T, material, what string) string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^=== [0-9a-f]{32} ` + regexp.QuoteMeta(what) + `[^\n]*$`).FindStringIndex(material)
	if m == nil {
		return ""
	}
	rest := material[m[1]:]
	if i := strings.Index(rest, "\n=== "); i >= 0 {
		rest = rest[:i]
	}
	return rest
}

func reviewParts(t *testing.T, dir string, extra ...string) (*reviewFake, int, string, string) {
	t.Helper()
	head := headOf(t, dir)
	f := newReviewFake(t, func() string { return shipAnswer("SHIP", head) })
	reviewHome(t, f, false)
	code, stdout, stderr := reserveRun(t, dir, append([]string{"land", "review", "work-gemini"}, extra...)...)
	return f, code, stdout, stderr
}

func returnAt(t *testing.T, stdout string) (path, text string, inPart []string) {
	t.Helper()
	var got struct {
		Path   string   `json:"path"`
		InPart []string `json:"in_part"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	data, err := os.ReadFile(got.Path)
	if err != nil {
		t.Fatal(err)
	}
	return got.Path, string(data), got.InPart
}

// A file past the per-file limit carries a single edit: the provider gets the
// neighbourhood of that edit, and the model, the return and the receipt are each
// told which file was cut down.
func TestLandReviewSendsALargeFileAsItsChangedParts(t *testing.T) {
	dir, _ := landWorld(t)
	lines := numbered("big", 3400)
	onMain(t, dir, map[string]string{"docs/big.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"docs/big.txt": changedAt(lines, 1700, "the one changed line")})
	if n := len(joined(lines)); n <= landreview.MaxFileBytes {
		t.Fatalf("the file is %d bytes, not over the per-file limit", n)
	}
	f, code, stdout, stderr := reviewParts(t, dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	part := fileSection(t, sent, "PART OF FILE docs/big.txt")
	if part == "" {
		t.Fatalf("the material does not name docs/big.txt as sent in part:\n%.2000s", sent)
	}
	for _, want := range []string{"the one changed line", "big line 01699", "big line 01710", "lines "} {
		if !strings.Contains(part, want) {
			t.Errorf("the part lacks %q:\n%.2000s", want, part)
		}
	}
	if strings.Contains(sent, "big line 00010") || strings.Contains(sent, "big line 03000") {
		t.Errorf("lines far from the change were sent")
	}
	path, text, inPart := returnAt(t, stdout)
	if !strings.Contains(text, `Files sent to the reviewer in part: "docs/big.txt"`+"\n") {
		t.Errorf("the return's header does not name the file sent in part:\n%s", text)
	}
	if len(inPart) != 1 || inPart[0] != "docs/big.txt" {
		t.Errorf("--json in_part = %v", inPart)
	}

	head := headOf(t, dir)
	other := filepath.Join(t.TempDir(), "return-host.md")
	if err := os.WriteFile(other, []byte("Reviewed head: "+head+"\n\nNo findings.\n\n### Verdict\n\n**SHIP** "+head+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := reserveRun(t, dir, "land", "--record-review", path, "--record-review", other); code != 0 {
		t.Fatalf("record-review: exit %d, stderr %q", code, stderr)
	}
	receipt, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(landing.ReviewReceiptsRelDir), head))
	if err != nil {
		t.Fatal(err)
	}
	var rec struct {
		Reviews []struct {
			InPart []string `json:"in_part"`
		} `json:"reviews"`
	}
	if err := json.Unmarshal(receipt, &rec); err != nil {
		t.Fatal(err)
	}
	if len(rec.Reviews) != 2 || len(rec.Reviews[0].InPart) != 1 || rec.Reviews[0].InPart[0] != "docs/big.txt" || len(rec.Reviews[1].InPart) != 0 {
		t.Fatalf("the receipt does not name the file sent in part:\n%s", receipt)
	}
}

// Six files that do not all fit: no more of them are excerpted than it takes,
// and the biggest goes first.
func TestLandReviewCutsTheLargestFilesUntilTheBranchFits(t *testing.T) {
	dir, _ := landWorld(t)
	base, change := map[string]string{}, map[string]string{}
	for i, n := range []int{2800, 2700, 2600, 2500, 2400, 900} {
		name := fmt.Sprintf("f%d.txt", i)
		lines := numbered(name, n)
		base[name] = joined(lines)
		change[name] = changedAt(lines, 400, "changed in "+name)
	}
	onMain(t, dir, base)
	onBranch(t, dir, change)
	f, code, stdout, stderr := reviewParts(t, dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if len(sent) > landreview.MaxMaterialBytes+64 {
		t.Fatalf("%d bytes were sent", len(sent))
	}
	_, _, inPart := returnAt(t, stdout)
	// About 860,000 bytes of whole files: cutting the largest one is enough.
	if len(inPart) != 1 || inPart[0] != "f0.txt" {
		t.Fatalf("in_part = %v, want the largest file alone", inPart)
	}
	for _, name := range []string{"f1.txt", "f5.txt"} {
		if fileSection(t, sent, "FILE "+name) == "" || !strings.Contains(sent, name+" line 00001") {
			t.Errorf("%s was not sent whole", name)
		}
	}
}

// Two runs over one head differ in nothing but the random marker token.
func TestLandReviewGivesTheSameMaterialTwice(t *testing.T) {
	dir, _ := landWorld(t)
	base, change := map[string]string{}, map[string]string{}
	for _, name := range []string{"b.txt", "a.txt", "d.txt", "c.txt", "e.txt"} {
		lines := numbered("same", 3000)
		base[name] = joined(lines)
		change[name] = changedAt(lines, 1000, "changed")
	}
	onMain(t, dir, base)
	onBranch(t, dir, change)
	token := regexp.MustCompile(`[0-9a-f]{32}`)
	var got []string
	for range 2 {
		f, code, _, stderr := reviewParts(t, dir)
		if code != 0 {
			t.Fatalf("exit %d, stderr %q", code, stderr)
		}
		got = append(got, token.ReplaceAllString(sentText(t, f), "TOKEN"))
	}
	if got[0] != got[1] {
		t.Fatal("the same branch gave two different materials")
	}
}

// One file is marked linguist-generated on main, another by a line the branch
// adds. The first mark cuts its file down; the second is ignored.
func TestLandReviewReadsWhatIsGeneratedFromTheBase(t *testing.T) {
	dir, _ := landWorld(t)
	gen, own := numbered("gen", 400), numbered("own", 400)
	onMain(t, dir, map[string]string{".gitattributes": "gen.txt linguist-generated\n", "gen.txt": joined(gen), "own.txt": joined(own)})
	onBranch(t, dir, map[string]string{
		".gitattributes": "own.txt linguist-generated\n",
		"gen.txt":        changedAt(gen, 200, "changed generated line"),
		"own.txt":        changedAt(own, 200, "changed own line"),
	})
	f, code, stdout, stderr := reviewParts(t, dir, "--json")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if fileSection(t, sent, "PART OF FILE gen.txt") == "" || strings.Contains(sent, "gen line 00001") {
		t.Errorf("the base's generated file was not sent in part")
	}
	if fileSection(t, sent, "FILE own.txt") == "" || !strings.Contains(sent, "own line 00001") {
		t.Errorf("a file only the branch calls generated was not sent whole")
	}
	if _, _, inPart := returnAt(t, stdout); len(inPart) != 1 || inPart[0] != "gen.txt" {
		t.Errorf("in_part = %v", inPart)
	}
}

// A file the change adds whole is not repeated where it must be cut: its every
// line is in the diff.
func TestLandReviewDoesNotRepeatAFileTheDiffHoldsWhole(t *testing.T) {
	dir, _ := landWorld(t)
	text := joined(numbered("new", 3400))
	onBranch(t, dir, map[string]string{"new.txt": text})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	sent := sentText(t, f)
	if n := strings.Count(sent, "new line 01700 "); n != 1 {
		t.Errorf("a line of the added file is sent %d times, want once, in the diff", n)
	}
	if !strings.Contains(sent, "FILE NOT REPEATED new.txt") {
		t.Errorf("the material does not say the file is not repeated:\n%.1000s", sent)
	}
}

// Leaving a line out of the request does not take it out of inspection: a
// secret, a private name or a stray byte there stops the run before any call.
func TestLandReviewRefusesWhatStandsInAnUnsentPart(t *testing.T) {
	secret := "sk-or-v1-" + testsecret.SyntheticHex(2612261000, 64)
	for name, tc := range map[string]struct {
		far  string
		want []string
	}{
		"a secret":       {"key = " + secret, []string{"secret", "docs/big.txt", "line 100"}},
		"a private key":  {"-----BEGIN " + "OPENSSH PRIVATE KEY-----", []string{"private key", "docs/big.txt", "line 100"}},
		"a private name": {"built with Zebrafish-Tool here", []string{"private names list", "line 100 of docs/big.txt"}},
		"not UTF-8":      {"a stray \xff byte", []string{"docs/big.txt", "binary"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			writeRel(t, dir, ".abcd/.work.local/private-names.txt", "zebrafish-tool\n")
			lines := numbered("big", 3400)
			lines[99] = tc.far
			onMain(t, dir, map[string]string{"docs/big.txt": joined(lines)})
			onBranch(t, dir, map[string]string{"docs/big.txt": changedAt(lines, 1700, "the one changed line")})
			f, code, stdout, stderr := reviewParts(t, dir)
			if code != 1 || !strings.Contains(stderr, "nothing was sent") {
				t.Fatalf("exit %d, stderr %q", code, stderr)
			}
			for _, want := range tc.want {
				if !strings.Contains(stderr, want) {
					t.Errorf("the refusal lacks %q: %q", want, stderr)
				}
			}
			if strings.Contains(stdout+stderr, secret) || strings.Contains(strings.ToLower(stderr), "zebrafish") {
				t.Errorf("the refusal shows the matched text: %q", stderr)
			}
			if f.calls.Load() != 0 {
				t.Fatalf("%d requests reached the provider", f.calls.Load())
			}
		})
	}
}

// A secret inside the part that is sent is blanked, as in a whole file.
func TestLandReviewBlanksASecretInASentPart(t *testing.T) {
	dir, _ := landWorld(t)
	secret := "sk-or-v1-" + testsecret.SyntheticHex(2612261001, 64)
	lines := numbered("big", 3400)
	lines[1704] = "key = " + secret
	onMain(t, dir, map[string]string{"big.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"big.txt": changedAt(lines, 1700, "the one changed line")})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if strings.Contains(f.received(), testsecret.SyntheticHex(2612261001, 64)) {
		t.Fatal("the secret reached the provider")
	}
}

// slowReview is a provider that answers only after delay.
func slowReview(t *testing.T, dir string, delay time.Duration) *reviewFake {
	t.Helper()
	head := headOf(t, dir)
	f := newReviewFake(t, func() string {
		time.Sleep(delay)
		return shipAnswer("SHIP", head)
	})
	reviewHome(t, f, false)
	return f
}

func callTraces(t *testing.T, dir string) []string {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(dir, ".abcd", ".work.local", "logs", "land-review", "*"))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// --first-byte-wait (iss-2612241043310887): a provider that starts too late is
// reported with the option's name and leaves a note behind, and the same
// provider is read once the run allows it longer.
func TestLandReviewRaisesTheWaitForTheFirstByte(t *testing.T) {
	was := landreview.DefaultFirstByteWait
	t.Cleanup(func() { landreview.DefaultFirstByteWait = was })
	landreview.DefaultFirstByteWait = 100 * time.Millisecond

	dir, _ := landWorld(t)
	f := slowReview(t, dir, 600*time.Millisecond)
	code, _, stderr := reserveRun(t, dir, "land", "review", "work-gemini")
	if code != 1 || !strings.Contains(stderr, "no answer within 100ms") || !strings.Contains(stderr, "--first-byte-wait") {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	traces := callTraces(t, dir)
	if len(traces) != 1 {
		t.Fatalf("traces of the given-up call: %v", traces)
	}
	b, err := os.ReadFile(traces[0])
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Provider: work-gemini", "Model: gemini-2.5-flash", "Material sent: ", " bytes", "Waited: ", "may still be billed", "no answer began within the time limit"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the trace lacks %q:\n%s", want, b)
		}
	}
	if !strings.Contains(stderr, filepath.Base(traces[0])) {
		t.Errorf("the refusal does not name the trace: %q", stderr)
	}

	code, _, stderr = reserveRun(t, dir, "land", "review", "work-gemini", "--first-byte-wait", "20s")
	if code != 0 {
		t.Fatalf("with the wait raised: exit %d, stderr %q", code, stderr)
	}
	if n := f.calls.Load(); n != 2 {
		t.Fatalf("%d calls", n)
	}
	if got := callTraces(t, dir); len(got) != 1 {
		t.Fatalf("an answered call left a trace: %v", got)
	}
}

// The built-in allowance exceeds the former five minutes without passing the
// ceiling of a call, and a value of zero, below it or above that ceiling stops
// the run before any request.
func TestLandReviewKeepsTheWaitInsideTheCallsLimit(t *testing.T) {
	if d := landreview.DefaultFirstByteWait; d <= 5*time.Minute || d >= landreview.MaxFirstByteWait {
		t.Fatalf("the default wait is %s, the whole call's limit %s", d, landreview.MaxFirstByteWait)
	}
	dir, _ := landWorld(t)
	for _, wait := range []string{"31m", "0s", "-1m"} {
		f, code, _, stderr := reviewParts(t, dir, "--first-byte-wait", wait)
		if code != 2 || !strings.Contains(stderr, "--first-byte-wait") || f.calls.Load() != 0 {
			t.Errorf("%s: exit %d, %d call(s), stderr %q", wait, code, f.calls.Load(), stderr)
		}
	}
}

// A generated file the branch empties is not said to be unchanged.
func TestLandReviewSaysAnEmptiedGeneratedFileLostItsLines(t *testing.T) {
	dir, _ := landWorld(t)
	onMain(t, dir, map[string]string{".gitattributes": "gen.txt linguist-generated\n", "gen.txt": joined(numbered("gen", 40))})
	onBranch(t, dir, map[string]string{"gen.txt": ""})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	section := fileSection(t, sentText(t, f), "PART OF FILE gen.txt")
	if !strings.Contains(section, "what was removed") || strings.Contains(section, "is changed") {
		t.Errorf("the emptied file is told as %q", section)
	}
}
