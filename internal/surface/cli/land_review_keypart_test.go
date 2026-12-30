package cli

import (
	"strconv"
	"strings"
	"testing"

	"github.com/intentdriven/abcd/internal/testsecret"
)

// Land review calls no provider for a branch with part of a private key in it,
// with or without the line that opens its block, in any of the texts it reads.
// Markers are assembled from halves at run time and every body is synthetic.

func TestLandReviewSendsNothingWhereATextHoldsPartOfAKey(t *testing.T) {
	mark := "PRIVATE" + " KEY-----"
	begin, end := "-----BEGIN "+mark, "-----END "+mark
	body := keyBody(2612281300, 4)
	shapes := map[string]string{
		"no opening marker": joined(body) + end + "\n",
		// Here the line refused is the opening marker's own.
		"the opening marker's line over a note and no end": begin + "\na note\n" + joined(body),
		"no marker at all":           joined(body) + "Zz9kQ1==\n",
		"one line and a shorter one": body[0] + "\nAwEH\n",
		"behind comment signs":       "// " + strings.Join(body, "\n// ") + "\n",
	}
	const current, before = `"notes/setup.txt"`, `"notes/setup.txt" as it was before the change`
	places := map[string]struct {
		arrange func(t *testing.T, dir, text string)
		of      string
		above   int
	}{
		"a file": {func(t *testing.T, dir, text string) {
			onBranch(t, dir, map[string]string{"notes/setup.txt": "notes\n" + text})
		}, current, 1},
		"an old version": {func(t *testing.T, dir, text string) {
			onMain(t, dir, map[string]string{"notes/setup.txt": "notes\n" + text})
			onBranch(t, dir, map[string]string{"notes/setup.txt": "notes on setup\nmore notes\n"})
		}, before, 1},
		"a commit message": {func(t *testing.T, dir, text string) {
			writeRel(t, dir, "notes/setup.txt", "notes\n")
			gitCmd(t, dir, "add", "-A")
			gitCommit(t, dir, "commit", "-q", "-m", "a fixture\n\n"+text)
		}, "a commit message", 2},
	}
	for shape, text := range shapes {
		for place, p := range places {
			t.Run(shape+" in "+place, func(t *testing.T) {
				dir, _ := landWorld(t)
				p.arrange(t, dir, text)
				refusedSendingNothing(t, dir, p.above+1, p.of, body)
			})
		}
	}
}

// A hunk that starts inside a certificate shows lines whose markers it does not
// hold, so the diff is refused although both versions of the file hold the
// whole block: where the change is inside the block, and where it is on the line
// after it.
func TestLandReviewSendsNothingWhereADiffHunkStartsMidBlock(t *testing.T) {
	body := keyBody(2612281400, 30)
	file := func(b []string, after string) string {
		return "-----BEGIN " + "CERTIFICATE-----\n" + joined(b) + "-----END " + "CERTIFICATE-----\n" + after + "\n"
	}
	inside := append([]string(nil), body...)
	inside[15] = testsecret.Synthetic(2612281499, 64)
	for name, changed := range map[string]string{
		"a line inside it": file(inside, "the root"),
		"the line after":   file(body, "the root, renewed"),
	} {
		t.Run(name, func(t *testing.T) {
			dir, _ := landWorld(t)
			onMain(t, dir, map[string]string{"notes/ca.txt": file(body, "the root")})
			onBranch(t, dir, map[string]string{"notes/ca.txt": changed})
			f, code, _, stderr := reviewParts(t, dir)
			if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "of the diff") {
				t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
			}
		})
	}
}

// A large file is sent as the lines around its change. Where those begin inside a
// certificate, no file and no hunk shows the block unwhole: only the request as
// put together holds its lines without the opening marker.
func TestLandReviewSendsNothingWhereOnlyAnExcerptHoldsTheLines(t *testing.T) {
	dir, _ := landWorld(t)
	lines := numbered("big", 3400)
	// The certificate stands on lines 1670 to 1690 and the excerpt around line
	// 1700 opens at line 1680, while the diff's hunk opens at line 1697.
	body := keyBody(2612281800, 19)
	lines[1669] = "-----BEGIN " + "CERTIFICATE-----"
	copy(lines[1670:1689], body)
	lines[1689] = "-----END " + "CERTIFICATE-----"
	onMain(t, dir, map[string]string{"notes/big.txt": joined(lines)})
	onBranch(t, dir, map[string]string{"notes/big.txt": changedAt(lines, 1700, "the one changed line")})
	f, code, stdout, stderr := reviewParts(t, dir)
	if code != 1 || f.calls.Load() != 0 || !strings.Contains(stderr, "of what would be sent") {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	for _, content := range body {
		if strings.Contains(stdout+stderr, content) {
			t.Errorf("the refusal shows the block's lines: %q", stderr)
		}
	}
}

func refusedSendingNothing(t *testing.T, dir string, line int, of string, body []string) {
	t.Helper()
	f, code, stdout, stderr := reviewParts(t, dir)
	if code != 1 || f.calls.Load() != 0 {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
	for _, say := range []string{"what looks like part of a private key at line " + strconv.Itoa(line) + " of " + of,
		"nothing was sent", "a reviewer that runs locally"} {
		if !strings.Contains(stderr, say) {
			t.Errorf("the refusal lacks %q: %q", say, stderr)
		}
	}
	for _, content := range body {
		if strings.Contains(stdout+stderr, content) {
			t.Errorf("the refusal shows the key: %q", stderr)
		}
	}
}

func TestLandReviewReviewsWholeBlocksOfOtherKindsAndDigests(t *testing.T) {
	block := func(label string, seed uint64) string {
		return "-----BEGIN " + label + "-----\n" + joined(keyBody(seed, 4)) + "-----END " + label + "-----\n"
	}
	dir, _ := landWorld(t)
	onBranch(t, dir, map[string]string{
		"notes/ca.txt":     block("CERTIFICATE", 2612281500),
		"notes/public.txt": block("PUBLIC KEY", 2612281600),
		"notes/ca.go": "package notes\n\nconst ca = `" + block("CERTIFICATE", 2612281510) + "`\n\nvar pub = []byte(`" +
			block("PUBLIC KEY", 2612281520) + "`)\n",
		"notes/go.sum": "example.org/a v1.2.3 h1:" + testsecret.Synthetic(2612281700, 43) + "=\n" +
			"example.org/a v1.2.3/go.mod h1:" + testsecret.Synthetic(2612281701, 43) + "=\n",
		"notes/dump.txt":   "00000000  4d 5a 90 00 03 00 00 00\n00000008  04 00 00 00 ff ff 00 00\n",
		"notes/single.txt": "one value:\n" + testsecret.Synthetic(2612281702, 64) + "\nand no more\n",
	})
	f, code, _, stderr := reviewParts(t, dir)
	if code != 0 || f.calls.Load() != 1 {
		t.Fatalf("exit %d, %d call(s), stderr %q", code, f.calls.Load(), stderr)
	}
}
